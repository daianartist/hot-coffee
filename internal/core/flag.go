package core

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

var (
	Port int
	Dir  string
	Help bool
)

// ParseFlags парсит CLI-флаги и валидирует входные значения.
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
