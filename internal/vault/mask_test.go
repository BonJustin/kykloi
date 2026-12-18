package vault

import (
	"strings"
	"testing"
)

func TestMaskInlineCodeSpans(t *testing.T) {
	text := "Hello `foo` and ``bar ` baz`` and not code"
	masked := MaskInlineCodeSpans(text)

	if len(masked) != len(text) {
		t.Fatalf("length mismatch: expected %d, got %d", len(text), len(masked))
	}

	expected := "Hello       and               and not code"
	if masked != expected {
		t.Fatalf("expected %q, got %q", expected, masked)
	}
}

func TestMaskInlineCodeUnclosedBacktick(t *testing.T) {
	text := "Command `git status and another `valid` span"
	masked := MaskInlineCodeSpans(text)

	if len(masked) != len(text) {
		t.Fatalf("length mismatch")
	}

	// Unclosed backtick on the left remains intact; closed span on the right is masked
	expected := "Command `git status and another        span"
	if masked != expected {
		t.Fatalf("expected %q, got %q", expected, masked)
	}
}

func TestMaskCodeAndDelimitersPreservesLengthAndNewlines(t *testing.T) {
	content := "# Heading\n\n" +
		"Text with `inline code` and [valid link](target.md).\n\n" +
		"```python\n" +
		"def foo():\n" +
		"    # [fake link](fake.md)\n" +
		"    return True\n" +
		"```\n\n" +
		"~~~text\n" +
		"Another block [also fake](skip.md)\n" +
		"~~~\n\n" +
		"<!-- HTML comment with [link](hidden.md) -->\n" +
		"Trailing text.\n"

	masked := MaskCodeAndDelimiters(content)

	// 1. Length preservation
	if len(masked) != len(content) {
		t.Fatalf("length mismatch: expected %d, got %d", len(content), len(masked))
	}

	// 2. Line count preservation
	contentLines := strings.Split(content, "\n")
	maskedLines := strings.Split(masked, "\n")
	if len(maskedLines) != len(contentLines) {
		t.Fatalf("line count mismatch: expected %d, got %d", len(contentLines), len(maskedLines))
	}

	// 3. Newline positions preservation
	for i := 0; i < len(content); i++ {
		if content[i] == '\n' && masked[i] != '\n' {
			t.Fatalf("newline missing at index %d", i)
		}
		if content[i] != '\n' && masked[i] == '\n' {
			t.Fatalf("unexpected newline at index %d", i)
		}
	}

	// 4. Content assertions
	if !strings.Contains(masked, "[valid link](target.md)") {
		t.Fatalf("expected valid link to be preserved")
	}
	if strings.Contains(masked, "inline code") {
		t.Fatalf("expected inline code to be masked")
	}
	if strings.Contains(masked, "[fake link](fake.md)") {
		t.Fatalf("expected fenced code content to be masked")
	}
	if strings.Contains(masked, "[also fake](skip.md)") {
		t.Fatalf("expected tilde fenced code content to be masked")
	}
	if strings.Contains(masked, "[link](hidden.md)") {
		t.Fatalf("expected HTML comment to be masked")
	}
}

func TestMaskCRLFPreservation(t *testing.T) {
	content := "Line 1\r\n```go\r\ncode\r\n```\r\nLine 2\r\n"
	masked := MaskCodeAndDelimiters(content)

	if len(masked) != len(content) {
		t.Fatalf("length mismatch on CRLF text")
	}
	if !strings.Contains(masked, "\r\n") {
		t.Fatalf("expected CRLF line endings to be preserved")
	}
	if strings.Contains(masked, "code") {
		t.Fatalf("expected fenced code to be masked")
	}
}

func TestUnclosedCodeFenceMasksToEOF(t *testing.T) {
	content := "Normal text\n```go\ncode line 1\ncode line 2"
	masked := MaskCodeAndDelimiters(content)

	if len(masked) != len(content) {
		t.Fatalf("length mismatch: expected %d, got %d", len(content), len(masked))
	}
	if strings.Contains(masked, "code line") {
		t.Fatalf("expected unclosed code fence to be masked until EOF")
	}
	if !strings.Contains(masked, "Normal text") {
		t.Fatalf("expected text before fence to remain intact")
	}
}
