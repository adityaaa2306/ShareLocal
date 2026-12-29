package qr

import "strings"

// Terminal renders two rows of modules per character cell. Set both colors
// explicitly so a dark terminal theme doesn't invert the code or its border.
func Terminal(link string) (string, error) {
	cells, err := encode(link)
	if err != nil {
		return "", err
	}
	const quiet = 4
	n := len(cells)
	dark := func(x, y int) bool {
		return x >= 0 && x < n && y >= 0 && y < n && cells[y][x]
	}
	var b strings.Builder
	for y := -quiet; y < n+quiet; y += 2 {
		b.WriteString("\x1b[30;107m")
		for x := -quiet; x < n+quiet; x++ {
			top, bottom := dark(x, y), dark(x, y+1)
			switch {
			case top && bottom:
				b.WriteRune('█')
			case top:
				b.WriteRune('▀')
			case bottom:
				b.WriteRune('▄')
			default:
				b.WriteByte(' ')
			}
		}
		b.WriteString("\x1b[0m\n")
	}
	return b.String(), nil
}
