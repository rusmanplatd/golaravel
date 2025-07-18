package storage

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// StreamResponse represents a streaming file response
type StreamResponse struct {
	Storage      Storage
	Path         string
	Filename     string
	MimeType     string
	Size         int64
	LastModified time.Time
	ETag         string
	Disposition  string // "attachment" or "inline"
	CacheControl string
	BufferSize   int
}

// NewStreamResponse creates a new streaming response
func NewStreamResponse(storage Storage, path string) (*StreamResponse, error) {
	// Check if file exists
	exists, err := storage.Exists(path)
	if err != nil {
		return nil, fmt.Errorf("failed to check file existence: %w", err)
	}

	if !exists {
		return nil, fmt.Errorf("file not found: %s", path)
	}

	// Get file metadata
	size, err := storage.Size(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get file size: %w", err)
	}

	lastModified, err := storage.LastModified(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get last modified time: %w", err)
	}

	mimeType, err := storage.MimeType(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get MIME type: %w", err)
	}

	filename := filepath.Base(path)
	etag := fmt.Sprintf(`"%x-%x"`, lastModified.Unix(), size)

	return &StreamResponse{
		Storage:      storage,
		Path:         path,
		Filename:     filename,
		MimeType:     mimeType,
		Size:         size,
		LastModified: lastModified,
		ETag:         etag,
		Disposition:  "inline",
		CacheControl: "public, max-age=31536000", // 1 year
		BufferSize:   32 * 1024,                  // 32KB buffer
	}, nil
}

// SetDisposition sets the Content-Disposition header
func (sr *StreamResponse) SetDisposition(disposition string) *StreamResponse {
	sr.Disposition = disposition
	return sr
}

// SetFilename sets the filename for the response
func (sr *StreamResponse) SetFilename(filename string) *StreamResponse {
	sr.Filename = filename
	return sr
}

// SetCacheControl sets the Cache-Control header
func (sr *StreamResponse) SetCacheControl(cacheControl string) *StreamResponse {
	sr.CacheControl = cacheControl
	return sr
}

// SetBufferSize sets the buffer size for streaming
func (sr *StreamResponse) SetBufferSize(size int) *StreamResponse {
	sr.BufferSize = size
	return sr
}

// AsAttachment sets the response as an attachment download
func (sr *StreamResponse) AsAttachment() *StreamResponse {
	sr.Disposition = "attachment"
	return sr
}

// AsInline sets the response as inline content
func (sr *StreamResponse) AsInline() *StreamResponse {
	sr.Disposition = "inline"
	return sr
}

// NoCache disables caching for the response
func (sr *StreamResponse) NoCache() *StreamResponse {
	sr.CacheControl = "no-cache, no-store, must-revalidate"
	return sr
}

// Stream streams the file to the HTTP response
func (sr *StreamResponse) Stream(c *gin.Context) error {
	// Set response headers
	sr.setHeaders(c)

	// Handle conditional requests
	if sr.handleConditionalRequest(c) {
		return nil
	}

	// Handle range requests
	if sr.handleRangeRequest(c) {
		return nil
	}

	// Stream the entire file
	return sr.streamFile(c, 0, sr.Size-1)
}

// setHeaders sets the response headers
func (sr *StreamResponse) setHeaders(c *gin.Context) {
	header := c.Header

	// Content type
	header("Content-Type", sr.MimeType)

	// Content disposition
	dispositionValue := sr.Disposition
	if sr.Filename != "" {
		dispositionValue += fmt.Sprintf("; filename=%q", sr.Filename)
	}
	header("Content-Disposition", dispositionValue)

	// Cache headers
	header("Cache-Control", sr.CacheControl)
	header("ETag", sr.ETag)
	header("Last-Modified", sr.LastModified.UTC().Format(http.TimeFormat))

	// Accept ranges
	header("Accept-Ranges", "bytes")

	// Content length (for full file)
	header("Content-Length", strconv.FormatInt(sr.Size, 10))
}

