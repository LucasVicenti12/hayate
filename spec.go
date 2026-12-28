package hayate

import (
	"fmt"
	"io"
	"strings"
)

type HtmlElement interface {
	Render(w io.Writer) error
}

type AttributeBuilder interface {
	Build() string
}

func RenderElement(
	w io.Writer,
	tag string,
	attrs []AttributeBuilder,
	children []HtmlElement,
	void bool,
) error {
	if _, err := io.WriteString(w, "<"+tag); err != nil {
		return fmt.Errorf("render %s opening tag: %w", tag, err)
	}

	for _, attr := range attrs {
		if attr == nil {
			continue
		}

		if _, err := io.WriteString(w, attr.Build()); err != nil {
			return fmt.Errorf("render %s attributes: %w", tag, err)
		}
	}

	if void {
		_, err := io.WriteString(w, ">\n")
		return err
	}

	if _, err := io.WriteString(w, ">\n"); err != nil {
		return fmt.Errorf("render %s opening tag: %w", tag, err)
	}

	for _, child := range children {
		if child == nil {
			continue
		}

		if err := child.Render(w); err != nil {
			return fmt.Errorf("render %s child: %w", tag, err)
		}
	}

	if _, err := io.WriteString(w, "</"+tag+">\n"); err != nil {
		return fmt.Errorf("render %s closing tag: %w", tag, err)
	}

	return nil
}

func BuildHTML(el HtmlElement) (string, error) {
	var b strings.Builder

	if err := el.Render(&b); err != nil {
		return "", err
	}

	return b.String(), nil
}
