// Command cards generates the share previews for the site: one page and one
// 1200x630 picture per percentage, plus the picture for the home page.
//
// Link crawlers don't run JavaScript and GitHub Pages can't render on request,
// so every preview has to exist as a file. The cards carry no year, which means
// they only need regenerating when the design changes:
//
//	go run ./cmd/cards
package main

import (
	"bytes"
	"html/template"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/blu3Beetle/yearXprogress/internal/progress"
)

const (
	site   = "https://blu3beetle.github.io/yearXprogress/"
	outDir = "docs"

	width, height = 1200, 630
	margin        = 72
	shadeDot      = 6 // size of one square in the ░ and ▓ patterns
)

// Greys only, so the pictures stay a few KB each.
var palette = func() color.Palette {
	p := make(color.Palette, 16)
	for i := range p {
		v := uint8(0x0b + i*(0xf4-0x0b)/15)
		p[i] = color.Gray{Y: v}
	}
	return p
}()

var ink, ground = image.NewUniform(palette[15]), image.NewUniform(palette[0])

var sharePage = template.Must(template.New("share").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<meta name="description" content="{{.Description}}">
<link rel="canonical" href="{{.Site}}">
<meta property="og:site_name" content="Year Progress">
<meta property="og:type" content="website">
<meta property="og:title" content="{{.Title}}">
<meta property="og:description" content="{{.Description}}">
<meta property="og:url" content="{{.URL}}">
<meta property="og:image" content="{{.URL}}card.png">
<meta property="og:image:type" content="image/png">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta property="og:image:alt" content="{{.Title}}">
<meta name="twitter:card" content="summary_large_image">
<meta name="color-scheme" content="dark light">
<script>location.replace("../../?from={{.Percent}}")</script>
</head>
<body><p><a href="../../">{{.Title}}. See it live.</a></p></body>
</html>
`))

func main() {
	log.SetFlags(0)
	if _, err := os.Stat(filepath.Join(outDir, "index.html")); err != nil {
		log.Fatalf("run this from the repo root: %v", err)
	}

	for pct := 0; pct <= 100; pct++ {
		n := strconv.Itoa(pct)
		dir := filepath.Join(outDir, "at", n)
		var page bytes.Buffer
		err := sharePage.Execute(&page, map[string]any{
			"Title":       n + "% of the year is gone",
			"Description": progress.Bar(float64(pct)) + " " + n + "%",
			"Site":        site,
			"URL":         site + "at/" + n + "/",
			"Percent":     pct,
		})
		if err != nil {
			log.Fatal(err)
		}
		write(filepath.Join(dir, "index.html"), page.Bytes())
		write(filepath.Join(dir, "card.png"), encode(percentCard(pct)))
	}
	write(filepath.Join(outDir, "og.png"), encode(homeCard()))
	write(filepath.Join(outDir, "digits.svg"), []byte(digitsSVG()))
	log.Printf("wrote 101 share pages, og.png and digits.svg to %s/", outDir)
}

func percentCard(pct int) image.Image {
	img := newCard()
	const px = 32
	eachPixel(strconv.Itoa(pct)+"%", func(col, row int) {
		x, y := margin+col*px, 60+row*px
		fill(img, image.Rect(x, y, x+px-4, y+px-4))
	})
	drawText(img, "of the year is gone", 60, margin-2, 452)
	drawBar(img, progress.Bar(float64(pct)), 488)
	return img
}

func homeCard() image.Image {
	img := newCard()
	drawText(img, "How much of the", 124, margin-6, 196)
	drawText(img, "year is gone?", 124, margin-6, 338)
	drawBar(img, progress.Bar(50), 488)
	return img
}

// drawBar draws the bot's text bar, one cell per character.
func drawBar(img draw.Image, bar string, top int) {
	cells := []rune(bar)
	const cellWidth, cellHeight, gap = 8 * shadeDot, 14 * shadeDot, 5
	for i, c := range cells {
		left := margin + i*(cellWidth+gap)
		for y := 0; y < cellHeight; y += shadeDot {
			for x := 0; x < cellWidth; x += shadeDot {
				// ░ lights one square in four, ▓ the other three
				corner := (x/shadeDot)%2 == 1 && (y/shadeDot)%2 == 0
				if corner == (c == '░') {
					fill(img, image.Rect(left+x, top+y, left+x+shadeDot, top+y+shadeDot))
				}
			}
		}
	}
}

func drawText(img draw.Image, s string, size float64, x, baseline int) {
	f, err := opentype.Parse(gomedium.TTF)
	if err != nil {
		log.Fatal(err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72})
	if err != nil {
		log.Fatal(err)
	}
	defer face.Close()
	d := font.Drawer{Dst: img, Src: ink, Face: face, Dot: fixed.P(x, baseline)}
	d.DrawString(s)
}

func newCard() draw.Image {
	img := image.NewPaletted(image.Rect(0, 0, width, height), palette)
	draw.Draw(img, img.Bounds(), ground, image.Point{}, draw.Src)
	return img
}

func fill(img draw.Image, r image.Rectangle) {
	draw.Draw(img, r, ink, image.Point{}, draw.Src)
}

func encode(img image.Image) []byte {
	var b bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&b, img); err != nil {
		log.Fatal(err)
	}
	return b.Bytes()
}

func write(path string, data []byte) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		log.Fatal(err)
	}
}
