package render

import (
	"strings"
	"testing"
)

func TestNewCodeRenderer(t *testing.T) {
	r := NewCodeRenderer(80)
	if r == nil {
		t.Fatal("NewCodeRenderer(80) returned nil")
	}
}

func TestRenderGo(t *testing.T) {
	r := NewCodeRenderer(80)
	src := `package main

import "fmt"

func main() {
	fmt.Println("hello world")
}
`
	out, err := r.Render(src, "Go")
	if err != nil {
		t.Fatalf("Render() returned error: %v", err)
	}
	if !strings.Contains(out, "hello world") {
		t.Errorf("Render() output does not contain source content 'hello world', got: %q", out)
	}
}

func TestRenderWithLineNumbers(t *testing.T) {
	r := NewCodeRenderer(80)
	src := `package main

func main() {}
`
	out, err := r.RenderWithLineNumbers(src, "Go")
	if err != nil {
		t.Fatalf("RenderWithLineNumbers() returned error: %v", err)
	}
	// Check that line numbers appear in the expected "   1 │" format
	if !strings.Contains(out, "1 \u2502") {
		t.Errorf("RenderWithLineNumbers() output does not contain line number '1 │', got: %q", out)
	}
	if !strings.Contains(out, "2 \u2502") {
		t.Errorf("RenderWithLineNumbers() output does not contain line number '2 │', got: %q", out)
	}
}

func TestDetectLanguageGo(t *testing.T) {
	got := DetectLanguage("main.go")
	if got != "Go" {
		t.Errorf("DetectLanguage(%q) = %q, want %q", "main.go", got, "Go")
	}
}

func TestDetectLanguagePy(t *testing.T) {
	got := DetectLanguage("script.py")
	if got != "Python" {
		t.Errorf("DetectLanguage(%q) = %q, want %q", "script.py", got, "Python")
	}
}

func TestDetectLanguageJs(t *testing.T) {
	got := DetectLanguage("index.js")
	if got != "JavaScript" {
		t.Errorf("DetectLanguage(%q) = %q, want %q", "index.js", got, "JavaScript")
	}
}

func TestDetectLanguageTs(t *testing.T) {
	got := DetectLanguage("app.ts")
	if got != "TypeScript" {
		t.Errorf("DetectLanguage(%q) = %q, want %q", "app.ts", got, "TypeScript")
	}
}

func TestDetectLanguageRs(t *testing.T) {
	got := DetectLanguage("main.rs")
	if got != "Rust" {
		t.Errorf("DetectLanguage(%q) = %q, want %q", "main.rs", got, "Rust")
	}
}

func TestDetectLanguageSh(t *testing.T) {
	got := DetectLanguage("build.sh")
	if got != "Bash" {
		t.Errorf("DetectLanguage(%q) = %q, want %q", "build.sh", got, "Bash")
	}
	gotBash := DetectLanguage("run.bash")
	if gotBash != "Bash" {
		t.Errorf("DetectLanguage(%q) = %q, want %q", "run.bash", gotBash, "Bash")
	}
}

func TestDetectLanguageYaml(t *testing.T) {
	got := DetectLanguage("config.yaml")
	if got != "YAML" {
		t.Errorf("DetectLanguage(%q) = %q, want %q", "config.yaml", got, "YAML")
	}
	gotYml := DetectLanguage("config.yml")
	if gotYml != "YAML" {
		t.Errorf("DetectLanguage(%q) = %q, want %q", "config.yml", gotYml, "YAML")
	}
}

func TestDetectLanguageJson(t *testing.T) {
	got := DetectLanguage("data.json")
	if got != "JSON" {
		t.Errorf("DetectLanguage(%q) = %q, want %q", "data.json", got, "JSON")
	}
}

func TestDetectLanguageUnknown(t *testing.T) {
	tests := []string{"file.txt", "noextension", "archive.tar.gz", "doc.pdf"}
	for _, path := range tests {
		got := DetectLanguage(path)
		if got != "" {
			t.Errorf("DetectLanguage(%q) = %q, want empty string", path, got)
		}
	}
}

func TestDetectFileTypeCode(t *testing.T) {
	codeFiles := []string{
		"main.go",
		"script.py",
		"index.js",
		"app.ts",
		"lib.rs",
		"build.sh",
		"run.bash",
		"config.yaml",
		"config.yml",
		"data.json",
	}
	for _, path := range codeFiles {
		got := DetectFileType(path)
		if got != FileTypeCode {
			t.Errorf("DetectFileType(%q) = %v, want FileTypeCode (%v)", path, got, FileTypeCode)
		}
	}
}

func TestRenderUnknownLanguage(t *testing.T) {
	r := NewCodeRenderer(80)
	src := "hello world plain text\n"
	out, err := r.Render(src, "")
	if err != nil {
		t.Fatalf("Render() with empty language returned error: %v", err)
	}
	if !strings.Contains(out, "hello world plain text") {
		t.Errorf("Render() with empty language does not contain source content, got: %q", out)
	}
}

func TestRenderMultipleLanguages(t *testing.T) {
	r := NewCodeRenderer(80)

	testCases := []struct {
		lang string
		src  string
	}{
		{"Python", "def hello():\n    print('hello')\n"},
		{"JavaScript", "function hello() { console.log('hello'); }\n"},
		{"TypeScript", "function hello(): void { console.log('hello'); }\n"},
		{"Rust", "fn main() { println!(\"hello\"); }\n"},
		{"Bash", "#!/bin/bash\necho hello\n"},
		{"YAML", "key: value\nlist:\n  - item1\n"},
		{"JSON", "{\"key\": \"value\"}\n"},
	}

	for _, tc := range testCases {
		t.Run(tc.lang, func(t *testing.T) {
			out, err := r.Render(tc.src, tc.lang)
			if err != nil {
				t.Fatalf("Render(%q) returned error: %v", tc.lang, err)
			}
			if len(out) == 0 {
				t.Errorf("Render(%q) returned empty output", tc.lang)
			}
		})
	}
}

func TestRenderWithLineNumbersMultipleLines(t *testing.T) {
	r := NewCodeRenderer(80)
	src := "line1\nline2\nline3\n"
	out, err := r.RenderWithLineNumbers(src, "")
	if err != nil {
		t.Fatalf("RenderWithLineNumbers() returned error: %v", err)
	}
	// Verify all three line numbers appear
	for _, num := range []string{"1 \u2502", "2 \u2502", "3 \u2502"} {
		if !strings.Contains(out, num) {
			t.Errorf("RenderWithLineNumbers() output missing line number marker %q, got: %q", num, out)
		}
	}
}
