import type { Block, TreeNode } from "@sourcehaven/halyard";
import { plainClick, type Host, type Renderers } from "@sourcehaven/halyard/lit";
import { html, nothing, type PropertyValues, type TemplateResult } from "lit";
import { repeat } from "lit/directives/repeat.js";
import { actionCheck, checkBox, checkOf } from "./check";
import { claimedActions } from "./claims";
import { decorations } from "./decor";
import { drawBlock, splitLead } from "./draw";
import { face } from "./face";
import { fieldText, glyph } from "./format";
import { isLineForm, splitForms } from "./forms";
import { intlLocale, intlTimeZone, t } from "./i18n";
import { placesOf, playMoves, type Places } from "./moves";
import { labelOf } from "./names";
import { tabbedBody } from "./tabs-view";
import { actionBar, closeOnClick, decorBox, icon, fieldControls, lensFrame, thumbnail, toneMark } from "./ui";
import { firstNavigation, viewOf, type ViewContext } from "./view";
import { blockPeriod, blockProps, CHECK_OK, checkLens, decodeAgendaV1, decorIcon, isKind, isPageForm, lookOf, markupProps, T } from "./vocab";
import { LocalizedElement } from "./localized";

/** The start time of a record, or "" when it has no span or only days. */
function startTime(b: Block): string {
  const span = blockPeriod(b);
  if (!span || span.start.length === 10) return "";
  return new Intl.DateTimeFormat(intlLocale(), { timeStyle: "short", timeZone: intlTimeZone() }).format(Date.parse(span.start));
}

/** What stands before the labels of a part, so its labels line up. */
interface Slots {
  time: boolean;
  lead: boolean;
}

function slotsOf(view: ViewContext, nodes: readonly TreeNode[]): Slots {
  const rows = nodes.flatMap((n) => (n.block?.type === T.record ? [n.block] : []));
  return {
    time: rows.some((b) => startTime(b) !== ""),
    lead: rows.some((b) => !!blockProps(b).face || !!decorIcon(b.decor) || !!checkOf(b, view.resolver.blockActions(b.id))),
  };
}

/** One record: time, box, face, then the label over one line of fields that wraps (vocabulary 11.16). */
function row(view: ViewContext, b: Block, slots: Slots): TemplateResult {
  const p = blockProps(b);
  const all = view.resolver.blockActions(b.id);
  const check = checkOf(b, all);
  const nav = firstNavigation(all.filter((a) => a.scope.level === "block" && a !== check?.action));
  const to = nav ? view.resolver.fill(nav, b.id) : null;
  const url = to ? view.href(to) : null;
  const rest = all.filter((a) => a !== nav && a !== check?.action);
  const perf = { subject: b.id };
  const follow = (e: MouseEvent): void => {
    if (!nav || !plainClick(e)) return;
    e.preventDefault();
    view.run(nav, perf);
  };
  const time = startTime(b);
  // The box shows the field it changes.
  const boxed = check ? actionCheck(check.action)!.field : "";
  const fields = p.fields.filter((f) => f.value !== "" && (!f.field || f.field !== boxed));
  const label = labelOf(b);
  return decorBox(
    decorations("block", b.type, b.decor),
    html`<article class=${`hyc-agenda-row${view.selected === b.id ? " hy-selected" : ""}`} data-hy-block=${b.id} data-hy-move=${b.id} tabindex="0"
      aria-label=${b.label || nothing} @focusin=${() => view.select(b.id)}>
      ${time ? html`<time class="hyc-agenda-time">${time}</time>` : slots.time ? html`<span class="hyc-agenda-time"></span>` : nothing}
      ${check ? html`<span class="hyc-agenda-lead">${checkBox(view, b, check)}</span>` : nothing}
      ${p.face ? html`<span class="hyc-agenda-lead">${face(view, p.face)}</span>` : !check && decorIcon(b.decor) ? html`<span class="hyc-agenda-lead">${icon(glyph(decorIcon(b.decor)), 18)}</span>` : !check && slots.lead ? html`<span class="hyc-agenda-lead"></span>` : nothing}${thumbnail(view, p.thumb)}
      <div class="hyc-agenda-main">
        <div class="hyc-agenda-label">${toneMark(p.tone)}${!nav
          ? html`<span class="hy-title">${label}</span>`
          : url
            ? html`<a class="hy-title" href=${url} @click=${follow}>${label}</a>`
            : html`<button type="button" class="hy-title" @click=${follow}>${label}</button>`}</div>
        ${p.text ? html`<p class="hyc-agenda-text">${p.text}</p>` : nothing}
        ${fields.length
          ? html`<dl class="hyc-agenda-fields">${fields.map(
              (f) => html`<div data-field=${f.field || nothing}><dt>${f.label}</dt><dd>${fieldControls(view, fieldText(f), lookOf(p, f.field), f.field ? view.resolver.fieldActions(b.id, f.field) : [], { subject: b.id, field: f.field }, f.label)}</dd></div>`,
            )}</dl>`
          : nothing}
      </div>
      ${rest.length
        ? html`<details class="hy-menu">
            <summary class="hy-menu-button" aria-haspopup="true" aria-label=${b.label ? t("actionsFor", b.label) : t("actions")}>⋯</summary>
            <div class="hy-menu-list" @click=${closeOnClick}>${actionBar(view, rest, perf, true)}</div>
          </details>`
        : nothing}
    </article>`,
  );
}

