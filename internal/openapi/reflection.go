package openapi

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"reflect"
	"regexp"
	"strings"
)

// ControllerReflector analyzes Go controller files to extract OpenAPI information
type ControllerReflector struct {
	fileSet     *token.FileSet
	packages    map[string]*ast.Package
	docPackages map[string]*doc.Package
}

// NewControllerReflector creates a new controller reflector
func NewControllerReflector() *ControllerReflector {
	return &ControllerReflector{
		fileSet:     token.NewFileSet(),
		packages:    make(map[string]*ast.Package),
		docPackages: make(map[string]*doc.Package),
	}
}

// AnalyzeControllerDirectory analyzes all Go files in a directory
func (cr *ControllerReflector) AnalyzeControllerDirectory(dir string) error {
	packages, err := parser.ParseDir(cr.fileSet, dir, nil, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("failed to parse directory %s: %w", dir, err)
	}

	for name, pkg := range packages {
		cr.packages[name] = pkg
		cr.docPackages[name] = doc.New(pkg, "./", doc.AllDecls)
	}

	return nil
}

// AnalyzeControllerFile analyzes a single Go controller file
func (cr *ControllerReflector) AnalyzeControllerFile(filename string) error {
	src, err := parser.ParseFile(cr.fileSet, filename, nil, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("failed to parse file %s: %w", filename, err)
	}

	// Create a package for this file
	pkgName := src.Name.Name
	if cr.packages[pkgName] == nil {
		cr.packages[pkgName] = &ast.Package{
			Name:  pkgName,
			Files: make(map[string]*ast.File),
		}
	}

	cr.packages[pkgName].Files[filename] = src
	cr.docPackages[pkgName] = doc.New(cr.packages[pkgName], "./", doc.AllDecls)

	return nil
}

// ExtractControllerInfo extracts OpenAPI information from a controller struct
func (cr *ControllerReflector) ExtractControllerInfo(controllerType reflect.Type) (*ControllerInfo, error) {
	info := &ControllerInfo{
		Name:    controllerType.Name(),
		Package: controllerType.PkgPath(),
		Methods: make(map[string]*MethodInfo),
	}

	// Extract methods from the controller
	for i := 0; i < controllerType.NumMethod(); i++ {
		method := controllerType.Method(i)

		// Skip unexported methods
		if !method.IsExported() {
			continue
		}

		methodInfo := &MethodInfo{
			Name:        method.Name,
			Type:        method.Type,
			Parameters:  cr.extractMethodParameters(method.Type),
			ReturnTypes: cr.extractMethodReturnTypes(method.Type),
		}

		// Try to extract documentation from source code
		if docInfo := cr.extractMethodDocumentation(controllerType.PkgPath(), controllerType.Name(), method.Name); docInfo != nil {
			methodInfo.Documentation = docInfo
		}

		info.Methods[method.Name] = methodInfo
	}

	return info, nil
}

// ControllerInfo holds information about a controller
type ControllerInfo struct {
	Name        string
	Package     string
	Methods     map[string]*MethodInfo
	Tags        []string
	Description string
}

// MethodInfo holds information about a controller method
type MethodInfo struct {
	Name          string
	Type          reflect.Type
	Parameters    []ParameterInfo
	ReturnTypes   []reflect.Type
	Documentation *MethodDocumentation
}

// ParameterInfo holds information about a method parameter
type ParameterInfo struct {
	Name string
	Type reflect.Type
}

// MethodDocumentation holds documentation extracted from comments
type MethodDocumentation struct {
	Summary     string
	Description string
	Tags        []string
	Parameters  []DocParameter
	Responses   []DocResponse
	Security    []string
	Deprecated  bool
}

// DocParameter holds parameter documentation
type DocParameter struct {
	Name        string
	Type        string
	In          string
	Required    bool
	Description string
	Example     string
}

// DocResponse holds response documentation
type DocResponse struct {
	Code        string
	Description string
	Type        string
	Example     string
}

