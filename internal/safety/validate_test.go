package safety

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidatePhone_Valid(t *testing.T) {
	tests := []struct {
		name  string
		phone string
	}{
		{"bare digits", "5511999999999"},
		{"with plus", "+5511999999999"},
		{"with spaces and dashes", "+55 11 99999-9999"},
		{"JID format", "5511999999999@s.whatsapp.net"},
		{"plus and JID", "+5511999999999@s.whatsapp.net"},
		{"10 digits min", "1234567890"},
		{"15 digits max", "123456789012345"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidatePhone(tt.phone); err != nil {
				t.Errorf("ValidatePhone(%q) = %v, want nil", tt.phone, err)
			}
		})
	}
}

func TestValidatePhone_Invalid(t *testing.T) {
	tests := []struct {
		name  string
		phone string
	}{
		{"too short", "123"},
		{"too long 16 digits", "1234567890123456"},
		{"empty", ""},
		{"no digits", "abcdef"},
		{"only plus", "+"},
		{"only spaces", "   "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidatePhone(tt.phone); err == nil {
				t.Errorf("ValidatePhone(%q) = nil, want error", tt.phone)
			}
		})
	}
}

func TestValidateFilePath_Valid(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(file, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}

	if err := ValidateFilePath(file); err != nil {
		t.Errorf("ValidateFilePath(%q) = %v, want nil", file, err)
	}
}

func TestValidateFilePath_NotFound(t *testing.T) {
	err := ValidateFilePath("/nonexistent/path/to/file.txt")
	if err == nil {
		t.Error("ValidateFilePath(nonexistent) = nil, want error")
	}
}

func TestValidateFilePath_IsDirectory(t *testing.T) {
	dir := t.TempDir()
	err := ValidateFilePath(dir)
	if err == nil {
		t.Errorf("ValidateFilePath(%q) = nil, want error for directory", dir)
	}
}

func TestValidateFileExtension_Valid(t *testing.T) {
	allowed := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
	tests := []string{"photo.jpg", "image.JPEG", "pic.png", "anim.gif", "sticker.webp"}
	for _, name := range tests {
		if err := ValidateFileExtension(name, allowed); err != nil {
			t.Errorf("ValidateFileExtension(%q) = %v, want nil", name, err)
		}
	}
}

func TestValidateFileExtension_Invalid(t *testing.T) {
	allowed := []string{".jpg", ".png"}
	if err := ValidateFileExtension("doc.pdf", allowed); err == nil {
		t.Error("ValidateFileExtension(doc.pdf) = nil, want error")
	}
}

func TestValidateRFC3339_Valid(t *testing.T) {
	if err := ValidateRFC3339("2024-01-15T10:30:00Z", "since"); err != nil {
		t.Errorf("ValidateRFC3339(valid) = %v, want nil", err)
	}
}

func TestValidateRFC3339_Invalid(t *testing.T) {
	tests := []string{
		"not-a-date",
		"2024-01-15",
		"",
	}
	for _, v := range tests {
		if err := ValidateRFC3339(v, "since"); err == nil {
			t.Errorf("ValidateRFC3339(%q) = nil, want error", v)
		}
	}
}
