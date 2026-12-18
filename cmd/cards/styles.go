package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"

	"golang.org/x/image/font/opentype"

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

// Some apps (WhatsApp on a computer, for one) cut the middle square out of the
// picture. Everything that has to be read stays inside it, with a little room to
// spare; the sides are decoration.
const (
	safeWidth = height - 50
	middle    = width / 2
)

func centred(img draw.Image, f *opentype.Font, size float64, s string, baseline int, c color.Color) {
	text(img, f, size, s, middle-textWidth(f, size, s)/2, baseline, c)
}

// twoLines splits a line between its sentences, or else at the space that leaves
// the halves closest in length.
func twoLines(s string) (string, string) {
	if i := strings.IndexAny(s, ".?"); i < len(s)-1 {
		return s[:i+1], s[i+2:]
	}
	best := 0
	for i, c := range s {
		if c == ' ' && max(i, len(s)-i) < max(best, len(s)-best) {
			best = i
		}
	}
	return s[:best], s[best+1:]
}

// aroundSurface places two lines of text so the waterline never runs through
// them: both above it, both below it, or one on each side.
func aroundSurface(surface, gap float64) (first, second int) {
	const usual, over, under = 440, 34, 84
	switch {
	case surface >= 520:
		b := min(usual+gap, surface-over)
		return int(b - gap), int(b)
	case surface >= 430:
		return int(min(usual, surface-over)), int(surface + under)
	default:
		b := max(usual, surface+under)
		return int(b), int(b + gap)
	}
}

func liquidCard(number string, pct int) *image.RGBA {
	m := moods[pct/10]
	line := m.cardLine()
	if number == "?%" {
		line = "How much of the year is gone?"
	}
	first, second := twoLines(line)
	size := fitText(bagel, number, safeWidth, 330)
	lineSize := min(fitText(bagel, first, safeWidth, 88), fitText(bagel, second, safeWidth, 88))

	surface := float64(height) * (1 - float64(pct)/100)
	firstAt, secondAt := aroundSurface(surface, lineSize*1.04)
	layer := func(ground, ink color.Color) *image.RGBA {
		img := newCanvas(ground)
		centred(img, bagel, size, number, 318, ink)
		centred(img, bagel, lineSize, first, firstAt, ink)
		centred(img, bagel, lineSize, second, secondAt, ink)
		// the measuring marks from the page
		for i := range 12 {
			y := height - i*height/12
			rect(img, 0, y-3, 46, 6, ink)
			rect(img, width-46, y-3, 46, 6, ink)
		}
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

	clockSticker(img, 1030, 190, 108, m.pop, m.popInk())
	clockSticker(img, 170, 440, 108, m.pop, m.popInk())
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
	const cx, cy, outer, band = middle, height / 2, 268.0, 22.0
	img := newCanvas(orbitGround)
	for i := 0; i < 24; i += 2 {
		shape(img, orbitRay, []point{{cx, cy}, polar(cx, cy, 1400, float64(i)/24), polar(cx, cy, 1400, float64(i+1)/24)})
	}
	turns := float64(pct) / 100
	for i, c := range orbitBands {
		r := outer - float64(i)*band
		arc(img, orbitTrack, cx, cy, r, band+1, 1)
		if pct > 0 {
			arc(img, c, cx, cy, r, band+1, turns)
		}
	}
	circle(img, orbitSun, cx, cy, 176)
	size := fitText(shrikhand, number, 312, 150)
	centred(img, shrikhand, size, number, 340, orbitGround)
	centred(img, shrikhand, 44, "of the lap", 400, orbitGround)

	planet := polar(cx, cy, outer-band*1.5, turns)
	circle(img, orbitGround, planet.x, planet.y, 58)
	circle(img, orbitPlanet, planet.x, planet.y, 46)
	return img
}

var (
	receiptGround = hex(0x12c96a)
	receiptInk    = hex(0x10130f)
)

func receiptCard(number string, pct int) *image.RGBA {
	img := newCanvas(receiptGround)

	// the paper, torn along the top and running off the bottom
	const paper, top = 540, 34
	const left = middle - paper/2
	outline := []point{{left + paper, height}, {left, height}}
	for i := 0; i <= 54; i++ {
		outline = append(outline, point{left + float64(i)*paper/54, top + 10*float64(i%2)})
	}
	shape(img, white, outline)

	// multiples of 11 keep the pixel font's pixels whole
	centred(img, departure, 44, "YEAR PROGRESS", 116, receiptInk)
	size := math.Floor(fitText(departure, number, paper-50, 264)/11) * 11
	x := middle - textWidth(departure, size, number)/2 - 6
	for i := 0; i <= 12; i++ { // the font has one weight, so smear it bolder
		text(img, departure, size, number, x+i, 352, receiptInk)
		text(img, departure, size, number, x+i, 352-12, receiptInk)
	}
	centred(img, departure, 44, "NO REFUNDS.", 432, receiptInk)

	// the barcode is the progress bar: the bars still to come are short
	const bars = 46
	for i := range bars {
		h := 120
		if (float64(i)+0.5)/bars >= float64(pct)/100 {
			h = 36
		}
		rect(img, left+40+i*10, 472, []int{3, 6, 3, 3, 8, 3, 6}[i*5%7], h, receiptInk)
	}

	// the months on either side, as on the page's receipt
	for i, name := range []string{"JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"} {
		const cells, cell = 8, 17
		x, y := 40+i/6*890, 96+i%6*84
		text(img, departure, 33, name, x, y+26, receiptInk)
		used := int(math.Round((float64(pct)/100*12 - float64(i)) * cells))
		for j := range cells {
			if j < used {
				rect(img, x+78+j*cell, y, cell-4, 28, receiptInk)
			} else {
				rect(img, x+78+j*cell+4, y+11, 6, 6, receiptInk)
			}
		}
	}
	return img
}

var (
	dotsGround = hex(0x0b0b0b)
	dotsInk    = hex(0xf4f4f4)
	dotsDim    = hex(0x3a3a3a)
)

func dotsCard(number string, pct int) *image.RGBA {
	img := newCanvas(dotsGround)

	// days still to come, down both sides
	const dot, cell, pitch = 6, 48, 53
	for y := 22; y < height-cell; y += pitch {
		for i := range 4 {
			shade(img, '░', 34+i*pitch, y, cell, cell, dot, dotsDim)
			shade(img, '░', width-34-cell-i*pitch, y, cell, cell, dot, dotsDim)
		}
	}

	const pixel = 19
	columns := eachPixel(number, func(int, int) {})
	left := middle - columns*pixel/2
	eachPixel(number, func(col, row int) {
		rect(img, left+col*pixel, 74+row*pixel, pixel-3, pixel-3, dotsInk)
	})
	centred(img, goMedium, 64, "of the year, gone.", 346, dotsInk)
	centred(img, goMedium, 64, "Just like that.", 422, dotsInk)

	// the bot's text bar, one cell per character
	for i, c := range []rune(progress.Bar(float64(pct))) {
		shade(img, c, middle-289+i*29, 470, 24, 96, dot, dotsInk)
	}
	return img
}

// shade fills a box the way ░ and ▓ do: ░ lights one square in four, ▓ the
// other three.
func shade(img draw.Image, c rune, left, top, w, h, dot int, ink color.Color) {
	for y := 0; y < h; y += dot {
		for x := 0; x < w; x += dot {
			corner := (x/dot)%2 == 1 && (y/dot)%2 == 0
			if corner == (c == '░') {
				rect(img, left+x, top+y, dot, dot, ink)
			}
		}
	}
}
