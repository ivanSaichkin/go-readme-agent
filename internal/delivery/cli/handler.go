package cli

import (
	"flag"
	"fmt"

	"github.com/ivanSaichkin/go-readme-agent/internal/domain"
	"github.com/ivanSaichkin/go-readme-agent/internal/usecase"
	"github.com/ivanSaichkin/go-readme-agent/pkg/logger"
)

type Handler struct {
	useCase usecase.ReadmeUseCase
	logger  logger.Logger
}

func NewHandler(useCase usecase.ReadmeUseCase, logger logger.Logger) *Handler {
	return &Handler{
		useCase: useCase,
		logger:  logger,
	}
}

func (h *Handler) Handle() error {
	var (
		projectPath = flag.String("path", ".", "Project directory path")
		outputFile  = flag.String("output", "README.md", "Output filename")
		model       = flag.String("model", "llama3.2", "LLM model name (use 'template' for template-only)")
		ollamaURL   = flag.String("ollama-url", "http://localhost:11434", "Ollama server URL")
	)

	flag.Parse()

	config := domain.ReadmeConfig{
		Model:    *model,
		Language: "en",
	}

	h.logger.Info("starting README agent",
		"path", *projectPath,
		"output", *outputFile,
		"model", *model,
		"ollamaURL", *ollamaURL,
	)

	if err := h.useCase.Execute(*projectPath, config); err != nil {
		return fmt.Errorf("failed to generate README: %w", err)
	}

	fmt.Printf("✅ README successfully generated at %s/README.md\n", *projectPath)
	return nil
}
