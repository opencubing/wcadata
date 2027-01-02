const namespace = "http://www.w3.org/2000/svg";
const properties = ["fill", "stroke", "stroke-width", "stroke-dasharray", "stroke-linecap",
  "stroke-linejoin", "opacity", "font-size", "font-weight", "text-anchor"];

function element(tag, attrs = {}, content) {
  const node = document.createElementNS(namespace, tag);
  for (const [name, value] of Object.entries(attrs)) node.setAttribute(name, value);
  if (content !== undefined) node.textContent = content;
  return node;
}

function graphic(svg) {
  const copy = svg.cloneNode(true);
  const source = [svg, ...svg.querySelectorAll("*")];
  const output = [copy, ...copy.querySelectorAll("*")];
  for (const [i, node] of source.entries()) {
    const clone = output[i];
    if (node.closest(".tip, .hit")) {
      clone.remove();
      continue;
    }
    const style = getComputedStyle(node);
    if (style.display === "none") {
      clone.remove();
      continue;
    }
    for (const name of properties) clone.setAttribute(name, style.getPropertyValue(name));
    if (clone.localName === "a") clone.removeAttribute("href");
  }
  const { width, height } = svg.viewBox.baseVal;
  copy.setAttribute("width", width);
  copy.setAttribute("height", height);
  return { node: copy, width, height };
}

function matrix(table) {
  const node = element("g");
  const box = table.getBoundingClientRect();
  for (const row of table.rows) {
    if (row.hasAttribute("data-filtered")) continue;
    let x = 0;
    for (const cell of row.cells) {
      const { y, width, height } = cell.getBoundingClientRect();
      const style = getComputedStyle(cell);
      const top = y - box.y;
      node.append(element("rect", { x, y: top, width: width - 1, height: height - 1, fill: style.backgroundColor }));
      const text = element("text", {
        x: x + width / 2, y: top + height / 2 + 5,
        "text-anchor": "middle", "font-size": style.fontSize, fill: style.color,
      }, cell.textContent.trim());
      node.append(text);
      x += width;
    }
  }
  return { node, width: box.width, height: box.height };
}

async function inlineAssets(image) {
  const assets = new Map();
  const defs = element("defs");
  for (const use of image.querySelectorAll("use")) {
    const url = new URL(use.getAttribute("href"), location.href);
    const id = url.hash.slice(1);
    url.hash = "";
    const key = url.href;
    if (!assets.has(key)) {
      const response = await fetch(key);
      if (!response.ok) throw new Error("Missing chart artwork");
      assets.set(key, new DOMParser().parseFromString(await response.text(), "image/svg+xml"));
    }
    if (!defs.querySelector(`[id="${id}"]`)) {
      const artwork = assets.get(key).getElementById(id);
      if (!artwork) throw new Error("Missing chart icon");
      defs.append(artwork.cloneNode(true));
    }
    use.setAttribute("href", `#${id}`);
  }
  image.prepend(defs);
}

function wrapWords(text, maxWidth, measure) {
  const lines = [];
  let line = "";
  for (const word of text.split(/\s+/)) {
    const next = line ? `${line} ${word}` : word;
    if (line && measure.measureText(next).width > maxWidth) {
      lines.push(line);
      line = word;
    } else {
      line = next;
    }
  }
  if (line) lines.push(line);
  return lines;
}

export async function downloadChart(card) {
  const plot = card.querySelector(".plot");
  const svg = plot.querySelector(":scope > svg");
  const chart = svg ? graphic(svg) : matrix(plot.querySelector(".heat"));
  const event = card.querySelector(".chart-head h3")?.textContent.trim();
  const topic = card.closest(".analysis-topic")?.querySelector("h2").textContent.trim();
  const title = topic ? `${topic}: ${event}` : card.querySelector("h2").textContent.trim();
  const note = card.querySelector(".chart-head + p").textContent.trim();
  const observation = card.querySelector(".chart-observation")?.textContent.trim();
  const context = (card.querySelector(".chart-subject") || document.querySelector(".tabs [aria-current], main .heading h2") || document.querySelector("main h1"))?.textContent.trim();
  const brand = card.querySelector(".chart-brand");
  const credit = document.querySelector('meta[name="wca-export-credit"]').content;
  const width = Math.ceil(Math.max(chart.width + 36, 560, title.length * 12 + 36));
  const copy = element("g", { "font-size": 14 });
  const measure = document.createElement("canvas").getContext("2d");
  measure.font = "14px Arial, sans-serif";
  let top = context ? 99 : 78;
  for (const [className, text, fill] of [["description", note, "#5f5f5f"], ["observation", observation, "#161616"]]) {
    if (!text) continue;
    const paragraph = element("g", { class: className, fill });
    for (const line of wrapWords(text, Math.min(690, width - 36), measure)) {
      paragraph.append(element("text", { x: 18, y: top }, line));
      top += 18;
    }
    copy.append(paragraph);
    top += 5;
  }
  const legend = element("g");
  let left = 18;
  for (const item of card.querySelectorAll(".legend li:not([data-filtered])")) {
    const itemWidth = item.textContent.length * 7 + 30;
    if (left + itemWidth > width - 18) {
      left = 18;
      top += 20;
    }
    legend.append(element("rect", { x: left, y: top - 11, width: 11, height: 11, rx: 2, fill: getComputedStyle(item).getPropertyValue("--color").trim() }),
      element("text", { x: left + 16, y: top, "font-size": 13 }, item.textContent));
    left += itemWidth;
  }
  top += 13;
  const height = Math.ceil(chart.height + top + 44);
  const brandColor = getComputedStyle(brand.querySelector("svg")).fill;
  const image = element("svg", { width, height, viewBox: `0 0 ${width} ${height}`, "font-family": "Arial, sans-serif" });
  image.append(element("title", {}, title),
    element("desc", {}, [note, observation].filter(Boolean).join(" ")),
    element("rect", { width, height, fill: "#fff" }),
    element("text", { x: 18, y: 56, "font-size": 22, "font-family": "Georgia, serif" }, title),
    element("text", { x: width - 18, y: 25, "font-size": 16, "font-family": "Georgia, serif", "text-anchor": "end", fill: brandColor }, brand.textContent.trim()));
  const logo = brand.querySelector("svg").cloneNode(true);
  for (const [key, value] of Object.entries({ x: width - 138, y: 11, width: 18, height: 18, fill: brandColor })) {
    logo.setAttribute(key, value);
  }
  image.append(logo);
  if (context) image.append(element("text", { x: 18, y: 77, "font-size": 13, fill: "#5f5f5f" }, context));
  image.append(copy);
  const body = element("g", { transform: `translate(${(width - chart.width) / 2} ${top})` });
  body.append(chart.node);
  image.append(legend, body, element("text", { x: 18, y: height - 16, "font-size": 12, fill: "#5f5f5f" }, credit));
  await inlineAssets(image);
  const url = URL.createObjectURL(new Blob([new XMLSerializer().serializeToString(image)], { type: "image/svg+xml" }));
  const path = location.pathname.split("/").filter(Boolean).join("-");
  const link = document.createElement("a");
  link.href = url;
  link.download = ["wca-analysis", path, card.id].filter(Boolean).join("-") + ".svg";
  document.body.append(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 10000);
}