// handleConditionalRequest handles If-None-Match and If-Modified-Since headers
func (sr *StreamResponse) handleConditionalRequest(c *gin.Context) bool {
	// Check If-None-Match (ETag)
	if ifNoneMatch := c.GetHeader("If-None-Match"); ifNoneMatch != "" {
		if ifNoneMatch == sr.ETag || ifNoneMatch == "*" {
			c.Status(http.StatusNotModified)
			return true
		}
	}

	// Check If-Modified-Since
	if ifModifiedSince := c.GetHeader("If-Modified-Since"); ifModifiedSince != "" {
		if t, err := http.ParseTime(ifModifiedSince); err == nil {
			if !sr.LastModified.After(t) {
				c.Status(http.StatusNotModified)
				return true
			}
		}
	}

	return false
}

// handleRangeRequest handles range requests (partial content)
func (sr *StreamResponse) handleRangeRequest(c *gin.Context) bool {
	rangeHeader := c.GetHeader("Range")
	if rangeHeader == "" {
		return false
	}

	ranges, err := parseRangeHeader(rangeHeader, sr.Size)
	if err != nil {
		c.Header("Content-Range", fmt.Sprintf("bytes */%d", sr.Size))
		c.Status(http.StatusRequestedRangeNotSatisfiable)
		return true
	}

	if len(ranges) == 0 {
		return false
	}

	// Handle single range
	if len(ranges) == 1 {
		r := ranges[0]

		// Set partial content headers
		c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", r.Start, r.End, sr.Size))
		c.Header("Content-Length", strconv.FormatInt(r.End-r.Start+1, 10))
		c.Status(http.StatusPartialContent)

		// Stream the range
		return sr.streamFile(c, r.Start, r.End) == nil
	}

	// Handle multiple ranges with multipart response
	// Laravel-style multipart range implementation
	// TODO: Implement multipart ranges

	// Generate a unique boundary
	boundary := generateBoundary()

	// Set multipart content type
	c.Header("Content-Type", fmt.Sprintf("multipart/byteranges; boundary=%s", boundary))
	c.Status(http.StatusPartialContent)

	// Calculate total response size
	var totalSize int64
	for _, r := range ranges {
		// Size of multipart headers + range data + boundary
		partHeaderSize := int64(len(fmt.Sprintf("\r\n--%s\r\nContent-Type: %s\r\nContent-Range: bytes %d-%d/%d\r\n\r\n",
			boundary, sr.MimeType, r.Start, r.End, sr.Size)))
		totalSize += partHeaderSize + (r.End - r.Start + 1)
	}
	// Add final boundary
	totalSize += int64(len(fmt.Sprintf("\r\n--%s--\r\n", boundary)))

	// Set content length
	c.Header("Content-Length", strconv.FormatInt(totalSize, 10))

	// Stream each part
	writer := c.Writer

	// Get file stream
	stream, err := sr.Storage.GetStream(sr.Path)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return true
	}
	defer stream.Close()

	// Write each range as a multipart section
	for i, r := range ranges {
		// Write boundary
		if i > 0 {
			writer.Write([]byte("\r\n"))
		}
		writer.Write([]byte(fmt.Sprintf("--%s\r\n", boundary)))

		// Write headers
		writer.Write([]byte(fmt.Sprintf("Content-Type: %s\r\n", sr.MimeType)))
		writer.Write([]byte(fmt.Sprintf("Content-Range: bytes %d-%d/%d\r\n\r\n",
			r.Start, r.End, sr.Size)))

		// Stream range content
		if seeker, ok := stream.(io.Seeker); ok {
			// Seek to start position if stream supports seeking
			if _, err := seeker.Seek(r.Start, io.SeekStart); err != nil {
				c.Status(http.StatusInternalServerError)
				return true
			}
		} else {
			// If stream is not seekable, create a new stream for each range
			stream.Close()
			stream, err = sr.Storage.GetStream(sr.Path)
			if err != nil {
				c.Status(http.StatusInternalServerError)
				return true
			}

			// Skip to start position
			if _, err := io.CopyN(io.Discard, stream, r.Start); err != nil {
				c.Status(http.StatusInternalServerError)
				return true
			}
		}

		// Stream range content
		bytesToCopy := r.End - r.Start + 1
		reader := io.LimitReader(stream, bytesToCopy)

		buffer := make([]byte, sr.BufferSize)
		for {
			n, err := reader.Read(buffer)
			if n > 0 {
				if _, writeErr := writer.Write(buffer[:n]); writeErr != nil {
					c.Status(http.StatusInternalServerError)
					return true
				}

				// Flush if possible
				if flusher, ok := writer.(http.Flusher); ok {
					flusher.Flush()
				}
			}

			if err == io.EOF {
				break
			}

			if err != nil {
				c.Status(http.StatusInternalServerError)
				return true
			}
		}
	}

	// Write final boundary
	writer.Write([]byte(fmt.Sprintf("\r\n--%s--\r\n", boundary)))

	// Flush final data
	if flusher, ok := writer.(http.Flusher); ok {
		flusher.Flush()
	}

	return true
}

