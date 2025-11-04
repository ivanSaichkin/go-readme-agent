package cli

import (
	"flag"
	"fmt"
	"os"

	"github.com/ivanSaichkin/go-readme-agent/internal/service"
)

type CLIHandler struct {
	readmeService *service.READMEService
}

func NewCLIHandler(ollamaURL, model string) *CLIHandler {
	return &CLIHandler{
		readmeService: service.NewREADMEService(ollamaURL, model),
	}
}

func (h *CLIHandler) Handle() {
	var (
		path      = flag.String("path", ".", "Project path to analyze")
		output    = flag.String("output", "README.md", "Output filename")
		model     = flag.String("model", "codellama:latest", "Ollama model to use")
		ollamaURL = flag.String("ollama-url", "http://localhost:11434", "Ollama server URL")
		help      = flag.Bool("help", false, "Show help message")
	)

	flag.Parse()

	if *help {
		h.showHelp()
		return
	}

	fmt.Println(" README Agent - Generating professional README.md files")
	fmt.Println("=========================================================")

	// Update service with provided parameters
	h.readmeService = service.NewREADMEService(*ollamaURL, *model)

	readmeContent, err := h.readmeService.GenerateREADME(*path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Error generating README: %v\n", err)
		os.Exit(1)
	}

	// Write to file
	err = os.WriteFile(*output, []byte(readmeContent), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Error writing README file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf(" Successfully generated %s\n", *output)
	fmt.Printf(" README Preview (first 500 characters):\n%s...\n", string(readmeContent[:min(500, len(readmeContent))]))
}

func (h *CLIHandler) showHelp() {
	fmt.Println(`README Agent - AI-powered README.md generator

Usage:
  readme-agent [flags]

Flags:
  -path string        Project path to analyze (default ".")
  -output string      Output filename (default "README.md")
  -model string       Ollama model to use (default "codellama:latest")
  -ollama-url string  Ollama server URL (default "http://localhost:11434")
  -help               Show this help message

Examples:
  readme-agent -path ./my-project
  readme-agent -path . -output README.md -model mistral:latest
  readme-agent -ollama-url http://localhost:11434

Supported Models:
  - codellama:latest, codellama:7b, codellama:13b, codellama:34b
  - mistral:latest, mistral:7b
  - llama2:latest, llama2:7b, llama2:13b
`)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
