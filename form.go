package hayate

import (
	"fmt"
	"html"
	"io"
	"strings"
)

type FormAttr struct {
	Action       string
	Method       string
	Enctype      string
	Target       string
	AutoComplete string

	NoValidate bool
}

func (a *FormAttr) Build() string {
	var b strings.Builder

	write := func(name, value string) {
		if value != "" {
			_, _ = fmt.Fprintf(&b, ` %s="%s"`, name, html.EscapeString(value))
		}
	}

	write("action", a.Action)
	write("method", a.Method)
	write("enctype", a.Enctype)
	write("target", a.Target)
	write("autocomplete", a.AutoComplete)

	if a.NoValidate {
		b.WriteString(" novalidate")
	}

	return b.String()
}

type Form struct {
	Attributes
	Events
	HTMXAttr

	FormAttr
	Children []HtmlElement
}

func (f *Form) Render(w io.Writer) error {
	return RenderElement(w, "form", []AttributeBuilder{
		&f.Attributes,
		&f.Events,
		&f.HTMXAttr,
		&f.FormAttr,
	}, f.Children, false)
}

func (f *Form) Build() (string, error) {
	return BuildHTML(f)
}
