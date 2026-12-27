/**
 * Moves the items of a list to their new places after a redraw, so the eye
 * keeps them: an item that stays slides, a new one fades in. Items pair by
 * their `data-hy-block` id. Nothing moves on the first draw or with reduced
 * motion.
 */
const EASE = "cubic-bezier(0.16, 1, 0.3, 1)";
/** Longer lists change without motion: measuring them would delay the input. */
const MAX_ITEMS = 200;

export type Places = ReadonlyMap<string, DOMRect>;

const items = (el: Element): HTMLElement[] => [...el.querySelectorAll<HTMLElement>("[data-hy-move]")];

/** The places of the items now, or null when their next change is not drawn as motion. */
export function placesOf(el: Element): Places | null {
  if (typeof matchMedia !== "function" || matchMedia("(prefers-reduced-motion: reduce)").matches) return null;
  const all = items(el);
  if (!all.length || all.length > MAX_ITEMS) return null;
  return new Map(all.map((x) => [x.dataset.hyMove!, x.getBoundingClientRect()]));
}

/** Plays the change from the places before a redraw. */
export function playMoves(el: Element, before: Places | null): void {
  if (!before) return;
  for (const x of items(el)) {
    if (typeof x.animate !== "function") return;
    const old = before.get(x.dataset.hyMove!);
    if (!old) {
      x.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 220, easing: "ease-out" });
      continue;
    }
    const now = x.getBoundingClientRect();
    const dx = old.left - now.left;
    const dy = old.top - now.top;
    if (Math.abs(dx) < 1 && Math.abs(dy) < 1) continue;
    x.animate([{ transform: `translate(${dx}px, ${dy}px)` }, { transform: "none" }], { duration: 320, easing: EASE });
  }
}
