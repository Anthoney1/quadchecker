package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

func main() {
	data, _ := io.ReadAll(os.Stdin)
	input := string(data)

	input = strings.TrimRight(input, "\n")

	if input == "" {
		fmt.Println("Not a quad function")
		return
	}

	lines := strings.Split(input, "\n")
	h := len(lines)
	w := len(lines[0])

	// If lines have inconsistent widths → invalid
	for _, l := range lines {
		if len(l) != w {
			fmt.Println("Not a quad function")
			return
		}
	}

	results := []string{}

	if quadA(w, h) == input {
		results = append(results, fmt.Sprintf("[quadA] [%d] [%d]", w, h))
	}
	if quadB(w, h) == input {
		results = append(results, fmt.Sprintf("[quadB] [%d] [%d]", w, h))
	}
	if quadC(w, h) == input {
		results = append(results, fmt.Sprintf("[quadC] [%d] [%d]", w, h))
	}
	if quadD(w, h) == input {
		results = append(results, fmt.Sprintf("[quadD] [%d] [%d]", w, h))
	}
	if quadE(w, h) == input {
		results = append(results, fmt.Sprintf("[quadE] [%d] [%d]", w, h))
	}

	if len(results) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	sort.Strings(results)
	fmt.Println(strings.Join(results, " || "))
}

// -----------------------
//    QUAD GENERATORS
// -----------------------

func quadA(x, y int) string {
	return drawQuad(x, y, 'o', 'o', 'o', 'o', '-', '|')
}

func quadB(x, y int) string {
	return drawQuad(x, y, '/', '\\', '\\', '/', '*', '*')
}

func quadC(x, y int) string {

	return drawQuad(x, y, 'A', 'A', 'C', 'C', 'B', 'B')
}

func quadD(x, y int) string {
	return drawQuad(x, y, 'A', 'C', 'A', 'C', 'B', 'B')
}

func quadE(x, y int) string {
	return drawQuad(x, y, 'A', 'C', 'C', 'A', 'B', 'B')
}

// Generic quad drawer
func drawQuad(x, y int, tl, tr, bl, br, h, v rune) string {
	if x <= 0 || y <= 0 {
		return ""
	}

	var b strings.Builder

	for row := 0; row < y; row++ {
		for col := 0; col < x; col++ {

			if row == 0 && col == 0 {
				b.WriteRune(tl)
			} else if row == 0 && col == x-1 {
				b.WriteRune(tr)
			} else if row == y-1 && col == 0 {
				b.WriteRune(bl)
			} else if row == y-1 && col == x-1 {
				b.WriteRune(br)
			} else if row == 0 || row == y-1 {
				b.WriteRune(h)
			} else if col == 0 || col == x-1 {
				b.WriteRune(v)
			} else {
				b.WriteRune(' ')
			}
		}
		if row != y-1 {
			b.WriteRune('\n')
		}
	}
	return b.String()
}
