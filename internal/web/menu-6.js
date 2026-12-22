const header = document.querySelector(".site-header");
const index = header.querySelector(".header-index");
const sections = [...index.querySelectorAll(".header-item")];
const menus = [...header.querySelectorAll(".mobile-index, .header-language")];
let active = -1;
let closeTimer;

function closeSection() {
  if (active === -1) return;
  const menu = sections[active];
  delete menu.dataset.open;
  delete menu.dataset.slide;
  menu.firstElementChild.setAttribute("aria-expanded", "false");
  active = -1;
}

function openSection(position) {
  if (position === active) return;
  const menu = sections[position];
  if (active !== -1) menu.dataset.slide = active < position ? "next" : "previous";
  closeSection();
  active = position;
  menu.dataset.open = "";
  menu.firstElementChild.setAttribute("aria-expanded", "true");
}

for (const [position, menu] of sections.entries()) {
  const trigger = menu.firstElementChild;
  trigger.setAttribute("aria-controls", menu.querySelector(".desk-panel").id);
  trigger.setAttribute("aria-expanded", "false");
  trigger.addEventListener("pointerenter", event => {
    if (event.pointerType !== "mouse" || position === active) return;
    const focusInPanel = sections[active]?.querySelector(".desk-panel").contains(document.activeElement);
    if (focusInPanel && document.activeElement.matches(":focus-visible")) return;
    openSection(position);
    if (focusInPanel) trigger.focus({ preventScroll: true });
  });
  trigger.addEventListener("focus", () => {
    if (trigger.matches(":focus-visible")) openSection(position);
  });

  const categories = [...menu.querySelectorAll(".menu-rail button")];
  const shelves = [...menu.querySelectorAll(".directory-shelf")];
  const selectCategory = active => {
    categories.forEach((button, i) => {
      button.setAttribute("aria-pressed", i === active);
      shelves[i].hidden = i !== active;
      shelves[i].toggleAttribute("data-changed", i === active);
    });
  };
  shelves.forEach((shelf, i) => { shelf.hidden = i !== 0; });
  categories.forEach((button, i) => {
    button.addEventListener("click", () => selectCategory(i));
  });
}
header.dataset.enhanced = "";

index.addEventListener("pointerenter", () => clearTimeout(closeTimer));
index.addEventListener("pointerleave", event => {
  if (event.pointerType !== "mouse") return;
  // Leave time to cross the gap between the links and the panel.
  closeTimer = setTimeout(() => {
    if (!index.querySelector(":focus-visible")) closeSection();
  }, 180);
});

const revealDistance = 12;
let barHeight = header.offsetHeight;
let scrollEdge = Math.max(0, window.scrollY);

function updateHeader() {
  const y = Math.max(0, window.scrollY);
  const scrolled = y > barHeight;
  header.toggleAttribute("data-scrolled", scrolled);
  const hidden = header.hasAttribute("data-nav-hidden");
  if (!scrolled || (hidden && scrollEdge - y >= revealDistance) || (!hidden && y - scrollEdge >= revealDistance)) {
    header.toggleAttribute("data-nav-hidden", scrolled && !hidden);
    scrollEdge = y;
  } else {
    scrollEdge = hidden ? Math.max(scrollEdge, y) : Math.min(scrollEdge, y);
  }
}

window.addEventListener("scroll", updateHeader, { passive: true });
window.addEventListener("resize", () => {
  barHeight = header.offsetHeight;
  if (!index.getClientRects().length) closeSection();
  for (const menu of menus) if (!menu.getClientRects().length) menu.open = false;
  updateHeader();
});
updateHeader();

document.addEventListener("click", ({ target }) => {
  if (!index.contains(target) || target.closest(".desk-panel a")) closeSection();
  for (const menu of menus) if (!menu.contains(target) || target.closest("a")) menu.open = false;
});

document.addEventListener("focusin", ({ target }) => {
  if (!sections[active]?.contains(target)) closeSection();
  for (const menu of menus) if (!menu.contains(target)) menu.open = false;
});

document.addEventListener("keydown", event => {
  if (event.key !== "Escape" || event.defaultPrevented) return;
  if (active !== -1) {
    if (index.contains(document.activeElement)) sections[active].firstElementChild.focus();
    closeSection();
    event.preventDefault();
  }
  for (const menu of menus.filter(menu => menu.open)) {
    if (menu.contains(document.activeElement)) menu.querySelector("summary").focus();
    menu.open = false;
    event.preventDefault();
  }
});
