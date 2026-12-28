package hayate

import (
	"fmt"
	"html"
	"io"
	"strings"
)

type TextareaAttr struct {
	Name        string
	Placeholder string
	Rows        int
	Cols        int
	MaxLength   int
	MinLength   int

	Required  bool
	Disabled  bool
	ReadOnly  bool
	AutoFocus bool
	Wrap      string
}

func (a *TextareaAttr) Build() string {
	var b strings.Builder

	write := func(name, value string) {
		if value != "" {
			_, _ = fmt.Fprintf(&b, ` %s="%s"`, name, html.EscapeString(value))
		}
	}

	write("name", a.Name)
	write("placeholder", a.Placeholder)
	write("wrap", a.Wrap)

	if a.Rows > 0 {
		_, _ = fmt.Fprintf(&b, ` rows="%d"`, a.Rows)
	}

	if a.Cols > 0 {
		_, _ = fmt.Fprintf(&b, ` cols="%d"`, a.Cols)
	}

	if a.MaxLength > 0 {
		_, _ = fmt.Fprintf(&b, ` maxlength="%d"`, a.MaxLength)
	}

	if a.MinLength > 0 {
		_, _ = fmt.Fprintf(&b, ` minlength="%d"`, a.MinLength)
	}

	if a.Required {
		b.WriteString(" required")
	}

	if a.Disabled {
		b.WriteString(" disabled")
	}

	if a.ReadOnly {
		b.WriteString(" readonly")
	}

	if a.AutoFocus {
		b.WriteString(" autofocus")
	}

	return b.String()
}

type Textarea struct {
	Attributes
	Events
	HTMXAttr

	TextareaAttr
	Children []HtmlElement
}

func (t *Textarea) Render(w io.Writer) error {
	return RenderElement(w, "textarea", []AttributeBuilder{
		&t.Attributes,
		&t.Events,
		&t.HTMXAttr,
		&t.TextareaAttr,
	}, t.Children, false)
}

func (t *Textarea) Build() (string, error) {
	return BuildHTML(t)
}
