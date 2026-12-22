const dialog = document.querySelector(".search");
const opener = document.querySelector(".search-open");
const input = dialog.querySelector("input");
const list = dialog.querySelector(".search-list");
const status = dialog.querySelector(".search-status");

const limits = { chart: 8, country: 5, event: 5, person: 8, page: 5 };
// NFKD leaves these letters whole. The server folds the names of people in the same way, in search_people.go.
const letters = { "ı": "i", "ł": "l", "đ": "d", "ø": "o", "ß": "ss", "×": "x" };
let entries;
let loading;
let people = [];
let peopleTotal = 0;
let asked = "";
let timer;
let options = [];
let active = -1;
let moved = false;

// Starts with a space, so that a space before a word finds where words begin.
function fold(text) {
  return " " + text.normalize("NFKD").toLowerCase().replace(/\p{M}/gu, "")
    .replace(/[ıłđøß×]/g, letter => letters[letter]).replace(/[^\p{L}\p{N}]+/gu, " ").trim();
}

function flatten(pages) {
  return pages.flatMap(({ k: kind, p: href, t: title, i: icon, w: words = "", c: charts = [] }) => {
    const page = fold(title);
    const context = page + fold(words);
    return [
      { kind, href, title, icon, fields: [page, fold(words)] },
      ...charts.map(chart => ({
        kind: "chart", href: `${href}#${chart.i}`, title: chart.t, icon, note: title,
        fields: [fold(chart.t), fold(chart.w ?? ""), context],
      })),
    ];
  });
}

async function load() {
  const response = await fetch(dialog.dataset.index);
  if (!response.ok) throw new Error(`Search index: HTTP ${response.status}`);
  entries = flatten(await response.json());
}

// Lower is better: a title before other words, and the start of a word before its middle.
function rank({ fields }, words) {
  let total = fields[0] === ` ${words.join(" ")}` ? -1 : 0;
  for (const word of words) {
    total += Math.min(...fields.map((text, i) => {
      if (text.includes(` ${word}`)) return i;
      return text.includes(word) ? i + fields.length : Infinity;
    }));
  }
  return total;
}

function find(words) {
  const groups = new Map(Object.keys(limits).map(kind => [kind, []]));
  for (const entry of entries.concat(people)) {
    const score = rank(entry, words);
    if (score < Infinity) groups.get(entry.kind).push({ entry, score });
  }
  const found = [...groups].filter(([, matches]) => matches.length);
  for (const [, matches] of found) matches.sort((a, b) => a.score - b.score);
  return found.sort(([, a], [, b]) => a[0].score - b[0].score);
}

function select(position) {
  options[active]?.setAttribute("aria-selected", "false");
  active = position;
  const option = options[active];
  option?.setAttribute("aria-selected", "true");
  if (option) input.setAttribute("aria-activedescendant", option.id);
  else input.removeAttribute("aria-activedescendant");
}

function row({ href, title, icon, note }, id) {
  const link = document.createElement("a");
  Object.assign(link, { id, href, tabIndex: -1 });
  link.setAttribute("role", "option");
  link.setAttribute("aria-selected", "false");
  if (icon) {
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", "0 0 24 24");
    svg.setAttribute("aria-hidden", "true");
    const use = document.createElementNS("http://www.w3.org/2000/svg", "use");
    use.setAttribute("href", `${dialog.dataset.icons}#${icon}`);
    svg.append(use);
    link.append(svg);
  }
  const text = document.createElement("span");
  text.append(title);
  if (note) {
    const small = document.createElement("small");
    small.textContent = note;
    text.append(" ", small);
  }
  link.append(text);
  return link;
}

