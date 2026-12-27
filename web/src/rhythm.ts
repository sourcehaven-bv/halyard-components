import { validPath, type Block } from "@sourcehaven/halyard";
import { plainClick } from "@sourcehaven/halyard/lit";
import { html, nothing, type TemplateResult } from "lit";
import { fieldText } from "./format";
import type { ViewContext } from "./view";
import { parseTime, type RhythmV1 } from "./vocab";

/** The most moments a client draws (vocabulary 13). */
export const MAX_MOMENTS = 60;

export interface PlacedMoment {
  /** Percent of the line. */
  at: number;
  title: string;
  path: string;
}

export interface RhythmLine {
  moments: PlacedMoment[];
  next: number | null;
}

/** The places on the line, or null when `from` and `to` do not span a time. */
export function rhythmLine(p: RhythmV1): RhythmLine | null {
  const from = parseTime(p.from);
  const to = parseTime(p.to);
  if (from === null || to === null || to <= from) return null;
  const place = (s: string): number | null => {
    const t = parseTime(s);
    return t === null || t < from || t > to ? null : ((t - from) / (to - from)) * 100;
  };
  const moments: PlacedMoment[] = [];
  for (const m of p.moments.slice(0, MAX_MOMENTS)) {
    const at = place(m.at);
    if (at === null) continue;
    const when = fieldText({ value: m.at, kind: m.at.length === 10 ? "date" : "instant", raw: m.at });
    moments.push({ at, title: m.label ? `${m.label}, ${when}` : when, path: m.path && validPath(m.path) ? m.path : "" });
  }
  return { moments, next: place(p.next) };
}

/** A `halyard-components.rhythm@1`: the summary, then the line (vocabulary 11.15). */
export function rhythm(view: ViewContext, block: Block, p: RhythmV1): TemplateResult {
  const line = rhythmLine(p);
  return html`<section class="hyc-rhythm" data-hy-block=${block.id} tabindex="0" aria-label=${block.label || nothing} @focusin=${() => view.select(block.id)}>
    <p>${p.summary}</p>
    ${line
      ? html`<div class="hyc-rhythm-line">
          ${line.moments.map((m) => {
            const url = m.path ? view.href(m.path) : null;
            const at = `inset-inline-start: ${m.at.toFixed(2)}%`;
            return url
              ? html`<a class="hyc-rhythm-moment" style=${at} href=${url} title=${m.title} aria-label=${m.title} @click=${(e: MouseEvent) => {
                  if (!plainClick(e)) return;
                  e.preventDefault();
                  view.open(m.path);
                }}></a>`
              : html`<span class="hyc-rhythm-moment" style=${at} title=${m.title} aria-hidden="true"></span>`;
          })}
          ${line.next === null
            ? nothing
            : html`<span class="hyc-rhythm-next" ?data-planned=${p.planned} style=${`inset-inline-start: ${line.next.toFixed(2)}%`} aria-hidden="true"></span>`}
        </div>`
      : nothing}
  </section>`;
}
