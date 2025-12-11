package core

import (
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
)

// SetupLogger настраивает slog с добавлением относительных путей к источникам.
func SetupLogger() *slog.Logger {
	projectRoot := getProjectRoot()

	opts := &slog.HandlerOptions{
		Level:       slog.LevelDebug,
		AddSource:   true,
		ReplaceAttr: sourceRelativeToRoot(projectRoot),
	}
	handler := slog.NewTextHandler(os.Stdout, opts)

	return slog.New(handler)
}

func getProjectRoot() string {
	_, file, _, _ := runtime.Caller(0)
	dir := filepath.Dir(file)

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parentDir := filepath.Dir(dir)
		if parentDir == dir {
			return filepath.Dir(file)
		}
		dir = parentDir
	}
}

func sourceRelativeToRoot(projectRoot string) func(groups []string, a slog.Attr) slog.Attr {
	return func(groups []string, a slog.Attr) slog.Attr {
		if a.Key == slog.SourceKey {
			if source, ok := a.Value.Any().(*slog.Source); ok {
				relPath, err := filepath.Rel(projectRoot, source.File)
				if err == nil {
					source.File = relPath
				}
			}
		}
		return a
	}
}
