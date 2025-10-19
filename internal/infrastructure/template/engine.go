package template

import (
	"bytes"
	"sort"
	"strings"
	"text/template"

	"github.com/ivanSaichkin/go-readme-agent/internal/domain"
)

type TemplateEngine struct{}

func NewTemplateEngine() domain.TemplateEngine {
	return &TemplateEngine{}
}

func (e *TemplateEngine) Render(analysis *domain.ProjectAnalysis) (string, error) {
	tmpl := e.getTemplate()

	data := struct {
		*domain.ProjectAnalysis
		MainLanguage   string
		BadgeURL       string
		TopLanguages   []LanguageStat
		KeyFiles       []domain.FileInfo
		BuildCommands  BuildCommands
		HasConfigFiles bool
		HasDocker      bool
		HasTests       bool
	}{
		ProjectAnalysis: analysis,
		MainLanguage:    e.getMainLanguage(analysis),
		BadgeURL:        e.getBadgeURL(analysis),
		TopLanguages:    e.getTopLanguages(analysis),
		KeyFiles:        e.getKeyFiles(analysis.Files),
		BuildCommands:   e.getBuildCommands(analysis),
		HasConfigFiles:  e.hasConfigFiles(analysis.Files),
		HasDocker:       e.hasDocker(analysis.Files),
		HasTests:        e.hasTests(analysis.Files),
	}

	var buf bytes.Buffer
	var err error
	t, _ := template.Must(template.New("readme").Funcs(template.FuncMap{
		"join":    strings.Join,
		"toLower": strings.ToLower,
		"trimSpace": func(s string) string {
			return strings.TrimSpace(s)
		},
	}), err).Parse(tmpl)

	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

type LanguageStat struct {
	Name    string
	Count   int
	Percent float64
}

type BuildCommands struct {
	Install string
	Build   string
	Run     string
	Test    string
}

func (e *TemplateEngine) getMainLanguage(analysis *domain.ProjectAnalysis) string {
	if len(analysis.Languages) == 0 {
		return "Multiple"
	}

	mainLang := "Unknown"
	maxFiles := 0

	for lang, count := range analysis.Languages {
		if count > maxFiles {
			maxFiles = count
			mainLang = lang
		}
	}

	return mainLang
}

func (e *TemplateEngine) getTopLanguages(analysis *domain.ProjectAnalysis) []LanguageStat {
	if len(analysis.Languages) == 0 {
		return []LanguageStat{}
	}

	totalFiles := analysis.Stats.TotalFiles
	var stats []LanguageStat

	for lang, count := range analysis.Languages {
		percent := float64(count) / float64(totalFiles) * 100
		stats = append(stats, LanguageStat{
			Name:    lang,
			Count:   count,
			Percent: percent,
		})
	}

	// Sort by count descending
	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Count > stats[j].Count
	})

	// Return top 5 languages
	if len(stats) > 5 {
		return stats[:5]
	}
	return stats
}

func (e *TemplateEngine) getBadgeURL(analysis *domain.ProjectAnalysis) string {
	mainLang := e.getMainLanguage(analysis)

	badgeMap := map[string]string{
		"Go":         "https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white",
		"Python":     "https://img.shields.io/badge/Python-3.8+-3776AB?logo=python&logoColor=white",
		"JavaScript": "https://img.shields.io/badge/JavaScript-ES6+-F7DF1E?logo=javascript&logoColor=black",
		"TypeScript": "https://img.shields.io/badge/TypeScript-4.0+-3178C6?logo=typescript&logoColor=white",
		"Java":       "https://img.shields.io/badge/Java-11+-007396?logo=openjdk&logoColor=white",
		"Rust":       "https://img.shields.io/badge/Rust-1.60+-000000?logo=rust&logoColor=white",
		"Node.js":    "https://img.shields.io/badge/Node.js-16+-339933?logo=nodedotjs&logoColor=white",
		"C++":        "https://img.shields.io/badge/C++-11+-00599C?logo=c%2B%2B&logoColor=white",
		"C":          "https://img.shields.io/badge/C-11+-A8B9CC?logo=c&logoColor=black",
		"PHP":        "https://img.shields.io/badge/PHP-7.4+-777BB4?logo=php&logoColor=white",
		"Ruby":       "https://img.shields.io/badge/Ruby-3.0+-CC342D?logo=ruby&logoColor=white",
		"Swift":      "https://img.shields.io/badge/Swift-5.0+-FA7343?logo=swift&logoColor=white",
		"Kotlin":     "https://img.shields.io/badge/Kotlin-1.6+-7F52FF?logo=kotlin&logoColor=white",
	}

	if badge, exists := badgeMap[mainLang]; exists {
		return badge
	}

	return "https://img.shields.io/badge/Project-Open%20Source-blue?logo=github"
}

