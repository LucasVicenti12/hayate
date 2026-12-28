package hayate

import (
	"fmt"
	"html"
	"strings"
)

type Attributes struct {
	ID              string
	Class           []string
	Style           string
	Title           string
	Hidden          bool
	Lang            string
	Dir             string
	TabIndex        *int
	AccessKey       string
	ContentEditable *bool
	Draggable       *bool
	SpellCheck      *bool
	Translate       *bool
	Inert           bool
	Data            map[string]string
	Aria            map[string]string
}

func (h *Attributes) Build() string {
	var builder strings.Builder

	writeAttr := func(name, value string) {
		if value == "" {
			return
		}

		_, _ = fmt.Fprintf(
			&builder,
			` %s="%s"`,
			name,
			html.EscapeString(value),
		)
	}

	writeBoolAttr := func(name string, value bool) {
		if value {
			_, _ = fmt.Fprintf(&builder, ` %s`, name)
		}
	}

	writeOptionalBoolAttr := func(name string, value *bool) {
		if value != nil {
			val := "false"
			if *value {
				val = "true"
			}
			writeAttr(name, val)
		}
	}

	writeAttr("id", h.ID)
	writeAttr("class", strings.Join(h.Class, " "))
	writeAttr("style", h.Style)
	writeAttr("title", h.Title)
	writeAttr("lang", h.Lang)
	writeAttr("dir", h.Dir)
	writeAttr("accesskey", h.AccessKey)

	if h.TabIndex != nil {
		writeAttr("tabindex", fmt.Sprint(*h.TabIndex))
	}

	writeBoolAttr("hidden", h.Hidden)
	writeBoolAttr("inert", h.Inert)

	writeOptionalBoolAttr("contenteditable", h.ContentEditable)
	writeOptionalBoolAttr("draggable", h.Draggable)
	writeOptionalBoolAttr("spellcheck", h.SpellCheck)

	if h.Translate != nil {
		val := "no"
		if *h.Translate {
			val = "yes"
		}
		writeAttr("translate", val)
	}

	for key, value := range h.Data {
		writeAttr("data-"+key, value)
	}

	for key, value := range h.Aria {
		writeAttr("aria-"+key, value)
	}

	return builder.String()
}
