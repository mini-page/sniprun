package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/mini-page/sniprun/internal/snip"
	"github.com/mini-page/sniprun/internal/store"

	"github.com/spf13/cobra"
)

var (
	configDir string
	rootCmd   = &cobra.Command{
		Use:   "sniprun [alias | command... alias]",
		Short: "Zoxide-style command snippet runner & alias database",
		Long: `sniprun (alias: snips) turns any long shell command into a short memorable snip.

Examples:
  snips winget upgrade --all --force --include-unknown "Winget-All"
  snips Winget-All
  snips save "Git-Sync" "git pull --rebase && git push"
  snips search
  snips export backup.json`,
		Args: cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) == 0 {
				runInteractiveSearch("")
				return
			}

			st, err := store.Open(GetConfigDir())
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error opening snip DB: %v\n", err)
				os.Exit(1)
			}

			// 1. Single arg: execute matching store snip or YAML snip
			if len(args) == 1 {
				if entry, ok := st.Get(args[0]); ok {
					_ = executeCommandLine(entry.Command)
					_ = st.RecordUse(entry.Alias)
					return
				}
				if s, _, err := snip.FindSnip(GetConfigDir(), args[0]); err == nil {
					if err := s.Execute(nil, false); err != nil {
						fmt.Fprintf(os.Stderr, "Execution failed: %v\n", err)
						os.Exit(1)
					}
					return
				}
				fmt.Fprintf(os.Stderr, "Snip '%s' not found. Run 'snips list' or 'snips search'.\n", args[0])
				os.Exit(1)
			}

			// 2. Multiple args: if first arg is an existing snip, execute it with remaining args
			if entry, ok := st.Get(args[0]); ok {
				full := entry.Command + " " + strings.Join(args[1:], " ")
				_ = executeCommandLine(full)
				_ = st.RecordUse(entry.Alias)
				return
			}
			if s, _, err := snip.FindSnip(GetConfigDir(), args[0]); err == nil {
				if err := s.Execute(args[1:], false); err != nil {
					fmt.Fprintf(os.Stderr, "Execution failed: %v\n", err)
					os.Exit(1)
				}
				return
			}

			// 3. Zoxide-style quick-save: `snips <command tokens...> "<Alias>"`
			alias := strings.TrimSpace(args[len(args)-1])
			command := strings.TrimSpace(strings.Join(args[:len(args)-1], " "))
			if err := st.Save(alias, command, "", "quick"); err != nil {
				fmt.Fprintf(os.Stderr, "Failed to save snip: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Saved snip '%s' -> %s\n", alias, command)
		},
	}
)

func executeCommandLine(command string) error {
	fmt.Printf("Executing: %s\n", command)
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		c = exec.Command("powershell", "-NoProfile", "-Command", command)
	} else {
		c = exec.Command("sh", "-c", command)
	}
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	err := c.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Execution failed: %v\n", err)
		os.Exit(1)
	}
	return nil
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&configDir, "config", "", "config directory (default is $HOME/.sniprun)")
}

func initConfig() {
	if configDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting home directory: %v\n", err)
			os.Exit(1)
		}
		configDir = filepath.Join(home, ".sniprun")
	}

	dirs := []string{
		configDir,
		filepath.Join(configDir, "snips", "local"),
		filepath.Join(configDir, "snips", "community"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating directory %s: %v\n", dir, err)
			os.Exit(1)
		}
	}
}

func GetConfigDir() string {
	return configDir
}