// extractMethodParameters extracts parameter information from method type
func (cr *ControllerReflector) extractMethodParameters(methodType reflect.Type) []ParameterInfo {
	var params []ParameterInfo

	// Skip receiver (first parameter)
	for i := 1; i < methodType.NumIn(); i++ {
		paramType := methodType.In(i)
		params = append(params, ParameterInfo{
			Name: fmt.Sprintf("param%d", i),
			Type: paramType,
		})
	}

	return params
}

// extractMethodReturnTypes extracts return type information from method type
func (cr *ControllerReflector) extractMethodReturnTypes(methodType reflect.Type) []reflect.Type {
	var returnTypes []reflect.Type

	for i := 0; i < methodType.NumOut(); i++ {
		returnTypes = append(returnTypes, methodType.Out(i))
	}

	return returnTypes
}

// extractMethodDocumentation extracts documentation from Go comments
func (cr *ControllerReflector) extractMethodDocumentation(pkgPath, typeName, methodName string) *MethodDocumentation {
	// Try to find the documentation in parsed packages
	for _, docPkg := range cr.docPackages {
		for _, docType := range docPkg.Types {
			if docType.Name == typeName {
				for _, method := range docType.Methods {
					if method.Name == methodName {
						return cr.parseMethodDocumentation(method.Doc)
					}
				}
			}
		}
	}

	return nil
}

// parseMethodDocumentation parses Go doc comments into OpenAPI documentation
func (cr *ControllerReflector) parseMethodDocumentation(docText string) *MethodDocumentation {
	if docText == "" {
		return nil
	}

	doc := &MethodDocumentation{
		Parameters: make([]DocParameter, 0),
		Responses:  make([]DocResponse, 0),
		Security:   make([]string, 0),
		Tags:       make([]string, 0),
	}

	lines := strings.Split(docText, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		// Parse OpenAPI annotations
		if strings.HasPrefix(line, "@Summary") {
			doc.Summary = strings.TrimSpace(strings.TrimPrefix(line, "@Summary"))
		} else if strings.HasPrefix(line, "@Description") {
			doc.Description = strings.TrimSpace(strings.TrimPrefix(line, "@Description"))
		} else if strings.HasPrefix(line, "@Tags") {
			tagsStr := strings.TrimSpace(strings.TrimPrefix(line, "@Tags"))
			doc.Tags = strings.Split(tagsStr, ",")
			for i, tag := range doc.Tags {
				doc.Tags[i] = strings.TrimSpace(tag)
			}
		} else if strings.HasPrefix(line, "@Param") {
			param := cr.parseParamAnnotation(line)
			if param != nil {
				doc.Parameters = append(doc.Parameters, *param)
			}
		} else if strings.HasPrefix(line, "@Success") || strings.HasPrefix(line, "@Failure") {
			response := cr.parseResponseAnnotation(line)
			if response != nil {
				doc.Responses = append(doc.Responses, *response)
			}
		} else if strings.HasPrefix(line, "@Security") {
			securityStr := strings.TrimSpace(strings.TrimPrefix(line, "@Security"))
			doc.Security = append(doc.Security, securityStr)
		} else if strings.HasPrefix(line, "@Deprecated") {
			doc.Deprecated = true
		} else if doc.Summary == "" {
			// Use first line as summary if no @Summary annotation
			doc.Summary = line
		} else if doc.Description == "" {
			// Use subsequent lines as description
			doc.Description = line
		}
	}

	return doc
}

// parseParamAnnotation parses @Param annotation
// Format: @Param name type location required "description" example
func (cr *ControllerReflector) parseParamAnnotation(line string) *DocParameter {
	// Remove @Param prefix
	paramStr := strings.TrimSpace(strings.TrimPrefix(line, "@Param"))

	// Use regex to parse the parameter annotation
	// @Param name type location required "description" example
	re := regexp.MustCompile(`(\w+)\s+(\w+)\s+(\w+)\s+(true|false)\s+"([^"]+)"(?:\s+(.+))?`)
	matches := re.FindStringSubmatch(paramStr)

	if len(matches) < 6 {
		return nil
	}

	param := &DocParameter{
		Name:        matches[1],
		Type:        matches[2],
		In:          matches[3],
		Required:    matches[4] == "true",
		Description: matches[5],
	}

	if len(matches) > 6 {
		param.Example = matches[6]
	}

	return param
}

