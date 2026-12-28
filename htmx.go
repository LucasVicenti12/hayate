package hayate

import (
	"fmt"
	"html"
	"strings"
)

type HTMXAttr struct {
	Get       string
	Post      string
	Put       string
	Patch     string
	Delete    string
	Trigger   string
	Target    string
	Swap      string
	Include   string
	Params    string
	Vals      string
	Headers   string
	Indicator string
	Disabled  string
	Confirm   string
	PushURL   string
	Ext       string
}

func (h *HTMXAttr) Build() string {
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

	write("hx-get", h.Get)
	write("hx-post", h.Post)
	write("hx-put", h.Put)
	write("hx-patch", h.Patch)
	write("hx-delete", h.Delete)

	write("hx-trigger", h.Trigger)
	write("hx-target", h.Target)
	write("hx-swap", h.Swap)

	write("hx-include", h.Include)
	write("hx-params", h.Params)
	write("hx-vals", h.Vals)
	write("hx-headers", h.Headers)

	write("hx-indicator", h.Indicator)
	write("hx-disabled-elt", h.Disabled)

	write("hx-confirm", h.Confirm)

	write("hx-push-url", h.PushURL)
	write("hx-ext", h.Ext)

	return b.String()
}