// generateBoundary generates a unique boundary for multipart responses
func generateBoundary() string {
	// Generate a random boundary similar to Laravel's approach
	return fmt.Sprintf("GoLaravelBoundary%x", time.Now().UnixNano())
}

// streamFile streams a portion of the file
func (sr *StreamResponse) streamFile(c *gin.Context, start, end int64) error {
	// Get file stream
	stream, err := sr.Storage.GetStream(sr.Path)
	if err != nil {
		return fmt.Errorf("failed to get file stream: %w", err)
	}
	defer stream.Close()

	// Skip to start position if needed
	if start > 0 {
		if seeker, ok := stream.(io.Seeker); ok {
			if _, err := seeker.Seek(start, io.SeekStart); err != nil {
				return fmt.Errorf("failed to seek to start position: %w", err)
			}
		} else {
			// If stream is not seekable, read and discard bytes
			if _, err := io.CopyN(io.Discard, stream, start); err != nil {
				return fmt.Errorf("failed to skip to start position: %w", err)
			}
		}
	}

	// Calculate bytes to copy
	bytesToCopy := end - start + 1

	// Create a limited reader if we're not reading to the end
	var reader io.Reader = stream
	if bytesToCopy < sr.Size {
		reader = io.LimitReader(stream, bytesToCopy)
	}

	// Stream with buffer
	return sr.streamWithBuffer(c.Writer, reader)
}

// streamWithBuffer streams data with buffering
func (sr *StreamResponse) streamWithBuffer(w io.Writer, r io.Reader) error {
	buffer := make([]byte, sr.BufferSize)

	for {
		n, err := r.Read(buffer)
		if n > 0 {
			if _, writeErr := w.Write(buffer[:n]); writeErr != nil {
				return fmt.Errorf("failed to write to response: %w", writeErr)
			}

			// Flush if possible
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			return fmt.Errorf("failed to read from stream: %w", err)
		}
	}

	return nil
}

// Range represents a byte range
type Range struct {
	Start int64
	End   int64
}