// parseResponseAnnotation parses @Success or @Failure annotation
// Format: @Success code {type} description
func (cr *ControllerReflector) parseResponseAnnotation(line string) *DocResponse {
	var prefix string
	if strings.HasPrefix(line, "@Success") {
		prefix = "@Success"
	} else if strings.HasPrefix(line, "@Failure") {
		prefix = "@Failure"
	} else {
		return nil
	}

	responseStr := strings.TrimSpace(strings.TrimPrefix(line, prefix))

	// Parse: code {type} description
	re := regexp.MustCompile(`(\d+)\s+\{([^}]+)\}\s+(.+)`)
	matches := re.FindStringSubmatch(responseStr)

	if len(matches) < 4 {
		return nil
	}

	return &DocResponse{
		Code:        matches[1],
		Type:        matches[2],
		Description: matches[3],
	}
}

// GetControllerMethods returns all methods for a controller
func (cr *ControllerReflector) GetControllerMethods(controllerInfo *ControllerInfo) []string {
	methods := make([]string, 0, len(controllerInfo.Methods))
	for name := range controllerInfo.Methods {
		methods = append(methods, name)
	}
	return methods
}

// GetMethodDocumentation returns documentation for a specific method
func (cr *ControllerReflector) GetMethodDocumentation(controllerInfo *ControllerInfo, methodName string) *MethodDocumentation {
	if method, exists := controllerInfo.Methods[methodName]; exists {
		return method.Documentation
	}
	return nil
}

// HasMethod checks if a controller has a specific method
func (cr *ControllerReflector) HasMethod(controllerInfo *ControllerInfo, methodName string) bool {
	_, exists := controllerInfo.Methods[methodName]
	return exists
}

// GetMethodParameters returns parameters for a specific method
func (cr *ControllerReflector) GetMethodParameters(controllerInfo *ControllerInfo, methodName string) []ParameterInfo {
	if method, exists := controllerInfo.Methods[methodName]; exists {
		return method.Parameters
	}
	return nil
}

// AnalyzeControllerPackage analyzes an entire controller package
func (cr *ControllerReflector) AnalyzeControllerPackage(packagePath string) (map[string]*ControllerInfo, error) {
	controllers := make(map[string]*ControllerInfo)

	// Parse the package directory
	err := cr.AnalyzeControllerDirectory(packagePath)
	if err != nil {
		return nil, err
	}

	// Extract controller information from each package
	for pkgName, docPkg := range cr.docPackages {
		for _, docType := range docPkg.Types {
			if strings.HasSuffix(docType.Name, "Controller") {
				controllerInfo := &ControllerInfo{
					Name:        docType.Name,
					Package:     pkgName,
					Description: docType.Doc,
					Methods:     make(map[string]*MethodInfo),
				}

				// Extract methods
				for _, method := range docType.Methods {
					methodInfo := &MethodInfo{
						Name:          method.Name,
						Documentation: cr.parseMethodDocumentation(method.Doc),
					}
					controllerInfo.Methods[method.Name] = methodInfo
				}

				controllers[docType.Name] = controllerInfo
			}
		}
	}

	return controllers, nil
}

// ExtractSwaggerAnnotations extracts Swagger/OpenAPI annotations from comments
func (cr *ControllerReflector) ExtractSwaggerAnnotations(comments *ast.CommentGroup) map[string]string {
	annotations := make(map[string]string)

	if comments == nil {
		return annotations
	}

	for _, comment := range comments.List {
		text := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))

		// Match @annotation value pattern
		re := regexp.MustCompile(`@(\w+)\s+(.+)`)
		matches := re.FindStringSubmatch(text)

		if len(matches) == 3 {
			annotations[matches[1]] = matches[2]
		}
	}

	return annotations
}

// GetControllerByName returns controller info by name
func (cr *ControllerReflector) GetControllerByName(controllers map[string]*ControllerInfo, name string) *ControllerInfo {
	return controllers[name]
}

// ListControllers returns all controller names
func (cr *ControllerReflector) ListControllers(controllers map[string]*ControllerInfo) []string {
	names := make([]string, 0, len(controllers))
	for name := range controllers {
		names = append(names, name)
	}
	return names
}
