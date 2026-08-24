// Package cli 实现 bridge-shm 的子命令路由。
package cli

import (
	"fmt"
	"io"
	"os"
)

// Run 是 CLI 入口，分发子命令。
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	cmd := args[0]
	sub := args[1:]
	switch cmd {
	case "analyze":
		return cmdAnalyze(sub, stdout, stderr)
	case "spectrum":
		return cmdSpectrum(sub, stdout, stderr)
	case "monitor":
		return cmdMonitor(sub, stdout, stderr)
	case "report":
		return cmdReport(sub, stdout, stderr)
	case "help", "--help", "-h":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n", cmd)
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: bridge-shm <command> [options]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "commands:")
	fmt.Fprintln(w, "  analyze   -series <file>              Signal statistics (RMS/peak/freq)")
	fmt.Fprintln(w, "  spectrum  -series <file> [-window W]  PSD analysis")
	fmt.Fprintln(w, "  monitor   -series <file> -baseline F  Health monitoring & alerts")
	fmt.Fprintln(w, "  report    -series <file> [-json]      Generate analysis report")
	fmt.Fprintln(w, "  help                                  Show this message")
}

func openSeries(path string, stderr io.Writer) (string, bool) {
	if path == "" {
		fmt.Fprintln(stderr, "error: -series flag is required")
		return "", false
	}
	if _, err := os.Stat(path); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return "", false
	}
	return path, true
}
