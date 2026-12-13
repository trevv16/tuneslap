package validation

import (
	"fmt"
	"mime"
	"path/filepath"
	"strings"
)

// Allowed upload types. SVG is left out on purpose: it can carry script and
// uploads are served from a public bucket.
var (
	audioUploadTypes = []string{
		"audio/mpeg", "audio/mp3", "audio/wav", "audio/x-wav", "audio/wave",
		"audio/webm", "audio/ogg", "audio/aac", "audio/mp4", "audio/x-m4a",
		"audio/flac", "audio/x-flac",
	}
	imageUploadTypes = []string{"image/jpeg", "image/jpg", "image/png", "image/gif", "image/webp"}

	audioUploadExtensions = []string{".mp3", ".wav", ".webm", ".ogg", ".aac", ".m4a", ".mp4", ".flac"}
	imageUploadExtensions = []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
)

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// ValidateUpload checks the declared name, type and size of a file before a
// presigned upload URL is issued for it.
func ValidateUpload(fileName, contentType string, fileSize, maxSize int64) ValidationResult {
	var errors []ValidationError

	var extensions []string
	mediaType, _, err := mime.ParseMediaType(contentType)
	switch {
	case err == nil && contains(audioUploadTypes, mediaType):
		extensions = audioUploadExtensions
	case err == nil && contains(imageUploadTypes, mediaType):
		extensions = imageUploadExtensions
	default:
		errors = append(errors, ValidationError{Field: "contentType", Message: "contentType is not an allowed audio or image type"})
	}

	if err := validateFileNameHelper("fileName", fileName); err != nil {
		errors = append(errors, *err)
	}

	// Names such as "Dr. Smith intro" have no real extension
	ext := strings.ToLower(filepath.Ext(fileName))
	if extensions != nil && ext != "" && !strings.Contains(ext, " ") && !contains(extensions, ext) {
		errors = append(errors, ValidationError{Field: "fileName", Message: "file extension does not match the content type"})
	}

	if fileSize < 1 || fileSize > maxSize {
		errors = append(errors, ValidationError{Field: "fileSize", Message: fmt.Sprintf("fileSize must be between 1 and %d bytes", maxSize)})
	}

	return ValidationResult{
		IsValid: len(errors) == 0,
		Errors:  errors,
	}
}
