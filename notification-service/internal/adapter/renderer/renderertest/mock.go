package renderertest

import "github.com/akhmy/notification-service/internal/usecase"

type MockRendererRegistry struct {
	GetFunc func(templateFile string) (usecase.Renderer, error)
}

func (m MockRendererRegistry) Get(templateFile string) (usecase.Renderer, error) {
	return m.GetFunc(templateFile)
}

type MockRenderer struct {
	RenderFunc func(data map[string]any) ([]byte, error)
}

func (m MockRenderer) Render(data map[string]any) ([]byte, error) {
	return m.RenderFunc(data)
}
