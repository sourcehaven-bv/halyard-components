import { html, nothing, type TemplateResult } from "lit";
import { hue, initials } from "./format";
import type { ViewContext } from "./view";
import type { Face } from "./vocab";

/**
 * A round picture, or initials when there is none or it fails to load
 * (face@1, vocabulary 8). It has no name for a screen reader: the label
 * stands next to it. On a page change it moves to the same thing on the new page.
 */
export function face(view: ViewContext, f: Face | null): TemplateResult | typeof nothing {
  if (!f || (!f.name && !f.path)) return nothing;
  const url = f.path ? view.asset(f.path) : null;
  return html`<span class="hy-avatar hyc-face" data-hy-pair style=${`--hy-avatar-hue: ${hue(f.name)}`} aria-hidden="true">${initials(f.name)}${url
    ? html`<img src=${url} alt="" loading="lazy" decoding="async" referrerpolicy="same-origin" draggable="false"
        @load=${(e: Event) => ((e.currentTarget as HTMLElement).hidden = false)}
        @error=${(e: Event) => ((e.currentTarget as HTMLElement).hidden = true)} />`
    : nothing}</span>`;
}
