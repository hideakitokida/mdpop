package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hideakitokida/mdpop/internal/app"
	"github.com/hideakitokida/mdpop/internal/cli"
	"github.com/hideakitokida/mdpop/internal/platform"
	"github.com/hideakitokida/mdpop/internal/ui"
)

func main() {
	cfg, err := cli.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if cfg.ShowHelp {
		fmt.Println(cli.HelpMessage())
		os.Exit(0)
	}

	if cfg.ShowVersion {
		fmt.Println(cli.VersionString())
		os.Exit(0)
	}

	// --select-file: セレクターのみ実行し、結果をファイルに書き出す。
	// ポップアップ内から呼ばれる内部用フラグ。
	if cfg.SelectFileDest != "" {
		if err := runSelectFile(cfg.SelectFileDest); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// popup subcommand/flag: launch the preview inside a tmux display-popup.
	if cfg.PopupMode {
		if err := runPopup(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// When no file path was provided via CLI arguments, check the clipboard.
	// The clipboard takes lower priority than an explicit argument — if the
	// user passed a path, we never inspect the clipboard.
	if cfg.FilePath == "" {
		if clipPath := platform.GetClipboardFilePath(); clipPath != "" {
			cfg.FilePath = clipPath
		}
	}

	model := app.NewModel(cfg)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// runPopup validates the tmux environment and launches mdpop as a tmux
// display-popup overlay.
func runPopup(cfg *cli.Config) error {
	env, err := platform.DetectTmux()
	if err != nil {
		return err
	}

	if err := platform.CheckPopupSupport(env); err != nil {
		return err
	}

	// ファイルパスを解決: 引数 → クリップボード → セレクターポップアップの順で試行
	filePath := cfg.FilePath
	if filePath == "" {
		if clipPath := platform.GetClipboardFilePath(); clipPath != "" {
			filePath = clipPath
		}
	}
	if filePath == "" {
		// セレクター用ポップアップを開き、選択結果を一時ファイル経由で受け取る
		selected, err := runSelectorPopup(env)
		if err != nil {
			return err
		}
		if selected == "" {
			return nil // ユーザーがキャンセル
		}
		filePath = selected
	}

	// プレビュー用ポップアップをタイトル付きで開く
	opts := platform.DefaultPopupOptions()
	opts.Title = " mdpop: " + filepath.Base(filePath) + " "
	command := buildPopupCommand(filePath)

	return platform.OpenPopup(opts, command, env)
}

// runSelectorPopup はセレクター用のポップアップを開き、選択されたファイルパスを返す。
// ポップアップ内で mdpop --select-file が実行され、結果は一時ファイル経由で返される。
func runSelectorPopup(env *platform.TmuxEnv) (string, error) {
	tmpFile, err := os.CreateTemp("", "mdpop-sel-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(tmpPath)

	self := os.Args[0]
	selectCmd := self + " --select-file " + shellQuote(tmpPath)

	selectOpts := platform.DefaultPopupOptions()
	selectOpts.Title = " mdpop "
	if err := platform.OpenPopup(selectOpts, selectCmd, env); err != nil {
		return "", err
	}

	data, err := os.ReadFile(tmpPath)
	if err != nil {
		return "", nil // ファイルが書かれなかった＝キャンセル
	}
	return strings.TrimSpace(string(data)), nil
}

// selectorRunner はファイル選択のみを行う軽量な tea.Model ラッパー。
type selectorRunner struct {
	selector ui.SelectorModel
}

func (m selectorRunner) Init() tea.Cmd { return m.selector.Init() }

func (m selectorRunner) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.selector, cmd = m.selector.Update(msg)
	if m.selector.Quitting || m.selector.Chosen != "" {
		return m, tea.Quit
	}
	return m, cmd
}

func (m selectorRunner) View() string { return m.selector.View() }

// runSelectFile はセレクターを対話的に実行し、選択パスを destPath に書き出す。
// ポップアップ内から --select-file フラグで呼ばれる内部用関数。
func runSelectFile(destPath string) error {
	m := selectorRunner{selector: ui.NewSelectorModel(".")}
	p := tea.NewProgram(m, tea.WithAltScreen())
	result, err := p.Run()
	if err != nil {
		return err
	}
	chosen := result.(selectorRunner).selector.Chosen
	if chosen != "" {
		return os.WriteFile(destPath, []byte(chosen), 0644)
	}
	return nil
}

// buildPopupCommand constructs the shell command to run inside the popup.
// It re-invokes the current mdpop binary (argv[0]) so the same version is
// used, and file paths with spaces are safely shell-quoted.
func buildPopupCommand(filePath string) string {
	self := os.Args[0]
	if filePath == "" {
		return self
	}
	return self + " " + shellQuote(filePath)
}

// shellQuote wraps a string in single quotes and escapes any embedded single
// quotes (POSIX sh safe quoting).
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}
