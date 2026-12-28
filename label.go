package hayate

import (
	"fmt"
	"html"
	"io"
)

type LabelAttr struct {
	For string
}

func (a *LabelAttr) Build() string {
	if a.For == "" {
		return ""
	}

	return fmt.Sprintf(` for="%s"`, html.EscapeString(a.For))
}

type Label struct {
	Attributes
	Events
	HTMXAttr

	LabelAttr
	Children []HtmlElement
}

func (l *Label) Render(w io.Writer) error {
	return RenderElement(w, "label", []AttributeBuilder{
		&l.Attributes,
		&l.Events,
		&l.HTMXAttr,
		&l.LabelAttr,
	}, l.Children, false)
}

func (l *Label) Build() (string, error) {
	return BuildHTML(l)
}
