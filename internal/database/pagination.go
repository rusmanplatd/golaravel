package database

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// PaginationResult represents the result of pagination
type PaginationResult struct {
	Data         interface{} `json:"data"`
	CurrentPage  int         `json:"current_page"`
	PerPage      int         `json:"per_page"`
	Total        int64       `json:"total"`
	LastPage     int         `json:"last_page"`
	From         int         `json:"from"`
	To           int         `json:"to"`
	FirstPageURL string      `json:"first_page_url,omitempty"`
	LastPageURL  string      `json:"last_page_url,omitempty"`
	NextPageURL  string      `json:"next_page_url,omitempty"`
	PrevPageURL  string      `json:"prev_page_url,omitempty"`
	Path         string      `json:"path,omitempty"`
	Links        []PageLink  `json:"links,omitempty"`
}

// PageLink represents a pagination link
type PageLink struct {
	URL    string `json:"url"`
	Label  string `json:"label"`
	Active bool   `json:"active"`
}

// CursorPaginationResult represents cursor-based pagination result
type CursorPaginationResult struct {
	Data         interface{} `json:"data"`
	HasMore      bool        `json:"has_more"`
	NextCursor   string      `json:"next_cursor,omitempty"`
	PrevCursor   string      `json:"prev_cursor,omitempty"`
	PerPage      int         `json:"per_page"`
	Count        int         `json:"count"`
	FirstPageURL string      `json:"first_page_url,omitempty"`
	NextPageURL  string      `json:"next_page_url,omitempty"`
	PrevPageURL  string      `json:"prev_page_url,omitempty"`
	Path         string      `json:"path,omitempty"`
}

// SimplePaginationResult represents simple pagination result
type SimplePaginationResult struct {
	Data        interface{} `json:"data"`
	CurrentPage int         `json:"current_page"`
	PerPage     int         `json:"per_page"`
	HasMore     bool        `json:"has_more"`
	NextPageURL string      `json:"next_page_url,omitempty"`
	PrevPageURL string      `json:"prev_page_url,omitempty"`
	Path        string      `json:"path,omitempty"`
}

// Cursor represents a pagination cursor
type Cursor struct {
	ID        string      `json:"id"`
	Column    string      `json:"column"`
	Value     interface{} `json:"value"`
	Direction string      `json:"direction"` // "next" or "prev"
	CreatedAt time.Time   `json:"created_at"`
}

// Paginator provides pagination functionality
type Paginator struct {
	db          *gorm.DB
	baseURL     string
	pathInfo    string
	queryParams map[string]string
}

// NewPaginator creates a new paginator
func NewPaginator(db *gorm.DB) *Paginator {
	return &Paginator{
		db:          db,
		queryParams: make(map[string]string),
	}
}

// SetBaseURL sets the base URL for pagination links
func (p *Paginator) SetBaseURL(url string) *Paginator {
	p.baseURL = url
	return p
}

// SetPath sets the path for pagination links
func (p *Paginator) SetPath(path string) *Paginator {
	p.pathInfo = path
	return p
}

// AddQueryParam adds a query parameter to pagination links
func (p *Paginator) AddQueryParam(key, value string) *Paginator {
	p.queryParams[key] = value
	return p
}

// Paginate performs length-aware pagination
func (p *Paginator) Paginate(dest interface{}, page, perPage int) (*PaginationResult, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 15
	}

	// Get total count
	var total int64
	if err := p.db.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count records: %w", err)
	}

	// Calculate pagination info
	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	offset := (page - 1) * perPage
	from := offset + 1
	to := offset + perPage

	// Get the data
	if err := p.db.Offset(offset).Limit(perPage).Find(dest).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch paginated data: %w", err)
	}

	// Adjust 'to' if it exceeds total
	if int64(to) > total {
		to = int(total)
	}

	// If no records, adjust 'from'
	if total == 0 {
		from = 0
	}

	result := &PaginationResult{
		Data:        dest,
		CurrentPage: page,
		PerPage:     perPage,
		Total:       total,
		LastPage:    lastPage,
		From:        from,
		To:          to,
		Path:        p.pathInfo,
	}

	// Generate URLs
	p.generatePaginationURLs(result)

	// Generate links
	p.generatePaginationLinks(result)

	return result, nil
}

