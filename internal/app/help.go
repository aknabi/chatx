package app

import (
	"flag"
	"fmt"
	"io"
)

func printRootHelp(out io.Writer) {
	fmt.Fprint(out, `chatx — inspect, search, export, and package ChatGPT data exports

Usage:
  chatx <command> [options]

Commands:
  list         List conversations
  find         Find conversations by title and metadata
  search       Search message content for people
  grep         Search message content for scripts
  stats        Show export statistics
  projects     List detected project metadata
  timeline     Show conversations chronologically
  export       Export one unambiguous conversation
  export-all   Export multiple conversations
  bootstrap    Build a deterministic corpus or agent-ready package
  version      Print the version

Quick examples:
  chatx list --input chatgpt-export.zip
  chatx find --input chatgpt-export.zip --query "Utility Knife"
  chatx search --input chatgpt-export.zip --query "standing water"
  chatx export --input chatgpt-export.zip --query "Utility Knife" --format md
  chatx bootstrap --input chatgpt-export.zip --manifest bootstrap.json

Input:
  Data commands accept --input PATH.
  PATH may be an export ZIP, extracted export directory, or JSON file.

Help:
  chatx <command> --help
`)
}

func newFlagSet(name string) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	return flags
}

func requestedHelp(args []string, help string, out io.Writer) bool {
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			fmt.Fprint(out, help)
			return true
		}
	}
	return false
}
