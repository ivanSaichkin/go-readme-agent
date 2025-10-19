package filesystem

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/ivanSaichkin/go-readme-agent/internal/domain"
	"github.com/ivanSaichkin/go-readme-agent/pkg/logger"
)

type Scanner struct {
	config *ScannerConfig
	logger logger.Logger
}

type ScannerConfig struct {
	MaxFileSize      int64
	MaxContentLength int
	Workers          int
}

func NewScanner(logger logger.Logger) *Scanner {
	return &Scanner{
		config: &ScannerConfig{
			MaxFileSize:      10 * 1024 * 1024,
			MaxContentLength: 8000,
			Workers:          10,
		},
		logger: logger,
	}
}

func (s *Scanner) Scan(path string) (*domain.ProjectAnalysis, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	analysis := &domain.ProjectAnalysis{
		Name:      filepath.Base(absPath),
		Languages: make(map[string]int),
		Structure: []string{},
		Stats:     domain.ProjectStats{},
	}

	files, structure, err := s.scanDirectory(absPath)
	if err != nil {
		return nil, err
	}

	analysis.Files = files
	analysis.Structure = structure
	analysis.Stats.TotalFiles = len(files)
	analysis.Stats.TotalLines = s.calculateTotalLines(files)
	analysis.Languages = s.aggregateLanguages(files)

	return analysis, nil
}

func (s *Scanner) scanDirectory(root string) ([]domain.FileInfo, []string, error) {
	var files []domain.FileInfo
	var structure []string
	var mu sync.Mutex

	paths := make(chan string, 100)
	results := make(chan domain.FileInfo, 100)
	errors := make(chan error, 100)

	var wg sync.WaitGroup

	for i := 0; i < s.config.Workers; i++ {
		wg.Add(1)
		go s.fileWorker(paths, results, errors, &wg)
	}

	var collectorWg sync.WaitGroup
	collectorWg.Add(1)
	go func() {
		defer collectorWg.Done()
		for file := range results {
			mu.Lock()
			files = append(files, file)
			mu.Unlock()
		}
	}()

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if s.shouldSkip(path, info) {
			return s.handleSkip(path, info)
		}

		relPath, _ := filepath.Rel(root, path)

		if info.IsDir() {
			mu.Lock()
			structure = append(structure, relPath+"/")
			mu.Unlock()
			return nil
		}

		if s.shouldAnalyzeFile(info) {
			paths <- path
		}

		return nil
	})

	if err != nil {
		close(paths)
		return nil, nil, err
	}

	close(paths)
	wg.Wait()
	close(results)
	collectorWg.Wait()

	select {
	case err := <-errors:
		return nil, nil, err
	default:
	}

	return files, structure, nil
}

func (s *Scanner) shouldSkip(path string, info os.FileInfo) bool {
	if strings.HasPrefix(info.Name(), ".") && info.Name() != "." && info.Name() != ".." {
		return true
	}
	return s.isTrivialDir(path, info)
}

func (s *Scanner) handleSkip(path string, info os.FileInfo) error {
	if info.IsDir() {
		return filepath.SkipDir
	}
	return nil
}

func (s *Scanner) isTrivialDir(path string, info os.FileInfo) bool {
	if !info.IsDir() {
		return false
	}

	trivialDirs := map[string]bool{
		".git": true, "node_modules": true, "vendor": true,
		"__pycache__": true, "target": true, "build": true,
		"dist": true, ".idea": true, ".vscode": true,
	}

	return trivialDirs[filepath.Base(path)]
}

func (s *Scanner) shouldAnalyzeFile(info os.FileInfo) bool {
	if info.Size() > s.config.MaxFileSize {
		return false
	}
	return s.isReadableFile(info.Name())
}

func (s *Scanner) isReadableFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	readableExts := map[string]bool{
		".go": true, ".py": true, ".js": true, ".ts": true, ".java": true,
		".cpp": true, ".c": true, ".rs": true, ".php": true, ".rb": true,
		".md": true, ".txt": true, ".json": true, ".yaml": true, ".yml": true,
		".toml": true, ".xml": true, ".html": true, ".css": true,
	}

	baseName := strings.ToLower(filename)
	configFiles := map[string]bool{
		"package.json": true, "go.mod": true, "requirements.txt": true,
		"cargo.toml": true, "pom.xml": true, "build.gradle": true,
		"dockerfile": true, "docker-compose.yml": true, "makefile": true,
	}

	return readableExts[ext] || configFiles[baseName]
}

func (s *Scanner) fileWorker(paths <-chan string, results chan<- domain.FileInfo, errors chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()

	for path := range paths {
		fileInfo, err := s.analyzeFile(path)
		if err != nil {
			select {
			case errors <- err:
			default:
			}
			continue
		}
		results <- fileInfo
	}
}

func (s *Scanner) analyzeFile(path string) (domain.FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return domain.FileInfo{}, err
	}

	content, err := s.readFileContent(path)
	if err != nil {
		return domain.FileInfo{}, err
	}

	return domain.FileInfo{
		Path:     path,
		Name:     info.Name(),
		Ext:      strings.ToLower(filepath.Ext(info.Name())),
		Size:     info.Size(),
		Lines:    strings.Count(content, "\n") + 1,
		Content:  content,
		Language: s.detectLanguage(info.Name()),
	}, nil
}

func (s *Scanner) readFileContent(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	contentStr := string(content)
	if len(contentStr) > s.config.MaxContentLength {
		contentStr = contentStr[:s.config.MaxContentLength] + "\n// ... (truncated)"
	}

	return contentStr, nil
}

func (s *Scanner) detectLanguage(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))

	langMap := map[string]string{
		".go": "Go", ".py": "Python", ".js": "JavaScript", ".ts": "TypeScript",
		".java": "Java", ".cpp": "C++", ".c": "C", ".rs": "Rust", ".php": "PHP",
		".rb": "Ruby", ".md": "Markdown", ".json": "JSON", ".yaml": "YAML",
		".yml": "YAML", ".toml": "TOML", ".xml": "XML", ".html": "HTML",
		".css": "CSS",
	}

	if lang, exists := langMap[ext]; exists {
		return lang
	}

	baseName := strings.ToLower(filename)
	configMap := map[string]string{
		"package.json": "Node.js", "go.mod": "Go", "requirements.txt": "Python",
		"cargo.toml": "Rust", "pom.xml": "Java", "build.gradle": "Java",
		"dockerfile": "Docker", "docker-compose.yml": "Docker", "makefile": "Makefile",
	}

	if lang, exists := configMap[baseName]; exists {
		return lang
	}

	return "Unknown"
}

func (s *Scanner) calculateTotalLines(files []domain.FileInfo) int {
	total := 0
	for _, file := range files {
		total += file.Lines
	}
	return total
}

func (s *Scanner) aggregateLanguages(files []domain.FileInfo) map[string]int {
	langs := make(map[string]int)
	for _, file := range files {
		langs[file.Language]++
	}
	return langs
}