func (e *TemplateEngine) getKeyFiles(files []domain.FileInfo) []domain.FileInfo {
	var keyFiles []domain.FileInfo
	priorityFiles := map[string]bool{
		"go.mod": true, "package.json": true, "requirements.txt": true,
		"cargo.toml": true, "pom.xml": true, "build.gradle": true,
		"dockerfile": true, "docker-compose.yml": true, "makefile": true,
		"cmakelists.txt": true, "setup.py": true, "gemfile": true,
	}

	for _, file := range files {
		lowerName := strings.ToLower(file.Name)
		if priorityFiles[lowerName] || e.isMainFile(file) || e.isConfigFile(file) {
			keyFiles = append(keyFiles, file)
		}
	}

	if len(keyFiles) > 10 {
		return keyFiles[:10]
	}
	return keyFiles
}

func (e *TemplateEngine) isMainFile(file domain.FileInfo) bool {
	mainPatterns := []string{
		"main.", "app.", "index.", "src/main", "bin/", "cmd/",
		"application.", "server.", "client.",
	}
	lowerPath := strings.ToLower(file.Path)

	for _, pattern := range mainPatterns {
		if strings.Contains(lowerPath, pattern) {
			return true
		}
	}
	return false
}

func (e *TemplateEngine) isConfigFile(file domain.FileInfo) bool {
	configExts := map[string]bool{
		".json": true, ".yaml": true, ".yml": true, ".toml": true,
		".ini": true, ".cfg": true, ".conf": true, ".properties": true,
	}
	return configExts[file.Ext]
}

func (e *TemplateEngine) getBuildCommands(analysis *domain.ProjectAnalysis) BuildCommands {
	mainLang := e.getMainLanguage(analysis)

	commands := map[string]BuildCommands{
		"Go": {
			Install: "go mod download",
			Build:   "go build",
			Run:     "go run main.go",
			Test:    "go test ./...",
		},
		"Node.js": {
			Install: "npm install",
			Build:   "npm run build",
			Run:     "npm start",
			Test:    "npm test",
		},
		"Python": {
			Install: "pip install -r requirements.txt",
			Build:   "python setup.py build",
			Run:     "python main.py",
			Test:    "python -m pytest",
		},
		"Rust": {
			Install: "cargo fetch",
			Build:   "cargo build --release",
			Run:     "cargo run",
			Test:    "cargo test",
		},
		"Java": {
			Install: "mvn dependency:resolve",
			Build:   "mvn compile",
			Run:     "mvn exec:java",
			Test:    "mvn test",
		},
	}

	if cmd, exists := commands[mainLang]; exists {
		return cmd
	}

	return BuildCommands{
		Install: "# Check project documentation",
		Build:   "# Check project documentation",
		Run:     "# Check project documentation",
		Test:    "# Check project documentation",
	}
}

func (e *TemplateEngine) hasConfigFiles(files []domain.FileInfo) bool {
	for _, file := range files {
		if e.isConfigFile(file) {
			return true
		}
	}
	return false
}

func (e *TemplateEngine) hasDocker(files []domain.FileInfo) bool {
	for _, file := range files {
		lowerName := strings.ToLower(file.Name)
		if strings.Contains(lowerName, "docker") {
			return true
		}
	}
	return false
}

func (e *TemplateEngine) hasTests(files []domain.FileInfo) bool {
	for _, file := range files {
		lowerPath := strings.ToLower(file.Path)
		if strings.Contains(lowerPath, "test") || strings.Contains(lowerPath, "spec") {
			return true
		}
	}
	return false
}

