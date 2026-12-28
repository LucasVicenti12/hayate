package hayate

import "io"

type Legend struct {
	Attributes
	Events
	HTMXAttr

	Children []HtmlElement
}

func (l *Legend) Render(w io.Writer) error {
	return RenderElement(w, "legend", []AttributeBuilder{
		&l.Attributes,
		&l.Events,
		&l.HTMXAttr,
	}, l.Children, false)
}

func (l *Legend) Build() (string, error) {
	return BuildHTML(l)
}
