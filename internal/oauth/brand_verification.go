package oauth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// BrandVerificationService handles OAuth client brand verification
type BrandVerificationService struct {
	db *database.Database
}

// VerificationStatus represents the verification status of a client
type VerificationStatus string

const (
	VerificationStatusPending   VerificationStatus = "pending"
	VerificationStatusInReview  VerificationStatus = "in_review"
	VerificationStatusVerified  VerificationStatus = "verified"
	VerificationStatusRejected  VerificationStatus = "rejected"
	VerificationStatusSuspended VerificationStatus = "suspended"
	VerificationStatusExpired   VerificationStatus = "expired"
)

// VerificationLevel represents the level of verification
type VerificationLevel string

const (
	VerificationLevelBasic      VerificationLevel = "basic"      // Basic domain verification
	VerificationLevelStandard   VerificationLevel = "standard"   // Standard business verification
	VerificationLevelEnterprise VerificationLevel = "enterprise" // Enterprise verification
)

// ClientVerification represents a client verification record
type ClientVerification struct {
	ID                string                 `json:"id" gorm:"primaryKey;type:char(26)"`
	ClientID          string                 `json:"client_id" gorm:"type:char(26);index"`
	Status            VerificationStatus     `json:"status" gorm:"index"`
	Level             VerificationLevel      `json:"level"`
	Domain            string                 `json:"domain" gorm:"index"`
	BusinessName      string                 `json:"business_name"`
	BusinessAddress   string                 `json:"business_address"`
	ContactEmail      string                 `json:"contact_email"`
	ContactPhone      string                 `json:"contact_phone"`
	WebsiteURL        string                 `json:"website_url"`
	PrivacyPolicyURL  string                 `json:"privacy_policy_url"`
	TermsOfServiceURL string                 `json:"terms_of_service_url"`
	LogoURL           string                 `json:"logo_url"`
	Description       string                 `json:"description"`
	Categories        []string               `json:"categories" gorm:"type:jsonb"`
	RequestedScopes   []string               `json:"requested_scopes" gorm:"type:jsonb"`
	VerificationToken string                 `json:"verification_token"`
	DomainVerified    bool                   `json:"domain_verified"`
	SubmittedAt       time.Time              `json:"submitted_at"`
	ReviewedAt        *time.Time             `json:"reviewed_at"`
	VerifiedAt        *time.Time             `json:"verified_at"`
	ExpiresAt         *time.Time             `json:"expires_at"`
	ReviewerID        *string                `json:"reviewer_id" gorm:"type:char(26)"`
	ReviewNotes       string                 `json:"review_notes"`
	RejectionReason   string                 `json:"rejection_reason"`
	Metadata          map[string]interface{} `json:"metadata" gorm:"type:jsonb"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
}

// VerificationDocument represents a document uploaded for verification
type VerificationDocument struct {
	ID             string    `json:"id" gorm:"primaryKey;type:char(26)"`
	VerificationID string    `json:"verification_id" gorm:"type:char(26);index"`
	DocumentType   string    `json:"document_type"` // business_license, tax_document, etc.
	FileName       string    `json:"file_name"`
	FilePath       string    `json:"file_path"`
	FileSize       int64     `json:"file_size"`
	MimeType       string    `json:"mime_type"`
	UploadedAt     time.Time `json:"uploaded_at"`
}

// VerificationAuditLog represents audit log for verification process
type VerificationAuditLog struct {
	ID             string                 `json:"id" gorm:"primaryKey;type:char(26)"`
	VerificationID string                 `json:"verification_id" gorm:"type:char(26);index"`
	Action         string                 `json:"action"` // submitted, reviewed, approved, rejected, etc.
	ActorID        *string                `json:"actor_id" gorm:"type:char(26)"`
	ActorType      string                 `json:"actor_type"` // user, admin, system
	Details        map[string]interface{} `json:"details" gorm:"type:jsonb"`
	IPAddress      string                 `json:"ip_address"`
	UserAgent      string                 `json:"user_agent"`
	CreatedAt      time.Time              `json:"created_at"`
}

// VerificationRequirements represents requirements for different verification levels
type VerificationRequirements struct {
	Level                VerificationLevel `json:"level"`
	RequiresDomain       bool              `json:"requires_domain"`
	RequiresBusinessInfo bool              `json:"requires_business_info"`
	RequiresDocuments    bool              `json:"requires_documents"`
	RequiredDocuments    []string          `json:"required_documents"`
	MaxScopes            int               `json:"max_scopes"`
	AllowedScopes        []string          `json:"allowed_scopes"`
	ReviewRequired       bool              `json:"review_required"`
	ValidityPeriod       time.Duration     `json:"validity_period"`
}

// NewBrandVerificationService creates a new brand verification service
func NewBrandVerificationService(db *database.Database) *BrandVerificationService {
	return &BrandVerificationService{
		db: db,
	}
}

// SubmitVerification submits a new verification request
func (s *BrandVerificationService) SubmitVerification(clientID string, req *VerificationRequest) (*ClientVerification, error) {
	// Check if client exists
	var client models.OAuthClient
	if err := s.db.Default().Where("id = ?", clientID).First(&client).Error; err != nil {
		return nil, fmt.Errorf("client not found: %w", err)
	}

	// Check for existing pending verification
	var existing ClientVerification
	err := s.db.Default().Where("client_id = ? AND status IN ?", clientID,
		[]VerificationStatus{VerificationStatusPending, VerificationStatusInReview}).First(&existing).Error

	if err == nil {
		return nil, fmt.Errorf("verification already pending for this client")
	}

	// Generate verification token
	token, err := s.generateVerificationToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate verification token: %w", err)
	}

	// Create verification record
	verification := &ClientVerification{
		ClientID:          clientID,
		Status:            VerificationStatusPending,
		Level:             req.Level,
		Domain:            req.Domain,
		BusinessName:      req.BusinessName,
		BusinessAddress:   req.BusinessAddress,
		ContactEmail:      req.ContactEmail,
		ContactPhone:      req.ContactPhone,
		WebsiteURL:        req.WebsiteURL,
		PrivacyPolicyURL:  req.PrivacyPolicyURL,
		TermsOfServiceURL: req.TermsOfServiceURL,
		LogoURL:           req.LogoURL,
		Description:       req.Description,
		Categories:        req.Categories,
		RequestedScopes:   req.RequestedScopes,
		VerificationToken: token,
		SubmittedAt:       time.Now(),
		Metadata:          make(map[string]interface{}),
	}

	if err := s.db.Default().Create(verification).Error; err != nil {
		return nil, fmt.Errorf("failed to create verification: %w", err)
	}

	// Log audit event
	s.logAuditEvent(verification.ID, "submitted", client.UserID, "user", map[string]interface{}{
		"level":  req.Level,
		"domain": req.Domain,
	}, "", "")

	return verification, nil
}

// VerifyDomain verifies domain ownership
func (s *BrandVerificationService) VerifyDomain(verificationID string) error {
	var verification ClientVerification
	if err := s.db.Default().Where("id = ?", verificationID).First(&verification).Error; err != nil {
		return fmt.Errorf("verification not found: %w", err)
	}

	if verification.Status != VerificationStatusPending {
		return fmt.Errorf("verification is not in pending status")
	}

	// Check domain verification methods
	verified, method, err := s.checkDomainVerification(verification.Domain, verification.VerificationToken)
	if err != nil {
		return fmt.Errorf("domain verification failed: %w", err)
	}

	if verified {
		verification.DomainVerified = true
		verification.Metadata["domain_verification_method"] = method
		verification.Metadata["domain_verified_at"] = time.Now()

		// Update status based on verification level requirements
		requirements := s.getVerificationRequirements(verification.Level)
		if !requirements.RequiresBusinessInfo && !requirements.RequiresDocuments {
			verification.Status = VerificationStatusVerified
			now := time.Now()
			verification.VerifiedAt = &now
			if requirements.ValidityPeriod > 0 {
				expiresAt := now.Add(requirements.ValidityPeriod)
				verification.ExpiresAt = &expiresAt
			}
		} else if requirements.ReviewRequired {
			verification.Status = VerificationStatusInReview
		}

		if err := s.db.Default().Save(&verification).Error; err != nil {
			return fmt.Errorf("failed to update verification: %w", err)
		}

		// Log audit event
		s.logAuditEvent(verification.ID, "domain_verified", nil, "system", map[string]interface{}{
			"method": method,
			"domain": verification.Domain,
		}, "", "")
	}

	return nil
}

// ReviewVerification allows admin to review and approve/reject verification
func (s *BrandVerificationService) ReviewVerification(verificationID, reviewerID string, approved bool, notes string) error {
	var verification ClientVerification
	if err := s.db.Default().Where("id = ?", verificationID).First(&verification).Error; err != nil {
		return fmt.Errorf("verification not found: %w", err)
	}

	if verification.Status != VerificationStatusInReview && verification.Status != VerificationStatusPending {
		return fmt.Errorf("verification is not in reviewable status")
	}

	now := time.Now()
	verification.ReviewedAt = &now
	verification.ReviewerID = &reviewerID
	verification.ReviewNotes = notes

	if approved {
		verification.Status = VerificationStatusVerified
		verification.VerifiedAt = &now

		// Set expiration based on verification level
		requirements := s.getVerificationRequirements(verification.Level)
		if requirements.ValidityPeriod > 0 {
			expiresAt := now.Add(requirements.ValidityPeriod)
			verification.ExpiresAt = &expiresAt
		}

		// Log audit event
		s.logAuditEvent(verification.ID, "approved", &reviewerID, "admin", map[string]interface{}{
			"notes": notes,
		}, "", "")
	} else {
		verification.Status = VerificationStatusRejected
		verification.RejectionReason = notes

		// Log audit event
		s.logAuditEvent(verification.ID, "rejected", &reviewerID, "admin", map[string]interface{}{
			"reason": notes,
		}, "", "")
	}

	if err := s.db.Default().Save(&verification).Error; err != nil {
		return fmt.Errorf("failed to update verification: %w", err)
	}

	return nil
}

// GetVerification retrieves verification details
func (s *BrandVerificationService) GetVerification(clientID string) (*ClientVerification, error) {
	var verification ClientVerification
	err := s.db.Default().Where("client_id = ?", clientID).
		Order("created_at DESC").First(&verification).Error

	if err != nil {
		return nil, fmt.Errorf("verification not found: %w", err)
	}

	return &verification, nil
}

// IsClientVerified checks if a client is verified
func (s *BrandVerificationService) IsClientVerified(clientID string) (bool, VerificationLevel, error) {
	var verification ClientVerification
	err := s.db.Default().Where("client_id = ? AND status = ?", clientID, VerificationStatusVerified).
		Order("created_at DESC").First(&verification).Error

	if err != nil {
		return false, "", nil // Not found means not verified
	}

	// Check if verification has expired
	if verification.ExpiresAt != nil && verification.ExpiresAt.Before(time.Now()) {
		// Mark as expired
		verification.Status = VerificationStatusExpired
		s.db.Default().Save(&verification)
		return false, verification.Level, nil
	}

	return true, verification.Level, nil
}

// GetVerificationRequirements returns requirements for a verification level
func (s *BrandVerificationService) getVerificationRequirements(level VerificationLevel) VerificationRequirements {
	switch level {
	case VerificationLevelBasic:
		return VerificationRequirements{
			Level:                VerificationLevelBasic,
			RequiresDomain:       true,
			RequiresBusinessInfo: false,
			RequiresDocuments:    false,
			RequiredDocuments:    []string{},
			MaxScopes:            5,
			AllowedScopes:        []string{"profile", "email", "read"},
			ReviewRequired:       false,
			ValidityPeriod:       365 * 24 * time.Hour, // 1 year
		}
	case VerificationLevelStandard:
		return VerificationRequirements{
			Level:                VerificationLevelStandard,
			RequiresDomain:       true,
			RequiresBusinessInfo: true,
			RequiresDocuments:    true,
			RequiredDocuments:    []string{"business_license"},
			MaxScopes:            15,
			AllowedScopes:        []string{"profile", "email", "read", "write", "admin"},
			ReviewRequired:       true,
			ValidityPeriod:       2 * 365 * 24 * time.Hour, // 2 years
		}
	case VerificationLevelEnterprise:
		return VerificationRequirements{
			Level:                VerificationLevelEnterprise,
			RequiresDomain:       true,
			RequiresBusinessInfo: true,
			RequiresDocuments:    true,
			RequiredDocuments:    []string{"business_license", "tax_document", "incorporation_certificate"},
			MaxScopes:            50,
			AllowedScopes:        []string{}, // All scopes allowed
			ReviewRequired:       true,
			ValidityPeriod:       3 * 365 * 24 * time.Hour, // 3 years
		}
	default:
		return VerificationRequirements{}
	}
}

// checkDomainVerification checks various methods of domain verification
func (s *BrandVerificationService) checkDomainVerification(domain, token string) (bool, string, error) {
	// Method 1: DNS TXT record
	if verified, err := s.checkDNSTXTRecord(domain, token); err == nil && verified {
		return true, "dns_txt", nil
	}

	// Method 2: HTML file verification
	if verified, err := s.checkHTMLFileVerification(domain, token); err == nil && verified {
		return true, "html_file", nil
	}

	// Method 3: Meta tag verification
	if verified, err := s.checkMetaTagVerification(domain, token); err == nil && verified {
		return true, "meta_tag", nil
	}

	return false, "", fmt.Errorf("domain verification failed for all methods")
}

// checkDNSTXTRecord checks for DNS TXT record verification
func (s *BrandVerificationService) checkDNSTXTRecord(domain, token string) (bool, error) {
	// Format the expected verification record
	expectedRecord := fmt.Sprintf("golaravel-verification=%s", token)

	// Define the verification domain - use a subdomain for verification
	verificationDomain := fmt.Sprintf("_golaravel-verification.%s", domain)

	// Perform DNS TXT record lookup
	txtRecords, err := net.LookupTXT(verificationDomain)
	if err != nil {
		// Handle common DNS errors with more specific messages
		if dnsErr, ok := err.(*net.DNSError); ok {
			if dnsErr.IsNotFound {
				return false, fmt.Errorf("verification TXT record not found for %s", verificationDomain)
			}
			if dnsErr.IsTimeout {
				return false, fmt.Errorf("DNS lookup timed out for %s", verificationDomain)
			}
		}
		return false, fmt.Errorf("DNS lookup error: %w", err)
	}

	// Check if any of the TXT records match our expected verification token
	for _, record := range txtRecords {
		if record == expectedRecord {
			return true, nil
		}
	}

	// Also check the main domain as a fallback
	txtRecords, err = net.LookupTXT(domain)
	if err == nil {
		for _, record := range txtRecords {
			if record == expectedRecord {
				return true, nil
			}
		}
	}

	// No matching record found
	return false, fmt.Errorf("verification TXT record not found - expected: %s", expectedRecord)
}

// checkHTMLFileVerification checks for HTML file verification
func (s *BrandVerificationService) checkHTMLFileVerification(domain, token string) (bool, error) {
	verificationURL := fmt.Sprintf("https://%s/.well-known/golaravel-verification.txt", domain)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(verificationURL)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("verification file not found")
	}

	// Read and check content
	buf := make([]byte, 1024)
	n, err := resp.Body.Read(buf)
	if err != nil && n == 0 {
		return false, err
	}

	content := strings.TrimSpace(string(buf[:n]))
	return content == token, nil
}

// checkMetaTagVerification checks for meta tag verification
func (s *BrandVerificationService) checkMetaTagVerification(domain, token string) (bool, error) {
	verificationURL := fmt.Sprintf("https://%s", domain)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(verificationURL)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("website not accessible")
	}

	// Read HTML content
	buf := make([]byte, 10240) // Read first 10KB
	n, err := resp.Body.Read(buf)
	if err != nil && n == 0 {
		return false, err
	}

	content := string(buf[:n])
	expectedTag := fmt.Sprintf(`<meta name="golaravel-verification" content="%s"`, token)

	return strings.Contains(content, expectedTag), nil
}

// generateVerificationToken generates a random verification token
func (s *BrandVerificationService) generateVerificationToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// logAuditEvent logs an audit event for verification process
func (s *BrandVerificationService) logAuditEvent(verificationID, action string, actorID *string, actorType string, details map[string]interface{}, ipAddress, userAgent string) {
	auditLog := VerificationAuditLog{
		VerificationID: verificationID,
		Action:         action,
		ActorID:        actorID,
		ActorType:      actorType,
		Details:        details,
		IPAddress:      ipAddress,
		UserAgent:      userAgent,
		CreatedAt:      time.Now(),
	}

	s.db.Default().Create(&auditLog)
}

// VerificationRequest represents a verification request
type VerificationRequest struct {
	Level             VerificationLevel `json:"level" binding:"required"`
	Domain            string            `json:"domain" binding:"required"`
	BusinessName      string            `json:"business_name"`
	BusinessAddress   string            `json:"business_address"`
	ContactEmail      string            `json:"contact_email" binding:"required,email"`
	ContactPhone      string            `json:"contact_phone"`
	WebsiteURL        string            `json:"website_url" binding:"required,url"`
	PrivacyPolicyURL  string            `json:"privacy_policy_url" binding:"required,url"`
	TermsOfServiceURL string            `json:"terms_of_service_url" binding:"required,url"`
	LogoURL           string            `json:"logo_url"`
	Description       string            `json:"description" binding:"required"`
	Categories        []string          `json:"categories"`
	RequestedScopes   []string          `json:"requested_scopes"`
}

// ValidateDomain validates if the domain matches the client's redirect URIs
func (s *BrandVerificationService) ValidateDomain(clientID, domain string) error {
	var client models.OAuthClient
	if err := s.db.Default().Where("id = ?", clientID).First(&client).Error; err != nil {
		return fmt.Errorf("client not found: %w", err)
	}

	if client.RedirectURI == nil || *client.RedirectURI == "" {
		return fmt.Errorf("client has no redirect URI configured")
	}

	redirectURL, err := url.Parse(*client.RedirectURI)
	if err != nil {
		return fmt.Errorf("invalid redirect URI: %w", err)
	}

	if !strings.EqualFold(redirectURL.Host, domain) {
		return fmt.Errorf("domain does not match client redirect URI")
	}

	return nil
}

// GetVerificationStats returns verification statistics
func (s *BrandVerificationService) GetVerificationStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Count total verifications
	var totalVerifications int64
	if err := s.db.Default().Model(&ClientVerification{}).Count(&totalVerifications).Error; err != nil {
		return nil, err
	}
	stats["total_verifications"] = totalVerifications

	// Count verifications by status
	var pendingVerifications, verifiedVerifications, rejectedVerifications, expiredVerifications int64
	s.db.Default().Model(&ClientVerification{}).Where("status = ?", VerificationStatusPending).Count(&pendingVerifications)
	s.db.Default().Model(&ClientVerification{}).Where("status = ?", VerificationStatusVerified).Count(&verifiedVerifications)
	s.db.Default().Model(&ClientVerification{}).Where("status = ?", VerificationStatusRejected).Count(&rejectedVerifications)
	s.db.Default().Model(&ClientVerification{}).Where("status = ?", VerificationStatusExpired).Count(&expiredVerifications)

	stats["pending_verifications"] = pendingVerifications
	stats["verified_verifications"] = verifiedVerifications
	stats["rejected_verifications"] = rejectedVerifications
	stats["expired_verifications"] = expiredVerifications

	// Count verifications by level
	var basicVerifications, standardVerifications, enterpriseVerifications int64
	s.db.Default().Model(&ClientVerification{}).Where("level = ?", VerificationLevelBasic).Count(&basicVerifications)
	s.db.Default().Model(&ClientVerification{}).Where("level = ?", VerificationLevelStandard).Count(&standardVerifications)
	s.db.Default().Model(&ClientVerification{}).Where("level = ?", VerificationLevelEnterprise).Count(&enterpriseVerifications)

	stats["basic_verifications"] = basicVerifications
	stats["standard_verifications"] = standardVerifications
	stats["enterprise_verifications"] = enterpriseVerifications

	// Count domain verified
	var domainVerified int64
	if err := s.db.Default().Model(&ClientVerification{}).Where("domain_verified = ?", true).Count(&domainVerified).Error; err != nil {
		return nil, err
	}
	stats["domain_verified"] = domainVerified

	return stats, nil
}

// GetPendingVerifications returns a paginated list of verifications with optional filtering
func (s *BrandVerificationService) GetPendingVerifications(page, limit int, status string) ([]ClientVerification, int64, error) {
	query := s.db.Default().Model(&ClientVerification{})

	// Apply status filter if provided
	if status != "" {
		query = query.Where("status = ?", status)
	} else {
		// Default to showing pending and in_review statuses if no status filter
		query = query.Where("status IN ?", []VerificationStatus{VerificationStatusPending, VerificationStatusInReview})
	}

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count verifications: %w", err)
	}

	// Apply pagination
	offset := (page - 1) * limit
	query = query.Offset(offset).Limit(limit)

	// Apply ordering
	query = query.Order("created_at DESC")

	// Execute query
	var verifications []ClientVerification
	if err := query.Find(&verifications).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to fetch verifications: %w", err)
	}

	return verifications, total, nil
}
