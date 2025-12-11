package core

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	Port int
	Dir  string
	Help bool
)

func ParseFlags() error {
	flag.IntVar(&Port, "port", 8080, "Port to listen on")
	flag.StringVar(&Dir, "dir", "./data", "Directory to serve")
	flag.BoolVar(&Help, "help", false, "Show help")

	flag.Usage = PrintHelp
	flag.Parse()

	if Help {
		PrintHelp()
		os.Exit(0)
	}

	Dir = filepath.Clean(Dir)

	if Port < 1024 || Port > 49151 {
		return fmt.Errorf("invalid port number")
	}

	parts := strings.Split(Dir, string(os.PathSeparator))
	for _, p := range parts {
		if p == ".." {
			return fmt.Errorf("invalid --dir: directory traversal ('..') is not allowed")
		}
	}

	info, err := os.Stat(Dir)
	if err != nil {
		return fmt.Errorf("invalid --dir: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("invalid --dir: path is not a directory")
	}

	return nil
}

func PrintHelp() {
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
