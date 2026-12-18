package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/blu3Beetle/yearXprogress/internal/progress"
)

// style is one look of the site: where it lives and how it draws a card.
// number is "96%", or "?%" for the picture on the style's own page.
type style struct {
	dir  string
	card func(number string, pct int) *image.RGBA
}

var styles = []style{
	{"", dotsCard},
	{"liquid", liquidCard},
	{"orbit", orbitCard},
	{"receipt", receiptCard},
}

const question = "How much of the year is gone?"

func liquidCard(number string, pct int) *image.RGBA {
	m := moods[pct/10]
	line := m.cardLine()
	if number == "?%" {
		line = question
	}
	size := fitText(bagel, number, width-2*margin, 500)
	lineSize := fitText(bagel, line, 830, 84)
	surface := float64(height) * (1 - float64(pct)/100)
	// small text can't be read with the surface running through it
	baseline := 548.0
	if pct <= 17 {
		baseline = min(baseline, surface-34)
	} else {
		baseline = max(baseline, surface+84)
	}
	layer := func(ground, ink color.Color) *image.RGBA {
		img := newCanvas(ground)
		text(img, bagel, size, number, margin-int(size*0.03), 418, ink)
		text(img, bagel, lineSize, line, margin, int(baseline), ink)
		return img
	}
	img := layer(m.ground, m.fill)

	// the same words in swapped colours, below the waterline
	if pct > 0 {
		outline := []point{{width, height}, {0, height}}
		for x := 0.0; x <= width; x += 4 {
			y := surface - 15*math.Sin(x/240*2*math.Pi)
			if pct == 100 {
				y = -1
			}
			outline = append(outline, point{x, y})
		}
		mask := image.NewAlpha(img.Bounds())
		shape(mask, color.Opaque, outline)
		draw.DrawMask(img, img.Bounds(), layer(m.fill, m.ground), image.Point{}, mask, image.Point{}, draw.Over)
	}

	clockSticker(img, 1062, 492, 112, m.pop, m.popInk())
	return img
}

// clockSticker is the scalloped clock from the Liquid page.
func clockSticker(img draw.Image, cx, cy, r float64, pop, ink color.Color) {
	outline := make([]point, 360)
	for i := range outline {
		turn := float64(i) / 360
		outline[i] = polar(cx, cy, r*(0.91+0.08*math.Cos(12*2*math.Pi*turn)), turn)
	}
	shape(img, pop, outline)
	hand(img, ink, cx, cy, r*0.6, r*0.09, 0.04)
	hand(img, ink, cx, cy, r*0.38, r*0.13, 0.28)
}

var (
	orbitGround = hex(0x2d0a31)
	orbitRay    = hex(0x3a1040)
	orbitTrack  = hex(0x4a1c50)
	orbitSun    = hex(0xffc21a)
	orbitPlanet = hex(0x3fe0cf)
	orbitPaper  = hex(0xffe3b0)
	orbitBands  = []color.RGBA{hex(0xff5d8f), hex(0xff4a1c), hex(0xff8a00), hex(0xffc21a)}
)

func orbitCard(number string, pct int) *image.RGBA {
	const cx, cy, outer, band = 842.0, 315.0, 254.0, 34.0
	img := newCanvas(orbitGround)
	for i := 0; i < 24; i += 2 {
		shape(img, orbitRay, []point{{cx, cy}, polar(cx, cy, 1400, float64(i)/24), polar(cx, cy, 1400, float64(i+1)/24)})
	}
	turns := float64(pct) / 100
	mid := outer - band*1.5
	for i, c := range orbitBands {
		r := outer - float64(i)*band
		arc(img, orbitTrack, cx, cy, r, band+1, 1)
		if pct > 0 {
			arc(img, c, cx, cy, r, band+1, turns)
		}
	}
	circle(img, orbitSun, cx, cy, 84)
	planet := polar(cx, cy, mid, turns)
	circle(img, orbitGround, planet.x, planet.y, 76)
	circle(img, orbitPlanet, planet.x, planet.y, 62)

	text(img, shrikhand, fitText(shrikhand, number, 470, 260), number, 56, 330, orbitPaper)
	text(img, shrikhand, 58, "of a lap around", 60, 424, orbitSun)
	text(img, shrikhand, 58, "the sun", 60, 490, orbitSun)
	return img
}

var (
	receiptGround = hex(0x12c96a)
	receiptInk    = hex(0x10130f)
)

func receiptCard(number string, pct int) *image.RGBA {
	img := newCanvas(receiptGround)
	const left, paper, top = 640, 500, 40

	// multiples of 11 keep the pixel font's pixels whole
	text(img, departure, 44, "YEAR PROGRESS", 60, 120, receiptInk)
	size := math.Floor(fitText(departure, number, 540, 297)/11) * 11
	for i := 0; i <= 12; i++ { // the font has one weight, so smear it bolder
		text(img, departure, size, number, 40+i, 402, receiptInk)
		text(img, departure, size, number, 40+i, 402-12, receiptInk)
	}
	text(img, departure, 33, "OF THE YEAR USED UP.", 60, 486, receiptInk)
	text(img, departure, 33, "NO REFUNDS.", 60, 532, receiptInk)

	// the paper runs off the bottom of the card, torn along the top
	outline := []point{{left + paper, height}, {left, height}}
	for i := 0; i <= 50; i++ {
		outline = append(outline, point{left + float64(i)*paper/50, top + 10*float64(i%2)})
	}
	shape(img, white, outline)
	months := []string{"JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}
	for i, name := range months {
		y := 100 + i*43
		text(img, departure, 33, name, left+36, y+26, receiptInk)
		const cells, cell = 14, 23
		used := int(math.Round((float64(pct)/100*12 - float64(i)) * cells))
		for j := 0; j < cells; j++ {
			x := left + 136 + j*cell
			if j < used {
				rect(img, x, y, cell-4, 28, receiptInk)
			} else {
				rect(img, x+(cell-4)/2-3, y+11, 6, 6, receiptInk)
			}
		}
	}
	return img
}

var (
	dotsGround = hex(0x0b0b0b)
	dotsInk    = hex(0xf4f4f4)
)

func dotsCard(number string, pct int) *image.RGBA {
	img := newCanvas(dotsGround)
	const pixel = 32
	eachPixel(number, func(col, row int) {
		rect(img, margin+col*pixel, 60+row*pixel, pixel-4, pixel-4, dotsInk)
	})
	text(img, goMedium, 60, "of the year, gone. Just like that.", margin-2, 452, dotsInk)

	// the bot's text bar, one cell per character
	const dot = 6
	const cellWidth, cellHeight, gap = 8 * dot, 14 * dot, 5
	for i, c := range []rune(progress.Bar(float64(pct))) {
		for y := 0; y < cellHeight; y += dot {
			for x := 0; x < cellWidth; x += dot {
				// ░ lights one square in four, ▓ the other three
				corner := (x/dot)%2 == 1 && (y/dot)%2 == 0
				if corner == (c == '░') {
					rect(img, margin+i*(cellWidth+gap)+x, 488+y, dot, dot, dotsInk)
				}
			}
		}
	}
	return img
}
