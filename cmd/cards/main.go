// Command cards generates the share previews for the site: for every style, one
// page and one 1200x630 picture per percentage, plus the picture for the style
// itself. It also writes the files the pages share with the cards.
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
	"image/png"
	"log"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"

	"github.com/blu3Beetle/yearXprogress/internal/progress"
)

const (
	site   = "https://blu3beetle.github.io/yearXprogress/"
	outDir = "docs"

	width, height = 1200, 630
	margin        = 72
)

var sharePage = template.Must(template.New("share").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<meta name="description" content="{{.Description}}">
<link rel="canonical" href="{{.Page}}">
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

	write(filepath.Join(outDir, "liquid", "moods.js"), []byte(moodsJS()))
	write(filepath.Join(outDir, "digits.svg"), []byte(digitsSVG()))

	var wg sync.WaitGroup
	slots := make(chan struct{}, max(1, runtime.NumCPU()/2))
	for _, s := range styles {
		write(filepath.Join(outDir, s.dir, "og.png"), encode(s.card("?%", 50)))
		for pct := 0; pct <= 100; pct++ {
			wg.Add(1)
			slots <- struct{}{}
			go func() {
				defer wg.Done()
				writeShare(s, pct)
				<-slots
			}()
		}
	}
	wg.Wait()
	log.Printf("wrote %d styles to %s/", len(styles), outDir)
}

func writeShare(s style, pct int) {
	n := strconv.Itoa(pct)
	page := site
	if s.dir != "" {
		page += s.dir + "/"
	}
	var b bytes.Buffer
	err := sharePage.Execute(&b, map[string]any{
		"Title":       n + "% of the year is gone",
		"Description": progress.Bar(float64(pct)) + " " + n + "%",
		"Page":        page,
		"URL":         page + "at/" + n + "/",
		"Percent":     pct,
	})
	if err != nil {
		log.Fatal(err)
	}
	dir := filepath.FromSlash(path.Join(outDir, s.dir, "at", n))
	write(filepath.Join(dir, "index.html"), b.Bytes())
	write(filepath.Join(dir, "card.png"), encode(s.card(n+"%", pct)))
}

func encode(img *image.RGBA) []byte {
	var b bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&b, quantize(img)); err != nil {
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
