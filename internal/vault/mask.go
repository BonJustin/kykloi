package vault

import (
	"regexp"
	"strings"
)

var (
	// htmlCommentRegex matches HTML comments across single and multiple lines.
	htmlCommentRegex = regexp.MustCompile(`(?s)<!--.*?-->`)
)

// MaskCodeAndDelimiters replaces fenced code blocks (``` and ~~~), HTML comments (<!-- -->),
// and inline code spans (`) with spaces while strictly preserving exact byte lengths,
// byte offsets, and newline positions.
//
// This enables downstream parsers (such as link extraction and citation auditing)
// to accurately extract offsets that map 1:1 with the original markdown document.
func MaskCodeAndDelimiters(content string) string {
	if content == "" {
		return ""
	}

	buf := []byte(content)

	// Step 1: Mask fenced code blocks (``` or ~~~)
	maskFencedCodeBlocks(buf)

	// Step 2: Mask HTML comments (<!-- ... -->)
	maskHTMLComments(buf)

	// Step 3: Mask inline code spans per line
	maskInlineCodeSpans(buf)

	return string(buf)
}

// MaskInlineCodeSpans replaces contents and delimiters of inline code spans with whitespace.
// Inline code spans are evaluated line-by-line according to CommonMark delimiter matching,
// preventing unclosed backticks on one line from invalidating subsequent lines.
func MaskInlineCodeSpans(text string) string {
	if !strings.Contains(text, "`") {
		return text
	}

	buf := []byte(text)
	maskInlineCodeSpans(buf)
	return string(buf)
}

// maskFencedCodeBlocks identifies fenced code blocks (``` or ~~~) and overwrites
// their delimiters and contents with spaces, strictly preserving newline characters.
func maskFencedCodeBlocks(buf []byte) {
	n := len(buf)
	inFenced := false
	var fenceChar byte
	fenceLen := 0

	lineStart := 0
	for lineStart < n {
		lineEnd := lineStart
		for lineEnd < n && buf[lineEnd] != '\n' {
			lineEnd++
		}
		if lineEnd < n && buf[lineEnd] == '\n' {
			lineEnd++
		}

		// Content boundary excluding trailing \r and \n
		contentEnd := lineEnd
		for contentEnd > lineStart && (buf[contentEnd-1] == '\n' || buf[contentEnd-1] == '\r') {
			contentEnd--
		}

		lineStr := string(buf[lineStart:contentEnd])
		stripped := strings.TrimSpace(lineStr)

		if !inFenced {
			if fChar, fLen, ok := parseFenceOpener(stripped); ok {
				inFenced = true
				fenceChar = fChar
				fenceLen = fLen

				// Mask opening fence line completely (excluding newlines)
				for p := lineStart; p < contentEnd; p++ {
					buf[p] = ' '
				}
			}
		} else {
			// Mask interior or closing fence line completely (excluding newlines)
			for p := lineStart; p < contentEnd; p++ {
				buf[p] = ' '
			}

			if isClosingFence(stripped, fenceChar, fenceLen) {
				inFenced = false
			}
		}

		lineStart = lineEnd
	}
}

// parseFenceOpener checks if a line begins with at least three consecutive
// backticks (`) or tildes (~). CommonMark disallows backticks in the info string
// of backtick fences.
func parseFenceOpener(stripped string) (byte, int, bool) {
	if len(stripped) < 3 {
		return 0, 0, false
	}
	fChar := stripped[0]
	if fChar != '`' && fChar != '~' {
		return 0, 0, false
	}

	count := 0
	for i := 0; i < len(stripped) && stripped[i] == fChar; i++ {
		count++
	}
	if count < 3 {
		return 0, 0, false
	}

	// CommonMark: backtick fence info strings cannot contain backticks
	if fChar == '`' && strings.ContainsRune(stripped[count:], '`') {
		return 0, 0, false
	}

	return fChar, count, true
}

// isClosingFence checks if a line closes the active fence block.
// CommonMark requires at least fenceLen matching characters and prohibits an info string.
func isClosingFence(stripped string, fenceChar byte, fenceLen int) bool {
	if len(stripped) < fenceLen {
		return false
	}

	count := 0
	for i := 0; i < len(stripped) && stripped[i] == fenceChar; i++ {
		count++
	}
	if count < fenceLen {
		return false
	}

	// Must contain only optional trailing whitespace, no info string
	rest := strings.TrimSpace(stripped[count:])
	return rest == ""
}

// maskHTMLComments matches all <!-- ... --> patterns and blanks all characters
// within them except newlines.
func maskHTMLComments(buf []byte) {
	matches := htmlCommentRegex.FindAllIndex(buf, -1)
	for _, m := range matches {
		start, end := m[0], m[1]
		for p := start; p < end; p++ {
			if buf[p] != '\r' && buf[p] != '\n' {
				buf[p] = ' '
			}
		}
	}
}

// maskInlineCodeSpans iterates over the buffer line by line and masks inline code spans.
func maskInlineCodeSpans(buf []byte) {
	n := len(buf)
	lineStart := 0
	for lineStart < n {
		lineEnd := lineStart
		for lineEnd < n && buf[lineEnd] != '\n' {
			lineEnd++
		}
		if lineEnd < n && buf[lineEnd] == '\n' {
			lineEnd++
		}

		contentEnd := lineEnd
		for contentEnd > lineStart && (buf[contentEnd-1] == '\n' || buf[contentEnd-1] == '\r') {
			contentEnd--
		}

		maskInlineCodeLine(buf[lineStart:contentEnd])

		lineStart = lineEnd
	}
}

// maskInlineCodeLine scans a single line and replaces contents and delimiters
// of inline code spans with spaces. Enforces equal-length delimiter matching.
func maskInlineCodeLine(line []byte) {
	n := len(line)
	i := 0
	for i < n {
		if line[i] == '`' {
			start := i
			for i < n && line[i] == '`' {
				i++
			}
			delimLen := i - start

			// Find matching closing delimiter run of equal length
			end := findMatchingBackticks(line, i, delimLen)
			if end != -1 {
				totalEnd := end + delimLen
				for p := start; p < totalEnd; p++ {
					line[p] = ' '
				}
				i = totalEnd
			}
		} else {
			i++
		}
	}
}

// findMatchingBackticks searches for the next delimiter run consisting of
// exactly delimLen backticks.
func findMatchingBackticks(line []byte, start int, delimLen int) int {
	n := len(line)
	i := start
	for i < n {
		if line[i] == '`' {
			runStart := i
			for i < n && line[i] == '`' {
				i++
			}
			runLen := i - runStart
			if runLen == delimLen {
				return runStart
			}
		} else {
			i++
		}
	}
	return -1
}
