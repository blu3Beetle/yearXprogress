// Draws the picture for "Share to Story": 1080x1920, in the look of the page.
// year.js only loads this on phones. Instagram lays its own buttons over the top
// and bottom of a story, so everything to read stays between TOP and BOTTOM.
const Story = (() => {
  const WIDTH = 1080, HEIGHT = 1920, TOP = 270, BOTTOM = 1570, SIDE = 80, MIDDLE = WIDTH / 2;
  const INNER = WIDTH - 2 * SIDE;
  const root = new URL(".", document.currentScript.src);
  const css = (name) => getComputedStyle(document.documentElement).getPropertyValue(name).trim();

  // The biggest size, up to limit, at which the text is no wider than width.
  function fit(ctx, text, family, width, limit = Infinity) {
    ctx.font = `500 100px ${family}`;
    return Math.min(limit, 100 * width / ctx.measureText(text).width);
  }

  function write(ctx, text, size, family, x, y, align = "center") {
    ctx.font = `500 ${size}px ${family}`;
    ctx.textAlign = align;
    ctx.fillText(text, x, y);
  }

  // Breaks text into lines no wider than width.
  function wrap(ctx, text, width) {
    return text.split(" ").reduce((lines, word) => {
      const longer = lines.length ? `${lines.at(-1)} ${word}` : word;
      if (lines.length && ctx.measureText(longer).width <= width) lines[lines.length - 1] = longer;
      else lines.push(word);
      return lines;
    }, []);
  }

  function outline(points) {
    const path = new Path2D();
    points.forEach(([x, y]) => path.lineTo(x, y));
    path.closePath();
    return path;
  }

  const polar = (x, y, r, turn) => [x + r * Math.sin(turn * 2 * Math.PI), y - r * Math.cos(turn * 2 * Math.PI)];
  const petals = (x, y, r, count, depth) => outline(Array.from({ length: 360 }, (_, i) =>
    polar(x, y, r * (1 - depth + depth * Math.cos(i / 360 * 2 * Math.PI * count)), i / 360)));

  // ░ lights one square in four, ▓ the other three.
  function shade(ctx, colour, dark, dot) {
    const tile = document.createElement("canvas");
    tile.width = tile.height = 2 * dot;
    const brush = tile.getContext("2d");
    brush.fillStyle = colour;
    if (dark) brush.fillRect(0, 0, 2 * dot, 2 * dot);
    brush[dark ? "clearRect" : "fillRect"](dot, 0, dot, dot);
    return ctx.createPattern(tile, "repeat");
  }

  const LOOKS = {
    async dots(ctx, { year, day, days, percent }) {
      const ground = css("--ground"), ink = css("--ink");
      ctx.fillStyle = ground;
      ctx.fillRect(0, 0, WIDTH, HEIGHT);

      // the same numerals as the page
      const sprite = new DOMParser().parseFromString(await (await fetch(new URL("digits.svg", root))).text(), "image/svg+xml");
      const glyphs = [...String(percent), "%"].map((c) => {
        const symbol = sprite.getElementById(c === "%" ? "pct" : `d${c}`);
        return { width: Number(symbol.getAttribute("viewBox").split(" ")[2]), path: new Path2D(symbol.firstElementChild.getAttribute("d")) };
      });
      const across = glyphs.reduce((sum, { width }) => sum + width + 11, -11);
      const scale = Math.min(INNER / across, 3.3);
      ctx.fillStyle = ink;
      ctx.save();
      ctx.translate(SIDE, TOP + 20);
      ctx.scale(scale, scale);
      for (const { width, path } of glyphs) {
        ctx.fill(path);
        ctx.translate(width + 11, 0);
      }
      ctx.restore();

      write(ctx, `of ${year}, gone.`, 84, "Go", SIDE, 740, "left");
      write(ctx, day === days ? "Take a bow." : "Just like that.", 84, "Go", SIDE, 840, "left");

      const pitch = Math.floor((INNER + 4) / 31), cell = pitch - 4, row = 42;
      const top = 910, ahead = shade(ctx, ink, false, 4), gone = shade(ctx, ink, true, 4);
      for (let month = 0; month < 12; month++) {
        for (let date = 1; date <= Year.monthLength(year, month); date++) {
          const n = Year.dayOfYear(year, month, date);
          ctx.fillStyle = n < day ? gone : n === day ? ink : ahead;
          ctx.fillRect(SIDE + (date - 1) * pitch, top + month * row, cell, row - 6);
        }
      }
      ctx.fillStyle = ink;
      write(ctx, `Day ${day} of ${days}`, 48, "Go", SIDE, 1490, "left");
    },

    liquid(ctx, { year, day, days, percent }) {
      const mood = MOODS[Math.floor(percent / 10)];
      const family = '"Bagel Fat One"';
      const digits = String(percent);
      const size = fit(ctx, digits, family, INNER, 760);
      const layer = (ground, ink) => {
        ctx.fillStyle = ground;
        ctx.fillRect(0, 0, WIDTH, HEIGHT);
        ctx.fillStyle = ink;
        ctx.font = `500 ${size}px ${family}`;
        const box = ctx.measureText(digits);
        const base = 380 + box.actualBoundingBoxAscent;
        write(ctx, digits, size, family, SIDE, base, "left");
        write(ctx, "%", 400, family, WIDTH - SIDE, base + 390, "right");
        ctx.font = `500 104px ${family}`;
        wrap(ctx, mood.line.replace("%s", year), INNER - 390).forEach((text, i) =>
          write(ctx, text, 104, family, SIDE, base + 180 + i * 112, "left"));
        for (let month = 0; month < 12; month++) {
          const y = HEIGHT * (1 - (Year.dayOfYear(year, month, 1) - 1) / days);
          ctx.fillRect(WIDTH - 34, y - 4, 34, 8);
        }
      };
      layer(mood.ground, mood.fill);
      ctx.save();
      const surface = HEIGHT * (1 - day / days);
      const wave = Array.from({ length: WIDTH / 6 + 1 }, (_, i) =>
        [i * 6, day === days ? -1 : surface - 24 * Math.sin(i * 6 / 540 * 2 * Math.PI)]);
      ctx.clip(outline([...wave, [WIDTH, HEIGHT], [0, HEIGHT]]));
      layer(mood.fill, mood.ground);
      ctx.restore();

      ctx.fillStyle = mood.pop;
      ctx.fill(petals(870, 400, 150, 12, 0.08));
      ctx.strokeStyle = mood.popInk;
      ctx.lineCap = "round";
      for (const [length, turn, thickness] of [[92, 0.17, 14], [58, 0.847, 20]]) { // ten past ten
        ctx.lineWidth = thickness;
        ctx.beginPath();
        ctx.moveTo(870, 400);
        ctx.lineTo(...polar(870, 400, length, turn));
        ctx.stroke();
      }

      const pill = (text, x, y, tilt) => {
        ctx.save();
        ctx.font = "500 46px Gabarito";
        const width = ctx.measureText(text).width + 84;
        ctx.translate(x + width / 2, y);
        ctx.rotate(tilt * Math.PI / 180);
        ctx.fillStyle = "#ffffff";
        ctx.beginPath();
        ctx.roundRect(-width / 2, -46, width, 92, 46);
        ctx.fill();
        ctx.fillStyle = "#160a24";
        write(ctx, text, 46, "Gabarito", 0, 16);
        ctx.restore();
      };
      pill(`Day ${day} of ${days}`, SIDE, 330, -5);
    },

    orbit(ctx, { year, day, days, percent }) {
      const x = MIDDLE, y = 690, outer = 370, band = 46, turns = day / days;
      const family = "Shrikhand";
      ctx.fillStyle = css("--ground");
      ctx.fillRect(0, 0, WIDTH, HEIGHT);
      ctx.fillStyle = css("--ray");
      for (let i = 0; i < 24; i += 2) ctx.fill(outline([[x, y], polar(x, y, 2200, i / 24), polar(x, y, 2200, (i + 1) / 24)]));

      ctx.lineWidth = band + 1;
      ["#ff5d8f", "#ff4a1c", "#ff8a00", "#ffc21a"].forEach((colour, i) => {
        for (const [stroke, end] of [[css("--track"), 1], [colour, turns]]) {
          ctx.strokeStyle = stroke;
          ctx.beginPath();
          ctx.arc(x, y, outer - i * band, -Math.PI / 2, (end - 0.25) * 2 * Math.PI);
          ctx.stroke();
        }
      });
      ctx.fillStyle = css("--sun");
      ctx.fill(petals(x, y, 142, 14, 0.08));
      const [px, py] = polar(x, y, outer - band * 1.5, turns);
      for (const [colour, r] of [[css("--ground"), 104], [css("--planet"), 84]]) {
        ctx.fillStyle = colour;
        ctx.beginPath();
        ctx.arc(px, py, r, 0, 2 * Math.PI);
        ctx.fill();
      }

      const number = `${percent}%`;
      ctx.fillStyle = css("--paper");
      write(ctx, number, fit(ctx, number, family, INNER - 40, 300), family, MIDDLE, 1330);
      ctx.fillStyle = css("--sun");
      const words = day === days ? ["lap done.", "Nice driving."] : [`of the ${year} lap`, "around the sun"];
      words.forEach((text, i) => write(ctx, text, 76, family, MIDDLE, 1424 + i * 80));
    },

    receipt(ctx, { year, month: now, date, day, days, percent }) {
      const family = '"Departure Mono"', ink = css("--ink");
      ctx.fillStyle = css("--ground");
      ctx.fillRect(0, 0, WIDTH, HEIGHT);
      const left = 130, right = WIDTH - left, inside = left + 50, edge = right - 50;
      const teeth = Array.from({ length: 42 }, (_, i) => left + i * (right - left) / 41);
      ctx.fillStyle = "#ffffff";
      ctx.fill(outline([...teeth.map((x, i) => [x, TOP + (i % 2) * 18]), ...teeth.map((x, i) => [x, BOTTOM + 40 - (i % 2) * 18]).reverse()]));

      // multiples of 11 keep the pixel font's pixels whole
      const row = (name, value, y, size = 33) => {
        write(ctx, name, size, family, inside, y, "left");
        write(ctx, value, size, family, edge, y, "right");
        ctx.font = `500 ${size}px ${family}`;
        const from = inside + ctx.measureText(name).width + 14, to = edge - ctx.measureText(value).width - 14;
        for (let x = from; x < to; x += 12) ctx.fillRect(x, y - 4, 4, 4);
      };
      const rule = (y) => { for (let x = inside; x < edge; x += 24) ctx.fillRect(x, y, 14, 4); };

      ctx.fillStyle = ink;
      write(ctx, "YEAR PROGRESS", 77, family, MIDDLE, 372);
      write(ctx, `${Year.pad(date)}/${Year.pad(now + 1)}/${year}`, 33, family, MIDDLE, 430);
      rule(462);
      Year.MONTHS.forEach((name, month) => {
        const length = Year.monthLength(year, month);
        const used = month < now ? length : month === now ? date : 0;
        ctx.fillStyle = used ? ink : css("--faint");
        row(name.toUpperCase(), `${Year.pad(used)}/${length}`, 518 + month * 45);
      });
      ctx.fillStyle = ink;
      rule(1038);
      row("DAYS USED", `${day}/${days}`, 1094);
      row("RESOLUTIONS", day <= 14 ? "PENDING" : "EXPIRED", 1139);
      const number = `${percent}%`;
      const size = Math.floor(fit(ctx, number, family, edge - inside - 40, 253) / 11) * 11;
      ctx.strokeStyle = ink;
      ctx.lineWidth = size * 0.045; // the font has one weight, so the outline makes it bolder
      ctx.lineJoin = "miter";
      write(ctx, number, size, family, MIDDLE, 1352);
      ctx.strokeText(number, MIDDLE, 1352);
      // the barcode is the progress bar: the bars still to come are short
      const bars = 60, step = (edge - inside) / bars;
      for (let i = 0; i < bars; i++) {
        ctx.fillRect(inside + i * step, 1392, [3, 7, 3, 3, 9, 3, 7][i * 5 % 7], (i + 0.5) / bars < day / days ? 88 : 28);
      }
      write(ctx, "NO REFUNDS.", 33, family, MIDDLE, 1528);
    },
  };

  return {
    async draw(look, today, families) {
      await Promise.all(families.map((family) => document.fonts.load(`500 100px ${family}`)));
      const canvas = document.createElement("canvas");
      canvas.width = WIDTH;
      canvas.height = HEIGHT;
      await LOOKS[look](canvas.getContext("2d"), today);
      const blob = await new Promise((done) => canvas.toBlob(done, "image/png"));
      return new File([blob], `year-progress-${today.percent}.png`, { type: "image/png" });
    },
  };
})();
