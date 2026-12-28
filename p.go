package hayate

import "io"

type P struct {
	Attributes
	Events
	HTMXAttr

	Children []HtmlElement
}

func (p *P) Render(w io.Writer) error {
	return RenderElement(w, "p", []AttributeBuilder{
		&p.Attributes,
		&p.Events,
		&p.HTMXAttr,
	}, p.Children, false)
}

func (p *P) Build() (string, error) {
	return BuildHTML(p)
}
