// The party on the last day of the year, at midnight, and on New Year's Day.
// year.js only loads this on those two days.
const Party = (() => {
  const calm = matchMedia("(prefers-reduced-motion: reduce)");
  const random = (from, to) => from + Math.random() * (to - from);

  // Each style throws its own thing. Drawn around 0,0 at a size of about 1.
  const THROWS = {
    pixel: (ctx) => ctx.rect(-0.5, -0.5, 1, 1),
    flower: (ctx) => {
      for (let i = 0; i <= 48; i++) {
        const angle = i / 48 * 2 * Math.PI;
        const r = 0.62 + 0.1 * Math.cos(8 * angle);
        ctx.lineTo(r * Math.cos(angle), r * Math.sin(angle));
      }
    },
    star: (ctx) => {
      for (let i = 0; i < 10; i++) {
        const angle = i / 10 * 2 * Math.PI;
        const r = i % 2 ? 0.3 : 0.75;
        ctx.lineTo(r * Math.sin(angle), -r * Math.cos(angle));
      }
    },
    strip: (ctx) => {
      ctx.moveTo(-0.35, -1.1);
      ctx.lineTo(0.35, -1.1);
      ctx.lineTo(0.35, 1);
      for (let i = 1; i <= 4; i++) ctx.lineTo(0.35 - i * 0.175, i % 2 ? 1.2 : 1);
    },
  };

  let look, canvas, ctx, bits = [], frame, last;

  function resize() {
    const sharp = Math.min(devicePixelRatio, 2);
    canvas.width = innerWidth * sharp;
    canvas.height = innerHeight * sharp;
    ctx.setTransform(sharp, 0, 0, sharp, 0, 0);
  }

  // fewer and smaller on a phone, so the page still shows through
  const room = () => Math.min(1, Math.sqrt(innerWidth * innerHeight / 1e6));

  function add(x, y, vx, vy) {
    if (bits.length > 420 * room()) return;
    bits.push({
      x, y, vx, vy,
      size: random(10, 22) * (0.4 + 0.6 * room()),
      turn: random(0, 7), spin: random(-6, 6),
      flip: random(0, 7), flips: look.throws === "strip" || look.throws === "flower" ? random(2, 7) : 0,
      colour: look.colours[Math.floor(Math.random() * look.colours.length)],
      life: random(2.2, 3.8),
    });
  }

  function burst(x, y, count = 46) {
    if (calm.matches) return;
    const power = Math.min(innerWidth, innerHeight) * 0.9;
    for (let i = 0; i < count * room(); i++) {
      const angle = random(0, 2 * Math.PI);
      const speed = power * Math.sqrt(Math.random()) * 1.1;
      add(x, y, speed * Math.cos(angle), speed * Math.sin(angle) - power * 0.25);
    }
    start();
  }

  function start() {
    if (frame) return;
    if (!canvas) {
      canvas = document.createElement("canvas");
      canvas.className = "party";
      canvas.setAttribute("aria-hidden", "true");
      document.body.append(canvas);
      ctx = canvas.getContext("2d");
      addEventListener("resize", resize);
      resize();
    }
    last = performance.now();
    frame = requestAnimationFrame(draw);
  }

  function draw(time) {
    const dt = Math.min((time - last) / 1000, 0.05);
    last = time;
    ctx.clearRect(0, 0, innerWidth, innerHeight);
    for (const bit of bits) {
      const drag = Math.exp(-1.7 * dt);
      bit.vx *= drag;
      bit.vy = bit.vy * drag + 620 * dt;
      bit.x += bit.vx * dt;
      bit.y += bit.vy * dt;
      bit.turn += bit.spin * dt;
      bit.flip += bit.flips * dt;
      bit.life -= dt;
      ctx.save();
      if (look.throws === "pixel") {
        // on a grid, like everything else in that style
        const step = room() < 0.7 ? 9 : 12;
        ctx.translate(Math.round(bit.x / step) * step, Math.round(bit.y / step) * step);
        ctx.scale(step - 2, step - 2);
      } else {
        ctx.translate(bit.x, bit.y);
        ctx.rotate(bit.turn);
        ctx.scale(bit.size * (bit.flips ? Math.cos(bit.flip) : 1), bit.size);
      }
      ctx.globalAlpha = Math.min(1, Math.max(0, bit.life * 2));
      ctx.beginPath();
      THROWS[look.throws](ctx);
      ctx.fillStyle = bit.colour;
      ctx.fill();
      ctx.restore();
    }
    bits = bits.filter((bit) => bit.life > 0 && bit.y < innerHeight + 40);
    frame = bits.length ? requestAnimationFrame(draw) : undefined;
  }

  function show(bursts) {
    for (let i = 0; i < bursts; i++) {
      setTimeout(() => burst(random(0.12, 0.88) * innerWidth, random(0.12, 0.55) * innerHeight), i * 330);
    }
  }

  // Full-screen words in the style's own lettering. The confetti falls between
  // the words and the colour behind them, so it never hides them.
  let sign;
  function showSign(text, role) {
    if (!sign) {
      sign = document.createElement("div");
      sign.className = "sign-over";
      sign.innerHTML = `<div class="ground"></div><p></p>`;
      document.body.append(sign);
    }
    if (sign.dataset.text === text) return;
    sign.dataset.text = text;
    sign.hidden = false;
    // on a tall screen, one word per line
    const words = innerHeight > innerWidth ? text.split(" ") : [text];
    const line = sign.lastChild.cloneNode();
    line.setAttribute("role", role);
    line.style.setProperty("--letters", Math.max(...words.map((word) => word.length)));
    line.append(...words.flatMap((word, i) => i ? [document.createElement("br"), word] : [word]));
    sign.lastChild.replaceWith(line); // a new element, so it animates again
  }

  // Goes out with the old year and in with the new: "100%", "Happy 2027!", then
  // the page underneath with its real number.
  function ringIn(year, fromTheTop) {
    const wait = fromTheTop ? 1700 : 0;
    if (fromTheTop) showSign("100%", "status");
    setTimeout(() => {
      showSign(`Happy ${year}!`, "status");
      show(16);
    }, wait);
    setTimeout(() => (sign.hidden = true), wait + 4500);
  }

  // Once per visit, so switching styles on New Year's Day isn't held up by it.
  function firstTime(year) {
    try {
      if (sessionStorage.getItem("rang in") === String(year)) return false;
      sessionStorage.setItem("rang in", year);
    } catch { /* storage blocked: show it again */ }
    return true;
  }

  let partied;
  return {
    celebrate(today, theme, say) {
      look = theme;
      const { year, day, days } = today;
      const before = partied;
      partied = year;
      if (before === year) return;
      if (day === days) {
        show(9);
        say(`That’s all of ${year}. ${calm.matches ? "Take a bow." : "Tap anywhere for more confetti."}`);
      } else if (firstTime(year) || before) {
        // all of New Year's Day; a page that was open at midnight has just counted down
        ringIn(year, !before);
      } else {
        show(6);
        say(`Happy ${year}! Barely used, still has that new year smell.`);
      }
      if (!before) addEventListener("pointerdown", (e) => burst(e.clientX, e.clientY, 30));
    },

    // the last ten seconds
    tick(secondsLeft, { day, days }) {
      if (day === days && secondsLeft <= 10) showSign(String(secondsLeft), "timer");
    },
  };
})();
