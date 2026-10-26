package renderer

import (
	"fmt"
	"io/fs"
	"strings"
	texttmpl "text/template"

	"github.com/akhmy/notification-service/internal/adapter/codec"
	"github.com/akhmy/notification-service/internal/usecase"
)

type Registry struct {
	tmplFS    fs.FS
	renderers map[string]usecase.Renderer
	codec     *codec.Codec
}

func NewRegistry(tmplFS fs.FS, codec *codec.Codec) *Registry {
	renderers := make(map[string]usecase.Renderer)
	return &Registry{
		tmplFS:    tmplFS,
		renderers: renderers,
		codec:     codec,
	}
}

func (r *Registry) Get(tmplFile string) (usecase.Renderer, error) {
	renderer, ok := r.renderers[tmplFile]
	if !ok {
		renderer, err := r.createRenderer(tmplFile)
		if err != nil {
			return nil, fmt.Errorf("create renderer: %w", err)
		}
		r.renderers[tmplFile] = renderer

		return renderer, nil
	}

	return renderer, nil
}

type InvalidTemplateFileNameError struct {
	Value string
}

func (e *InvalidTemplateFileNameError) Error() string {
	return "invalid template file name: " + e.Value
}

func (r *Registry) createRenderer(tmplFile string) (usecase.Renderer, error) {
	if strings.HasSuffix(tmplFile, ".gotmpl") {
		tmpl, err := texttmpl.New(tmplFile).Option("missingkey=error").ParseFS(r.tmplFS, tmplFile)
		if err != nil {
			return nil, fmt.Errorf("create template: %w", err)
		}

		return newTextRenderer(tmpl), nil
	}

	return nil, &InvalidTemplateFileNameError{Value: tmplFile}
}
