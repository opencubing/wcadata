import { setupChartTools } from "./chart-tools-8.js";

for (const controls of document.querySelectorAll(".range-controls")) {
  const card = controls.closest(".card");
  const content = card.querySelector(".range-content");
  const first = controls.querySelector('[name="first"]');
  const last = controls.querySelector('[name="last"]');
  const leftLabel = controls.querySelector("[data-first]");
  const rightLabel = controls.querySelector("[data-last]");
  const track = controls.querySelector(".range-track");
  const reset = controls.querySelector(".range-reset");
  const error = controls.querySelector(".range-error");
  const min = +first.min, max = +last.max;
  let shown = "all", request, timer, drag;

  function draw() {
    const start = first.valueAsNumber, end = last.valueAsNumber;
    leftLabel.textContent = start;
    rightLabel.textContent = end;
    track.style.setProperty("--range-start", `${100 * (start - min) / (max - min)}%`);
    track.style.setProperty("--range-end", `${100 * (end - min) / (max - min)}%`);
    track.toggleAttribute("data-single", start === end);
    reset.disabled = start === min && end === max;
    return reset.disabled ? "all" : `${start}-${end}`;
  }

  function choose(key) {
    const [start, end] = key === "all" ? [min, max] : key.split("-").map(Number);
    first.value = start;
    last.value = end;
    draw();
  }

  async function load() {
    clearTimeout(timer);
    const key = draw();
    request?.abort();
    error.hidden = true;
    if (key === shown) {
      content.removeAttribute("aria-busy");
      return;
    }
    const active = new AbortController();
    request = active;
    content.setAttribute("aria-busy", "true");
    try {
      const response = await fetch(`/chart-range/${controls.dataset.event}/${key}`, { signal: active.signal });
      if (!response.ok) throw new Error(response.status);
      const fragment = await response.text();
      if (active.signal.aborted) return;
      content.innerHTML = fragment;
      shown = key;
      card.dataset.shareHash = key === "all" ? card.id : `${card.id}-${key}`;
      setupChartTools(card);
    } catch {
      if (!active.signal.aborted) {
        choose(shown);
        error.hidden = false;
      }
    } finally {
      if (request === active) {
        content.removeAttribute("aria-busy");
        request = undefined;
      }
    }
  }

  function input({ target }) {
    if (first.valueAsNumber > last.valueAsNumber) {
      if (target === first) first.value = last.value;
      else last.value = first.value;
    }
    draw();
    request?.abort();
    clearTimeout(timer);
    if (!drag) timer = setTimeout(load, 140);
  }

  controls.addEventListener("input", input);
  controls.addEventListener("change", load);
  function yearAt(x) {
    const { left, width } = track.getBoundingClientRect();
    const inset = parseFloat(getComputedStyle(track, "::before").left);
    return min + Math.round((max - min) * Math.max(0, Math.min(1, (x - left - inset) / (width - 2 * inset))));
  }
  track.addEventListener("pointerdown", event => {
    if (!event.isPrimary || event.button !== 0) return;
    event.preventDefault();
    const year = yearAt(event.clientX);
    const start = first.valueAsNumber, end = last.valueAsNumber;
    const upperHalf = event.offsetY < track.clientHeight / 2;
    const nearerStart = start === end && year === start ? upperHalf : year * 2 < start + end;
    const handle = nearerStart ? first : last;
    drag = { handle, pointer: event.pointerId };
    track.setPointerCapture(event.pointerId);
    handle.focus({ preventScroll: true });
    handle.value = year;
    input({ target: handle });
  });
  track.addEventListener("pointermove", event => {
    if (drag?.pointer !== event.pointerId) return;
    const { handle } = drag;
    const year = yearAt(event.clientX);
    if (year !== handle.valueAsNumber) {
      handle.value = year;
      input({ target: handle });
    }
  });
  function finishDrag(event) {
    if (drag?.pointer !== event.pointerId) return;
    drag = undefined;
    load();
  }
  for (const event of ["pointerup", "pointercancel", "lostpointercapture"]) {
    track.addEventListener(event, finishDrag);
  }
  reset.addEventListener("click", () => {
    first.focus({ preventScroll: true });
    choose("all");
    load();
  });

  function followLink() {
    const hash = location.hash;
    const match = /^#time-distribution-(\d{4})-(\d{4})$/.exec(hash) || /^#barriers-(\d{4})$/.exec(hash);
    if (!match) return;
    const start = +match[1], end = +(match[2] || match[1]);
    if (start < min || end > max || start > end) return;
    choose(`${start}-${end}`);
    load();
    card.scrollIntoView();
  }
  if (min < max) {
    controls.hidden = false;
    window.addEventListener("hashchange", followLink);
    followLink();
  }
}
