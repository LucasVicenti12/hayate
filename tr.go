package hayate

import "io"

type Tr struct {
	Attributes
	Events

	Children []HtmlElement
}

func (t *Tr) Render(w io.Writer) error {
	return RenderElement(w, "tr", []AttributeBuilder{
		&t.Attributes,
		&t.Events,
	}, t.Children, false)
}

func (t *Tr) Build() (string, error) {
	return BuildHTML(t)
}
