package core

import (
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
)

func SetupLogger() *slog.Logger {
	projectRoot := getProjectRoot()
	opts := &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.SourceKey {
				val := a.Value.Any()
				if source, ok := val.(*slog.Source); ok {
					relPath, err := filepath.Rel(projectRoot, source.File)
					if err == nil {
						source.File = relPath
					}
					a.Value = slog.AnyValue(source)
				}
			}
			return a
		},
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
