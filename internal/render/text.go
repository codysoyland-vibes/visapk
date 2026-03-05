package render

// TextRenderer renders content as plain text.
type TextRenderer struct{}

func (r *TextRenderer) Render(content []byte, width int) string {
	return string(content)
}

func (r *TextRenderer) Name() string {
	return "text"
}
