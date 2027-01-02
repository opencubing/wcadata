const menu = document.querySelector('nav[aria-label="Main"]');

document.addEventListener("click", ({ target }) => {
  const open = menu.querySelector("details[open]");
  if (open && (!open.contains(target) || target.closest(".menu-panel a"))) open.open = false;
});

document.addEventListener("keydown", event => {
  if (event.key !== "Escape") return;
  const open = menu.querySelector("details[open]");
  if (!open) return;
  open.open = false;
  open.querySelector("summary").focus();
});
