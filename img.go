package hayate

import (
	"fmt"
	"html"
	"io"
	"strings"
)

type ImgAttr struct {
	Src            string
	Alt            string
	Width          int
	Height         int
	Loading        string
	Decoding       string
	SrcSet         string
	Sizes          string
	CrossOrigin    string
	ReferrerPolicy string

	IsMap bool
}

func (a *ImgAttr) Build() string {
	var b strings.Builder

	write := func(name, value string) {
		if value != "" {
			_, _ = fmt.Fprintf(&b, ` %s="%s"`, name, html.EscapeString(value))
		}
	}

	write("src", a.Src)
	write("alt", a.Alt)
	write("loading", a.Loading)
	write("decoding", a.Decoding)
	write("srcset", a.SrcSet)
	write("sizes", a.Sizes)
	write("crossorigin", a.CrossOrigin)
	write("referrerpolicy", a.ReferrerPolicy)

	if a.Width > 0 {
		_, _ = fmt.Fprintf(&b, ` width="%d"`, a.Width)
	}

	if a.Height > 0 {
		_, _ = fmt.Fprintf(&b, ` height="%d"`, a.Height)
	}

	if a.IsMap {
		b.WriteString(" ismap")
	}

	return b.String()
}

type Img struct {
	Attributes
	Events
	HTMXAttr

	ImgAttr
}

func (i *Img) Render(w io.Writer) error {
	return RenderElement(w, "img", []AttributeBuilder{
		&i.Attributes,
		&i.Events,
		&i.HTMXAttr,
		&i.ImgAttr,
	}, nil, true)
}

func (i *Img) Build() (string, error) {
	return BuildHTML(i)
}
