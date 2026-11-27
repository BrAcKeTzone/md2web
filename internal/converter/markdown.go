package converter

import (
	"bytes"
	"fmt"

	treeblood "github.com/wyatt915/goldmark-treeblood"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	goldmarkhtml "github.com/yuin/goldmark/renderer/html"
)

var markdownParser = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		extension.Footnote,
		treeblood.MathML(),
		highlighting.NewHighlighting(
			highlighting.WithStyle("github"),
		),
	),
	goldmark.WithRendererOptions(
		goldmarkhtml.WithUnsafe(),
	),
)

func Convert(source []byte) (string, error) {
	// Normalize LaTeX delimiters for the TreeBlood extension.
	normalizedSource := normalizeMathDelimiters(source)

	var output bytes.Buffer

	if err := markdownParser.Convert(normalizedSource, &output); err != nil {
		return "", fmt.Errorf("failed to render Markdown: %w", err)
	}

	return output.String(), nil
}

// normalizeMathDelimiters adjusts single-backslash AMS delimiters
// to the delimiter format expected by the current TreeBlood extension.
//
// It does not modify fenced code blocks or inline code spans.
func normalizeMathDelimiters(source []byte) []byte {
	lines := bytes.SplitAfter(source, []byte("\n"))

	var output bytes.Buffer

	var fenceChar byte
	fenceLength := 0
	inlineCodeTicks := 0

	for _, line := range lines {
		// Preserve fenced code blocks without modifying their contents.
		if fenceChar != 0 {
			output.Write(line)

			if isClosingFence(line, fenceChar, fenceLength) {
				fenceChar = 0
				fenceLength = 0
			}

			continue
		}

		// Detect fenced code block openings.
		if inlineCodeTicks == 0 {
			char, length, ok := detectOpeningFence(line)

			if ok {
				fenceChar = char
				fenceLength = length

				output.Write(line)
				continue
			}
		}

		// Normalize mathematical delimiters outside code blocks.
		output.Write(normalizeMathLine(line, &inlineCodeTicks))
	}

	return output.Bytes()
}

// normalizeMathLine converts single-backslash AMS delimiters
// into the two-backslash format expected by TreeBlood.
func normalizeMathLine(line []byte, inlineCodeTicks *int) []byte {
	var output bytes.Buffer

	for i := 0; i < len(line); {
		// Track inline code spans using backtick delimiters.
		if line[i] == '`' {
			start := i

			for i < len(line) && line[i] == '`' {
				i++
			}

			tickCount := i - start

			if *inlineCodeTicks == 0 {
				*inlineCodeTicks = tickCount
			} else if tickCount == *inlineCodeTicks {
				*inlineCodeTicks = 0
			}

			output.Write(line[start:i])
			continue
		}

		// Handle consecutive backslashes.
		if line[i] == '\\' {
			start := i

			for i < len(line) && line[i] == '\\' {
				i++
			}

			backslashCount := i - start

			// Do not alter escaped backticks.
			if i < len(line) &&
				line[i] == '`' &&
				backslashCount%2 == 1 {
				output.Write(line[start:i])
				continue
			}

			// Only normalize math delimiters outside inline code.
			if *inlineCodeTicks == 0 &&
				backslashCount == 1 &&
				i < len(line) &&
				isMathDelimiter(line[i]) {
				output.WriteString(`\\`)
				continue
			}

			output.Write(line[start:i])
			continue
		}

		output.WriteByte(line[i])
		i++
	}

	return output.Bytes()
}

func isMathDelimiter(char byte) bool {
	return char == '(' ||
		char == ')' ||
		char == '[' ||
		char == ']'
}

// detectOpeningFence identifies Markdown fenced code block openings.
func detectOpeningFence(line []byte) (byte, int, bool) {
	i := 0

	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}

	if i >= len(line) {
		return 0, 0, false
	}

	char := line[i]

	if char != '`' && char != '~' {
		return 0, 0, false
	}

	start := i

	for i < len(line) && line[i] == char {
		i++
	}

	length := i - start

	if length < 3 {
		return 0, 0, false
	}

	// CommonMark does not allow backticks in a backtick fence's info string.
	if char == '`' && bytes.Contains(line[i:], []byte("`")) {
		return 0, 0, false
	}

	return char, length, true
}

// isClosingFence identifies the closing line of a fenced code block.
func isClosingFence(line []byte, char byte, minimumLength int) bool {
	i := 0

	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}

	start := i

	for i < len(line) && line[i] == char {
		i++
	}

	if i-start < minimumLength {
		return false
	}

	// A closing fence may only contain trailing whitespace.
	for i < len(line) {
		if line[i] != ' ' &&
			line[i] != '\t' &&
			line[i] != '\r' &&
			line[i] != '\n' {
			return false
		}

		i++
	}

	return true
}
