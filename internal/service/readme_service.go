package service

import (
	"fmt"

	"strings"

	"github.com/ivanSaichkin/go-readme-agent/internal/domain"
	"github.com/ivanSaichkin/go-readme-agent/internal/infrastructure"
)

type READMEService struct {
	ollamaClient domain.LLMClient
	fileScanner  domain.FileScanner
}

func NewREADMEService(ollamaURL, model string) *READMEService {
	return &READMEService{
		ollamaClient: infrastructure.NewOllamaClient(ollamaURL, model),
		fileScanner:  infrastructure.NewFileScanner(),
	}
}

func (s *READMEService) GenerateREADME(projectPath string) (string, error) {
	fmt.Printf("Analyzing project structure at: %s\n", projectPath)

	// Analyze project structure
	projectInfo, err := s.fileScanner.AnalyzeProject(projectPath)
	if err != nil {
		return "", fmt.Errorf("failed to analyze project: %v", err)
	}

	fmt.Printf("Detected language: %s\n", projectInfo.Language)
	fmt.Printf("Found %d files\n", len(projectInfo.ProjectFiles))

	// Create comprehensive prompt for README generation
	prompt := s.createREADMEPrompt(projectInfo)

	fmt.Printf("Generating README using AI model...\n")

	// Generate README using Ollama
	readmeContent, err := s.ollamaClient.GenerateContent(prompt)
	if err != nil {
		return "", fmt.Errorf("failed to generate README: %v", err)
	}

	// Clean up the response
	readmeContent = strings.TrimSpace(readmeContent)

	return readmeContent, nil
}

func (s *READMEService) createREADMEPrompt(info *domain.ProjectInfo) string {
	filesList := strings.Join(info.ProjectFiles, "\n- ")
	if filesList != "" {
		filesList = "- " + filesList
	}

	depsList := strings.Join(info.Dependencies, ", ")

	return fmt.Sprintf(`Create a professional README.md file in English for a %s project.

PROJECT DETAILS:
- Project Name: %s
- Primary Language: %s
- Key Dependencies: %s
- Project Files:
%s

PROJECT STRUCTURE INFORMATION:
%s

README REQUIREMENTS:
1. Create a comprehensive, professional README.md file
2. Use proper Markdown formatting with headers, code blocks, and lists
3. Include these sections:
   - Project Title and Description
   - Features
   - Installation Instructions
   - Usage Examples with code snippets
   - Configuration (if applicable)
   - Project Structure
   - Contributing Guidelines
   - License (assume MIT unless specified otherwise)

4. Make it welcoming to contributors
5. Include relevant badges at the top if applicable
6. Provide clear, copy-paste ready code examples
7. Make sure installation and usage instructions are accurate for the detected technology stack

Generate only the README content without additional explanations:`,
		info.Language, info.Name, info.Language, depsList, filesList, info.Structure)
}
