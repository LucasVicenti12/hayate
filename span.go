package hayate

import "io"

type Span struct {
	Attributes
	Events
	HTMXAttr

	Children []HtmlElement
}

func (s *Span) Render(w io.Writer) error {
	return RenderElement(w, "span", []AttributeBuilder{
		&s.Attributes,
		&s.Events,
		&s.HTMXAttr,
	}, s.Children, false)
}

func (s *Span) Build() (string, error) {
	return BuildHTML(s)
}
