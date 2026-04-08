package ui

import (
	"os"
	"path/filepath"
	"testing"
)

// createTempFiles は t.TempDir() 配下に指定ファイルを作成するヘルパー。
func createTempFiles(t *testing.T, files []string) string {
	t.Helper()
	root := t.TempDir()
	for _, f := range files {
		path := filepath.Join(root, f)
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("MkdirAll(%q): %v", dir, err)
		}
		if err := os.WriteFile(path, []byte("content"), 0644); err != nil {
			t.Fatalf("WriteFile(%q): %v", path, err)
		}
	}
	return root
}

func TestScanFiles_Tier1FilesFirst(t *testing.T) {
	root := createTempFiles(t, []string{
		"notes.txt",
		"README.md",
		"main.go",
		"data.csv",
		"config.json",
	})

	entries, err := ScanFiles(root)
	if err != nil {
		t.Fatalf("ScanFiles error: %v", err)
	}

	// tier 1 ファイルが先に来ることを確認
	var tier1Paths []string
	var tier2Paths []string
	for _, e := range entries {
		if e.Tier == 1 {
			tier1Paths = append(tier1Paths, e.Path)
		} else {
			tier2Paths = append(tier2Paths, e.Path)
		}
	}

	// tier1 ファイルは README.md, config.json, main.go の3つ
	if len(tier1Paths) != 3 {
		t.Errorf("tier1 count = %d, want 3 (got %v)", len(tier1Paths), tier1Paths)
	}

	// tier2 ファイルは data.csv, notes.txt の2つ
	if len(tier2Paths) != 2 {
		t.Errorf("tier2 count = %d, want 2 (got %v)", len(tier2Paths), tier2Paths)
	}

	// entries の前半が全て tier1 であることを確認
	for i, e := range entries {
		if i < len(tier1Paths) && e.Tier != 1 {
			t.Errorf("entries[%d] should be tier1, got tier%d (%s)", i, e.Tier, e.Path)
		}
		if i >= len(tier1Paths) && e.Tier != 2 {
			t.Errorf("entries[%d] should be tier2, got tier%d (%s)", i, e.Tier, e.Path)
		}
	}
}

func TestScanFiles_AlphabeticalWithinTier(t *testing.T) {
	root := createTempFiles(t, []string{
		"z_file.md",
		"a_file.md",
		"m_file.md",
	})

	entries, err := ScanFiles(root)
	if err != nil {
		t.Fatalf("ScanFiles error: %v", err)
	}

	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}

	// アルファベット順: a, m, z
	if entries[0].Path != "a_file.md" {
		t.Errorf("entries[0] = %q, want a_file.md", entries[0].Path)
	}
	if entries[1].Path != "m_file.md" {
		t.Errorf("entries[1] = %q, want m_file.md", entries[1].Path)
	}
	if entries[2].Path != "z_file.md" {
		t.Errorf("entries[2] = %q, want z_file.md", entries[2].Path)
	}
}

func TestScanFiles_ExcludesDotDirectories(t *testing.T) {
	root := createTempFiles(t, []string{
		"visible.md",
		".hidden/secret.md",
		".git/config",
	})

	entries, err := ScanFiles(root)
	if err != nil {
		t.Fatalf("ScanFiles error: %v", err)
	}

	// ドットディレクトリ内のファイルは除外される
	if len(entries) != 1 {
		t.Errorf("expected 1 entry (only visible.md), got %d: %v", len(entries), entries)
	}
	if len(entries) > 0 && entries[0].Path != "visible.md" {
		t.Errorf("entries[0] = %q, want visible.md", entries[0].Path)
	}
}