// parseRangeHeader parses the Range header
func parseRangeHeader(rangeHeader string, fileSize int64) ([]Range, error) {
	if !strings.HasPrefix(rangeHeader, "bytes=") {
		return nil, fmt.Errorf("invalid range header format")
	}

	rangeSpec := strings.TrimPrefix(rangeHeader, "bytes=")
	ranges := strings.Split(rangeSpec, ",")

	var result []Range

	for _, r := range ranges {
		r = strings.TrimSpace(r)

		if strings.Contains(r, "-") {
			parts := strings.Split(r, "-")
			if len(parts) != 2 {
				return nil, fmt.Errorf("invalid range format: %s", r)
			}

			var start, end int64
			var err error

			if parts[0] == "" {
				// Suffix range: -500 (last 500 bytes)
				if parts[1] == "" {
					return nil, fmt.Errorf("invalid range format: %s", r)
				}

				suffix, err := strconv.ParseInt(parts[1], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("invalid range format: %s", r)
				}

				start = fileSize - suffix
				if start < 0 {
					start = 0
				}
				end = fileSize - 1
			} else if parts[1] == "" {
				// Start range: 500- (from byte 500 to end)
				start, err = strconv.ParseInt(parts[0], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("invalid range format: %s", r)
				}
				end = fileSize - 1
			} else {
				// Full range: 0-499
				start, err = strconv.ParseInt(parts[0], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("invalid range format: %s", r)
				}

				end, err = strconv.ParseInt(parts[1], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("invalid range format: %s", r)
				}
			}

			// Validate range
			if start < 0 || end >= fileSize || start > end {
				return nil, fmt.Errorf("invalid range: %d-%d for file size %d", start, end, fileSize)
			}

			result = append(result, Range{Start: start, End: end})
		}
	}

	return result, nil
}

// StreamDownload streams a file as a download
func StreamDownload(c *gin.Context, storage Storage, path string, filename ...string) error {
	response, err := NewStreamResponse(storage, path)
	if err != nil {
		return err
	}

	response.AsAttachment()

	if len(filename) > 0 && filename[0] != "" {
		response.SetFilename(filename[0])
	}

	return response.Stream(c)
}

// StreamInline streams a file for inline display
func StreamInline(c *gin.Context, storage Storage, path string) error {
	response, err := NewStreamResponse(storage, path)
	if err != nil {
		return err
	}

	response.AsInline()

	return response.Stream(c)
}

// StreamWithOptions streams a file with custom options
func StreamWithOptions(c *gin.Context, storage Storage, path string, options StreamOptions) error {
	response, err := NewStreamResponse(storage, path)
	if err != nil {
		return err
	}

	if options.Filename != "" {
		response.SetFilename(options.Filename)
	}

	if options.Disposition != "" {
		response.SetDisposition(options.Disposition)
	}

	if options.CacheControl != "" {
		response.SetCacheControl(options.CacheControl)
	}

	if options.BufferSize > 0 {
		response.SetBufferSize(options.BufferSize)
	}

	return response.Stream(c)
}

// StreamOptions contains options for streaming responses
type StreamOptions struct {
	Filename     string
	Disposition  string
	CacheControl string
	BufferSize   int
}

// ChunkedUpload handles chunked file uploads
type ChunkedUpload struct {
	Storage     Storage
	TempStorage Storage
	ChunkSize   int64
	MaxSize     int64
}

// NewChunkedUpload creates a new chunked upload handler
func NewChunkedUpload(storage Storage, options ...ChunkedUploadOption) *ChunkedUpload {
	cu := &ChunkedUpload{
		Storage:     storage,
		TempStorage: storage,
		ChunkSize:   1024 * 1024,       // 1MB default chunk size
		MaxSize:     100 * 1024 * 1024, // 100MB default max size
	}

	for _, option := range options {
		option(cu)
	}

	return cu
}

// ChunkedUploadOption is a function that configures chunked upload
type ChunkedUploadOption func(*ChunkedUpload)

// WithTempStorage sets the temporary storage for chunks
func WithTempStorage(storage Storage) ChunkedUploadOption {
	return func(cu *ChunkedUpload) {
		cu.TempStorage = storage
	}
}

// WithChunkSize sets the chunk size
func WithChunkSize(size int64) ChunkedUploadOption {
	return func(cu *ChunkedUpload) {
		cu.ChunkSize = size
	}
}

// WithMaxSize sets the maximum file size
func WithMaxSize(size int64) ChunkedUploadOption {
	return func(cu *ChunkedUpload) {
		cu.MaxSize = size
	}
}

