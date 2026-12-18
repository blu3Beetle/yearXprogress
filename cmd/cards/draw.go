package main

import (
	"cmp"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"log"
	"math"
	"slices"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

//go:embed fonts/*.ttf
var fontFiles embed.FS

var (
	bagel     = loadFont("bagel")
	shrikhand = loadFont("shrikhand")
	departure = loadFont("departure")
	goMedium  = parseFont(gomedium.TTF)
)

func loadFont(name string) *opentype.Font {
	data, err := fontFiles.ReadFile("fonts/" + name + ".ttf")
	if err != nil {
		log.Fatal(err)
	}
	return parseFont(data)
}

func parseFont(data []byte) *opentype.Font {
	f, err := opentype.Parse(data)
	if err != nil {
		log.Fatal(err)
	}
	return f
}

func hex(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}
}

func css(c color.RGBA) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// contrast is the WCAG contrast ratio.
func contrast(a, b color.RGBA) float64 {
	luminance := func(c color.RGBA) float64 {
		linear := func(v uint8) float64 {
			s := float64(v) / 255
			if s <= 0.04045 {
				return s / 12.92
			}
			return math.Pow((s+0.055)/1.055, 2.4)
		}
		return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
	}
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func newCanvas(c color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	return img
}

func rect(img draw.Image, x, y, w, h int, c color.Color) {
	draw.Draw(img, image.Rect(x, y, x+w, y+h), image.NewUniform(c), image.Point{}, draw.Over)
}

func textWidth(f *opentype.Font, size float64, s string) int {
	face := newFace(f, size)
	defer face.Close()
	return font.MeasureString(face, s).Ceil()
}

// fitText is the biggest size, up to limit, at which s is no wider than w.
func fitText(f *opentype.Font, s string, w int, limit float64) float64 {
	return min(limit, 100*float64(w)/float64(textWidth(f, 100, s)))
}

func text(img draw.Image, f *opentype.Font, size float64, s string, x, baseline int, c color.Color) {
	face := newFace(f, size)
	defer face.Close()
	d := font.Drawer{Dst: img, Src: image.NewUniform(c), Face: face, Dot: fixed.P(x, baseline)}
	d.DrawString(s)
}

func newFace(f *opentype.Font, size float64) font.Face {
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72})
	if err != nil {
		log.Fatal(err)
	}
	return face
}

type point struct{ x, y float64 }

// shape fills a closed outline.
func shape(img draw.Image, c color.Color, outline []point) {
	z := vector.NewRasterizer(width, height)
	for i, p := range outline {
		if i == 0 {
			z.MoveTo(float32(p.x), float32(p.y))
		} else {
			z.LineTo(float32(p.x), float32(p.y))
		}
	}
	z.ClosePath()
	z.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{})
}

// polar is the point at a clockwise angle from 12 o'clock, in turns.
func polar(cx, cy, r, turn float64) point {
	sin, cos := math.Sincos(turn * 2 * math.Pi)
	return point{cx + r*sin, cy - r*cos}
}

func circle(img draw.Image, c color.Color, cx, cy, r float64) {
	outline := make([]point, 180)
	for i := range outline {
		outline[i] = polar(cx, cy, r, float64(i)/180)
	}
	shape(img, c, outline)
}

// arc draws a ring of the given thickness from 12 o'clock, with a round end.
func arc(img draw.Image, c color.Color, cx, cy, r, thickness, turns float64) {
	const steps = 360
	var outline []point
	for i := 0; i <= steps; i++ {
		outline = append(outline, polar(cx, cy, r+thickness/2, turns*float64(i)/steps))
	}
	for i := steps; i >= 0; i-- {
		outline = append(outline, polar(cx, cy, r-thickness/2, turns*float64(i)/steps))
	}
	shape(img, c, outline)
}

// hand draws a clock hand.
func hand(img draw.Image, c color.Color, cx, cy, length, thickness, turn float64) {
	tip := polar(cx, cy, length, turn)
	side := polar(0, 0, thickness/2, turn+0.25)
	shape(img, c, []point{{cx + side.x, cy + side.y}, {tip.x + side.x, tip.y + side.y}, {tip.x - side.x, tip.y - side.y}, {cx - side.x, cy - side.y}})
	circle(img, c, cx, cy, thickness/2)
	circle(img, c, tip.x, tip.y, thickness/2)
}

// quantize reduces an image to its 256 most used colours. The cards are flat
// colour, so nothing is lost but file size.
func quantize(src *image.RGBA) *image.Paletted {
	counts := map[color.RGBA]int{}
	for i := 0; i < len(src.Pix); i += 4 {
		counts[color.RGBA{src.Pix[i], src.Pix[i+1], src.Pix[i+2], 0xff}]++
	}
	colours := make([]color.RGBA, 0, len(counts))
	for c := range counts {
		colours = append(colours, c)
	}
	slices.SortFunc(colours, func(a, b color.RGBA) int {
		if n := cmp.Compare(counts[b], counts[a]); n != 0 {
			return n
		}
		return cmp.Compare(css(a), css(b)) // same picture, same file
	})
	palette := make(color.Palette, 0, 256)
	for _, c := range colours[:min(len(colours), 256)] {
		palette = append(palette, c)
	}
	index := make(map[color.RGBA]uint8, len(colours))
	for _, c := range colours {
		index[c] = uint8(palette.Index(c))
	}
	out := image.NewPaletted(src.Bounds(), palette)
	for i := range out.Pix {
		p := src.Pix[i*4:]
		out.Pix[i] = index[color.RGBA{p[0], p[1], p[2], 0xff}]
	}
	return out
}
