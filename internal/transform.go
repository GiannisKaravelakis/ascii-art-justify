package internal

import (
	"strings"
)

type Block struct {
	Lines []string
	Width int
}

// TransformAndAlign transforms the input text to ASCII art and aligns it
func TransformAndAlign(input string, asciiMap map[rune][]string, width int, align string) string {
	textLines := strings.Split(input, "\\n")
	var out strings.Builder

	for _, line := range textLines {
		var rendered []string
		if align == "justify" {
			rendered = renderJustifyLine(line, asciiMap, width)
		} else {
			block := renderLine(line, asciiMap)
			rendered = alignBlock(block, width, align)
		}

		for _, row := range rendered {
			out.WriteString(row)
			out.WriteByte('\n')
		}
	}

	return out.String()
}

// alignBlock applies left/right/center alignment to a block
func alignBlock(block Block, width int, align string) []string {
	pad := width - block.Width
	if pad < 0 {
		pad = 0
	}

	left, right := 0, 0
	switch align {
	case "right":
		left = pad
	case "center":
		left = pad / 2
		right = pad - left
	default: // left
		right = pad
	}

	out := make([]string, len(block.Lines))
	for i, line := range block.Lines {
		out[i] = strings.Repeat(" ", left) + line + strings.Repeat(" ", right)
	}
	return out
}

// renderJustifyLine renders a line using justification
func renderJustifyLine(line string, asciiMap map[rune][]string, width int) []string {
	words := strings.Fields(line)
	if len(words) == 0 {
		// empty line
		return make([]string, 8)
	}

	// Render each word as a block
	var blocks []Block
	totalWidth := 0
	for _, w := range words {
		b := renderWord(w, asciiMap)
		blocks = append(blocks, b)
		totalWidth += b.Width
	}

	gaps := len(blocks) - 1
	spaceTotal := width - totalWidth
	if spaceTotal < gaps {
		spaceTotal = gaps // minimal 1 space per gap
	}
	baseSpace := 0
	extra := 0
	if gaps > 0 {
		baseSpace = spaceTotal / gaps
		extra = spaceTotal % gaps
	}

	out := make([]string, 8)
	for row := 0; row < 8; row++ {
		var lineBuilder strings.Builder
		for i, b := range blocks {
			lineBuilder.WriteString(b.Lines[row])
			if i < gaps {
				spaces := baseSpace
				if extra > 0 {
					spaces++
					extra--
				}
				lineBuilder.WriteString(strings.Repeat(" ", spaces))
			}
		}
		out[row] = lineBuilder.String()
	}
	return out
}

// renderWord renders a single word (or sequence of runes) as a block
func renderWord(word string, asciiMap map[rune][]string) Block {
	lines := make([]string, 8)

	for i := 0; i < 8; i++ {
		var row strings.Builder
		for _, ch := range word {
			rows := asciiMap[ch]
			if rows == nil {
				continue
			}
			row.WriteString(rows[i])
		}
		lines[i] = row.String()
	}

	width := 0
	for _, l := range lines {
		if len(l) > width {
			width = len(l)
		}
	}

	return Block{
		Lines: lines,
		Width: width,
	}
}

// renderLine renders a full line including spaces as a single block
func renderLine(line string, asciiMap map[rune][]string) Block {
	return renderWord(line, asciiMap)
}
