package hayate

import (
	"fmt"
	"html"
	"io"
)

type text struct {
	Content string
}

func Text(content string) HtmlElement {
	return &text{
		Content: content,
	}
}

func (t *text) Render(w io.Writer) error {
	if _, err := io.WriteString(w, html.EscapeString(t.Content)); err != nil {
		return fmt.Errorf("rendering text content: %w", err)
	}
	return nil
}

func (t *text) Build() (string, error) {
	return BuildHTML(t)
}