// SimplePaginate performs simple pagination (no total count)
func (p *Paginator) SimplePaginate(dest interface{}, page, perPage int) (*SimplePaginationResult, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 15
	}

	offset := (page - 1) * perPage

	// Get one extra record to check if there are more pages
	if err := p.db.Offset(offset).Limit(perPage + 1).Find(dest).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch paginated data: %w", err)
	}

	// Check if we have more records
	collection := Collect(dest)
	hasMore := collection.Count() > perPage

	// Remove the extra record if present
	if hasMore {
		items := collection.Take(perPage).All()
		// Update dest with the trimmed data
		p.updateDestination(dest, items)
	}

	result := &SimplePaginationResult{
		Data:        dest,
		CurrentPage: page,
		PerPage:     perPage,
		HasMore:     hasMore,
		Path:        p.pathInfo,
	}

	// Generate URLs
	p.generateSimplePaginationURLs(result)

	return result, nil
}

// CursorPaginate performs cursor-based pagination
func (p *Paginator) CursorPaginate(dest interface{}, cursor string, perPage int, column string) (*CursorPaginationResult, error) {
	if perPage < 1 {
		perPage = 15
	}
	if column == "" {
		column = "id"
	}

	query := p.db

	// Apply cursor if provided
	if cursor != "" {
		cursorData, err := p.decodeCursor(cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor: %w", err)
		}

		// Apply cursor condition based on direction
		if cursorData.Direction == "next" {
			query = query.Where(fmt.Sprintf("%s > ?", column), cursorData.Value)
		} else {
			query = query.Where(fmt.Sprintf("%s < ?", column), cursorData.Value)
		}
	}

	// Order by the cursor column
	query = query.Order(fmt.Sprintf("%s ASC", column))

	// Get one extra record to check if there are more pages
	if err := query.Limit(perPage + 1).Find(dest).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch cursor paginated data: %w", err)
	}

	// Check if we have more records
	collection := Collect(dest)
	hasMore := collection.Count() > perPage
	count := collection.Count()

	// Remove the extra record if present
	if hasMore {
		items := collection.Take(perPage).All()
		p.updateDestination(dest, items)
		count = perPage
	}

	result := &CursorPaginationResult{
		Data:    dest,
		HasMore: hasMore,
		PerPage: perPage,
		Count:   count,
		Path:    p.pathInfo,
	}

	// Generate cursors
	if count > 0 {
		firstItem := collection.First()
		lastItem := collection.Last()

		if hasMore {
			// Generate next cursor from the last item
			nextCursor, err := p.encodeCursor(lastItem, column, "next")
			if err == nil {
				result.NextCursor = nextCursor
			}
		}

		// Generate previous cursor from the first item
		if cursor != "" {
			prevCursor, err := p.encodeCursor(firstItem, column, "prev")
			if err == nil {
				result.PrevCursor = prevCursor
			}
		}
	}

	// Generate URLs
	p.generateCursorPaginationURLs(result)

	return result, nil
}

// LengthAwarePaginate is an alias for Paginate
func (p *Paginator) LengthAwarePaginate(dest interface{}, page, perPage int) (*PaginationResult, error) {
	return p.Paginate(dest, page, perPage)
}

// generatePaginationURLs generates URLs for pagination result
func (p *Paginator) generatePaginationURLs(result *PaginationResult) {
	if p.baseURL == "" {
		return
	}

	baseURL := p.buildBaseURL()

	// First page URL
	result.FirstPageURL = p.buildPageURL(baseURL, 1)

	// Last page URL
	result.LastPageURL = p.buildPageURL(baseURL, result.LastPage)

	// Next page URL
	if result.CurrentPage < result.LastPage {
		result.NextPageURL = p.buildPageURL(baseURL, result.CurrentPage+1)
	}

	// Previous page URL
	if result.CurrentPage > 1 {
		result.PrevPageURL = p.buildPageURL(baseURL, result.CurrentPage-1)
	}
}

