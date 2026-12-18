package main

import (
	"fmt"
	"strings"
)

// The big numerals, shared by the cards and the page (which loads them from
// docs/digits.svg).
const digitRows = 10

var digits = map[rune][digitRows]string{
	'0': {".#####.", "#######", "##...##", "##...##", "##...##", "##...##", "##...##", "##...##", "#######", ".#####."},
	'1': {"..##", ".###", "####", "..##", "..##", "..##", "..##", "..##", "..##", "..##"},
	'2': {".#####.", "#######", "##...##", ".....##", "....###", "..####.", ".###...", "###....", "#######", "#######"},
	'3': {".#####.", "#######", "##...##", ".....##", "..####.", "..####.", ".....##", "##...##", "#######", ".#####."},
	'4': {"....###", "...####", "..##.##", ".##..##", "##...##", "#######", "#######", ".....##", ".....##", ".....##"},
	'5': {"#######", "#######", "##.....", "######.", "#######", ".....##", ".....##", "##...##", "#######", ".#####."},
	'6': {"..####.", ".#####.", "###....", "##.....", "######.", "#######", "##...##", "##...##", "#######", ".#####."},
	'7': {"#######", "#######", ".....##", "....##.", "....##.", "...##..", "...##..", "..##...", "..##...", "..##..."},
	'8': {".#####.", "#######", "##...##", "##...##", ".#####.", ".#####.", "##...##", "##...##", "#######", ".#####."},
	'9': {".#####.", "#######", "##...##", "##...##", "#######", ".######", ".....##", "....###", ".#####.", ".####.."},
	'?': {".#####.", "#######", "##...##", ".....##", "....###", "...###.", "...##..", ".......", "...##..", "...##.."},
	'%': {"###....##", "#.#...##.", "###..##..", "....##...", "....##...", "...##....", "...##....", "..##..###", ".##...#.#", "##....###"},
}

// eachPixel calls fn with the column and row of every lit pixel in s and
// returns the total width in columns.
func eachPixel(s string, fn func(col, row int)) int {
	x := 0
	for _, r := range s {
		glyph := digits[r]
		for row, line := range glyph {
			for col, c := range line {
				if c == '#' {
					fn(x+col, row)
				}
			}
		}
		x += len(glyph[0]) + 1
	}
	return x - 1
}

// digitsSVG is a sprite with one symbol per numeral, 10 units per pixel.
func digitsSVG() string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg">` + "\n")
	for _, r := range "0123456789%" {
		id := "d" + string(r)
		if r == '%' {
			id = "pct"
		}
		var path strings.Builder
		width := eachPixel(string(r), func(col, row int) {
			fmt.Fprintf(&path, "M%d %dh9v9h-9z", col*10, row*10)
		})
		fmt.Fprintf(&b, `<symbol id="%s" viewBox="0 0 %d %d"><path fill="currentColor" d="%s"/></symbol>`+"\n",
			id, width*10-1, digitRows*10-1, path.String())
	}
	b.WriteString("</svg>\n")
	return b.String()
}
