const cacheKey = "wca-avatar-cache";
const pauseKey = "wca-avatar-pause-until";
const hour = 60 * 60 * 1000;
const defaultPause = 5 * 60 * 1000;
const primary = document.querySelector(".profile-person [data-avatar]");
const marker = document.querySelector(".position-photo");
const requested = new WeakSet();

function read(storage, key) {
  try {
    return window[storage].getItem(key);
  } catch {
    return null;
  }
}

function write(storage, key, value) {
  try {
    window[storage].setItem(key, value);
  } catch {
    // The photos are optional when browser storage is unavailable.
  }
}

function cachedPhotos() {
  try {
    return (JSON.parse(read("sessionStorage", cacheKey)) || [])
      .filter(photo => photo.expires > Date.now());
  } catch {
    return [];
  }
}

function approvedURL(raw) {
  try {
    const url = new URL(raw);
    if (url.origin === "https://avatars.worldcubeassociation.org" && !url.username && !url.password) return url.href;
  } catch {
    return null;
  }
  return null;
}

let pausedUntil = 0;
let nextRequest = 0;

function pause(retryAfter, fallback) {
  const now = Date.now();
  const retry = /^\d+$/.test(retryAfter)
    ? now + Number(retryAfter) * 1000
    : Date.parse(retryAfter);
  pausedUntil = Number.isFinite(retry) ? Math.max(now + 1000, retry) : now + fallback;
  write("localStorage", pauseKey, String(pausedUntil));
}

async function thumbnail(id) {
  const photos = cachedPhotos();
  const cached = photos.find(photo => photo.id === id);
  if (cached) return approvedURL(cached.url);

  const wait = nextRequest - Date.now();
  if (wait > 0) await new Promise(resolve => setTimeout(resolve, wait));
  if (Date.now() < Math.max(pausedUntil, Number(read("localStorage", pauseKey)) || 0)) return;
  nextRequest = Date.now() + 1000;

  let response;
  try {
    response = await fetch(`https://www.worldcubeassociation.org/api/v0/persons/${id}`, {
      credentials: "omit",
      referrerPolicy: "no-referrer",
      signal: AbortSignal.timeout(4500),
    });
  } catch {
    // A cross-origin 429 without CORS headers also appears as a failed fetch.
    pause(null, defaultPause);
    return;
  }
  if (response.status === 429 || response.status === 503) {
    pause(response.headers.get("Retry-After"), defaultPause);
    return;
  }
  if (response.status === 403) {
    pause(null, defaultPause);
    return;
  }
  if (!response.ok) return;

  const { person } = await response.json();
  if (!person) return;
  const avatar = person.avatar;
  const url = !avatar?.is_default && avatar?.status === "approved" ? approvedURL(avatar.thumb_url) : null;
  const entry = { id, url, expires: Date.now() + (url ? hour : hour / 4) };
  write("sessionStorage", cacheKey, JSON.stringify([entry, ...cachedPhotos().filter(p => p.id !== id)].slice(0, 32)));
  return url;
}

async function showPhoto(avatar, url) {
  if (!url) return;
  const image = new Image();
  image.alt = "";
  image.referrerPolicy = "no-referrer";
  image.src = url;
  try {
    await image.decode();
  } catch {
    return;
  }
  avatar.append(image);
  if (avatar === primary && marker) {
    // Keep the photo outside the SVG so a standalone export uses the initials.
    marker.closest(".profile-report").style.setProperty("--profile-photo", `url(${JSON.stringify(url)})`);
  }
}

let queue = Promise.resolve();
const observer = new IntersectionObserver(entries => {
  for (const { target, isIntersecting } of entries) {
    if (!isIntersecting) continue;
    observer.unobserve(target);
    const avatar = target === marker ? primary : target;
    if (requested.has(avatar)) continue;
    requested.add(avatar);
    queue = queue.then(async () => {
      showPhoto(avatar, await thumbnail(avatar.dataset.avatar));
    }).catch(() => {});
  }
});

document.querySelectorAll("[data-avatar]").forEach(node => observer.observe(node));
if (primary && marker) observer.observe(marker);
