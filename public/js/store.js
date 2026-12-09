(function () {
  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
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

  function openDrawer() {
    if (!drawer) return;
    drawer.hidden = false;
    if (overlay) overlay.hidden = false;
    loadCart();
  }
  function closeDrawer() {
    if (drawer) drawer.hidden = true;
    if (overlay && (!sheet || sheet.hidden)) overlay.hidden = true;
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
      alert(err.message);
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
    sheet.hidden = false;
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
    if (sheet) sheet.hidden = true;
    if (overlay && (!drawer || drawer.hidden)) overlay.hidden = true;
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
    const min = Math.min(40, width - items.length * spacing);
    const max = 24;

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
        const w = el.offsetWidth || 168;
        el.style.transform = `translate3d(${x - w / 2}px, ${y - 8}px, 0) rotate(${deg}deg)`;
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
      width = stage.clientWidth;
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

  function bootRack() {
    const pin = document.querySelector("[data-rack-pin]");
    if (!pin || !desktopQuery.matches) return;
    const pieces = [...pin.querySelectorAll(".piece")];
    const n = pieces.length;
    if (!n) return;
    if (!reduced) pin.style.height = (n * 90) + "vh";
    let index = 0;
    const detail = document.querySelector("[data-detail]");
    function apply(el, slot) {
      const d = slot;
      let x = 6;
      let y = 16;
      let rot = 0;
      let scale = 1;
      let z = 80;
      let opacity = 1;
      if (d < 0) {
        x = -28; y = 18; rot = -75; scale = 0.85; z = 20; opacity = d < -1 ? 0 : 0.35;
      } else if (d > 0) {
        x = 30 + d * 6.2;
        y = 16 + d * 1.6;
        rot = 78;
        scale = Math.max(0.34, 0.58 - d * 0.05);
        z = -d * 70;
        opacity = d > 6 ? 0 : 1;
      } else {
        x = 6; y = 16;
      }
      const img = el.querySelector("img");
      const side = el.dataset.side;
      if (img) img.src = Math.abs(rot) > 60 && side ? side : el.dataset.front;
      const shown = Math.abs(rot) > 60 && side ? Math.sign(rot) * 14 : rot;
      el.style.left = x + "%";
      el.style.top = y + "%";
      el.style.opacity = opacity;
      el.style.zIndex = String(20 - Math.abs(d));
      el.style.transform = `translateZ(${z}px) rotateY(${shown}deg) scale(${scale})`;
    }
    function show(i) {
      pieces.forEach((el, idx) => apply(el, idx - i));
      const g = byId[Number(pieces[i].dataset.id)];
      if (!g || !detail) return;
      detail.querySelector("[data-detail-count]").textContent = g.indexLabel + " / " + g.totalLabel;
      detail.querySelector("[data-detail-name]").textContent = g.name;
      detail.querySelectorAll("[data-detail-color], [data-detail-color-2]").forEach((el) => { el.textContent = g.color; });
      detail.querySelector("[data-detail-price]").textContent = g.price;
      const price2 = detail.querySelector("[data-detail-price-2]");
      if (price2) price2.textContent = g.priceTag;
      detail.querySelector("[data-detail-blurb]").textContent = g.description;
      detail.querySelector("[data-detail-fit]").textContent = g.fit;
      const link = detail.querySelector("[data-detail-link]");
      if (link) link.href = "/products/" + g.slug;
      const add = detail.querySelector("[data-detail-add]");
      if (add) add.dataset.id = g.id;
      const sizes = detail.querySelector("[data-detail-sizes]");
      sizes.innerHTML = g.sizes.map((s) => `<button type="button" data-size="${s.label}" ${s.available ? "" : "disabled"}>${s.label}</button>`).join("");
      let chosen = "";
      sizes.querySelectorAll("button").forEach((btn) => btn.addEventListener("click", () => {
        chosen = btn.dataset.size;
        sizes.querySelectorAll("button").forEach((b) => b.classList.toggle("is-on", b === btn));
      }));
      add.onclick = async () => {
        const label = add.querySelector("[data-add-label]");
        if (!chosen) { if (label) label.textContent = "Choose a size"; return; }
        if (label) label.textContent = "Adding...";
        try {
          const quote = await postJSON("/cart/items", { product_id: Number(add.dataset.id), size: chosen, quantity: 1, mode: "add" });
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
    function fromScroll() {
      if (reduced) return;
      const travel = pin.offsetHeight - window.innerHeight;
      const p = travel <= 0 ? 0 : Math.min(1, Math.max(0, (window.scrollY - pin.offsetTop) / travel));
      const next = Math.round(p * (n - 1));
      if (next !== index) { index = next; show(index); }
    }
    pieces.forEach((el) => el.addEventListener("click", () => {
      const i = Number(el.dataset.index);
      if (reduced) { index = i; show(i); return; }
      const travel = pin.offsetHeight - window.innerHeight;
      const top = pin.offsetTop + (n === 1 ? 0 : (i / (n - 1)) * travel);
      window.scrollTo({ top, behavior: "smooth" });
    }));
    show(0);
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
      if (photo) photo.src = btn.dataset.image;
      if (cut && btn.dataset.cutout) cut.src = btn.dataset.cutout;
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
    function onScroll() {
      const travel = pin.offsetHeight - window.innerHeight;
      const p = travel <= 0 ? 0 : Math.min(1, Math.max(0, (window.scrollY - pin.offsetTop) / travel));
      word.style.transform = `scale(${1 + p * 6.5})`;
      const open = p > 0.84;
      pin.classList.toggle("is-open", open);
      document.querySelector(".d-head")?.classList.toggle("on-dark", open);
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
})();
