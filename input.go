package hayate

import (
	"fmt"
	"html"
	"io"
	"strings"
)

type InputAttr struct {
	Type         string
	Name         string
	Value        string
	Placeholder  string
	Autocomplete string

	Min  string
	Max  string
	Step string

	Required  bool
	Disabled  bool
	ReadOnly  bool
	Checked   bool
	Multiple  bool
	AutoFocus bool
}

func (a *InputAttr) Build() string {
	var b strings.Builder

	write := func(name, value string) {
		if value == "" {
			return
		}

		_, _ = fmt.Fprintf(&b, ` %s="%s"`, name, html.EscapeString(value))
	}

	writeBool := func(name string, value bool) {
		if value {
			_, _ = fmt.Fprintf(&b, ` %s`, name)
		}
	}

	write("type", a.Type)
	write("name", a.Name)
	write("value", a.Value)
	write("placeholder", a.Placeholder)
	write("autocomplete", a.Autocomplete)

	write("min", a.Min)
	write("max", a.Max)
	write("step", a.Step)

	writeBool("required", a.Required)
	writeBool("disabled", a.Disabled)
	writeBool("readonly", a.ReadOnly)
	writeBool("checked", a.Checked)
	writeBool("multiple", a.Multiple)
	writeBool("autofocus", a.AutoFocus)

	return b.String()
}

type Input struct {
	Attributes
	Events

	InputAttr
	Children []HtmlElement
}

func (i *Input) Render(w io.Writer) error {
	return RenderElement(w, "input", []AttributeBuilder{
		&i.Attributes,
		&i.Events,
		&i.InputAttr,
	}, nil, true)
}

func (i *Input) Build() (string, error) {
	return BuildHTML(i)
}
