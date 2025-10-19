package domain

type ProjectAnalysis struct {
	Name      string
	Files     []FileInfo
	Structure []string
	Languages map[string]int
	Stats     ProjectStats
}

type FileInfo struct {
	Path     string
	Name     string
	Ext      string
	Size     int64
	Lines    int
	Content  string
	Language string
}

type ProjectStats struct {
	TotalFiles int
	TotalLines int
}

type ReadmeConfig struct {
	Model    string
	Language string
	Template string
}
