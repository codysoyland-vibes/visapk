package render

import (
	"encoding/pem"
	"net/http"
	"strings"
)

// DetectRenderer returns the appropriate renderer for the given filename and content.
func DetectRenderer(filename string, content []byte) Renderer {
	// 1. Filename-based detection.
	switch {
	case filename == ".PKGINFO":
		return &PKGINFORenderer{}
	case strings.HasSuffix(filename, ".pem") || strings.HasSuffix(filename, ".crt"):
		return &X509Renderer{}
	case strings.HasSuffix(filename, ".pub") || strings.HasSuffix(filename, ".rsa"):
		return &X509Renderer{}
	case strings.HasSuffix(filename, ".json"):
		return &JSONRenderer{}
	}

	// 2. Content-based detection.
	// Check for PEM data.
	if block, _ := pem.Decode(content); block != nil {
		return &X509Renderer{}
	}

	// Use Go's built-in content type detection.
	ct := http.DetectContentType(content)
	switch {
	case strings.HasPrefix(ct, "text/"):
		return &TextRenderer{}
	case ct == "application/json":
		return &JSONRenderer{}
	}

	// 3. Fallback: hexdump for binary, text for printable.
	if isPrintable(content) {
		return &TextRenderer{}
	}
	return &HexdumpRenderer{}
}

// RenderForMode renders content using the specified mode.
func RenderForMode(hexdump, rawText bool, filename string, raw []byte, width int) string {
	switch {
	case hexdump:
		return (&HexdumpRenderer{}).Render(raw, width)
	case rawText:
		return (&TextRenderer{}).Render(raw, width)
	default:
		return DetectRenderer(filename, raw).Render(raw, width)
	}
}

func isPrintable(b []byte) bool {
	// Check first 512 bytes.
	check := b
	if len(check) > 512 {
		check = check[:512]
	}
	for _, c := range check {
		if c == 0 {
			return false
		}
	}
	return true
}
