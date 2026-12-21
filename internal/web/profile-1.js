const photos = new Map();

async function thumbnail(id) {
  const response = await fetch(`https://www.worldcubeassociation.org/api/v0/persons/${id}`, {
    credentials: "omit",
    referrerPolicy: "no-referrer",
    signal: AbortSignal.timeout(4500),
  });
  if (!response.ok) return;
  const { person } = await response.json();
  const avatar = person?.avatar;
  if (!avatar?.thumb_url || avatar.is_default || avatar.status !== "approved") return;
  const photo = new URL(avatar.thumb_url);
  if (photo.origin === "https://avatars.worldcubeassociation.org") return photo.href;
}

const observer = new IntersectionObserver(entries => {
  for (const { target, isIntersecting } of entries) {
    if (!isIntersecting) continue;
    observer.unobserve(target);
    const id = target.dataset.avatar;
    if (!photos.has(id)) photos.set(id, thumbnail(id).catch(() => {}));
    photos.get(id).then(async url => {
      if (!url) return;
      const image = new Image();
      image.alt = "";
      image.referrerPolicy = "no-referrer";
      image.src = url;
      try {
        await image.decode();
        target.append(image);
      } catch {
        // Keep the placeholder if the WCA image is unavailable.
      }
    });
  }
});

document.querySelectorAll("[data-avatar]").forEach(node => observer.observe(node));
