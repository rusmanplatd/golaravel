package resources

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/resources"
)

// FileResource represents a file API resource
type FileResource struct {
	*resources.BaseJsonResource
}

// NewFileResource creates a new file resource
func NewFileResource(file *models.File) *FileResource {
	return &FileResource{
		BaseJsonResource: resources.NewJsonResource(file),
	}
}

// ToArray converts the file resource to an array
func (fr *FileResource) ToArray(ctx *gin.Context) map[string]interface{} {
	file, ok := fr.GetResource().(*models.File)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":            file.ID,
		"filename":      file.Filename,
		"original_name": file.OriginalName,
		"path":          file.Path,
		"url":           file.URL,
		"thumbnail_url": file.ThumbnailURL,
		"mime_type":     file.MimeType,
		"size":          file.Size,
		"type":          file.Type,
		"status":        file.Status,
		"category":      file.Category,
		"tags":          file.Tags,
		"metadata":      file.Metadata,
		"is_public":     file.IsPublic,
		"is_temporary":  file.IsTemporary,
		"hash":          file.Hash,
		"disk":          file.Disk,
		"folder":        file.Folder,
		"description":   file.Description,
		"alt_text":      file.AltText,
		"expires_at":    fr.formatDate(file.ExpiresAt),
		"created_at":    file.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"updated_at":    file.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),

		// Conditional attributes
		"owner":     fr.whenLoaded("owner", fr.getOwner(ctx, file)),
		"variants":  fr.whenLoaded("variants", fr.getVariants(ctx, file)),
		"shares":    fr.whenLoaded("shares", fr.getShares(ctx, file)),
		"downloads": fr.whenLoaded("downloads", fr.getDownloads(ctx, file)),

		// Admin-only attributes
		"created_by": fr.whenAdmin(ctx, file.CreatedBy),
		"updated_by": fr.whenAdmin(ctx, file.UpdatedBy),
		"deleted_at": fr.whenAdmin(ctx, fr.formatDate(file.DeletedAt)),
		"deleted_by": fr.whenAdmin(ctx, file.DeletedBy),
	}
}

// With adds additional data to the resource
func (fr *FileResource) With(ctx *gin.Context) map[string]interface{} {
	return map[string]interface{}{
		"meta": map[string]interface{}{
			"resource_type": "file",
			"version":       "1.0",
		},
	}
}

// Helper methods

// formatDate formats a date pointer
func (fr *FileResource) formatDate(date interface{}) interface{} {
	if date == nil {
		return nil
	}

	switch d := date.(type) {
	case *string:
		if d == nil {
			return nil
		}
		return *d
	default:
		return date
	}
}

// whenLoaded includes data when relationship is loaded
func (fr *FileResource) whenLoaded(relationship string, value interface{}) interface{} {
	if value == nil {
		return nil
	}
	return value
}

// whenAdmin includes data only for admin users
func (fr *FileResource) whenAdmin(ctx *gin.Context, value interface{}) interface{} {
	userRole, exists := ctx.Get("user_role")
	if !exists || userRole != "admin" {
		return nil
	}
	return value
}

// getOwner gets the file owner
func (fr *FileResource) getOwner(ctx *gin.Context, file *models.File) interface{} {
	// This would typically be loaded from the database
	return nil
}

// getVariants gets the file variants
func (fr *FileResource) getVariants(ctx *gin.Context, file *models.File) interface{} {
	// This would typically be loaded from the database
	return nil
}

// getShares gets the file shares
func (fr *FileResource) getShares(ctx *gin.Context, file *models.File) interface{} {
	// This would typically be loaded from the database
	return nil
}

// getDownloads gets the file downloads
func (fr *FileResource) getDownloads(ctx *gin.Context, file *models.File) interface{} {
	// This would typically be loaded from the database
	return nil
}

// FileCollection represents a collection of file resources
type FileCollection struct {
	*resources.BaseResourceCollection
}

// NewFileCollection creates a new file collection
func NewFileCollection(files []*models.File) *FileCollection {
	return &FileCollection{
		BaseResourceCollection: resources.NewResourceCollection(files),
	}
}

// CollectResource processes each file in the collection
func (fc *FileCollection) CollectResource(ctx *gin.Context, resource interface{}) resources.JsonResource {
	if file, ok := resource.(*models.File); ok {
		return NewFileResource(file)
	}
	return resources.NewJsonResource(resource)
}

// FilePaginatedCollection represents a paginated collection of file resources
type FilePaginatedCollection struct {
	*resources.PaginatedResourceCollection
}

// NewFilePaginatedCollection creates a new paginated file collection
func NewFilePaginatedCollection(files []*models.File, pagination *resources.PaginationMeta) *FilePaginatedCollection {
	collection := resources.NewPaginatedResourceCollection(files, pagination)
	collection.SetCollects(func(ctx *gin.Context, resource interface{}) resources.JsonResource {
		if file, ok := resource.(*models.File); ok {
			return NewFileResource(file)
		}
		return resources.NewJsonResource(resource)
	})

	return &FilePaginatedCollection{
		PaginatedResourceCollection: collection,
	}
}

