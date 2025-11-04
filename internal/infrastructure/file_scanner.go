package infrastructure

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ivanSaichkin/go-readme-agent/internal/domain"
)

type FileScanner struct{}

func NewFileScanner() *FileScanner {
	return &FileScanner{}
}

func (f *FileScanner) AnalyzeProject(path string) (*domain.ProjectInfo, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	info := &domain.ProjectInfo{
		ProjectFiles: []string{},
		Dependencies: []string{},
	}

	err = filepath.Walk(absPath, func(filePath string, fileInfo fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip hidden directories like .git, .vscode, etc.
		if fileInfo.IsDir() {
			if strings.HasPrefix(fileInfo.Name(), ".") && fileInfo.Name() != "." {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip hidden files
		if strings.HasPrefix(fileInfo.Name(), ".") {
			return nil
		}

		relativePath := strings.TrimPrefix(filePath, absPath)
		relativePath = strings.TrimPrefix(relativePath, string(filepath.Separator))
		info.ProjectFiles = append(info.ProjectFiles, relativePath)

		// Analyze file content for language and dependencies
		f.analyzeFile(filePath, fileInfo, info)

		return nil
	})

	if err != nil {
		return nil, err
	}

	info.Name = filepath.Base(absPath)
	return info, nil
}

func (f *FileScanner) analyzeFile(path string, fileInfo fs.FileInfo, info *domain.ProjectInfo) {
	ext := strings.ToLower(filepath.Ext(path))
	base := filepath.Base(path)

	// Detect programming language from file extensions
	if info.Language == "" {
		switch ext {
		case ".go":
			info.Language = "Go"
		case ".py":
			info.Language = "Python"
		case ".js":
			info.Language = "JavaScript"
		case ".ts":
			info.Language = "TypeScript"
		case ".java":
			info.Language = "Java"
		case ".rs":
			info.Language = "Rust"
		case ".cpp", ".cc", ".cxx", ".c":
			info.Language = "C++"
		case ".cs":
			info.Language = "C#"
		case ".php":
			info.Language = "PHP"
		case ".rb":
			info.Language = "Ruby"
		}
	}

	// Detect dependency files and build systems
	switch base {
	case "go.mod":
		info.Dependencies = append(info.Dependencies, "Go modules")
		f.readDependencyFile(path, info)
	case "package.json":
		info.Dependencies = append(info.Dependencies, "Node.js packages")
		f.readDependencyFile(path, info)
	case "requirements.txt", "Pipfile", "pyproject.toml":
		info.Dependencies = append(info.Dependencies, "Python packages")
		f.readDependencyFile(path, info)
	case "Cargo.toml":
		info.Dependencies = append(info.Dependencies, "Rust crates")
		f.readDependencyFile(path, info)
	case "pom.xml", "build.gradle", "build.gradle.kts":
		info.Dependencies = append(info.Dependencies, "Java dependencies")
		f.readDependencyFile(path, info)
	case "composer.json":
		info.Dependencies = append(info.Dependencies, "PHP packages")
		f.readDependencyFile(path, info)
	case "Gemfile":
		info.Dependencies = append(info.Dependencies, "Ruby gems")
		f.readDependencyFile(path, info)
	}

	// Read important configuration files
	if base == "Dockerfile" || base == "docker-compose.yml" || base == ".env.example" {
		content, err := os.ReadFile(path)
		if err == nil {
			info.Structure += fmt.Sprintf("\n## %s\n```\n%s\n```\n", base, string(content))
		}
	}
}

func (f *FileScanner) readDependencyFile(path string, info *domain.ProjectInfo) {
	content, err := os.ReadFile(path)
	if err == nil {
		base := filepath.Base(path)
		info.Structure += fmt.Sprintf("\n## %s\n```\n%s\n```\n", base, string(content))
	}
}
