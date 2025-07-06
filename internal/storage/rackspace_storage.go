package storage

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
)

// RackspaceConfig holds configuration for Rackspace Cloud Files
type RackspaceConfig struct {
	Username                  string
	APIKey                    string
	Region                    string
	Container                 string
	AuthURL                   string
	InternalURL               bool
	TempURLKey                string
	TempURLKey2               string
	URLType                   string // public, internal, or admin
	SwiftLargeObjectThreshold int64
}

// RackspaceStorage implements the Storage interface for Rackspace Cloud Files
type RackspaceStorage struct {
	*Adapter
	config      *RackspaceConfig
	authToken   string
	storageURL  string
	cdnURL      string
	httpClient  *http.Client
	tokenExpiry time.Time
}

// NewRackspaceStorage creates a new Rackspace Cloud Files storage instance
func NewRackspaceStorage(config DiskConfig) (*RackspaceStorage, error) {
	// Parse Rackspace-specific options
	username, _ := config.Options["username"].(string)
	apiKey, _ := config.Options["api_key"].(string)
	region, _ := config.Options["region"].(string)
	container, _ := config.Options["container"].(string)
	authURL, _ := config.Options["auth_url"].(string)
	tempURLKey, _ := config.Options["temp_url_key"].(string)
	urlType, _ := config.Options["url_type"].(string)

	if username == "" || apiKey == "" || region == "" || container == "" {
		return nil, fmt.Errorf("rackspace storage requires username, api_key, region, and container")
	}

	if authURL == "" {
		authURL = "https://identity.api.rackspacecloud.com/v2.0"
	}

	rackspaceConfig := &RackspaceConfig{
		Username:                  username,
		APIKey:                    apiKey,
		Region:                    region,
		Container:                 container,
		AuthURL:                   authURL,
		TempURLKey:                tempURLKey,
		URLType:                   urlType,
		SwiftLargeObjectThreshold: 5 * 1024 * 1024 * 1024, // 5GB
	}

	storage := &RackspaceStorage{
		Adapter:    NewAdapter(config),
		config:     rackspaceConfig,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}

	if err := storage.authenticate(); err != nil {
		return nil, fmt.Errorf("failed to authenticate with Rackspace: %w", err)
	}

	return storage, nil
}

