package main

import (
	"os"

	"github.com/ivanSaichkin/go-readme-agent/internal/delivery/cli"
	"github.com/ivanSaichkin/go-readme-agent/internal/infrastructure/filesystem"
	"github.com/ivanSaichkin/go-readme-agent/internal/infrastructure/llm"
	"github.com/ivanSaichkin/go-readme-agent/internal/infrastructure/template"
	"github.com/ivanSaichkin/go-readme-agent/internal/usecase"
	"github.com/ivanSaichkin/go-readme-agent/pkg/logger"
)

func main() {
	appLogger := logger.New()

	// Initialize infrastructure
	scanner := filesystem.NewScanner(appLogger)
	ollama := llm.NewOllamaClient("llama3.2", "http://localhost:11434")
	templateEngine := template.NewTemplateEngine()

	// Initialize use case
	readmeUseCase := usecase.NewReadmeUseCase(scanner, ollama, templateEngine, appLogger)

	// Initialize delivery
	handler := cli.NewHandler(readmeUseCase, appLogger)

	if err := handler.Handle(); err != nil {
		appLogger.Error("application failed", "error", err)
		os.Exit(1)
	}
}