// generateSimplePaginationURLs generates URLs for simple pagination result
func (p *Paginator) generateSimplePaginationURLs(result *SimplePaginationResult) {
	if p.baseURL == "" {
		return
	}

	baseURL := p.buildBaseURL()

	// Next page URL
	if result.HasMore {
		result.NextPageURL = p.buildPageURL(baseURL, result.CurrentPage+1)
	}

	// Previous page URL
	if result.CurrentPage > 1 {
		result.PrevPageURL = p.buildPageURL(baseURL, result.CurrentPage-1)
	}
}

// generateCursorPaginationURLs generates URLs for cursor pagination result
func (p *Paginator) generateCursorPaginationURLs(result *CursorPaginationResult) {
	if p.baseURL == "" {
		return
	}

	baseURL := p.buildBaseURL()

	// First page URL (no cursor)
	result.FirstPageURL = p.buildCursorURL(baseURL, "")

	// Next page URL
	if result.NextCursor != "" {
		result.NextPageURL = p.buildCursorURL(baseURL, result.NextCursor)
	}

	// Previous page URL
	if result.PrevCursor != "" {
		result.PrevPageURL = p.buildCursorURL(baseURL, result.PrevCursor)
	}
}

// generatePaginationLinks generates pagination links
func (p *Paginator) generatePaginationLinks(result *PaginationResult) {
	if p.baseURL == "" {
		return
	}

	baseURL := p.buildBaseURL()
	links := []PageLink{}

	// Previous link
	if result.CurrentPage > 1 {
		links = append(links, PageLink{
			URL:    p.buildPageURL(baseURL, result.CurrentPage-1),
			Label:  "Previous",
			Active: false,
		})
	} else {
		links = append(links, PageLink{
			URL:    "",
			Label:  "Previous",
			Active: false,
		})
	}

	// Page number links
	start := max(1, result.CurrentPage-2)
	end := min(result.LastPage, result.CurrentPage+2)

	// Add first page if not in range
	if start > 1 {
		links = append(links, PageLink{
			URL:    p.buildPageURL(baseURL, 1),
			Label:  "1",
			Active: false,
		})
		if start > 2 {
			links = append(links, PageLink{
				URL:    "",
				Label:  "...",
				Active: false,
			})
		}
	}

	// Add page range
	for i := start; i <= end; i++ {
		links = append(links, PageLink{
			URL:    p.buildPageURL(baseURL, i),
			Label:  strconv.Itoa(i),
			Active: i == result.CurrentPage,
		})
	}

	// Add last page if not in range
	if end < result.LastPage {
		if end < result.LastPage-1 {
			links = append(links, PageLink{
				URL:    "",
				Label:  "...",
				Active: false,
			})
		}
		links = append(links, PageLink{
			URL:    p.buildPageURL(baseURL, result.LastPage),
			Label:  strconv.Itoa(result.LastPage),
			Active: false,
		})
	}

	// Next link
	if result.CurrentPage < result.LastPage {
		links = append(links, PageLink{
			URL:    p.buildPageURL(baseURL, result.CurrentPage+1),
			Label:  "Next",
			Active: false,
		})
	} else {
		links = append(links, PageLink{
			URL:    "",
			Label:  "Next",
			Active: false,
		})
	}

	result.Links = links
}

// buildBaseURL builds the base URL for pagination
func (p *Paginator) buildBaseURL() string {
	url := p.baseURL
	if p.pathInfo != "" {
		url += p.pathInfo
	}
	return url
}

// buildPageURL builds a page URL
func (p *Paginator) buildPageURL(baseURL string, page int) string {
	params := make(map[string]string)
	for k, v := range p.queryParams {
		params[k] = v
	}
	params["page"] = strconv.Itoa(page)

	return p.buildURLWithParams(baseURL, params)
}

// buildCursorURL builds a cursor URL
func (p *Paginator) buildCursorURL(baseURL, cursor string) string {
	params := make(map[string]string)
	for k, v := range p.queryParams {
		params[k] = v
	}
	if cursor != "" {
		params["cursor"] = cursor
	}

	return p.buildURLWithParams(baseURL, params)
}

// buildURLWithParams builds a URL with query parameters
func (p *Paginator) buildURLWithParams(baseURL string, params map[string]string) string {
	if len(params) == 0 {
		return baseURL
	}

	var queryParts []string
	for key, value := range params {
		queryParts = append(queryParts, fmt.Sprintf("%s=%s", key, value))
	}

	separator := "?"
	if strings.Contains(baseURL, "?") {
		separator = "&"
	}

	return fmt.Sprintf("%s%s%s", baseURL, separator, strings.Join(queryParts, "&"))
}

