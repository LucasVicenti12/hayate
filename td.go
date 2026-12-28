package hayate

import (
	"fmt"
	"html"
	"io"
	"strings"
)

type TdAttr struct {
	ColSpan int
	RowSpan int
	Headers string
}

func (a *TdAttr) Build() string {
	var b strings.Builder

	if a.ColSpan > 0 {
		_, _ = fmt.Fprintf(&b, ` colspan="%d"`, a.ColSpan)
	}

	if a.RowSpan > 0 {
		_, _ = fmt.Fprintf(&b, ` rowspan="%d"`, a.RowSpan)
	}

	if a.Headers != "" {
		_, _ = fmt.Fprintf(&b, ` headers="%s"`, html.EscapeString(a.Headers))
	}

	return b.String()
}

type Td struct {
	Attributes
	Events

	TdAttr
	Children []HtmlElement
}

func (t *Td) Render(w io.Writer) error {
	return RenderElement(w, "td", []AttributeBuilder{
		&t.Attributes,
		&t.Events,
		&t.TdAttr,
	}, t.Children, false)
}

func (t *Td) Build() (string, error) {
	return BuildHTML(t)
}
