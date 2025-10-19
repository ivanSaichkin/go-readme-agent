package usecase

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ivanSaichkin/go-readme-agent/internal/domain"
	"github.com/ivanSaichkin/go-readme-agent/pkg/logger"
)

type ReadmeUseCase interface {
	Execute(path string, config domain.ReadmeConfig) error
}

type readmeUseCase struct {
	scanner  domain.ProjectScanner
	llm      domain.LLMProvider
	template domain.TemplateEngine
	logger   logger.Logger
	repo     domain.ReadmeRepository
}

func NewReadmeUseCase(
	scanner domain.ProjectScanner,
	llm domain.LLMProvider,
	template domain.TemplateEngine,
	logger logger.Logger,
) ReadmeUseCase {
	return &readmeUseCase{
		scanner:  scanner,
		llm:      llm,
		template: template,
		logger:   logger,
		repo:     &fileReadmeRepository{},
	}
}

func (uc *readmeUseCase) Execute(path string, config domain.ReadmeConfig) error {
	uc.logger.Info("starting README generation workflow",
		"path", path,
		"model", config.Model,
	)

	analysis, err := uc.scanner.Scan(path)
	if err != nil {
		uc.logger.Error("project analysis failed", "error", err)
		return err
	}

	uc.logger.Info("project analysis completed",
		"files", analysis.Stats.TotalFiles,
		"languages", len(analysis.Languages),
	)

	content, err := uc.generateContent(analysis, config)
	if err != nil {
		uc.logger.Error("content generation failed", "error", err)
		return err
	}

	outputPath := filepath.Join(path, "README.md")
	if err := uc.repo.Save(content, outputPath); err != nil {
		uc.logger.Error("failed to save README", "error", err)
		return err
	}

	uc.logger.Info("README successfully generated", "output", outputPath)
	return nil
}

func (uc *readmeUseCase) generateContent(analysis *domain.ProjectAnalysis, config domain.ReadmeConfig) (string, error) {
	if uc.shouldUseLLM(config) {
		content, err := uc.generateWithLLM(analysis)
		if err == nil {
			return content, nil
		}
		uc.logger.Warn("LLM generation failed, using template", "error", err)
	}

	return uc.template.Render(analysis)
}

func (uc *readmeUseCase) shouldUseLLM(config domain.ReadmeConfig) bool {
	if uc.llm == nil || config.Model == "template" {
		return false
	}

	return uc.llm.IsAvailable(context.Background())
}

func (uc *readmeUseCase) generateWithLLM(analysis *domain.ProjectAnalysis) (string, error) {
	uc.logger.Info("generating README with LLM")

	prompt := uc.buildPrompt(analysis)
	content, err := uc.llm.Generate(context.Background(), prompt)
	if err != nil {
		return "", err
	}

	return uc.sanitizeContent(content), nil
}

func (uc *readmeUseCase) buildPrompt(analysis *domain.ProjectAnalysis) string {
	var prompt strings.Builder

	prompt.WriteString(uc.getSystemPrompt())
	prompt.WriteString("\n\n## Project Analysis:\n\n")
	prompt.WriteString(uc.formatProjectContext(analysis))
	prompt.WriteString("\n\nGenerate a comprehensive README.md:")

	return prompt.String()
}

func (uc *readmeUseCase) getSystemPrompt() string {
	return `You are an expert technical writer. Create a professional README.md file in English.

Requirements:
- Use proper Markdown formatting
- Include: Project Description, Features, Installation, Usage, Configuration
- Be specific and accurate based on the code analysis
- Include relevant code examples
- Do not invent unsupported features
- Keep it concise but comprehensive
- Start directly with the title (no introduction text)`
}

func (uc *readmeUseCase) formatProjectContext(analysis *domain.ProjectAnalysis) string {
	var context strings.Builder

	context.WriteString("Project: " + analysis.Name + "\n")
	context.WriteString("Total Files: " + strconv.Itoa(analysis.Stats.TotalFiles) + "\n")
	context.WriteString("Total Lines: " + strconv.Itoa(analysis.Stats.TotalLines) + "\n\n")

	context.WriteString("Languages:\n")
	for lang, count := range analysis.Languages {
		context.WriteString("- " + lang + ": " + strconv.Itoa(count) + " files\n")
	}

	context.WriteString("\nKey Files:\n")
	for i, file := range analysis.Files {
		if i >= 8 {
			break
		}
		context.WriteString("### " + file.Path + "\n")
		context.WriteString("Language: " + file.Language + "\n")
		context.WriteString("```" + strings.ToLower(file.Language) + "\n")
		context.WriteString(file.Content + "\n```\n\n")
	}

	return context.String()
}

func (uc *readmeUseCase) sanitizeContent(content string) string {
	content = strings.TrimSpace(content)

	return content
}

type fileReadmeRepository struct{}

func (r *fileReadmeRepository) Save(content string, path string) error {
	return os.WriteFile(path, []byte(content), 0644)
}
