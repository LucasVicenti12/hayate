package hayate

import (
	"fmt"
	"html"
	"io"
	"strings"
)

type OptionAttr struct {
	Value    string
	Label    string
	Selected bool
	Disabled bool
}

func (a *OptionAttr) Build() string {
	var b strings.Builder

	if a.Value != "" {
		_, _ = fmt.Fprintf(&b, ` value="%s"`, html.EscapeString(a.Value))
	}

	if a.Label != "" {
		_, _ = fmt.Fprintf(&b, ` label="%s"`, html.EscapeString(a.Label))
	}

	if a.Selected {
		b.WriteString(" selected")
	}

	if a.Disabled {
		b.WriteString(" disabled")
	}

	return b.String()
}

type Option struct {
	Attributes

	OptionAttr
	Children []HtmlElement
}

func (o *Option) Render(w io.Writer) error {
	return RenderElement(w, "option", []AttributeBuilder{
		&o.Attributes,
		&o.OptionAttr,
	}, o.Children, false)
}

func (o *Option) Build() (string, error) {
	return BuildHTML(o)
}
