package app

import (
	"fmt"
	"io"
)

// Run executes the chatx CLI.
func Run(args []string, version string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printRootHelp(stdout)
		return nil
	}

	switch args[0] {
	case "help", "-h", "--help":
		printRootHelp(stdout)
		return nil
	case "version", "--version":
		fmt.Fprintln(stdout, version)
		return nil
	case "list":
		return runList(args[1:], stdout)
	case "find":
		return runFind(args[1:], stdout)
	case "search":
		return runSearch(args[1:], stdout, false)
	case "grep":
		return runSearch(args[1:], stdout, true)
	case "stats":
		return runStats(args[1:], stdout)
	case "projects":
		return runProjects(args[1:], stdout)
	case "timeline":
		return runTimeline(args[1:], stdout)
	case "export":
		return runExport(args[1:], stdout)
	case "export-all":
		return runExportAll(args[1:], stdout)
	case "bootstrap":
		return runBootstrap(args[1:], stdout)
	default:
		return fmt.Errorf("unknown command %q; run 'chatx --help'", args[0])
	}
}