// UploadChunk handles a single chunk upload
func (cu *ChunkedUpload) UploadChunk(c *gin.Context) error {
	// Get chunk parameters
	uploadID := c.PostForm("upload_id")
	chunkNumber := c.PostForm("chunk_number")
	totalChunks := c.PostForm("total_chunks")
	filename := c.PostForm("filename")

	if uploadID == "" || chunkNumber == "" || totalChunks == "" || filename == "" {
		return fmt.Errorf("missing required parameters")
	}

	// Get the chunk file
	file, header, err := c.Request.FormFile("chunk")
	if err != nil {
		return fmt.Errorf("failed to get chunk file: %w", err)
	}
	defer file.Close()

	// Store the chunk
	chunkPath := fmt.Sprintf("chunks/%s/%s", uploadID, chunkNumber)
	if err := cu.TempStorage.PutFile(chunkPath, file); err != nil {
		return fmt.Errorf("failed to store chunk: %w", err)
	}

	// Check if all chunks are uploaded
	totalChunksInt, err := strconv.Atoi(totalChunks)
	if err != nil {
		return fmt.Errorf("invalid total_chunks: %s", totalChunks)
	}

	chunkNumberInt, err := strconv.Atoi(chunkNumber)
	if err != nil {
		return fmt.Errorf("invalid chunk_number: %s", chunkNumber)
	}

	// If this is the last chunk, assemble the file
	if chunkNumberInt == totalChunksInt {
		if err := cu.assembleFile(uploadID, filename, totalChunksInt); err != nil {
			return fmt.Errorf("failed to assemble file: %w", err)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":      true,
		"chunk":        chunkNumber,
		"uploaded":     header.Size,
		"upload_id":    uploadID,
		"total_chunks": totalChunks,
	})

	return nil
}

// assembleFile assembles chunks into the final file
func (cu *ChunkedUpload) assembleFile(uploadID, filename string, totalChunks int) error {
	// Create a pipe for streaming
	pr, pw := io.Pipe()

	// Start assembling chunks in a goroutine
	go func() {
		defer pw.Close()

		for i := 1; i <= totalChunks; i++ {
			chunkPath := fmt.Sprintf("chunks/%s/%d", uploadID, i)

			// Get chunk stream
			stream, err := cu.TempStorage.GetStream(chunkPath)
			if err != nil {
				pw.CloseWithError(fmt.Errorf("failed to get chunk %d: %w", i, err))
				return
			}

			// Copy chunk to pipe
			if _, err := io.Copy(pw, stream); err != nil {
				stream.Close()
				pw.CloseWithError(fmt.Errorf("failed to copy chunk %d: %w", i, err))
				return
			}

			stream.Close()
		}
	}()

	// Store the assembled file
	if err := cu.Storage.PutFile(filename, pr); err != nil {
		return fmt.Errorf("failed to store assembled file: %w", err)
	}

	// Clean up chunks
	if err := cu.cleanupChunks(uploadID, totalChunks); err != nil {
		// Log error but don't fail the operation
		fmt.Printf("Warning: failed to cleanup chunks for upload %s: %v\n", uploadID, err)
	}

	return nil
}

// cleanupChunks removes temporary chunk files
func (cu *ChunkedUpload) cleanupChunks(uploadID string, totalChunks int) error {
	for i := 1; i <= totalChunks; i++ {
		chunkPath := fmt.Sprintf("chunks/%s/%d", uploadID, i)
		if err := cu.TempStorage.Delete(chunkPath); err != nil {
			return fmt.Errorf("failed to delete chunk %d: %w", i, err)
		}
	}

	// Try to remove the upload directory
	uploadDir := fmt.Sprintf("chunks/%s", uploadID)
	cu.TempStorage.DeleteDirectory(uploadDir)

	return nil
}