/** The parts of one parent, by id: a new row does not redraw a form after it, so the form keeps its focus. */
function parts(view: ViewContext, nodes: readonly TreeNode[], slots: Slots, above = ""): unknown {
  return repeat(nodes, (n) => n.block?.id ?? n.markup!.id, (n) => part(view, n, slots, above));
}

function part(view: ViewContext, n: TreeNode, slots: Slots, above = ""): TemplateResult {
  if (n.block) return n.block.type === T.record ? row(view, n.block, slots) : html`${drawBlock(view, n.block)}`;
  const m = n.markup!;
  if (isPageForm(n)) {
    // A form with the label of its group does not repeat it.
    const named = !!m.label && m.label === above;
    return html`<div class=${`hyc-agenda-form${isLineForm(view, n) ? " hyc-line-form" : ""}${named ? " hyc-named" : ""}`}>${view.tree([n])}</div>`;
  }
  const p = markupProps(m);
  const title = labelOf(m);
  return decorBox(
    decorations("markup", m.kind, m.decor),
    html`<section class="hyc-agenda-part" data-hy-markup=${m.id} aria-label=${m.label || nothing}>
      ${m.label
        ? html`<header><h2>${title}</h2>${p.count === null || p.count < 0 ? nothing : html`<span class="hyc-agenda-count">${p.count}</span>`}${p.summary ? html`<p>${p.summary}</p>` : nothing}
            ${actionBar(view, view.resolver.markupActions(m.id), { subject: m.id }, true, title)}</header>`
        : nothing}
      ${parts(view, n.children, slotsOf(view, n.children), m.label)}
    </section>`,
  );
}

/** The column of an agenda. An element of its own, so its rows can move to their new places. */
export class HycAgenda extends LocalizedElement {
  static override properties = { view: { attribute: false }, root: { attribute: false } };
  declare view: ViewContext;
  declare root: TreeNode;
  private placed: Places | null = null;

  protected override createRenderRoot(): HTMLElement {
    return this;
  }

  protected override willUpdate(changed: PropertyValues): void {
    super.willUpdate(changed);
    this.placed = this.hasUpdated ? placesOf(this) : null;
  }

  protected override updated(): void {
    playMoves(this, this.placed);
  }

  protected override render(): TemplateResult {
    const asides = this.root.children.filter((n) => isKind(n, T.aside));
    const main = this.root.children.filter((n) => !isKind(n, T.aside));
    return html`<div class="hyc-agenda" ?data-aside=${asides.length > 0}>
      <div class="hyc-agenda-column">${parts(this.view, main, slotsOf(this.view, main))}</div>
      ${asides.map((n) => html`<aside class="hyc-agenda-aside" data-hy-markup=${n.markup!.id} aria-label=${n.markup!.label || nothing}>${parts(this.view, n.children, slotsOf(this.view, n.children))}</aside>`)}
    </div>`;
  }
}

if (typeof customElements !== "undefined" && !customElements.get("hyc-agenda")) customElements.define("hyc-agenda", HycAgenda);

/** The `halyard-components.agenda@1` lens: a page that reads as a day (vocabulary 11.16). */
function agenda(host: Host, all: TreeNode): TemplateResult {
  const view = viewOf(host);
  const { root: body, lead } = splitLead(view, all);
  const { root, forms } = splitForms(view, body, () => false);
  return lensFrame(view, T.agenda, html`${tabbedBody(view, root, (node) => html`${lead}${forms}<hyc-agenda .view=${view} .root=${node}></hyc-agenda>`)}`);
}

/** Registers the `halyard-components.agenda@1` lens. */
export function registerAgenda(r: Renderers): void {
  r.lens(T.agenda, decodeAgendaV1, (it) => agenda(it.host, it.root), {
    check: (page) => checkLens(page) === CHECK_OK,
    claims: (page) => claimedActions(T.agenda, page),
  });
}

declare global {
  interface HTMLElementTagNameMap {
    "hyc-agenda": HycAgenda;
  }
}
