package hayate

import (
	"io"
)

type Div struct {
	Attributes
	Events
	Children []HtmlElement
}

func (d *Div) Build() (string, error) {
	return BuildHTML(d)
}

func (d *Div) Render(w io.Writer) error {
	return RenderElement(w, "button", []AttributeBuilder{
		&d.Attributes,
		&d.Events,
	}, d.Children, false)
}
