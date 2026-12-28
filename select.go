package hayate

import (
	"fmt"
	"html"
	"io"
	"strings"
)

type SelectAttr struct {
	Name      string
	Size      int
	Required  bool
	Disabled  bool
	Multiple  bool
	AutoFocus bool
}

func (a *SelectAttr) Build() string {
	var b strings.Builder

	if a.Name != "" {
		_, _ = fmt.Fprintf(&b, ` name="%s"`, html.EscapeString(a.Name))
	}

	if a.Size > 0 {
		_, _ = fmt.Fprintf(&b, ` size="%d"`, a.Size)
	}

	if a.Required {
		b.WriteString(" required")
	}

	if a.Disabled {
		b.WriteString(" disabled")
	}

	if a.Multiple {
		b.WriteString(" multiple")
	}

	if a.AutoFocus {
		b.WriteString(" autofocus")
	}

	return b.String()
}

type Select struct {
	Attributes
	Events
	HTMXAttr

	SelectAttr
	Children []HtmlElement
}

func (s *Select) Render(w io.Writer) error {
	return RenderElement(w, "select", []AttributeBuilder{
		&s.Attributes,
		&s.Events,
		&s.HTMXAttr,
		&s.SelectAttr,
	}, s.Children, false)
}

func (s *Select) Build() (string, error) {
	return BuildHTML(s)
}
