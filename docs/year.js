// What every style shares: the date sums, the share button and the style switcher.
// Load it in <head>, then call Year.start({ day, tick }): day runs once and again
// at midnight, tick runs about 20 times a second.
const Year = (() => {
  const root = new URL(".", document.currentScript.src);
  const STYLES = { Dots: "", Liquid: "liquid/", Orbit: "orbit/", Receipt: "receipt/" };
  const MONTHS = ["January", "February", "March", "April", "May", "June",
                  "July", "August", "September", "October", "November", "December"];
  const DAY = 86400000;
  const $ = (id) => document.getElementById(id);
  const calm = matchMedia("(prefers-reduced-motion: reduce)");

  const pad = (n, len = 2) => String(n).padStart(len, "0");
  const plural = (n, word) => `${n} ${word}${n === 1 ? "" : "s"}`;
  const ordinal = (n) => {
    const suffixes = ["th", "st", "nd", "rd"];
    const v = n % 100;
    return n + (suffixes[(v - 20) % 10] || suffixes[v] || suffixes[0]);
  };

  // Calendar days counted in UTC, so a daylight saving change can't shift them.
  const dayOfYear = (year, month, date) => (Date.UTC(year, month, date) - Date.UTC(year, 0, 0)) / DAY;
  const monthLength = (year, month) => new Date(year, month + 1, 0).getDate();

  // Same sums as internal/progress, so the page is right before the Go build
  // arrives. Once it has, the percentage comes from Go.
  function compute(now) {
    const year = now.getFullYear();
    const day = dayOfYear(year, now.getMonth(), now.getDate());
    const days = dayOfYear(year, 11, 31);
    const percent = window.computeProgress ? computeProgress().percentage : Math.floor(day / days * 100);
    return { year, month: now.getMonth(), date: now.getDate(), day, days, percent };
  }

  let today, page;

  function drawDay(now) {
    today = compute(now);
    document.title = `${today.percent}% of ${today.year} is gone`;
    $("share").textContent = `Share ${today.percent}%`;
    page.day(today);
  }

  function tick() {
    const now = new Date();
    if (!today || today.date !== now.getDate() || today.month !== now.getMonth() || today.year !== now.getFullYear()) {
      drawDay(now);
    }
    const left = Math.ceil((new Date(today.year + 1, 0, 1) - now) / 1000);
    page.tick({
      now,
      // until next year: "12 days 23:06:55", or just the time on the last day
      left: (left >= 86400 ? plural(Math.floor(left / 86400), "day") + " " : "") +
        `${pad(Math.floor(left / 3600) % 24)}:${pad(Math.floor(left / 60) % 60)}:${pad(left % 60)}`,
      date: `${ordinal(now.getDate())} ${MONTHS[now.getMonth()]} ${today.year}`,
      time: `${pad(now.getHours())}:${pad(now.getMinutes())}:${pad(now.getSeconds())}` +
        (calm.matches ? "" : ":" + pad(now.getMilliseconds(), 3)),
    }, today);
  }

  async function copy(text) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // older browsers, or not allowed: the old copy command
      const box = document.createElement("textarea");
      box.value = text;
      box.style.cssText = "position:fixed;opacity:0";
      document.body.append(box);
      box.select();
      const ok = document.execCommand("copy");
      box.remove();
      return ok;
    }
  }

  let toast, toastTimer;
  function showToast(text, card, link) {
    if (!toast) {
      toast = document.createElement("div");
      toast.className = "toast";
      toast.innerHTML = `<img alt="" width="1200" height="630"><p role="status"></p><p class="link"></p>`;
      document.body.append(toast);
    }
    toast.hidden = false;
    toast.children[0].src = card;
    toast.children[1].textContent = text;
    toast.children[2].textContent = link;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => (toast.hidden = true), 5000);
  }

  // Every style has a page per percentage with a ready-made preview picture
  // (see cmd/cards), so the thumbnail shows the number and look that was shared.
  async function share() {
    const { year, percent } = today;
    const url = new URL(`at/${percent}/`, location.origin + location.pathname).href;
    // Phones get the share sheet. On a computer people expect a copied link.
    if (matchMedia("(pointer: coarse)").matches && navigator.share) {
      try {
        await navigator.share({ title: `${percent}% of ${year} is gone. Thoughts?`, url });
      } catch { /* closed the share sheet */ }
      return;
    }
    const copied = await copy(url);
    showToast(copied ? "Link copied. Go ruin someone’s day." : "Couldn’t copy. Here’s the link, the old-fashioned way:", `${url}card.png`, url.replace(/^https?:\/\//, ""));
  }

  function drawStyles() {
    const here = location.pathname.replace(/index\.html$/, "");
    $("styles").innerHTML = Object.entries(STYLES).map(([name, path]) => {
      const url = new URL(path, root);
      return `<a href="${url}"${url.pathname === here ? ' aria-current="page"' : ""}>${name}</a>`;
    }).join("");
    // where the next page's entrance starts from
    $("styles").addEventListener("click", (e) => {
      const button = e.target.closest("a")?.getBoundingClientRect();
      if (!button) return;
      try {
        sessionStorage.setItem("pressed", JSON.stringify([button.x + button.width / 2, button.y + button.height / 2]));
      } catch { /* storage blocked: it starts from the middle */ }
    });
  }

  addEventListener("pagereveal", (e) => {
    if (!e.viewTransition) return;
    try {
      const [x, y] = JSON.parse(sessionStorage.getItem("pressed"));
      document.documentElement.style.setProperty("--from-x", `${x}px`);
      document.documentElement.style.setProperty("--from-y", `${y}px`);
    } catch { /* nothing saved */ }
  });

  function showSharedNumber() {
    const from = new URLSearchParams(location.search).get("from");
    if (!/^\d{1,3}$/.test(from) || from > 100) return;
    if (Number(from) !== today.percent) {
      $("shared").textContent = `It was ${from}% when this was shared. ` +
        (from > today.percent ? "Then a whole new year happened." : "Time flies.");
      $("shared").hidden = false;
    }
    history.replaceState(null, "", location.pathname);
  }

  function loadGo() {
    const script = document.createElement("script");
    script.src = new URL("wasm_exec.js", root);
    script.onload = async () => {
      try {
        const go = new Go();
        const { instance } = await WebAssembly.instantiateStreaming(fetch(new URL("progress.wasm", root)), go.importObject);
        go.run(instance);
        if (computeProgress().percentage !== today.percent) drawDay(new Date());
      } catch (err) {
        console.warn("Go build didn't load, using the page's own sums", err);
      }
    };
    document.head.append(script);
  }

  function start(handlers) {
    page = handlers;
    drawStyles();
    tick();
    setInterval(tick, 47);
    showSharedNumber();
    $("share").addEventListener("click", share);
    loadGo();
  }

  return { start, MONTHS, dayOfYear, monthLength, pad };
})();