// PublicFileResource represents a public file resource (limited data)
type PublicFileResource struct {
	*resources.BaseJsonResource
}

// NewPublicFileResource creates a new public file resource
func NewPublicFileResource(file *models.File) *PublicFileResource {
	return &PublicFileResource{
		BaseJsonResource: resources.NewJsonResource(file),
	}
}

// ToArray converts the public file resource to an array
func (pfr *PublicFileResource) ToArray(ctx *gin.Context) map[string]interface{} {
	file, ok := pfr.GetResource().(*models.File)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":            file.ID,
		"filename":      file.Filename,
		"original_name": file.OriginalName,
		"url":           file.URL,
		"thumbnail_url": file.ThumbnailURL,
		"mime_type":     file.MimeType,
		"size":          file.Size,
		"type":          file.Type,
		"description":   file.Description,
		"alt_text":      file.AltText,
		"created_at":    file.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// FileVariantResource represents a file variant resource
type FileVariantResource struct {
	*resources.BaseJsonResource
}

// NewFileVariantResource creates a new file variant resource
func NewFileVariantResource(variant *models.FileVariant) *FileVariantResource {
	return &FileVariantResource{
		BaseJsonResource: resources.NewJsonResource(variant),
	}
}

// ToArray converts the file variant resource to an array
func (fvr *FileVariantResource) ToArray(ctx *gin.Context) map[string]interface{} {
	variant, ok := fvr.GetResource().(*models.FileVariant)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":         variant.ID,
		"file_id":    variant.FileID,
		"name":       variant.Name,
		"path":       variant.Path,
		"url":        variant.URL,
		"size":       variant.Size,
		"width":      variant.Width,
		"height":     variant.Height,
		"quality":    variant.Quality,
		"format":     variant.Format,
		"created_at": variant.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"updated_at": variant.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),

		// Conditional attributes
		"file": fvr.whenLoaded("file", fvr.getFile(ctx, variant)),
	}
}

// whenLoaded includes data when relationship is loaded
func (fvr *FileVariantResource) whenLoaded(relationship string, value interface{}) interface{} {
	if value == nil {
		return nil
	}
	return value
}

// getFile gets the file
func (fvr *FileVariantResource) getFile(ctx *gin.Context, variant *models.FileVariant) interface{} {
	// This would typically be loaded from the database
	return nil
}

// FileShareResource represents a file share resource
type FileShareResource struct {
	*resources.BaseJsonResource
}

// NewFileShareResource creates a new file share resource
func NewFileShareResource(share *models.FileShare) *FileShareResource {
	return &FileShareResource{
		BaseJsonResource: resources.NewJsonResource(share),
	}
}

// ToArray converts the file share resource to an array
func (fsr *FileShareResource) ToArray(ctx *gin.Context) map[string]interface{} {
	share, ok := fsr.GetResource().(*models.FileShare)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":             share.ID,
		"file_id":        share.FileID,
		"token":          share.Token,
		"name":           share.Name,
		"password":       share.Password,
		"expires_at":     fsr.formatDate(share.ExpiresAt),
		"max_downloads":  share.MaxDownloads,
		"download_count": share.DownloadCount,
		"is_active":      share.IsActive,
		"created_at":     share.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"updated_at":     share.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),

		// Conditional attributes
		"file": fsr.whenLoaded("file", fsr.getFile(ctx, share)),
	}
}

// formatDate formats a date pointer
func (fsr *FileShareResource) formatDate(date interface{}) interface{} {
	if date == nil {
		return nil
	}

	switch d := date.(type) {
	case *string:
		if d == nil {
			return nil
		}
		return *d
	default:
		return date
	}
}

// whenLoaded includes data when relationship is loaded
func (fsr *FileShareResource) whenLoaded(relationship string, value interface{}) interface{} {
	if value == nil {
		return nil
	}
	return value
}

// getFile gets the file
func (fsr *FileShareResource) getFile(ctx *gin.Context, share *models.FileShare) interface{} {
	// This would typically be loaded from the database
	return nil
}

// Factory functions for easy resource creation

// MakeFileResource creates a file resource
func MakeFileResource(file *models.File) resources.JsonResource {
	return NewFileResource(file)
}

// MakePublicFileResource creates a public file resource
func MakePublicFileResource(file *models.File) resources.JsonResource {
	return NewPublicFileResource(file)
}

// MakeFileVariantResource creates a file variant resource
func MakeFileVariantResource(variant *models.FileVariant) resources.JsonResource {
	return NewFileVariantResource(variant)
}

// MakeFileShareResource creates a file share resource
func MakeFileShareResource(share *models.FileShare) resources.JsonResource {
	return NewFileShareResource(share)
}

// MakeFileCollection creates a file collection
func MakeFileCollection(files []*models.File) resources.ResourceCollection {
	return NewFileCollection(files)
}

// MakeFilePaginatedCollection creates a paginated file collection
func MakeFilePaginatedCollection(files []*models.File, pagination *resources.PaginationMeta) *FilePaginatedCollection {
	return NewFilePaginatedCollection(files, pagination)
}
