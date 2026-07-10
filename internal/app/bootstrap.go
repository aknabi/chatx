package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/aknabi/chatx/internal/bootstrap"
	"github.com/aknabi/chatx/internal/exportdata"
)

func runBootstrap(args []string, out io.Writer) error {
	const help = `Purpose:
  Package selected conversations and files for reuse or agent handoff.

Usage:
  chatx bootstrap --input PATH --manifest FILE [--output PATH]

Manifest:
  The manifest is JSON. See examples/bootstrap-project.json and
  examples/bootstrap-focused.json.

Modes:
  bundle  Create one deterministic Markdown corpus.
  prompt  Create an agent-ready source directory.

Examples:
  chatx bootstrap --input chatgpt-export.zip --manifest bootstrap.json
  chatx bootstrap --input chatgpt-export.zip --manifest bootstrap.json --output ./bootstrap-package

Notes:
  bootstrap performs no AI synthesis and requires no credentials.

Related:
  projects, export-all
`
	if requestedHelp(args, help, out) {
		return nil
	}

	flags := newFlagSet("bootstrap")
	input := flags.String("input", "", "export ZIP, directory, or JSON file")
	manifestPath := flags.String("manifest", "", "JSON manifest")
	output := flags.String("output", "", "output file or directory")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *manifestPath == "" {
		return errors.New("missing --manifest")
	}

	manifest, err := bootstrap.LoadManifest(*manifestPath)
	if err != nil {
		return err
	}
	all, err := exportdata.Read(*input)
	if err != nil {
		return err
	}
	selected, err := bootstrap.Select(all, manifest)
	if err != nil {
		return err
	}

	mode := strings.ToLower(manifest.Mode)
	if mode == "" {
		mode = "bundle"
	}
	if *output == "" {
		if mode == "prompt" {
			*output = "bootstrap-package"
		} else {
			*output = "BOOTSTRAP-SOURCES.md"
		}
	}

	switch mode {
	case "bundle":
		return os.WriteFile(
			*output,
			[]byte(bootstrap.Bundle(manifest.Name, selected, manifest.IncludeSystem)),
			0o644,
		)
	case "prompt":
		return bootstrap.WritePromptPackage(*output, manifest, selected)
	default:
		return fmt.Errorf("unsupported bootstrap mode %q", mode)
	}
}
