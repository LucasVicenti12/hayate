package hayate

import (
	"fmt"
	"html"
	"io"
	"strings"
)

type ThAttr struct {
	Scope   string
	ColSpan int
	RowSpan int
	Abbr    string
}

func (a *ThAttr) Build() string {
	var b strings.Builder

	if a.Scope != "" {
		_, _ = fmt.Fprintf(&b, ` scope="%s"`, html.EscapeString(a.Scope))
	}

	if a.ColSpan > 0 {
		_, _ = fmt.Fprintf(&b, ` colspan="%d"`, a.ColSpan)
	}

	if a.RowSpan > 0 {
		_, _ = fmt.Fprintf(&b, ` rowspan="%d"`, a.RowSpan)
	}

	if a.Abbr != "" {
		_, _ = fmt.Fprintf(&b, ` abbr="%s"`, html.EscapeString(a.Abbr))
	}

	return b.String()
}

type Th struct {
	Attributes
	Events

	ThAttr
	Children []HtmlElement
}

func (t *Th) Render(w io.Writer) error {
	return RenderElement(w, "th", []AttributeBuilder{
		&t.Attributes,
		&t.Events,
		&t.ThAttr,
	}, t.Children, false)
}

func (t *Th) Build() (string, error) {
	return BuildHTML(t)
}
