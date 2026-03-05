package render

// Renderer renders file content as a displayable string.
type Renderer interface {
	Render(content []byte, width int) string
	Name() string
}
