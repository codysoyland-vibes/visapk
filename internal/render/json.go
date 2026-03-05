package render

import (
	"bytes"
	"encoding/json"
)

// JSONRenderer renders JSON with indentation.
type JSONRenderer struct{}

func (r *JSONRenderer) Render(content []byte, width int) string {
	var out bytes.Buffer
	if err := json.Indent(&out, content, "", "  "); err != nil {
		// If it's not valid JSON, return as text.
		return string(content)
	}
	return out.String()
}

func (r *JSONRenderer) Name() string {
	return "json"
}