// encodeCursor encodes a cursor from an item
func (p *Paginator) encodeCursor(item interface{}, column, direction string) (string, error) {
	value := getFieldValue(item, column)
	if value == nil {
		return "", fmt.Errorf("cursor column %s not found in item", column)
	}

	cursor := Cursor{
		Column:    column,
		Value:     value,
		Direction: direction,
		CreatedAt: time.Now(),
	}

	// Get ID if available
	if id := getFieldValue(item, "id"); id != nil {
		cursor.ID = fmt.Sprintf("%v", id)
	}

	// JSON encode the cursor
	cursorJSON, err := json.Marshal(cursor)
	if err != nil {
		return "", fmt.Errorf("failed to encode cursor: %w", err)
	}

	// Base64 encode for URL safety
	return base64.URLEncoding.EncodeToString(cursorJSON), nil
}

// decodeCursor decodes a cursor string
func (p *Paginator) decodeCursor(cursor string) (*Cursor, error) {
	// Base64 decode
	cursorJSON, err := base64.URLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, fmt.Errorf("failed to decode cursor: %w", err)
	}

	// JSON decode
	var cursorData Cursor
	if err := json.Unmarshal(cursorJSON, &cursorData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cursor: %w", err)
	}

	return &cursorData, nil
}

// updateDestination updates the destination with new data
func (p *Paginator) updateDestination(dest interface{}, items []interface{}) {
	// Laravel-style implementation to handle different slice types
	destValue := reflect.ValueOf(dest)
	if destValue.Kind() == reflect.Ptr {
		destValue = destValue.Elem()
	}

	if destValue.Kind() == reflect.Slice {
		// Get the element type of the destination slice
		elemType := destValue.Type().Elem()

		// Clear the slice
		destValue.Set(reflect.MakeSlice(destValue.Type(), 0, len(items)))

		// Append new items with proper type conversion
		for _, item := range items {
			itemValue := reflect.ValueOf(item)

			// Handle type conversion if needed
			if itemValue.Type() != elemType {
				// If the item is a pointer but the slice expects values
				if itemValue.Kind() == reflect.Ptr && elemType.Kind() != reflect.Ptr {
					if !itemValue.IsNil() {
						itemValue = itemValue.Elem()
					} else {
						// Skip nil pointers if slice expects values
						continue
					}
				}

				// If the slice expects pointers but the item is a value
				if itemValue.Kind() != reflect.Ptr && elemType.Kind() == reflect.Ptr {
					// Create a new pointer of the right type
					newPtr := reflect.New(itemValue.Type())
					// Set the value
					newPtr.Elem().Set(itemValue)
					itemValue = newPtr
				}

				// If types still don't match but are convertible
				if itemValue.Type() != elemType && itemValue.Type().ConvertibleTo(elemType) {
					itemValue = itemValue.Convert(elemType)
				}
			}

			// Only append if the types match now
			if itemValue.Type().AssignableTo(elemType) {
				destValue.Set(reflect.Append(destValue, itemValue))
			}
		}
	} else if destValue.Kind() == reflect.Map {
		// Handle map destinations
		keyType := destValue.Type().Key()
		elemType := destValue.Type().Elem()

		// Clear the map
		destValue.Set(reflect.MakeMap(destValue.Type()))

		// Try to convert items to map entries
		for _, item := range items {
			if mapItem, ok := item.(map[string]interface{}); ok {
				// Extract key and value based on map structure
				if keyVal, hasKey := mapItem["key"]; hasKey {
					if valVal, hasVal := mapItem["value"]; hasVal {
						// Convert key and value to proper types
						keyValue := reflect.ValueOf(keyVal)
						if keyValue.Type().ConvertibleTo(keyType) {
							keyValue = keyValue.Convert(keyType)

							valValue := reflect.ValueOf(valVal)
							if valValue.Type().ConvertibleTo(elemType) {
								valValue = valValue.Convert(elemType)

								// Set the map entry
								destValue.SetMapIndex(keyValue, valValue)
							}
						}
					}
				}
			}
		}
	} else if destValue.Kind() == reflect.Struct && len(items) > 0 {
		// Handle struct destination - copy the first item's fields
		if len(items) > 0 {
			itemValue := reflect.ValueOf(items[0])
			if itemValue.Kind() == reflect.Ptr {
				itemValue = itemValue.Elem()
			}

			if itemValue.Kind() == reflect.Struct {
				// Copy all exported fields
				for i := 0; i < itemValue.NumField(); i++ {
					if destField := destValue.FieldByName(itemValue.Type().Field(i).Name); destField.IsValid() && destField.CanSet() {
						sourceField := itemValue.Field(i)
						if sourceField.Type().AssignableTo(destField.Type()) {
							destField.Set(sourceField)
						} else if sourceField.Type().ConvertibleTo(destField.Type()) {
							destField.Set(sourceField.Convert(destField.Type()))
						}
					}
				}
			}
		}
	}
}

