package util

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

var (
	DataDirFlag = flag.String("dir", "data", "Path to the data directory")
	PortFlag    = flag.String("port", "8080", "Port for the HTTP server")
	HelpFlag    = flag.Bool("help", false, "Show help information")
)

var ErrInvalidDataDir = errors.New("invalid data directory name")


func InitDataDirectory(dir string) error {
	if isForbiddenDir(dir) {
		return ErrInvalidDataDir
	}

	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("failed to create data directory %q: %w", dir, err)
		}
	}

	ensureFileWithContent(filepath.Join(dir, "menu_items.json"), "[]")
	ensureFileWithContent(filepath.Join(dir, "inventory.json"), "[]")
	ensureFileWithContent(filepath.Join(dir, "orders.json"), "[]")

	return nil
}

func isForbiddenDir(dir string) bool {
	switch dir {
	case "internal", "models", "cmd", "...", "..":
		return true
	default:
		return false
	}
}

func ensureFileWithContent(path string, defaultContent string) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		f, err := os.Create(path)
		if err != nil {
			fmt.Printf("failed to create file %s: %v\n", path, err)
			return
		}
		defer f.Close()

		if _, err := f.WriteString(defaultContent); err != nil {
			fmt.Printf("failed to write default content to %s: %v\n", path, err)
		}
	}
}

func IsValidPortString(port string) bool {
	n, err := strconv.Atoi(port)
	return err == nil && n > 1024 && n <= 65535
}

func PrintUsage() {
	fmt.Println(`$ ./hot-coffee --help
Coffee Shop Management System

Usage:
  hot-coffee [--port <N>] [--dir <S>]
  hot-coffee --help

Options:
  --help       Show this screen.
  --port N     Port number.
  --dir S      Path to the data directory.`)
}
