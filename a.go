package hayate

import (
	"fmt"
	"html"
	"io"
	"strings"
)

type AAttr struct {
	Href     string
	Target   string
	Rel      string
	Download string
	Hreflang string
	Type     string
}

func (a *AAttr) Build() string {
	var b strings.Builder

	write := func(name, value string) {
		if value == "" {
			return
		}

		_, _ = fmt.Fprintf(&b, ` %s="%s"`, name, html.EscapeString(value))
	}

	write("href", a.Href)
	write("target", a.Target)
	write("rel", a.Rel)
	write("download", a.Download)
	write("hreflang", a.Hreflang)
	write("type", a.Type)

	return b.String()
}

type A struct {
	Attributes
	Events

	AAttr
	Children []HtmlElement
}

func (a *A) Render(w io.Writer) error {
	return RenderElement(w, "a", []AttributeBuilder{
		&a.Attributes,
		&a.Events,
		&a.AAttr,
	}, a.Children, false)
}

func (a *A) Build() (string, error) {
	return BuildHTML(a)
}