// authenticate performs authentication with Rackspace Identity API
func (r *RackspaceStorage) authenticate() error {
	authData := map[string]interface{}{
		"auth": map[string]interface{}{
			"RAX-KSKEY:apiKeyCredentials": map[string]interface{}{
				"username": r.config.Username,
				"apiKey":   r.config.APIKey,
			},
		},
	}

	jsonData, err := json.Marshal(authData)
	if err != nil {
		return fmt.Errorf("failed to marshal auth data: %w", err)
	}

	req, err := http.NewRequest("POST", r.config.AuthURL+"/tokens", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create auth request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send auth request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("authentication failed with status: %d", resp.StatusCode)
	}

	var authResp struct {
		Access struct {
			Token struct {
				ID      string    `json:"id"`
				Expires time.Time `json:"expires"`
			} `json:"token"`
			ServiceCatalog []struct {
				Name      string `json:"name"`
				Type      string `json:"type"`
				Endpoints []struct {
					Region      string `json:"region"`
					PublicURL   string `json:"publicURL"`
					InternalURL string `json:"internalURL"`
					AdminURL    string `json:"adminURL"`
				} `json:"endpoints"`
			} `json:"serviceCatalog"`
		} `json:"access"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		return fmt.Errorf("failed to decode auth response: %w", err)
	}

	r.authToken = authResp.Access.Token.ID
	r.tokenExpiry = authResp.Access.Token.Expires

	// Find Cloud Files service endpoints
	for _, service := range authResp.Access.ServiceCatalog {
		if service.Type == "object-store" {
			for _, endpoint := range service.Endpoints {
				if endpoint.Region == r.config.Region {
					switch r.config.URLType {
					case "internal":
						r.storageURL = endpoint.InternalURL
					case "admin":
						r.storageURL = endpoint.AdminURL
					default:
						r.storageURL = endpoint.PublicURL
					}
					break
				}
			}
		}
	}

	if r.storageURL == "" {
		return fmt.Errorf("could not find storage URL for region: %s", r.config.Region)
	}

	return nil
}

// ensureAuthenticated checks if token is valid and re-authenticates if needed
func (r *RackspaceStorage) ensureAuthenticated() error {
	if time.Now().After(r.tokenExpiry.Add(-5 * time.Minute)) {
		return r.authenticate()
	}
	return nil
}

// makeRequest creates and executes HTTP request with authentication
func (r *RackspaceStorage) makeRequest(method, path string, body io.Reader, headers map[string]string) (*http.Response, error) {
	if err := r.ensureAuthenticated(); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/%s/%s", r.storageURL, r.config.Container, strings.TrimPrefix(path, "/"))
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("X-Auth-Token", r.authToken)
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	return r.httpClient.Do(req)
}

// Exists checks if a file exists
func (r *RackspaceStorage) Exists(path string) (bool, error) {
	resp, err := r.makeRequest("HEAD", path, nil, nil)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}

// Get retrieves file contents
func (r *RackspaceStorage) Get(path string) ([]byte, error) {
	resp, err := r.makeRequest("GET", path, nil, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("file not found: %s", path)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get file: %s (status: %d)", path, resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

// GetStream returns a readable stream for the file
func (r *RackspaceStorage) GetStream(path string) (io.ReadCloser, error) {
	resp, err := r.makeRequest("GET", path, nil, nil)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, fmt.Errorf("file not found: %s", path)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("failed to get file stream: %s (status: %d)", path, resp.StatusCode)
	}

	return resp.Body, nil
}

// Put stores file contents
func (r *RackspaceStorage) Put(path string, contents []byte) error {
	return r.PutWithVisibility(path, contents, "")
}

// PutWithVisibility stores file contents with visibility setting
func (r *RackspaceStorage) PutWithVisibility(path string, contents []byte, visibility string) error {
	headers := make(map[string]string)
	headers["Content-Type"] = r.getMimeType(path)

	// Set metadata based on visibility
	if visibility == "public" {
		headers["X-Object-Meta-Access-Control-Allow-Origin"] = "*"
	}

	resp, err := r.makeRequest("PUT", path, bytes.NewReader(contents), headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to put file: %s (status: %d)", path, resp.StatusCode)
	}

	// Dispatch event
	r.DispatchEvent("file.stored", path, map[string]interface{}{
		"size":       len(contents),
		"visibility": visibility,
	})

	return nil
}

// PutStream stores file from a stream
func (r *RackspaceStorage) PutStream(path string, stream io.Reader) error {
	return r.PutStreamWithVisibility(path, stream, "")
}

// PutStreamWithVisibility stores file from a stream with visibility setting
func (r *RackspaceStorage) PutStreamWithVisibility(path string, stream io.Reader, visibility string) error {
	headers := make(map[string]string)
	headers["Content-Type"] = r.getMimeType(path)

	if visibility == "public" {
		headers["X-Object-Meta-Access-Control-Allow-Origin"] = "*"
	}

	resp, err := r.makeRequest("PUT", path, stream, headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to put file stream: %s (status: %d)", path, resp.StatusCode)
	}

	// Dispatch event
	r.DispatchEvent("file.stored", path, map[string]interface{}{
		"size":       0, // Size unknown for stream
		"visibility": visibility,
	})

	return nil
}

// Delete removes a file
func (r *RackspaceStorage) Delete(path string) error {
	resp, err := r.makeRequest("DELETE", path, nil, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("failed to delete file: %s (status: %d)", path, resp.StatusCode)
	}

	// Dispatch event
	r.DispatchEvent("file.deleted", path, map[string]interface{}{})

	return nil
}

// Copy copies a file to a new location
func (r *RackspaceStorage) Copy(from, to string) error {
	headers := map[string]string{
		"X-Copy-From": fmt.Sprintf("/%s/%s", r.config.Container, strings.TrimPrefix(from, "/")),
	}

	resp, err := r.makeRequest("PUT", to, nil, headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("failed to copy file from %s to %s (status: %d)", from, to, resp.StatusCode)
	}

	return nil
}

// Move moves a file to a new location
func (r *RackspaceStorage) Move(from, to string) error {
	if err := r.Copy(from, to); err != nil {
		return err
	}
	return r.Delete(from)
}

// Missing checks if a file is missing
func (r *RackspaceStorage) Missing(path string) (bool, error) {
	exists, err := r.Exists(path)
	return !exists, err
}

// MimeType returns the MIME type of a file
func (r *RackspaceStorage) MimeType(path string) (string, error) {
	resp, err := r.makeRequest("HEAD", path, nil, nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", fmt.Errorf("file not found: %s", path)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to get file metadata: %s (status: %d)", path, resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		return r.getMimeType(path), nil
	}

	return contentType, nil
}

// PutFile stores a file from a reader
func (r *RackspaceStorage) PutFile(path string, file io.Reader) error {
	return r.PutStream(path, file)
}

// PutFileAs stores a file with a custom name
func (r *RackspaceStorage) PutFileAs(path string, file io.Reader, name string) error {
	fullPath := filepath.Join(path, name)
	return r.PutFile(fullPath, file)
}

// Path returns the full path for a file
func (r *RackspaceStorage) Path(path string) string {
	return path
}

// SetVisibility sets the visibility of a file
func (r *RackspaceStorage) SetVisibility(path string, visibility string) error {
	// Rackspace Cloud Files doesn't support per-object ACLs like S3
	// Visibility is controlled at the container level via CDN
	return nil
}

// GetVisibility returns the visibility of a file
func (r *RackspaceStorage) GetVisibility(path string) (string, error) {
	// For Cloud Files, visibility is container-level, not object-level
	return "private", nil
}

// Size returns the size of a file
func (r *RackspaceStorage) Size(path string) (int64, error) {
	resp, err := r.makeRequest("HEAD", path, nil, nil)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return 0, fmt.Errorf("file not found: %s", path)
	}

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("failed to get file size: %s (status: %d)", path, resp.StatusCode)
	}

	return resp.ContentLength, nil
}

// LastModified returns the last modified time of a file
func (r *RackspaceStorage) LastModified(path string) (time.Time, error) {
	resp, err := r.makeRequest("HEAD", path, nil, nil)
	if err != nil {
		return time.Time{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return time.Time{}, fmt.Errorf("file not found: %s", path)
	}

	if resp.StatusCode != http.StatusOK {
		return time.Time{}, fmt.Errorf("failed to get file metadata: %s (status: %d)", path, resp.StatusCode)
	}

	lastModified := resp.Header.Get("Last-Modified")
	if lastModified == "" {
		return time.Time{}, fmt.Errorf("no last modified header found")
	}

	return time.Parse(time.RFC1123, lastModified)
}

// URL returns the URL for a file
func (r *RackspaceStorage) URL(path string) (string, error) {
	if r.cdnURL != "" {
		return fmt.Sprintf("%s/%s", r.cdnURL, strings.TrimPrefix(path, "/")), nil
	}
	return fmt.Sprintf("%s/%s/%s", r.storageURL, r.config.Container, strings.TrimPrefix(path, "/")), nil
}

// TemporaryURL generates a temporary URL for a file
func (r *RackspaceStorage) TemporaryURL(path string, expiration time.Duration) (string, error) {
	if r.config.TempURLKey == "" {
		return "", fmt.Errorf("temp URL key not configured")
	}

	expirationTime := time.Now().Add(expiration)
	return r.generateTempURL(path, expirationTime, "GET", r.config.TempURLKey)
}

// generateTempURL creates a temporary URL with HMAC signature
func (r *RackspaceStorage) generateTempURL(path string, expiration time.Time, method, key string) (string, error) {
	expires := expiration.Unix()
	objectPath := fmt.Sprintf("/%s/%s", r.config.Container, strings.TrimPrefix(path, "/"))

	// Create HMAC signature
	hmacBody := fmt.Sprintf("%s\n%d\n%s", method, expires, objectPath)
	mac := hmac.New(sha1.New, []byte(key))
	mac.Write([]byte(hmacBody))
	sig := hex.EncodeToString(mac.Sum(nil))

	baseURL, err := r.URL(path)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s?temp_url_sig=%s&temp_url_expires=%d", baseURL, sig, expires), nil
}

// Files returns a list of files in a directory
func (r *RackspaceStorage) Files(directory string) ([]string, error) {
	return r.listObjects(directory, false)
}

// AllFiles returns all files recursively in a directory
func (r *RackspaceStorage) AllFiles(directory string) ([]string, error) {
	return r.listObjects(directory, true)
}

// Directories returns a list of directories
func (r *RackspaceStorage) Directories(directory string) ([]string, error) {
	// Cloud Files doesn't have true directories, simulate with delimiter
	prefix := strings.TrimSuffix(directory, "/")
	if prefix != "" {
		prefix += "/"
	}

	url := fmt.Sprintf("%s/%s?delimiter=/&prefix=%s", r.storageURL, r.config.Container, url.QueryEscape(prefix))

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-Auth-Token", r.authToken)
	req.Header.Set("Accept", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to list directories (status: %d)", resp.StatusCode)
	}

	var objects []struct {
		Subdir string `json:"subdir"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&objects); err != nil {
		return nil, err
	}

	var directories []string
	for _, obj := range objects {
		if obj.Subdir != "" {
			directories = append(directories, strings.TrimSuffix(obj.Subdir, "/"))
		}
	}

	return directories, nil
}

