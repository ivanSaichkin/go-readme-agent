package domain

// LLMClient interface for AI content generation
type LLMClient interface {
	GenerateContent(prompt string) (string, error)
}

// FileScanner interface for project analysis
type FileScanner interface {
	AnalyzeProject(path string) (*ProjectInfo, error)
}

type ProjectInfo struct {
	Name         string
	Language     string
	Description  string
	Dependencies []string
	ProjectFiles []string
	Structure    string
}

type READMEGenerator interface {
	GenerateREADME(projectPath string) (string, error)
}
