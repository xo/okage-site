// The Lottie player of the animations. src/lib/directives.mjs writes a button
// with the class ok-lottie and the address of a Lottie file. This script
// loads lottie-web only on a page that has such a button, and plays the file
// as SVG, in a loop. A click pauses the animation, and the next click plays
// it again. A reader who asks the system for less motion sees the first
// frame, and a click plays it.

type Player = import("lottie-web").AnimationItem;

async function startPlayer(el: HTMLButtonElement): Promise<void> {
  if (el.dataset.started) return;
  el.dataset.started = "true";
  const src = el.dataset.src;
  if (!src) return;
  const { default: lottie } = await import("lottie-web/build/player/lottie_light");
  const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const anim: Player = lottie.loadAnimation({
    container: el,
    renderer: "svg",
    loop: true,
    autoplay: !still,
    path: src,
    rendererSettings: { preserveAspectRatio: "xMidYMid meet" },
  });
  el.setAttribute("aria-pressed", String(!still));
  anim.addEventListener("data_failed", () => {
    anim.destroy();
    el.textContent = "The Lottie file did not load.";
  });
  el.addEventListener("click", () => {
    if (anim.isPaused) anim.play();
    else anim.pause();
    el.setAttribute("aria-pressed", String(!anim.isPaused));
  });
}

function initPlayers(): void {
  for (const el of document.querySelectorAll<HTMLButtonElement>(".ok-lottie")) {
    void startPlayer(el);
  }
}

initPlayers();
document.addEventListener("astro:page-load", initPlayers);
