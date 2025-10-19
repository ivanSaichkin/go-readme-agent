package domain

import "context"

type ProjectScanner interface {
	Scan(path string) (*ProjectAnalysis, error)
}

type LLMProvider interface {
	Generate(ctx context.Context, prompt string) (string, error)
	IsAvailable(ctx context.Context) bool
}

type TemplateEngine interface {
	Render(analysis *ProjectAnalysis) (string, error)
}

type ReadmeRepository interface {
	Save(content string, path string) error
}