// Helper functions for min/max
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// PaginationConfig represents pagination configuration
type PaginationConfig struct {
	DefaultPerPage int    `json:"default_per_page"`
	MaxPerPage     int    `json:"max_per_page"`
	PageName       string `json:"page_name"`
	CursorName     string `json:"cursor_name"`
	ShowLinks      bool   `json:"show_links"`
	ShowNumbers    bool   `json:"show_numbers"`
	OnEachSide     int    `json:"on_each_side"`
}

// DefaultPaginationConfig returns default pagination configuration
func DefaultPaginationConfig() *PaginationConfig {
	return &PaginationConfig{
		DefaultPerPage: 15,
		MaxPerPage:     100,
		PageName:       "page",
		CursorName:     "cursor",
		ShowLinks:      true,
		ShowNumbers:    true,
		OnEachSide:     2,
	}
}

// PaginationMeta represents pagination metadata
type PaginationMeta struct {
	Total       int64 `json:"total"`
	Count       int   `json:"count"`
	PerPage     int   `json:"per_page"`
	CurrentPage int   `json:"current_page"`
	TotalPages  int   `json:"total_pages"`
	HasMore     bool  `json:"has_more"`
	Links       Links `json:"links"`
}

// Links represents pagination links
type Links struct {
	First string `json:"first,omitempty"`
	Last  string `json:"last,omitempty"`
	Prev  string `json:"prev,omitempty"`
	Next  string `json:"next,omitempty"`
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	Data interface{}    `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

// ToPaginatedResponse converts pagination result to API response format
func (r *PaginationResult) ToPaginatedResponse() *PaginatedResponse {
	return &PaginatedResponse{
		Data: r.Data,
		Meta: PaginationMeta{
			Total:       r.Total,
			Count:       r.To - r.From + 1,
			PerPage:     r.PerPage,
			CurrentPage: r.CurrentPage,
			TotalPages:  r.LastPage,
			HasMore:     r.CurrentPage < r.LastPage,
			Links: Links{
				First: r.FirstPageURL,
				Last:  r.LastPageURL,
				Prev:  r.PrevPageURL,
				Next:  r.NextPageURL,
			},
		},
	}
}

// ToPaginatedResponse converts simple pagination result to API response format
func (r *SimplePaginationResult) ToPaginatedResponse() *PaginatedResponse {
	collection := Collect(r.Data)
	return &PaginatedResponse{
		Data: r.Data,
		Meta: PaginationMeta{
			Count:       collection.Count(),
			PerPage:     r.PerPage,
			CurrentPage: r.CurrentPage,
			HasMore:     r.HasMore,
			Links: Links{
				Prev: r.PrevPageURL,
				Next: r.NextPageURL,
			},
		},
	}
}

// ToPaginatedResponse converts cursor pagination result to API response format
func (r *CursorPaginationResult) ToPaginatedResponse() *PaginatedResponse {
	return &PaginatedResponse{
		Data: r.Data,
		Meta: PaginationMeta{
			Count:   r.Count,
			PerPage: r.PerPage,
			HasMore: r.HasMore,
			Links: Links{
				First: r.FirstPageURL,
				Prev:  r.PrevPageURL,
				Next:  r.NextPageURL,
			},
		},
	}
}