// listObjects lists objects with optional recursion
func (r *RackspaceStorage) listObjects(directory string, recursive bool) ([]string, error) {
	prefix := strings.TrimSuffix(directory, "/")
	if prefix != "" {
		prefix += "/"
	}

	url := fmt.Sprintf("%s/%s?prefix=%s", r.storageURL, r.config.Container, url.QueryEscape(prefix))
	if !recursive {
		url += "&delimiter=/"
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("X-Auth-Token", r.authToken)
	req.Header.Set("Accept", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to list objects (status: %d)", resp.StatusCode)
	}

	var objects []struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&objects); err != nil {
		return nil, err
	}

	var files []string
	for _, obj := range objects {
		files = append(files, obj.Name)
	}

	return files, nil
}

// AllDirectories returns all directories recursively
func (r *RackspaceStorage) AllDirectories(directory string) ([]string, error) {
	// For Cloud Files, we need to simulate directory structure
	files, err := r.AllFiles(directory)
	if err != nil {
		return nil, err
	}

	dirMap := make(map[string]bool)
	for _, file := range files {
		dir := filepath.Dir(file)
		for dir != "." && dir != "/" {
			dirMap[dir] = true
			dir = filepath.Dir(dir)
		}
	}

	var directories []string
	for dir := range dirMap {
		directories = append(directories, dir)
	}

	return directories, nil
}

// DeleteDirectory removes a directory and all its contents
func (r *RackspaceStorage) DeleteDirectory(directory string) error {
	files, err := r.AllFiles(directory)
	if err != nil {
		return err
	}

	for _, file := range files {
		if err := r.Delete(file); err != nil {
			return err
		}
	}

	return nil
}

// MakeDirectory creates a directory (no-op for Cloud Files)
func (r *RackspaceStorage) MakeDirectory(directory string) error {
	// Cloud Files doesn't have true directories, they're implied by object paths
	return nil
}

// getMimeType returns the MIME type for a file based on its extension
func (r *RackspaceStorage) getMimeType(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".pdf":
		return "application/pdf"
	case ".txt":
		return "text/plain"
	case ".html":
		return "text/html"
	case ".css":
		return "text/css"
	case ".js":
		return "application/javascript"
	case ".json":
		return "application/json"
	case ".xml":
		return "application/xml"
	case ".zip":
		return "application/zip"
	default:
		return "application/octet-stream"
	}
}
