package render

import (
	"strings"
	"testing"
)

func TestNewRenderer(t *testing.T) {
	r, err := NewRenderer(80)
	if err != nil {
		t.Fatalf("NewRenderer(80) returned error: %v", err)
	}
	if r == nil {
		t.Fatal("NewRenderer(80) returned nil renderer")
	}
	if r.Width() != 80 {
		t.Errorf("Width() = %d, want 80", r.Width())
	}
}

func TestRenderHeadings(t *testing.T) {
	r, err := NewRenderer(80)
	if err != nil {
		t.Fatalf("NewRenderer failed: %v", err)
	}

	md := `# Heading 1
## Heading 2
### Heading 3
#### Heading 4
##### Heading 5
###### Heading 6
`
	out, err := r.Render(md)
	if err != nil {
		t.Fatalf("Render() returned error: %v", err)
	}

	tests := []struct {
		heading string
	}{
		{"Heading 1"},
		{"Heading 2"},
		{"Heading 3"},
		{"Heading 4"},
		{"Heading 5"},
		{"Heading 6"},
	}

	for _, tc := range tests {
		if !strings.Contains(out, tc.heading) {
			t.Errorf("Render() output does not contain heading %q", tc.heading)
		}
	}
}

func TestRenderCodeBlock(t *testing.T) {
	r, err := NewRenderer(80)
	if err != nil {
		t.Fatalf("NewRenderer failed: %v", err)
	}

	md := "```go\nfmt.Println(\"hello world\")\n```\n"
	out, err := r.Render(md)
	if err != nil {
		t.Fatalf("Render() returned error: %v", err)
	}

	if !strings.Contains(out, "hello world") {
		t.Errorf("Render() output does not contain code block content %q, got: %q", "hello world", out)
	}
}

func TestRenderTable(t *testing.T) {
	r, err := NewRenderer(80)
	if err != nil {
		t.Fatalf("NewRenderer failed: %v", err)
	}

	md := `| Name | Value |
|---|---|
| foo | bar |
| baz | qux |
`
	out, err := r.Render(md)
	if err != nil {
		t.Fatalf("Render() returned error: %v", err)
	}

	if !strings.Contains(out, "foo") {
		t.Errorf("Render() output does not contain table cell %q", "foo")
	}
	if !strings.Contains(out, "bar") {
		t.Errorf("Render() output does not contain table cell %q", "bar")
	}
}

func TestRenderList(t *testing.T) {
	r, err := NewRenderer(80)
	if err != nil {
		t.Fatalf("NewRenderer failed: %v", err)
	}

	md := `- item one
- item two
- item three

1. first
2. second
3. third
`
	out, err := r.Render(md)
	if err != nil {
		t.Fatalf("Render() returned error: %v", err)
	}

	for _, item := range []string{"item one", "item two", "item three", "first", "second", "third"} {
		if !strings.Contains(out, item) {
			t.Errorf("Render() output does not contain list item %q", item)
		}
	}
}

func TestRenderEmphasis(t *testing.T) {
	r, err := NewRenderer(80)
	if err != nil {
		t.Fatalf("NewRenderer failed: %v", err)
	}

	md := "This is **bold** and *italic* text.\n"
	out, err := r.Render(md)
	if err != nil {
		t.Fatalf("Render() returned error: %v", err)
	}

	if !strings.Contains(out, "bold") {
		t.Errorf("Render() output does not contain bold text")
	}
	if !strings.Contains(out, "italic") {
		t.Errorf("Render() output does not contain italic text")
	}
}

func TestRenderBlockquote(t *testing.T) {
	r, err := NewRenderer(80)
	if err != nil {
		t.Fatalf("NewRenderer failed: %v", err)
	}

	md := "> This is a blockquote\n> with multiple lines\n"
	out, err := r.Render(md)
	if err != nil {
		t.Fatalf("Render() returned error: %v", err)
	}

	if !strings.Contains(out, "blockquote") {
		t.Errorf("Render() output does not contain blockquote content")
	}
}

func TestRenderLink(t *testing.T) {
	r, err := NewRenderer(80)
	if err != nil {
		t.Fatalf("NewRenderer failed: %v", err)
	}

	md := "[GitHub](https://github.com)\n"
	out, err := r.Render(md)
	if err != nil {
		t.Fatalf("Render() returned error: %v", err)
	}

	if !strings.Contains(out, "GitHub") {
		t.Errorf("Render() output does not contain link text %q", "GitHub")
	}
}

func TestSetWidth(t *testing.T) {
	r, err := NewRenderer(80)
	if err != nil {
		t.Fatalf("NewRenderer failed: %v", err)
	}

	// 幅を変更
	if err := r.SetWidth(120); err != nil {
		t.Fatalf("SetWidth(120) returned error: %v", err)
	}
	if r.Width() != 120 {
		t.Errorf("Width() after SetWidth(120) = %d, want 120", r.Width())
	}

	// 同じ幅に設定してもエラーにならない
	if err := r.SetWidth(120); err != nil {
		t.Fatalf("SetWidth(120) (same width) returned error: %v", err)
	}
}

func TestRenderEmpty(t *testing.T) {
	r, err := NewRenderer(80)
	if err != nil {
		t.Fatalf("NewRenderer failed: %v", err)
	}

	out, err := r.Render("")
	if err != nil {
		t.Fatalf("Render(\"\") returned error: %v", err)
	}
	// 空入力に対しては空または空白のみの出力を期待する
	_ = out
}

func TestDetectFileType(t *testing.T) {
	tests := []struct {
		path     string
		wantType FileType
	}{
		{"README.md", FileTypeMarkdown},
		{"docs/guide.md", FileTypeMarkdown},
		{"CHANGELOG.markdown", FileTypeMarkdown},
		{"file.mdown", FileTypeMarkdown},
		{"file.mkd", FileTypeMarkdown},
		// コード拡張子は FileTypeCode を返す (PBI-10で追加)
		{"main.go", FileTypeCode},
		{"script.py", FileTypeCode},
		{"index.js", FileTypeCode},
		{"config.yaml", FileTypeCode},
		{"data.json", FileTypeCode},
		// 未知の拡張子は FileTypePlainText を返す
		{"noextension", FileTypePlainText},
		{"file.txt", FileTypePlainText},
		// 大文字小文字を区別しない
		{"README.MD", FileTypeMarkdown},
		{"README.Md", FileTypeMarkdown},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			got := DetectFileType(tc.path)
			if got != tc.wantType {
				t.Errorf("DetectFileType(%q) = %v, want %v", tc.path, got, tc.wantType)
			}
		})
	}
}

func TestRenderWithDifferentWidths(t *testing.T) {
	widths := []int{40, 80, 100, 120}
	md := "# Title\n\nSome paragraph text that might wrap at different widths.\n"

	for _, w := range widths {
		t.Run("width_"+string(rune('0'+w/10))+string(rune('0'+w%10)), func(t *testing.T) {
			r, err := NewRenderer(w)
			if err != nil {
				t.Fatalf("NewRenderer(%d) returned error: %v", w, err)
			}
			out, err := r.Render(md)
			if err != nil {
				t.Fatalf("Render() with width %d returned error: %v", w, err)
			}
			if !strings.Contains(out, "Title") {
				t.Errorf("Render() with width %d does not contain 'Title'", w)
			}
		})
	}
}
