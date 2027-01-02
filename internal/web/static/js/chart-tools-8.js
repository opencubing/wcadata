function setupDisplay(form, card, tell) {
  const plot = card.querySelector(".plot");
  const { size, values, guides } = form.elements;
  const fieldset = form.querySelector("fieldset");
  const list = form.querySelector(".chart-choices");
  const search = fieldset.querySelector("input");
  const noMatches = form.querySelector(".chart-no-matches");
  const percent = new Intl.NumberFormat(document.documentElement.lang, { style: "percent" });
  form.querySelector("[data-values]").hidden = !plot.querySelector(".value");
  form.querySelector("[data-guides]").hidden = !plot.querySelector(".grid");

  const groups = new Map();
  for (const node of card.querySelectorAll("[data-group]")) {
    const key = node.dataset.group;
    if (!key) continue;
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key).push(node);
  }

  const categories = [...card.querySelectorAll(".legend li, [data-series], [data-entry-label]")].map(node =>
    [node.dataset.group, node.dataset.series || node.dataset.entryLabel || node.textContent]);
  const choices = [];
  if (categories.length > 1) {
    fieldset.hidden = false;
    search.parentElement.hidden = categories.length < 8;
    for (const [key, name] of categories) {
      const label = document.createElement("label");
      const input = document.createElement("input");
      input.type = "checkbox";
      input.defaultChecked = true;
      label.append(input, name);
      list.append(label);
      choices.push({ key, name, input, label });
    }
  }

  function update() {
    plot.style.setProperty("--label-scale", size.value / 100);
    size.parentElement.querySelector("output").value = percent.format(size.value / 100);
    plot.toggleAttribute("data-guides-off", !guides.checked);
    plot.toggleAttribute("data-values-off", !values.checked);
    plot.toggleAttribute("data-partial", choices.some(choice => !choice.input.checked));
    const query = search.value.trim().toLocaleLowerCase();
    for (const { key, name, input, label } of choices) {
      label.hidden = !name.toLocaleLowerCase().includes(query);
      for (const node of groups.get(key) || []) node.toggleAttribute("data-filtered", !input.checked);
    }
    noMatches.hidden = choices.some(({ label }) => !label.hidden);
  }

  form.addEventListener("submit", event => event.preventDefault());
  form.addEventListener("input", ({ target }) => {
    if (list.contains(target) && choices.every(choice => !choice.input.checked)) {
      target.checked = true;
      tell("required");
    }
    update();
  });
  form.addEventListener("reset", () => requestAnimationFrame(update));
}

function setDisplay(button, open) {
  button.setAttribute("aria-expanded", open);
  button.nextElementSibling.hidden = !open;
}

// Other sites never see what comes after the #, so the chart goes in the address too.
function chartLink(id) {
  const url = new URL(location.href);
  url.search = new URLSearchParams({ chart: id });
  return url;
}

function nameChart() {
  const id = location.hash.slice(1);
  if (!id || !document.getElementById(id)?.matches(".card:has(.chart-tools)")) return;
  const url = chartLink(id);
  if (url.href !== location.href) history.replaceState(history.state, "", url);
}

export function setupChartTools(card) {
  const tools = card.querySelector(".chart-tools");
  if (!tools) return;
  const display = tools.querySelector("[data-display]");
  const status = tools.querySelector(".chart-status");
  let timer;
  function tell(key) {
    clearTimeout(timer);
    status.value = status.dataset[key];
    if (key !== "downloading") timer = setTimeout(() => { status.value = ""; }, 3000);
  }
  display.parentElement.hidden = false;
  display.addEventListener("click", () => setupDisplay(display.nextElementSibling, card, tell), { once: true });
  display.addEventListener("click", () => setDisplay(display, display.getAttribute("aria-expanded") === "false"));
  const copy = tools.querySelector("[data-copy]");
  copy.hidden = !card.id;
  copy.addEventListener("click", async () => {
    const url = chartLink(card.id);
    url.hash = card.dataset.shareHash || card.id;
    try {
      await navigator.clipboard.writeText(url.href);
      tell("copied");
    } catch {
      window.prompt(status.dataset.copyPrompt, url.href);
    }
  });
  const download = tools.querySelector("[data-download]");
  download.hidden = false;
  download.addEventListener("click", async () => {
    download.disabled = true;
    tell("downloading");
    try {
      const { downloadChart } = await import("./chart-image-5.js");
      await downloadChart(card);
      tell("downloaded");
    } catch {
      tell("downloadError");
    } finally {
      download.disabled = false;
    }
  });
}

for (const card of document.querySelectorAll(".card")) setupChartTools(card);
nameChart();
addEventListener("hashchange", nameChart);
if (document.querySelector(".range-controls")) import("./chart-range-2.js");

document.addEventListener("click", ({ target }) => {
  for (const button of document.querySelectorAll("[data-display][aria-expanded='true']")) {
    if (!button.parentElement.contains(target)) setDisplay(button, false);
  }
});
document.addEventListener("keydown", event => {
  if (event.key !== "Escape") return;
  const button = event.target.closest(".chart-display")?.querySelector("[data-display][aria-expanded='true']");
  if (!button) return;
  setDisplay(button, false);
  button.focus();
});