func (e *TemplateEngine) getTemplate() string {
	return `# {{.Name}}

![Language]({{.BadgeURL}})
![Files](https://img.shields.io/badge/files-{{.Stats.TotalFiles}}-success)
![Lines](https://img.shields.io/badge/lines-{{.Stats.TotalLines}}-informational)
{{if .HasDocker}}![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?logo=docker&logoColor=white){{end}}
{{if .HasTests}}![Testing](https://img.shields.io/badge/Testing-Enabled-4CAF50?logo=testinglibrary&logoColor=white){{end}}

## 📋 Table of Contents

- [Overview](#-overview)
- [Features](#-features)
- [Project Structure](#-project-structure)
- [Installation](#-installation)
- [Usage](#-usage)
{{if .HasConfigFiles}}- [Configuration](#-configuration){{end}}
- [Development](#-development)
- [Contributing](#-contributing)
- [License](#-license)

## 🎯 Overview

**{{.Name}}** is a {{.MainLanguage}} project with {{.Stats.TotalFiles}} files and approximately {{.Stats.TotalLines}} lines of code.

**Key Statistics:**
- **Total Files:** {{.Stats.TotalFiles}}
- **Total Lines:** {{.Stats.TotalLines}}
- **Main Language:** {{.MainLanguage}}
- **Supported Languages:** {{range $index, $lang := .TopLanguages}}{{if $index}}, {{end}}{{$lang.Name}} ({{$lang.Count}} files){{end}}

## ✨ Features

Based on the code analysis, this project offers:

- **Core functionality** implemented in **{{.MainLanguage}}**
- **Modular architecture** with clear separation of concerns
- **Comprehensive codebase** with well-structured components
{{if .HasConfigFiles}}- **Flexible configuration** management{{end}}
{{if .HasDocker}}- **Container support** with Docker{{end}}
{{if .HasTests}}- **Test coverage** with automated testing{{end}}
- **Cross-platform compatibility**

## 📁 Project Structure


{{range .Structure}}{{.}}
{{end}}


**Key Files:**
{{range .KeyFiles}}
- {{.Path}} ({{.Language}}, {{.Lines}} lines){{end}}

## 🚀 Installation

### Prerequisites

- **{{.MainLanguage}}** runtime/compiler
- Package manager specific to your ecosystem
{{if .HasDocker}}- **Docker** (optional, for containerized deployment){{end}}

### Quick Start

1. **Clone the repository**
   bash
   git clone <repository-url>
   cd {{.Name}}


2. **Install dependencies**
   bash
   {{.BuildCommands.Install}}


3. **Build the project**
   bash
   {{.BuildCommands.Build}}


## 💻 Usage

### Running the Application

bash
{{.BuildCommands.Run}}


### Examples

**Basic usage:**
bash
# Start the application
{{.BuildCommands.Run}}


{{if .HasTests}}
### Testing

Run the test suite to verify everything works correctly:

bash
{{.BuildCommands.Test}}

{{end}}

{{if .HasDocker}}
### Docker Support

Build and run using Docker:

bash
# Build the Docker image
docker build -t {{.Name | toLower}} .

# Run the container
docker run -p 8080:8080 {{.Name | toLower}}

{{end}}

{{if .HasConfigFiles}}
## ⚙️ Configuration

The project supports various configuration options through:

{{range .KeyFiles}}{{if .IsConfigFile}}- {{.Path}} - {{.Language}} configuration file
{{end}}{{end}}

**Environment Variables:**
bash
# Copy and modify according to your needs
cp .env.example .env

{{end}}

## 🔧 Development

### Setting Up Development Environment

1. **Fork and clone** the repository
2. **Create a branch** for your feature
   bash
   git checkout -b feature/your-feature-name


3. **Make your changes** and test thoroughly
4. **Commit your changes** with descriptive messages
  bash
   git commit -m "feat: add your feature description"


5. **Push and create a Pull Request**

### Code Style

- Follow {{.MainLanguage}} best practices
- Write clear, documented code
- Include tests for new functionality

## 🤝 Contributing

We welcome contributions! Please see our contributing guidelines:

1. **Report bugs** by opening an issue
2. **Suggest features** through issue discussions
3. **Submit pull requests** for bug fixes and features
4. **Improve documentation** to help other users

**Workflow:**
- Fork the repository
- Create a feature branch
- Make your changes
- Add or update tests
- Submit a pull request

## 📊 Project Insights

**Language Distribution:**
{{range .TopLanguages}}
- **{{.Name}}:** {{.Count}} files ({{printf "%.1f" .Percent}}%){{end}}

**Project Health:**
- ✅ Well-structured codebase
- ✅ Multiple configuration options
- {{if .HasTests}}✅ Comprehensive testing{{else}}⚠️ Limited test coverage{{end}}
- {{if .HasDocker}}✅ Containerization support{{else}}ℹ️ No container configuration{{end}}

## 📄 License

This project is licensed under the **MIT License** - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Built with ❤️ using modern development practices
- Thanks to all contributors who have helped shape this project

---

<div align="center">

**🔍 Discovered by [AI Readme Agent](https://github.com/your-username/readme-agent)**
*This README was automatically generated based on code analysis*

</div>

---
*Last updated: {{ now | date "January 2, 2006" }}*
`
}
