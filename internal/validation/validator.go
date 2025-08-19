package validation

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
)

const (
	// MaxEmailLength is the maximum allowed email address length
	MaxEmailLength = 254
	// MaxDomainLength is the maximum allowed domain length
	MaxDomainLength = 253
	// MaxAttachmentSize is the maximum attachment size in bytes (10MB)
	MaxAttachmentSize = 10 * 1024 * 1024
	// MaxSubjectLength is the maximum subject line length
	MaxSubjectLength = 998
	// MaxMessageSize is the maximum total message size (25MB)
	MaxMessageSize = 25 * 1024 * 1024
	// MaxRecipients is the maximum number of recipients per message
	MaxRecipients = 100
)

var (
	// Domain validation regex (simplified, RFC compliant)
	domainRegex = regexp.MustCompile(`^([a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`)
	// Username validation regex (local part of email)
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+$`)
	// Safe path regex to prevent directory traversal
	safePathRegex = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
)

// ValidateEmail validates an email address
func ValidateEmail(email string) error {
	if email == "" {
		return errors.New("email address cannot be empty")
	}

	if len(email) > MaxEmailLength {
		return fmt.Errorf("email address exceeds maximum length of %d characters", MaxEmailLength)
	}

	// Parse email address
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return fmt.Errorf("invalid email address format: %w", err)
	}

	// Extract local and domain parts
	parts := strings.Split(addr.Address, "@")
	if len(parts) != 2 {
		return errors.New("invalid email address format")
	}

	localPart := parts[0]
	domainPart := parts[1]

	// Validate local part
	if localPart == "" {
		return errors.New("email local part cannot be empty")
	}
	if len(localPart) > 64 {
		return errors.New("email local part exceeds 64 characters")
	}
	if !usernameRegex.MatchString(localPart) {
		return errors.New("email local part contains invalid characters")
	}
	if strings.HasPrefix(localPart, ".") || strings.HasSuffix(localPart, ".") {
		return errors.New("email local part cannot start or end with a dot")
	}
	if strings.Contains(localPart, "..") {
		return errors.New("email local part cannot contain consecutive dots")
	}

	// Validate domain part
	if err := ValidateDomain(domainPart); err != nil {
		return fmt.Errorf("invalid domain in email address: %w", err)
	}

	return nil
}

// ValidateEmailList validates a list of email addresses
func ValidateEmailList(emails []string) error {
	if len(emails) == 0 {
		return errors.New("email list cannot be empty")
	}

	if len(emails) > MaxRecipients {
		return fmt.Errorf("too many recipients (max %d)", MaxRecipients)
	}

	seen := make(map[string]bool)
	for _, email := range emails {
		// Check for duplicates
		normalized := strings.ToLower(strings.TrimSpace(email))
		if seen[normalized] {
			return fmt.Errorf("duplicate email address: %s", email)
		}
		seen[normalized] = true

		// Validate individual email
		if err := ValidateEmail(email); err != nil {
			return fmt.Errorf("invalid email %s: %w", email, err)
		}
	}

	return nil
}

// ValidateDomain validates a domain name
func ValidateDomain(domain string) error {
	if domain == "" {
		return errors.New("domain cannot be empty")
	}

	if len(domain) > MaxDomainLength {
		return fmt.Errorf("domain exceeds maximum length of %d characters", MaxDomainLength)
	}

	// Convert to lowercase for validation
	domain = strings.ToLower(domain)

	// Check for valid characters and format
	if !domainRegex.MatchString(domain) {
		return errors.New("invalid domain format")
	}

	// Check individual label lengths
	labels := strings.Split(domain, ".")
	for _, label := range labels {
		if len(label) > 63 {
			return errors.New("domain label exceeds 63 characters")
		}
		if strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return errors.New("domain labels cannot start or end with hyphens")
		}
	}

	return nil
}

// ValidatePassword validates a password
func ValidatePassword(password string) error {
	if password == "" {
		return errors.New("password cannot be empty")
	}

	if len(password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}

	if len(password) > 128 {
		return errors.New("password exceeds maximum length of 128 characters")
	}

	// Check for basic complexity
	hasUpper := false
	hasLower := false
	hasDigit := false
	hasSpecial := false

	for _, char := range password {
		switch {
		case 'A' <= char && char <= 'Z':
			hasUpper = true
		case 'a' <= char && char <= 'z':
			hasLower = true
		case '0' <= char && char <= '9':
			hasDigit = true
		case strings.ContainsRune("!@#$%^&*()_+-=[]{}|;:,.<>?", char):
			hasSpecial = true
		}
	}

	complexity := 0
	if hasUpper {
		complexity++
	}
	if hasLower {
		complexity++
	}
	if hasDigit {
		complexity++
	}
	if hasSpecial {
		complexity++
	}

	if complexity < 3 {
		return errors.New("password must contain at least 3 of: uppercase, lowercase, digits, special characters")
	}

	return nil
}

// ValidateUsername validates a username
func ValidateUsername(username string) error {
	if username == "" {
		return errors.New("username cannot be empty")
	}

	if len(username) < 3 {
		return errors.New("username must be at least 3 characters long")
	}

	if len(username) > 64 {
		return errors.New("username exceeds maximum length of 64 characters")
	}

	if !usernameRegex.MatchString(username) {
		return errors.New("username contains invalid characters")
	}

	return nil
}

// ValidateMailboxName validates a mailbox name
func ValidateMailboxName(name string) error {
	if name == "" {
		return errors.New("mailbox name cannot be empty")
	}

	if len(name) > 255 {
		return errors.New("mailbox name exceeds maximum length of 255 characters")
	}

	// Check for dangerous patterns
	if strings.Contains(name, "..") {
		return errors.New("mailbox name cannot contain '..'")
	}

	if strings.Contains(name, "//") {
		return errors.New("mailbox name cannot contain '//'")
	}

	// Don't allow absolute paths
	if strings.HasPrefix(name, "/") {
		return errors.New("mailbox name cannot be an absolute path")
	}

	return nil
}

// ValidateAttachmentSize validates attachment size
func ValidateAttachmentSize(size int64) error {
	if size <= 0 {
		return errors.New("attachment size must be positive")
	}

	if size > MaxAttachmentSize {
		return fmt.Errorf("attachment size exceeds maximum of %d MB", MaxAttachmentSize/(1024*1024))
	}

	return nil
}

// ValidateMessageSize validates total message size
func ValidateMessageSize(size int64) error {
	if size <= 0 {
		return errors.New("message size must be positive")
	}

	if size > MaxMessageSize {
		return fmt.Errorf("message size exceeds maximum of %d MB", MaxMessageSize/(1024*1024))
	}

	return nil
}

// ValidateSubject validates an email subject
func ValidateSubject(subject string) error {
	if len(subject) > MaxSubjectLength {
		return fmt.Errorf("subject exceeds maximum length of %d characters", MaxSubjectLength)
	}

	// Check for control characters
	for _, r := range subject {
		if r < 32 && r != 9 { // Allow tab but no other control characters
			return errors.New("subject contains invalid control characters")
		}
	}

	return nil
}

// ValidateQuota validates quota settings
func ValidateQuota(quotaBytes int64) error {
	if quotaBytes < 0 {
		return errors.New("quota cannot be negative")
	}

	// Maximum quota of 10GB
	maxQuota := int64(10 * 1024 * 1024 * 1024)
	if quotaBytes > maxQuota {
		return fmt.Errorf("quota exceeds maximum of %d GB", maxQuota/(1024*1024*1024))
	}

	return nil
}

// ValidatePaginationParams validates pagination parameters
func ValidatePaginationParams(page, limit int) error {
	if page < 1 {
		return errors.New("page must be greater than 0")
	}

	if limit < 1 {
		return errors.New("limit must be greater than 0")
	}

	if limit > 100 {
		return errors.New("limit cannot exceed 100")
	}

	return nil
}

// SanitizeInput removes potentially dangerous characters from input
func SanitizeInput(input string) string {
	// Remove null bytes
	input = strings.ReplaceAll(input, "\x00", "")
	
	// Trim whitespace
	input = strings.TrimSpace(input)
	
	return input
}