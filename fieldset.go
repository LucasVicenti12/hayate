package hayate

import (
	"fmt"
	"html"
	"io"
	"strings"
)

type FieldsetAttr struct {
	Disabled bool
	Name     string
}

func (a *FieldsetAttr) Build() string {
	var b strings.Builder

	if a.Disabled {
		b.WriteString(" disabled")
	}

	if a.Name != "" {
		_, _ = fmt.Fprintf(&b, ` name="%s"`, html.EscapeString(a.Name))
	}

	return b.String()
}

type Fieldset struct {
	Attributes
	Events
	HTMXAttr

	FieldsetAttr
	Children []HtmlElement
}

func (f *Fieldset) Render(w io.Writer) error {
	return RenderElement(w, "fieldset", []AttributeBuilder{
		&f.Attributes,
		&f.Events,
		&f.HTMXAttr,
		&f.FieldsetAttr,
	}, f.Children, false)
}

func (f *Fieldset) Build() (string, error) {
	return BuildHTML(f)
}
