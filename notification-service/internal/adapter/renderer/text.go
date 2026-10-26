package renderer

import (
	"bytes"
	"fmt"
	"text/template"
)

type TextRenderer struct {
	tmpl *template.Template
}

func newTextRenderer(tmpl *template.Template) *TextRenderer {
	return &TextRenderer{
		tmpl: tmpl,
	}
}

func (r *TextRenderer) Render(data map[string]any) ([]byte, error) {
	buf := bytes.NewBuffer(make([]byte, 0))

	err := r.tmpl.Execute(buf, data)
	if err != nil {
		return nil, fmt.Errorf("execute template: %w", err)
	}

	return buf.Bytes(), nil
}