// GetUploadStatus returns the status of a chunked upload
func (cu *ChunkedUpload) GetUploadStatus(uploadID string, totalChunks int) (map[string]interface{}, error) {
	var uploadedChunks []int
	var totalSize int64

	for i := 1; i <= totalChunks; i++ {
		chunkPath := fmt.Sprintf("chunks/%s/%d", uploadID, i)

		exists, err := cu.TempStorage.Exists(chunkPath)
		if err != nil {
			return nil, fmt.Errorf("failed to check chunk %d: %w", i, err)
		}

		if exists {
			uploadedChunks = append(uploadedChunks, i)

			size, err := cu.TempStorage.Size(chunkPath)
			if err == nil {
				totalSize += size
			}
		}
	}

	return map[string]interface{}{
		"upload_id":       uploadID,
		"total_chunks":    totalChunks,
		"uploaded_chunks": uploadedChunks,
		"uploaded_count":  len(uploadedChunks),
		"total_size":      totalSize,
		"complete":        len(uploadedChunks) == totalChunks,
	}, nil
}

// Progressive download with resume support
type ProgressiveDownload struct {
	Storage    Storage
	Path       string
	BufferSize int
}

// NewProgressiveDownload creates a new progressive download
func NewProgressiveDownload(storage Storage, path string) *ProgressiveDownload {
	return &ProgressiveDownload{
		Storage:    storage,
		Path:       path,
		BufferSize: 64 * 1024, // 64KB buffer
	}
}

// Download starts a progressive download with resume support
func (pd *ProgressiveDownload) Download(c *gin.Context) error {
	// Check if file exists
	exists, err := pd.Storage.Exists(pd.Path)
	if err != nil {
		return fmt.Errorf("failed to check file existence: %w", err)
	}

	if !exists {
		c.Status(http.StatusNotFound)
		return fmt.Errorf("file not found: %s", pd.Path)
	}

	// Get file size
	size, err := pd.Storage.Size(pd.Path)
	if err != nil {
		return fmt.Errorf("failed to get file size: %w", err)
	}

	// Handle range request for resume support
	rangeHeader := c.GetHeader("Range")
	var start int64 = 0

	if rangeHeader != "" {
		ranges, err := parseRangeHeader(rangeHeader, size)
		if err == nil && len(ranges) > 0 {
			start = ranges[0].Start
			c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", ranges[0].Start, ranges[0].End, size))
			c.Header("Content-Length", strconv.FormatInt(ranges[0].End-ranges[0].Start+1, 10))
			c.Status(http.StatusPartialContent)
		}
	} else {
		c.Header("Content-Length", strconv.FormatInt(size, 10))
	}

	// Set headers
	c.Header("Accept-Ranges", "bytes")
	c.Header("Content-Type", "application/octet-stream")

	// Stream file
	stream, err := pd.Storage.GetStream(pd.Path)
	if err != nil {
		return fmt.Errorf("failed to get file stream: %w", err)
	}
	defer stream.Close()

	// Skip to start position if needed
	if start > 0 {
		if seeker, ok := stream.(io.Seeker); ok {
			if _, err := seeker.Seek(start, io.SeekStart); err != nil {
				return fmt.Errorf("failed to seek to start position: %w", err)
			}
		} else {
			if _, err := io.CopyN(io.Discard, stream, start); err != nil {
				return fmt.Errorf("failed to skip to start position: %w", err)
			}
		}
	}

	// Stream with progress
	buffer := make([]byte, pd.BufferSize)
	for {
		n, err := stream.Read(buffer)
		if n > 0 {
			if _, writeErr := c.Writer.Write(buffer[:n]); writeErr != nil {
				return fmt.Errorf("failed to write to response: %w", writeErr)
			}

			if flusher, ok := c.Writer.(http.Flusher); ok {
				flusher.Flush()
			}
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			return fmt.Errorf("failed to read from stream: %w", err)
		}
	}

	return nil
}
