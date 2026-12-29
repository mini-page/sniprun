package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/mini-page/sniprun/internal/store"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(searchCmd)
}

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Interactive fuzzy search & run saved snips",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		q := ""
		if len(args) == 1 {
			q = args[0]
		}
		runInteractiveSearch(q)
	},
}

func runInteractiveSearch(query string) {
	st, err := store.Open(GetConfigDir())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening snip DB: %v\n", err)
		os.Exit(1)
	}

	entries := st.Search(query)
	if len(entries) == 0 {
		fmt.Println("No saved snips yet. Save one with:")
		fmt.Println(`  snips winget upgrade --all --force --include-unknown "Winget-All"`)
		fmt.Println(`  snips save "MyAlias" "your long command"`)
		return
	}

	// Prefer fzf if installed for instant TUI fuzzy filtering
	if _, err := exec.LookPath("fzf"); err == nil {
		var lines []string
		for _, e := range entries {
			lines = append(lines, fmt.Sprintf("%-18s | %-4d | %s", e.Alias, e.UseCount, e.Command))
		}
		fzf := exec.Command("fzf", "--height", "45%", "--reverse", "--border", "--header", "sniprun — Enter to execute snip")
		fzf.Stdin = strings.NewReader(strings.Join(lines, "\n"))
		fzf.Stderr = os.Stderr
		out, err := fzf.Output()
		if err != nil {
			return
		}
		picked := strings.TrimSpace(string(out))
		if picked == "" {
			return
		}
		alias := strings.TrimSpace(strings.SplitN(picked, "|", 2)[0])
		if entry, ok := st.Get(alias); ok {
			_ = executeCommandLine(entry.Command)
			_ = st.RecordUse(entry.Alias)
		}
		return
	}

	// Fallback numbered interactive prompt
	fmt.Printf("\nSaved Snips (%d):\n", len(entries))
	for i, e := range entries {
		fmt.Printf("  %2d. %-18s (%dx)  %s\n", i+1, e.Alias, e.UseCount, e.Command)
	}
	fmt.Print("\nRun # (or Enter to cancel): ")
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	idx, err := strconv.Atoi(line)
	if err != nil || idx < 1 || idx > len(entries) {
		fmt.Println("Cancelled.")
		return
	}
	chosen := entries[idx-1]
	_ = executeCommandLine(chosen.Command)
	_ = st.RecordUse(chosen.Alias)
}
