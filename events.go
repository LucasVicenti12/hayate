package hayate

import (
	"fmt"
	"html"
	"strings"
)

type Events struct {
	OnClick       string
	OnDoubleClick string
	OnMouseEnter  string
	OnMouseLeave  string
	OnKeyDown     string
	OnKeyUp       string
	OnChange      string
	OnInput       string
	OnSubmit      string
	OnFocus       string
	OnBlur        string
	OnLoad        string
	OnError       string
	OnScroll      string
	OnResize      string
}

func (e *Events) Build() string {
	var b strings.Builder

	write := func(name, value string) {
		if value == "" {
			return
		}

		_, _ = fmt.Fprintf(
			&b,
			` %s="%s"`,
			name,
			html.EscapeString(value),
		)
	}

	write("onclick", e.OnClick)
	write("ondblclick", e.OnDoubleClick)
	write("onmouseenter", e.OnMouseEnter)
	write("onmouseleave", e.OnMouseLeave)

	write("onkeydown", e.OnKeyDown)
	write("onkeyup", e.OnKeyUp)

	write("onchange", e.OnChange)
	write("oninput", e.OnInput)
	write("onsubmit", e.OnSubmit)

	write("onfocus", e.OnFocus)
	write("onblur", e.OnBlur)

	write("onload", e.OnLoad)
	write("onerror", e.OnError)
	write("onscroll", e.OnScroll)
	write("onresize", e.OnResize)

	return b.String()
}