function render() {
  if (!entries) return;
  const kept = options[active]?.href;
  const words = fold(input.value).split(" ").filter(Boolean);
  const found = words.length ? find(words) : [];
  options = [];
  list.replaceChildren(...found.map(([kind, matches]) => {
    const group = document.createElement("div");
    group.setAttribute("role", "group");
    const heading = document.createElement("p");
    heading.id = `search-${kind}`;
    heading.textContent = dialog.dataset[kind];
    group.setAttribute("aria-labelledby", heading.id);
    const rows = matches.slice(0, limits[kind]).map(({ entry }, i) => row(entry, `search-${kind}-${i}`));
    options.push(...rows);
    group.append(heading, ...rows);
    return group;
  }));
  list.scrollTop = 0;
  input.setAttribute("aria-expanded", options.length > 0);
  select(options.length ? Math.max(0, moved ? options.findIndex(({ href }) => href === kept) : 0) : -1);
  const total = found.reduce((sum, [kind, matches]) => sum + (kind === "person" ? Math.max(matches.length, peopleTotal) : matches.length), 0);
  if (total) status.textContent = dialog.dataset.shown.replace("%d", options.length).replace("%d", total);
  else status.textContent = input.value.trim() && !timer ? dialog.dataset.none.replace("%s", () => input.value.trim()) : "";
}

async function findPeople(text) {
  let found = { total: 0, people: null };
  try {
    const response = await fetch(dialog.dataset.people, { method: "POST", body: text });
    if (response.ok) found = await response.json();
  } catch {} // The other results still help.
  if (text !== asked) return;
  timer = undefined;
  peopleTotal = found.total;
  people = (found.people ?? []).map(({ i: id, n: name, c: icon }) => ({
    kind: "person", href: dialog.dataset.profiles + id, title: name, icon, note: id, fields: [fold(name), fold(id)],
  }));
  render();
}

function update() {
  const text = input.value.trim();
  if (text !== asked) {
    asked = text;
    moved = false;
    peopleTotal = 0;
    clearTimeout(timer);
    timer = text ? setTimeout(findPeople, 150, text) : undefined;
  }
  loading ??= load().catch(() => {
    loading = undefined;
    status.textContent = dialog.dataset.error;
  });
  loading.then(render);
}

function open() {
  dialog.showModal();
  input.select();
  update();
}

opener.addEventListener("click", open);
dialog.querySelector(".search-close").addEventListener("click", () => dialog.close());
input.addEventListener("input", update);

input.addEventListener("keydown", event => {
  if (event.isComposing || !options.length) return;
  const step = { ArrowDown: 1, ArrowUp: -1 }[event.key];
  if (step) {
    moved = true;
    select((active + step + options.length) % options.length);
    options[active].scrollIntoView({ block: "nearest" });
  } else if (event.key === "Enter") {
    options[active].dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, ctrlKey: event.ctrlKey, metaKey: event.metaKey, shiftKey: event.shiftKey }));
  } else {
    return;
  }
  event.preventDefault();
});

list.addEventListener("pointermove", ({ target }) => {
  const position = options.indexOf(target.closest("a"));
  if (position === -1 || position === active) return;
  moved = true;
  select(position);
});
list.addEventListener("click", event => {
  if (event.target.closest("a") && !event.ctrlKey && !event.metaKey && !event.shiftKey) dialog.close();
});

if (!("closedBy" in HTMLDialogElement.prototype)) {
  const outside = ({ clientX: x, clientY: y }) => {
    const box = dialog.getBoundingClientRect();
    return x < box.left || x > box.right || y < box.top || y > box.bottom;
  };
  let pressedOutside = false;
  dialog.addEventListener("pointerdown", event => { pressedOutside = outside(event); });
  dialog.addEventListener("pointerup", event => { if (pressedOutside && outside(event)) dialog.close(); });
}

document.addEventListener("keydown", event => {
  if (event.key !== "/" || event.defaultPrevented || event.isComposing || event.ctrlKey || event.metaKey || event.altKey) return;
  if (dialog.open || event.target.isContentEditable || event.target.closest?.("input:not([type=range], [type=checkbox]), textarea, select")) return;
  event.preventDefault();
  open();
});
