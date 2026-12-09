import { spring } from "./vendor/spring.js";

  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  document.documentElement.dataset.motion = reduced ? "reduce" : "full";
  const desktopQuery = window.matchMedia("(min-width: 1024px)");
  const garments = (window.STORE && window.STORE.garments) || [];
  const byId = Object.create(null);
  garments.forEach((g) => { byId[g.id] = g; });

  const csrf = () => {
    const tag = document.querySelector('meta[name="csrf-token"]');
    return tag ? tag.content : "";
  };

  async function postJSON(url, body) {
    const res = await fetch(url, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "Accept": "application/json",
        "X-CSRF-TOKEN": csrf(),
      },
      body: JSON.stringify(body),
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(data.message || "Something went wrong.");
    return data;
  }

  function setCount(n) {
    document.querySelectorAll("[data-cart-count]").forEach((el) => {
      el.textContent = n;
      if (el.classList.contains("badge")) el.hidden = !n;
    });
  }

  const overlay = document.querySelector("[data-overlay]");
  const drawer = document.querySelector("[data-drawer]");
  const sheet = document.querySelector("[data-sheet]");

  let stopDrawer = () => {};
  let stopSheet = () => {};
  let stopOverlay = () => {};
  function toast(message) {
    const el = document.querySelector("[data-toast]");
    if (!el) return;
    el.textContent = message;
    el.classList.add("is-on");
    clearTimeout(toast.timer);
    toast.timer = setTimeout(() => el.classList.remove("is-on"), 2400);
  }
  function slide(el, from, to, axis, stopRef, done) {
    if (!el) return () => {};
    el.hidden = false;
    el.classList.add("is-on");
    const apply = (value, finished) => {
      const x = axis === "x" ? value : 0;
      const y = axis === "y" ? value : 0;
      el.style.transform = `translate3d(${x}%, ${y}%, 0)`;
      if (finished && to > 50) {
        el.hidden = true;
        el.classList.remove("is-on");
      }
      if (finished) done?.();
    };
    stopRef();
    return spring(from, to, { stiffness: axis === "x" ? 320 : 280, damping: 28, reduced }, apply);
  }
  function fadeOverlay(to) {
    if (!overlay) return;
    if (to > 0) {
      overlay.hidden = false;
      overlay.classList.add("is-on");
    }
    stopOverlay();
    stopOverlay = spring(to > 0 ? 0 : 1, to, { stiffness: 400, damping: 40, reduced }, (value, finished) => {
      overlay.style.opacity = String(value);
      if (finished && to === 0) {
        overlay.hidden = true;
        overlay.classList.remove("is-on");
      }
    });
  }
  function openDrawer() {
    if (!drawer) return;
    stopDrawer = slide(drawer, 110, 0, "x", stopDrawer);
    fadeOverlay(1);
    loadCart();
  }
  function closeDrawer() {
    if (!drawer) return;
    stopDrawer = slide(drawer, 0, 110, "x", stopDrawer, () => drawer.classList.remove("is-on"));
    if (!sheet || !sheet.classList.contains("is-on")) fadeOverlay(0);
  }
  document.querySelectorAll("[data-cart]").forEach((btn) => btn.addEventListener("click", openDrawer));
  document.querySelector("[data-drawer-close]")?.addEventListener("click", closeDrawer);
  overlay?.addEventListener("click", () => { closeDrawer(); closeSheet(); closeSearch(); });

  async function loadCart() {
    const body = document.querySelector("[data-drawer-body]");
    if (!body) return;
    const res = await fetch("/cart", { headers: { Accept: "application/json" } });
    const quote = await res.json();
    setCount(quote.count || 0);
    const est = document.querySelector("[data-estimated]");
    if (est) est.textContent = quote.estimated || "₦0.00";
    const code = document.querySelector("[data-code-form] input");
    if (code && quote.code) code.value = quote.code;
    if (!quote.lines || !quote.lines.length) {
      body.innerHTML = "<p class='blurb'>Your bag is empty.</p>";
      return;
    }
    body.innerHTML = quote.lines.map((line) => `
      <article class="line">
        <img src="${line.image}" alt="">
        <div>
          <h3>${escapeHTML(line.name)}</h3>
          <p>Size ${escapeHTML(line.size)} · ${escapeHTML(line.unit)}</p>
          <div class="stepper">
            <button type="button" data-step="${line.product_id}" data-size="${line.size}" data-qty="${line.quantity - 1}" aria-label="Fewer">−</button>
            <span>${line.quantity}</span>
            <button type="button" data-step="${line.product_id}" data-size="${line.size}" data-qty="${line.quantity + 1}" aria-label="More">+</button>
          </div>
        </div>
        <strong>${escapeHTML(line.line)}</strong>
      </article>`).join("");
    body.querySelectorAll("[data-step]").forEach((btn) => btn.addEventListener("click", async () => {
      await postJSON("/cart/items", {
        product_id: Number(btn.dataset.step),
        size: btn.dataset.size,
        quantity: Number(btn.dataset.qty),
        mode: "set",
      });
      loadCart();
    }));
  }

  document.querySelector("[data-code-form]")?.addEventListener("submit", async (e) => {
    e.preventDefault();
    const code = new FormData(e.target).get("code") || "";
    try {
      await postJSON("/cart/discount", { code });
      loadCart();
    } catch (err) {
      toast(err.message);
    }
  });

  function escapeHTML(value) {
    return String(value).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
  }

  const share = document.querySelector("[data-share]");
  share?.addEventListener("click", async () => {
    const data = { title: document.title, url: location.href };
    if (navigator.share) {
      try { await navigator.share(data); return; } catch (e) { /* fall through */ }
    }
    await navigator.clipboard.writeText(location.href);
    share.setAttribute("aria-label", "Link copied");
  });
  const pop = document.querySelector("[data-profile-pop]");
  document.querySelector("[data-profile]")?.addEventListener("click", () => {
    if (pop) pop.hidden = !pop.hidden;
  });

  const search = document.querySelector("[data-search]");
  function closeSearch() { if (search) search.hidden = true; }
  document.querySelector("[data-search-open]")?.addEventListener("click", () => { if (search) search.hidden = false; });
  document.querySelector("[data-search-close]")?.addEventListener("click", closeSearch);

  let sheetId = 0;
  let sheetFace = "front";
  let sheetSize = "";
  function openSheet(id) {
    const g = byId[id];
    if (!g || !sheet) return;
    sheetId = id;
    sheetFace = "front";
    sheetSize = "";
    stopSheet = slide(sheet, 104, 0, "y", stopSheet);
    fadeOverlay(1);
    sheet.querySelector("[data-sheet-img]").src = g.front;
    sheet.querySelector("[data-sheet-img]").alt = g.name + " in " + g.color;
    sheet.querySelector("[data-sheet-count]").textContent = g.indexLabel + " / " + g.totalLabel;
    sheet.querySelector("[data-sheet-name]").textContent = g.name;
    sheet.querySelector("[data-sheet-price]").textContent = g.price;
    sheet.querySelector("[data-sheet-link]").href = "/products/" + g.slug;
    const sizes = sheet.querySelector("[data-sheet-sizes]");
    sizes.innerHTML = g.sizes.map((s) => `<button type="button" data-size="${s.label}" ${s.available ? "" : "disabled"}>${s.label}</button>`).join("");
    sizes.querySelectorAll("button").forEach((btn) => btn.addEventListener("click", () => {
      sheetSize = btn.dataset.size;
      sizes.querySelectorAll("button").forEach((b) => b.classList.toggle("is-on", b === btn));
      const add = sheet.querySelector("[data-sheet-add]");
      add.classList.add("is-ready");
      add.textContent = "Add to cart";
      add.classList.remove("is-done");
      sheet.querySelector("[data-sheet-added]").hidden = true;
    }));
    sheet.querySelectorAll("[data-face]").forEach((b) => b.classList.toggle("is-on", b.dataset.face === "front"));
    const add = sheet.querySelector("[data-sheet-add]");
    add.classList.remove("is-ready", "is-done");
    add.textContent = "Add to cart";
    sheet.querySelector("[data-sheet-added]").hidden = true;
    sheet.querySelector("[data-sheet-close]").focus();
  }
  function closeSheet() {
    if (!sheet) return;
    stopSheet = slide(sheet, 0, 104, "y", stopSheet, () => sheet.classList.remove("is-on"));
    if (!drawer || !drawer.classList.contains("is-on")) fadeOverlay(0);
  }
  document.querySelectorAll("[data-open]").forEach((btn) => {
    if (btn.classList.contains("hang") || btn.classList.contains("story")) {
      btn.addEventListener("click", (e) => {
        if (btn.dataset.dragged === "1") { btn.dataset.dragged = "0"; return; }
        openSheet(Number(btn.dataset.open));
      });
    }
  });
  document.querySelector("[data-sheet-close]")?.addEventListener("click", closeSheet);
  sheet?.querySelectorAll("[data-face]").forEach((btn) => btn.addEventListener("click", () => {
    const g = byId[sheetId];
    if (!g) return;
    sheetFace = btn.dataset.face;
    sheet.querySelector("[data-sheet-img]").src = sheetFace === "back" ? g.back : g.front;
    sheet.querySelectorAll("[data-face]").forEach((b) => b.classList.toggle("is-on", b === btn));
  }));
  document.querySelector("[data-sheet-add]")?.addEventListener("click", async (e) => {
    if (!sheetSize) { e.currentTarget.textContent = "Choose a size"; return; }
    const btn = e.currentTarget;
    btn.textContent = "Adding...";
    try {
      const quote = await postJSON("/cart/items", { product_id: sheetId, size: sheetSize, quantity: 1, mode: "add" });
      setCount(quote.count);
      btn.textContent = "Added to cart";
      btn.classList.add("is-done");
      sheet.querySelector("[data-sheet-added]").hidden = false;
    } catch (err) {
      btn.textContent = err.message;
    }
  });
  document.querySelector("[data-open-cart]")?.addEventListener("click", (e) => {
    e.preventDefault();
    closeSheet();
    openDrawer();
  });

  document.querySelectorAll("[data-face]").forEach((btn) => {
    const img = document.getElementById("product-img");
    if (!img) return;
    btn.addEventListener("click", () => {
      img.src = btn.dataset.face === "back" ? img.dataset.back : img.dataset.front;
      btn.parentElement.querySelectorAll("button").forEach((b) => b.classList.toggle("is-on", b === btn));
    });
  });

  document.querySelector("[data-add-form]")?.addEventListener("submit", async (e) => {
    if (!desktopQuery.matches && false) return;
    const form = e.currentTarget;
    const size = new FormData(form).get("size");
    if (!size) { e.preventDefault(); return; }
    if (!window.fetch) return;
    e.preventDefault();
    const label = form.querySelector("[data-add-label]");
    const button = form.querySelector(".bag-btn");
    if (label) label.textContent = "Adding...";
    button?.classList.add("is-done");
    try {
      const quote = await postJSON("/cart/items", {
        product_id: Number(new FormData(form).get("product_id")),
        size,
        quantity: 1,
        mode: "add",
      });
      setCount(quote.count);
      if (label) label.textContent = "Added";
      openDrawer();
    } catch (err) {
      if (label) label.textContent = err.message;
    }
  });

  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") { closeSheet(); closeDrawer(); closeSearch(); }
  });

  function bootRail() {
    const stage = document.getElementById("rail-stage");
    if (!stage || desktopQuery.matches) return;
    const items = [...stage.querySelectorAll(".hang")];
    if (!items.length) return;
    const path = document.getElementById("rail-path");
    let width = stage.clientWidth;
    let offset = 0;
    let velocity = 0;
    let dragging = false;
    let lastX = 0;
    let lastT = 0;
    let moved = 0;
    let pointerV = 0;
    let accel = 0;
    const spacing = 148;
    const angles = items.map(() => 0);
    const angV = items.map(() => 0);
    let min = 40;
    const max = 24;
    function recompute() {
      width = stage.clientWidth;
      min = Math.min(40, width - items.length * spacing);
    }

    function yAt(x) {
      const n = (x - width / 2) / (width / 2 || 1);
      return 36 + 16 * n * n;
    }
    function drawRail() {
      if (!path) return;
      const y0 = yAt(0);
      const y1 = yAt(width);
      const yc = 2 * yAt(width / 2) - y0;
      path.setAttribute("d", `M0 ${y0} Q ${width / 2} ${yc} ${width} ${y1}`);
    }
    function place() {
      items.forEach((el, i) => {
        const x = 24 + i * spacing + offset;
        const y = yAt(x);
        const deg = angles[i] * 180 / Math.PI;
        el.style.transform = `translate3d(${x - 84}px, ${y - 8}px, 0) rotate(${deg}deg)`;
      });
    }
    let raf = 0;
    let hover = -1;
    function step(now) {
      const dt = Math.min(0.032, (now - (step.last || now)) / 1000 || 0.016);
      step.last = now;
      if (!dragging) {
        if (offset > max) velocity += (max - offset) * 10 * dt;
        if (offset < min) velocity += (min - offset) * 10 * dt;
        velocity *= Math.exp(-2.4 * dt);
        offset += velocity * dt;
      }
      let alive = dragging || Math.abs(velocity) > 4;
      items.forEach((_, i) => {
        if (reduced) { angles[i] = 0; angV[i] = 0; return; }
        const lean = Math.max(-0.42, Math.min(0.42, -velocity * 0.00045));
        const extra = hover === i && !dragging ? Math.sin(now / 280) * 0.04 : 0;
        const angAcc = 90 * (lean + extra - angles[i]) - 9 * angV[i] - accel * 0.00012;
        angV[i] += angAcc * dt;
        angles[i] += angV[i] * dt;
        if (Math.abs(angV[i]) > 0.01 || Math.abs(angles[i] - lean) > 0.01) alive = true;
      });
      accel *= 0.8;
      place();
      if (alive) raf = requestAnimationFrame(step);
      else raf = 0;
    }
    function wake() { if (!raf) raf = requestAnimationFrame(step); }
    function bounds() {
      recompute();
      drawRail();
      place();
    }
    bounds();
    offset = Math.min(max, Math.max(min, width * 0.08 - spacing));
    place();
    if (!reduced) wake();

    stage.addEventListener("pointerdown", (e) => {
      dragging = true;
      moved = 0;
      lastX = e.clientX;
      lastT = performance.now();
      pointerV = 0;
      velocity = 0;
      stage.setPointerCapture(e.pointerId);
    });
    stage.addEventListener("pointermove", (e) => {
      if (!dragging) {
        const hit = e.target.closest(".hang");
        hover = hit ? items.indexOf(hit) : -1;
        if (hover >= 0) wake();
        return;
      }
      const now = performance.now();
      const dx = e.clientX - lastX;
      const dt = Math.max(8, now - lastT);
      moved += Math.abs(dx);
      const v = dx / dt * 1000;
      accel = (v - pointerV) / (dt / 1000);
      pointerV = v;
      offset += dx;
      lastX = e.clientX;
      lastT = now;
      place();
    });
    function endDrag(e) {
      if (!dragging) return;
      dragging = false;
      velocity = pointerV;
      const hang = e.target.closest?.(".hang");
      if (hang && moved > 8) hang.dataset.dragged = "1";
      wake();
    }
    stage.addEventListener("pointerup", endDrag);
    stage.addEventListener("pointercancel", endDrag);
    stage.addEventListener("wheel", (e) => {
      e.preventDefault();
      const delta = Math.abs(e.deltaX) > Math.abs(e.deltaY) ? e.deltaX : e.deltaY;
      velocity += -delta * 2.2;
      wake();
    }, { passive: false });
    stage.tabIndex = 0;
    stage.addEventListener("keydown", (e) => {
      if (e.key === "ArrowRight") velocity += 700;
      if (e.key === "ArrowLeft") velocity -= 700;
      wake();
    });
    window.addEventListener("resize", bounds);
  }

  function setWords(el, text) {
    const parts = String(text).trim().split(/\s+/).filter(Boolean);
    el.replaceChildren();
    parts.forEach((word, i) => {
      const s = document.createElement("span");
      s.className = "nm";
      s.style.setProperty("--i", String(i));
      s.textContent = word;
      el.appendChild(s);
    });
  }

  function bootRack() {
    const pin = document.querySelector("[data-rack-pin]");
    if (!pin || !desktopQuery.matches) return;
    const pieces = [...pin.querySelectorAll(".piece")];
    const n = pieces.length;
    if (!n) return;
    if (!reduced) pin.style.height = (n * 90) + "vh";
    let index = 0;
    const detail = document.querySelector("[data-detail]");
    const stage = pin.querySelector("[data-rack]");
    const visuals = pieces.map(() => ({ x: 0, y: 0, rot: 0, sc: 1, z: 0, op: 1, vx: 0, vy: 0, vr: 0, vs: 0, vz: 0, vo: 0 }));
    let targets = pieces.map(() => ({ x: 0, y: 0, rot: 0, sc: 1, z: 0, op: 1 }));
    let stageW = 1;
    let stageH = 1;
    let pinTop = 0;
    let pinHeight = 0;
    let rackFrame = 0;
    function measure() {
      stageW = stage?.clientWidth || 1;
      stageH = stage?.clientHeight || 1;
      pinTop = pin.offsetTop;
      pinHeight = pin.offsetHeight;
    }
    function pose(d) {
      if (d < 0) return { x: -0.28, y: 0.18, rot: -75, sc: 0.85, z: 20, op: d < -1 ? 0 : 0.35 };
      if (d > 0) return { x: 0.3 + d * 0.062, y: 0.16 + d * 0.016, rot: 78, sc: Math.max(0.34, 0.58 - d * 0.05), z: -d * 70, op: d > 6 ? 0 : 1 };
      return { x: 0.06, y: 0.16, rot: 0, sc: 1, z: 80, op: 1 };
    }
    function approach(current, velocity, target, dt) {
      if (reduced) return [target, 0, false];
      const accel = 170 * (target - current) - 22 * velocity;
      velocity += accel * dt;
      current += velocity * dt;
      return [current, velocity, Math.abs(target - current) > 0.001 || Math.abs(velocity) > 0.02];
    }
    function writeRack(now) {
      const dt = Math.min(0.032, (now - (writeRack.last || now)) / 1000 || 0.016);
      writeRack.last = now;
      let moving = false;
      pieces.forEach((el, i) => {
        const v = visuals[i];
        const t = targets[i];
        let live;
        [v.x, v.vx, live] = approach(v.x, v.vx, t.x, dt); moving = moving || live;
        [v.y, v.vy, live] = approach(v.y, v.vy, t.y, dt); moving = moving || live;
        [v.rot, v.vr, live] = approach(v.rot, v.vr, t.rot, dt); moving = moving || live;
        [v.sc, v.vs, live] = approach(v.sc, v.vs, t.sc, dt); moving = moving || live;
        [v.z, v.vz, live] = approach(v.z, v.vz, t.z, dt); moving = moving || live;
        [v.op, v.vo, live] = approach(v.op, v.vo, t.op, dt); moving = moving || live;
        const shown = Math.abs(v.rot) > 55 && el.dataset.side ? Math.sign(v.rot || 1) * 14 : v.rot;
        el.style.opacity = String(v.op);
        el.style.transform = `translate3d(${v.x * stageW}px, ${v.y * stageH}px, ${v.z}px) rotateY(${shown}deg) scale(${v.sc})`;
      });
      rackFrame = moving ? requestAnimationFrame(writeRack) : 0;
    }
    function aim(active) {
      pieces.forEach((el, i) => {
        targets[i] = pose(i - active);
        const img = el.querySelector("img");
        const useSide = Math.abs(targets[i].rot) > 60 && el.dataset.side;
        const next = useSide ? el.dataset.side : el.dataset.front;
        if (img && img.getAttribute("src") !== next) img.src = next;
      });
      if (!rackFrame) rackFrame = requestAnimationFrame(writeRack);
    }
    let holdRack = 0;
    if (detail) {
      detail.addEventListener("pointerdown", () => { holdRack = performance.now() + 1000; });
      detail.addEventListener("click", (e) => {
        const btn = e.target.closest("[data-detail-sizes] button");
        if (!btn || btn.disabled) return;
        holdRack = performance.now() + 1000;
        detail.dataset.chosen = btn.dataset.size;
        btn.parentElement.querySelectorAll("button").forEach((b) => b.classList.toggle("is-on", b === btn));
      });
    }
    function show(i) {
      aim(i);
      const g = byId[Number(pieces[i].dataset.id)];
      if (!g || !detail) return;
      const add = detail.querySelector("[data-detail-add]");
      const same = add && add.dataset.id === String(g.id);
      if (!same) delete detail.dataset.chosen;
      detail.querySelector("[data-detail-count]").textContent = g.indexLabel + " / " + g.totalLabel;
      const title = detail.querySelector(".piece-name");
      const nameEl = detail.querySelector("[data-detail-name]");
      if (nameEl) setWords(nameEl, g.name);
      if (title && show.seen && !reduced) {
        title.classList.remove("in-blur");
        void title.offsetWidth;
        title.classList.add("in-blur");
      }
      show.seen = true;
      detail.querySelectorAll("[data-detail-color], [data-detail-color-2]").forEach((el) => { el.textContent = g.color; });
      detail.querySelector("[data-detail-price]").textContent = g.price;
      const price2 = detail.querySelector("[data-detail-price-2]");
      if (price2) price2.textContent = g.priceTag;
      detail.querySelector("[data-detail-blurb]").textContent = g.description;
      detail.querySelector("[data-detail-fit]").textContent = g.fit;
      const link = detail.querySelector("[data-detail-link]");
      if (link) link.href = "/products/" + g.slug;
      const sizes = detail.querySelector("[data-detail-sizes]");
      sizes.innerHTML = g.sizes.map((s) => `<button type="button" data-size="${s.label}" ${s.available ? "" : "disabled"}>${s.label}</button>`).join("");
      const keep = detail.dataset.chosen;
      if (keep) {
        const kept = [...sizes.querySelectorAll("button")].find((b) => b.dataset.size === keep && !b.disabled);
        if (kept) kept.classList.add("is-on");
        else delete detail.dataset.chosen;
      }
      if (!add) return;
      add.dataset.id = g.id;
      add.onclick = async () => {
        const label = add.querySelector("[data-add-label]");
        const picked = detail.dataset.chosen;
        const live = [...sizes.querySelectorAll("button")].find((b) => b.dataset.size === picked && !b.disabled);
        if (!live) { if (label) label.textContent = "Choose a size"; return; }
        if (label) label.textContent = "Adding...";
        try {
          const quote = await postJSON("/cart/items", { product_id: Number(add.dataset.id), size: picked, quantity: 1, mode: "add" });
          setCount(quote.count);
          if (label) label.textContent = "Added";
          add.classList.add("is-done");
          openDrawer();
          setTimeout(() => { if (label) label.textContent = "Add to bag"; add.classList.remove("is-done"); }, 1200);
        } catch (err) {
          if (label) label.textContent = err.message;
        }
      };
    }
    let scrollQueued = false;
    function fromScroll() {
      if (reduced || scrollQueued || performance.now() < holdRack) return;
      scrollQueued = true;
      requestAnimationFrame(() => {
        scrollQueued = false;
        const travel = pinHeight - window.innerHeight;
        const p = travel <= 0 ? 0 : Math.min(1, Math.max(0, (window.scrollY - pinTop) / travel));
        const next = Math.round(p * (n - 1));
        if (next !== index) { index = next; show(index); }
      });
    }
    pieces.forEach((el) => el.addEventListener("click", () => {
      const i = Number(el.dataset.index);
      if (reduced) { index = i; show(i); return; }
      const travel = pinHeight - window.innerHeight;
      const top = pinTop + (n === 1 ? 0 : (i / (n - 1)) * travel);
      window.scrollTo({ top, behavior: "smooth" });
    }));
    measure();
    aim(0);
    visuals.forEach((v, i) => Object.assign(v, targets[i]));
    show(0);
    window.addEventListener("resize", measure);
    if (!reduced) window.addEventListener("scroll", fromScroll, { passive: true });
  }

  function bootLooks() {
    if (!desktopQuery.matches) return;
    const photo = document.querySelector("[data-look-photo]");
    const cut = document.querySelector("[data-look-cutout]");
    const name = document.querySelector("[data-look-name]");
    document.querySelectorAll("[data-src]").forEach((img) => { if (!img.getAttribute("src")) img.src = img.dataset.src; });
    const buttons = [...document.querySelectorAll("[data-look]")];
    function activate(btn) {
      buttons.forEach((b) => b.classList.toggle("is-on", b === btn));
      const swap = (img, src) => {
        if (!img || !src || img.getAttribute("src") === src) return;
        if (reduced) { img.src = src; return; }
        img.style.opacity = "0";
        window.setTimeout(() => { img.src = src; img.style.opacity = "1"; }, 160);
      };
      swap(photo, btn.dataset.image);
      swap(cut, btn.dataset.cutout);
      if (name) name.innerHTML = escapeHTML(btn.dataset.name) + (btn.dataset.color ? " <em>in " + escapeHTML(btn.dataset.color) + "</em>" : "");
    }
    buttons.forEach((btn) => {
      btn.addEventListener("mouseenter", () => activate(btn));
      btn.addEventListener("focus", () => activate(btn));
    });
  }

  function bootLetters() {
    const pin = document.querySelector("[data-letters]");
    if (!pin || !desktopQuery.matches) return;
    const word = pin.querySelector(".mask-word");
    const source = document.querySelector("[data-letter-image]");
    if (source && source.dataset.letterImage) {
      const url = `url("${source.dataset.letterImage}")`;
      pin.style.setProperty("--letter", url);
      word.style.backgroundImage = url;
    }
    if (reduced) return;
    pin.style.height = "260vh";
    let letterTop = 0;
    let letterHeight = 0;
    let letterQueued = false;
    const measureLetters = () => {
      letterTop = pin.offsetTop;
      letterHeight = pin.offsetHeight;
    };
    measureLetters();
    window.addEventListener("resize", measureLetters);
    function onScroll() {
      if (letterQueued) return;
      letterQueued = true;
      requestAnimationFrame(() => {
        letterQueued = false;
        const travel = letterHeight - window.innerHeight;
        const p = travel <= 0 ? 0 : Math.min(1, Math.max(0, (window.scrollY - letterTop) / travel));
        word.style.transform = `scale(${1 + p * 6.5})`;
        const open = p > 0.84;
        pin.classList.toggle("is-open", open);
        document.querySelector(".d-head")?.classList.toggle("on-dark", open);
      });
    }
    window.addEventListener("scroll", onScroll, { passive: true });
    onScroll();
  }

  if (desktopQuery.matches) {
    bootRack();
    bootLooks();
    bootLetters();
  } else {
    bootRail();
  }
