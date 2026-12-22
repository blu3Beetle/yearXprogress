# yearXprogress

[![Post year progress](https://github.com/blu3Beetle/yearXprogress/actions/workflows/post.yml/badge.svg)](https://github.com/blu3Beetle/yearXprogress/actions/workflows/post.yml)

A bot that posts an update on how much of the year has passed:

```
YearProgress - ▓▓▓▓▓▓▓▓▓░░░░░░░░░░░ 47%
```

It checks in every 3 hours, but only actually posts when the percentage has gone up since the last post. Runs as a one-shot binary triggered by a GitHub Actions cron schedule — no server, no database, nothing to host. Each run:

1. Computes how much of the current year has elapsed (leap-year aware, via Go's `time.YearDay()`)
2. Loads the last posted percentage from a GitHub Gist
3. Skips posting if that percentage hasn't changed
4. Posts the update to Bluesky
5. Saves the new percentage back to the Gist

## Why a Gist instead of a database?

Didn't want to keep a database running for one number storage. And committing the state back into this repo every few hours is too noisy. A Gist does the job fine- can read and update over the API, sitting in the side.

## The page

[blu3beetle.github.io/yearXprogress](https://blu3beetle.github.io/yearXprogress/) shows the same number live. The percentage comes from the same Go code, compiled to WebAssembly. It comes in four styles, switchable from any of them:

- `/` Dots, one cell per day, black and white
- `/liquid/` a tank that fills up. New colours every 10%
- `/orbit/` one lap around the sun. You can drag the planet
- `/receipt/` the year, itemised

On phones there is also a Share to Story button. It draws a tall picture of the current style right there on the phone (`docs/story.js`) and copies the link for Instagram's Link sticker.

There is a party on the last day of the year, at midnight and all of New Year's Day. To see it early, run the site locally and add `?now=2026-12-31T23:59:45` to the address.

The share button gives a link like `/orbit/at/96/`, and its thumbnail shows 96% in that style. GitHub Pages can't draw pictures on request, so they are all generated up front with `go run ./cmd/cards`. Only needs a re-run when a design changes.

The visitor count is kept by a tiny Cloudflare Worker in `counter/`, since GitHub Pages can't keep a number. One total for all the styles, each browser counted once, nothing else stored. Deploy with `npx wrangler deploy` from that folder.

## Architecture

```
main.go
├── internal/progress     — year-progress % + bar rendering (no dependencies)
├── internal/state        — reads/writes state.json in a GitHub Gist
└── internal/blueskypost  — logs in and posts a status update to Bluesky

cmd/wasm                  — internal/progress for the browser
cmd/cards                 — share pages and thumbnails for every style
counter                   — Cloudflare Worker that counts visitors
docs                      — the site (year.js and year.css are shared by the styles)
```
