package hayate

import (
	"io"
)

type Table struct {
	Attributes
	Events

	Children []HtmlElement
}

func (t *Table) Render(w io.Writer) error {
	return RenderElement(w, "table", []AttributeBuilder{
		&t.Attributes,
		&t.Events,
	}, t.Children, false)
}

func (t *Table) Build() (string, error) {
	return BuildHTML(t)
}
