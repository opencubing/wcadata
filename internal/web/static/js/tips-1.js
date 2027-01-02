function beside(pointer, size, start, end) {
  const gap = 12;
  const after = pointer + gap;
  const position = after + size <= end ? after : pointer - gap - size;
  return Math.max(start, Math.min(position, end - size));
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
  }
}, { passive: true });