func TestScanFiles_ExcludesBinaryExtensions(t *testing.T) {
	root := createTempFiles(t, []string{
		"main.go",
		"binary.exe",
		"lib.so",
		"image.png",
		"archive.zip",
	})

	entries, err := ScanFiles(root)
	if err != nil {
		t.Fatalf("ScanFiles error: %v", err)
	}

	// バイナリ拡張子は除外され、main.go のみ残る
	if len(entries) != 1 {
		t.Errorf("expected 1 entry (only main.go), got %d: %v", len(entries), entries)
	}
	if len(entries) > 0 && entries[0].Path != "main.go" {
		t.Errorf("entries[0] = %q, want main.go", entries[0].Path)
	}
}

func TestScanFiles_RecursiveScan(t *testing.T) {
	root := createTempFiles(t, []string{
		"README.md",
		"internal/app/model.go",
		"internal/cli/cli.go",
		"cmd/main.go",
	})

	entries, err := ScanFiles(root)
	if err != nil {
		t.Fatalf("ScanFiles error: %v", err)
	}

	if len(entries) != 4 {
		t.Errorf("expected 4 entries, got %d: %v", len(entries), entries)
	}

	// パスが相対パスであることを確認
	for _, e := range entries {
		if filepath.IsAbs(e.Path) {
			t.Errorf("path should be relative, got absolute: %q", e.Path)
		}
	}
}

func TestScanFiles_EmptyDirectory(t *testing.T) {
	root := t.TempDir()

	entries, err := ScanFiles(root)
	if err != nil {
		t.Fatalf("ScanFiles error: %v", err)
	}

	if len(entries) != 0 {
		t.Errorf("expected 0 entries for empty dir, got %d", len(entries))
	}
}

func TestScanFiles_AllTier1Extensions(t *testing.T) {
	tier1Files := []string{
		"file.md",
		"file.go",
		"file.py",
		"file.js",
		"file.ts",
		"file.rs",
		"file.sh",
		"file.yaml",
		"file.yml",
		"file.json",
	}
	root := createTempFiles(t, tier1Files)

	entries, err := ScanFiles(root)
	if err != nil {
		t.Fatalf("ScanFiles error: %v", err)
	}

	if len(entries) != len(tier1Files) {
		t.Errorf("expected %d tier1 entries, got %d", len(tier1Files), len(entries))
	}
	for _, e := range entries {
		if e.Tier != 1 {
			t.Errorf("file %q should be tier1, got tier%d", e.Path, e.Tier)
		}
	}
}

func TestScanFiles_FileEntryHasCorrectTier(t *testing.T) {
	root := createTempFiles(t, []string{
		"README.md", // tier 1
		"notes.txt", // tier 2
	})

	entries, err := ScanFiles(root)
	if err != nil {
		t.Fatalf("ScanFiles error: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	// README.md は tier1 (先に来る)
	if entries[0].Path != "README.md" || entries[0].Tier != 1 {
		t.Errorf("entries[0] = {%s, tier%d}, want {README.md, tier1}", entries[0].Path, entries[0].Tier)
	}
	// notes.txt は tier2 (後に来る)
	if entries[1].Path != "notes.txt" || entries[1].Tier != 2 {
		t.Errorf("entries[1] = {%s, tier%d}, want {notes.txt, tier2}", entries[1].Path, entries[1].Tier)
	}
}

func TestScanFilesCmd_ReturnsCmdThatSendsMsg(t *testing.T) {
	root := createTempFiles(t, []string{"test.md"})

	cmd := ScanFilesCmd(root)
	if cmd == nil {
		t.Fatal("ScanFilesCmd should return a non-nil Cmd")
	}

	// Cmd を実行して FilesScannedMsg が返ることを確認
	msg := cmd()
	scanned, ok := msg.(FilesScannedMsg)
	if !ok {
		t.Fatalf("expected FilesScannedMsg, got %T", msg)
	}
	if len(scanned.Files) != 1 {
		t.Errorf("expected 1 file, got %d", len(scanned.Files))
	}
	if scanned.Files[0].Path != "test.md" {
		t.Errorf("file path = %q, want test.md", scanned.Files[0].Path)
	}
}
