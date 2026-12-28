package hayate

import (
	"fmt"
	"html"
	"io"
	"strings"
)

type ButtonAttr struct {
	Type       string
	Name       string
	Value      string
	Form       string
	FormAction string
	FormMethod string

	Disabled  bool
	AutoFocus bool
}

func (a *ButtonAttr) Build() string {
	var b strings.Builder

	write := func(name, value string) {
		if value == "" {
			return
		}

		_, _ = fmt.Fprintf(&b, ` %s="%s"`, name, html.EscapeString(value))
	}

	writeBool := func(name string, value bool) {
		if value {
			_, _ = fmt.Fprintf(&b, ` %s`, name)
		}
	}

	write("type", a.Type)
	write("name", a.Name)
	write("value", a.Value)
	write("form", a.Form)
	write("formaction", a.FormAction)
	write("formmethod", a.FormMethod)

	writeBool("disabled", a.Disabled)
	writeBool("autofocus", a.AutoFocus)

	return b.String()
}

type Button struct {
	Attributes
	Events

	ButtonAttr
	Children []HtmlElement
}

func (b *Button) Render(w io.Writer) error {
	return RenderElement(w, "button", []AttributeBuilder{
		&b.Attributes,
		&b.Events,
		&b.ButtonAttr,
	}, b.Children, false)
}

func (b *Button) Build() (string, error) {
	return BuildHTML(b)
}
