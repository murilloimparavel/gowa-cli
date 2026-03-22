package safety

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// phoneRegex matches E.164 numbers (10-15 digits) with optional WhatsApp JID suffix.
var phoneRegex = regexp.MustCompile(`^\d{10,15}(@s\.whatsapp\.net)?$`)

// ValidatePhone checks that phone is a valid E.164 number or WhatsApp JID.
// Accepts optional + prefix, spaces, and dashes which are stripped before validation.
// JID suffix (@s.whatsapp.net) is preserved when present.
func ValidatePhone(phone string) error {
	// If input contains JID suffix, extract and validate the number part separately
	var suffix string
	if idx := strings.Index(phone, "@"); idx != -1 {
		suffix = phone[idx:]
		phone = phone[:idx]
	}

	// Strip +, spaces, and dashes — keep only digits
	cleaned := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1 // strip
	}, phone)

	// Re-attach JID suffix if present
	cleaned = cleaned + suffix

	if !phoneRegex.MatchString(cleaned) {
		return fmt.Errorf("invalid phone number %q: expected 10-15 digits (e.g. 5511999999999 or +55 11 99999-9999) or JID (e.g. 5511999999999@s.whatsapp.net)", phone)
	}
	return nil
}

// ValidateFilePath checks that the file at path exists and is accessible.
func ValidateFilePath(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file not found: %s", path)
		}
		return fmt.Errorf("cannot access file %s: %w", path, err)
	}
	if info.IsDir() {
		return fmt.Errorf("path is a directory, not a file: %s", path)
	}
	return nil
}

// ValidateFileExtension checks that the file extension is in the allowed list.
// Extensions in allowed should include the leading dot (e.g. ".jpg").
func ValidateFileExtension(path string, allowed []string) error {
	ext := strings.ToLower(filepath.Ext(path))
	for _, a := range allowed {
		if ext == strings.ToLower(a) {
			return nil
		}
	}
	return fmt.Errorf("unsupported file extension %q for %s: allowed extensions are %s", ext, filepath.Base(path), strings.Join(allowed, ", "))
}

// ValidateRFC3339 checks that value is a valid RFC3339 timestamp.
// flagName is used in the error message to identify which flag is invalid.
func ValidateRFC3339(value, flagName string) error {
	_, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return fmt.Errorf("invalid --%s value %q: expected RFC3339 format (e.g. 2024-01-15T10:30:00Z)", flagName, value)
	}
	return nil
}
