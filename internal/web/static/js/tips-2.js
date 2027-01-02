function beside(pointer, size, start, end) {
  const gap = 12;
  const after = pointer + gap;
  const position = after + size <= end ? after : pointer - gap - size;
  return Math.max(start, Math.min(position, end - size));
}

// Columns are drawn before the bands that receive the pointer, so they are matched by position.
function highlight(band) {
  const svg = band.ownerSVGElement;
  const { x, width } = band.querySelector(".hit:not(.icon-hit)");
  const start = x.baseVal.value;
  const end = start + width.baseVal.value;
  for (const column of svg.querySelectorAll(".column")) {
    const left = parseFloat(column.getAttribute("d").slice(1));
    column.classList.toggle("current", left >= start && left < end);
  }
  svg.classList.add("focused");
}

function clearHighlight(band) {
  band.ownerSVGElement.classList.remove("focused");
}

document.addEventListener("pointerover", (event) => {
  const band = event.target.closest(".plot .band");
  if (band && event.pointerType === "mouse") highlight(band);
}, { passive: true });

document.addEventListener("focusin", (event) => {
  if (!event.target.matches(".plot :focus-visible")) return;
  const band = event.target.closest(".band") || event.target.querySelector(".band");
  if (band) highlight(band);
});

document.addEventListener("focusout", (event) => {
  const band = event.target.closest(".plot .band") || event.target.closest(".plot a")?.querySelector(".band");
  if (band) clearHighlight(band);
});

if (matchMedia("(width < 60rem)").matches) {
  for (const plot of document.querySelectorAll("[data-latest]")) plot.scrollLeft = plot.scrollWidth;
}

document.addEventListener("pointermove", (event) => {
  if (event.pointerType !== "mouse") return;
  const band = event.target.closest(".plot .band");
  if (!band) return;

  const tip = band.querySelector(".tip-card");
  const box = tip.firstElementChild;
  const matrix = band.ownerSVGElement.getScreenCTM();
  const bounds = band.closest(".plot").getBoundingClientRect();
  const x = beside(event.clientX, box.width.baseVal.value * matrix.a,
    Math.max(4, bounds.left + 4), Math.min(document.documentElement.clientWidth, bounds.right) - 4);
  const y = beside(event.clientY, box.height.baseVal.value * matrix.d,
    Math.max(4, bounds.top + 4), Math.min(document.documentElement.clientHeight, bounds.bottom) - 4);
  const dx = (x - matrix.e) / matrix.a - box.x.baseVal.value;
  const dy = (y - matrix.f) / matrix.d - box.y.baseVal.value;
  tip.style.setProperty("--cursor-tip", `translate(${dx}px, ${dy}px)`);
}, { passive: true });

document.addEventListener("pointerout", (event) => {
  const band = event.target.closest(".plot .band");
  if (band && !band.contains(event.relatedTarget)) {
    band.querySelector(".tip-card").style.removeProperty("--cursor-tip");
    clearHighlight(band);
  }
}, { passive: true });
