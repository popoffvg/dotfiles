// Command wm-board shows the TODOs of a wm spec as a board: one column per status, one card per TODO, with the GitHub state of its PRs.
// In a terminal it runs as a TUI with mouse support; with -json, -show, or a pipe it prints once.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

type options struct {
	notesDir string
	repo     string
	stream   int
	filter   string
	show     string
	asJSON   bool
	skipPRs  bool
}

func main() {
	opts, err := parseOptions(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "wm-board:", err)
		os.Exit(2)
	}
	if err := run(opts); err != nil {
		fmt.Fprintln(os.Stderr, "wm-board:", err)
		os.Exit(1)
	}
}

func parseOptions(args []string) (options, error) {
	var opts options
	flags := flag.NewFlagSet("wm-board", flag.ContinueOnError)
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "usage: wm-board [flags] [notes-dir]")
		flags.PrintDefaults()
	}
	flags.StringVar(&opts.repo, "repo", "", "git checkout of the TODO branches (default: found by wm-graph.py)")
	flags.IntVar(&opts.stream, "stream", 0, "show only this stream number")
	flags.StringVar(&opts.filter, "filter", "", "show only TODOs whose id or title holds this text")
	flags.StringVar(&opts.show, "show", "", "print the file of one TODO, for example S1-3")
	flags.BoolVar(&opts.asJSON, "json", false, "print the board as JSON")
	flags.BoolVar(&opts.skipPRs, "no-pr", false, "do not ask GitHub for PR state")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if flags.NArg() > 1 {
		return options{}, fmt.Errorf("parse arguments: want at most one notes dir, got %d", flags.NArg())
	}
	opts.notesDir = flags.Arg(0)
	return opts, nil
}

func run(opts options) error {
	isTerminal := term.IsTerminal(int(os.Stdout.Fd()))
	if isTerminal && !lipgloss.HasDarkBackground() {
		markdownStyle = "light"
	}
	if opts.show != "" {
		return printTodoFile(opts)
	}
	if opts.asJSON || !isTerminal {
		return printBoard(opts)
	}
	ghErrors = io.Discard
	return runTUI(opts)
}

func printBoard(opts options) error {
	b, err := readBoard(opts.notesDir, opts.repo, !opts.skipPRs)
	if err != nil {
		return err
	}
	b.Todos = filterTodos(b.Todos, opts.stream, strings.ToLower(opts.filter))
	if opts.asJSON {
		out, err := json.MarshalIndent(b, "", "  ")
		if err != nil {
			return fmt.Errorf("write board JSON: %w", err)
		}
		fmt.Println(string(out))
		return nil
	}
	fmt.Println(renderBoard(b))
	return nil
}

func printTodoFile(opts options) error {
	text, err := readTodoFile(opts.notesDir, opts.repo, opts.show)
	if err != nil {
		return err
	}
	fmt.Print(renderMarkdown(text))
	return nil
}
