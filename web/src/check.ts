import type { Action, Block, Page } from "@sourcehaven/halyard";
import { html, nothing, type TemplateResult } from "lit";
import { live } from "lit/directives/live.js";
import { defineOnce } from "./draw";
import { itemName } from "./names";
import type { ViewContext } from "./view";
import { blockProps, T } from "./vocab";
import { LocalizedElement } from "./localized";

/** A record's check box: the action it sends and its state (vocabulary 5.6). */
export interface RecordCheck {
  action: Action;
  on: boolean;
}

/** The `props.check` of a block action, or null when a client draws the plain action (vocabulary 5.6). */
export function actionCheck(a: Action): { field: string; on: string } | null {
  if (a.kind !== "submit" || a.scope.level !== "block" || a.confirm || a.form || a.many) return null;
  const c = a.props?.["check"];
  if (typeof c !== "object" || c === null || Array.isArray(c)) return null;
  const { field, on } = c as Record<string, unknown>;
  return typeof field === "string" && field && typeof on === "string" && on ? { field, on } : null;
}

/** The check of a record among its applicable block actions, or null: the first one counts. */
export function checkOf(block: Block, actions: readonly Action[]): RecordCheck | null {
  if (block.type !== T.record) return null;
  for (const action of actions) {
    const c = actionCheck(action);
    if (!c) continue;
    const f = blockProps(block).fields.find((x) => x.field === c.field);
    return f ? { action, on: f.value === c.on } : null;
  }
  return null;
}

/** The check box of block, or nothing. */
export function checkBox(view: ViewContext, block: Block, check: RecordCheck | null): TemplateResult | typeof nothing {
  if (!check) return nothing;
  return html`<hyc-check .view=${view} .action=${check.action} .subject=${block.id} .name=${itemName(block)} .on=${check.on} .page=${view.page}></hyc-check>`;
}

/**
 * `<hyc-check>`: the check box of a record (vocabulary 5.6). A click sends
 * the wanted state in `values.done` and shows it at once. Any outcome but
 * `stored` shows the page's state again; a stored one keeps the new state
 * until the next page. When the record leaves the list, focus moves to the
 * next box, else to the one before.
 */
export class HycCheck extends LocalizedElement {
  static override properties = {
    view: { attribute: false },
    action: { attribute: false },
    subject: { attribute: false },
    name: { attribute: false },
    on: { attribute: false },
    page: { attribute: false },
  };
  declare view: ViewContext | null;
  declare action: Action | null;
  /** The block id. */
  declare subject: string;
  /** The record's label, the accessible name of the box. */
  declare name: string;
  /** The state on the page. */
  declare on: boolean;
  declare page: Page | null;
  /** The state asked for; page is set once it is stored. */
  private wanted: { subject: string; done: boolean; stored: Page | null } | null = null;
  /** Where focus goes when this box leaves the page. */
  private neighbours: HycCheck[] = [];

  constructor() {
    super();
    this.view = null;
    this.action = null;
    this.subject = "";
    this.name = "";
    this.on = false;
    this.page = null;
  }

  override createRenderRoot(): HTMLElement {
    return this;
  }

  override disconnectedCallback(): void {
    super.disconnectedCallback();
    const near = this.neighbours;
    this.neighbours = [];
    if (!near.length) return;
    // After the redraw: a box that only moved is connected again, and one the user left does not take focus back.
    setTimeout(() => {
      const free = !document.activeElement || document.activeElement === document.body;
      if (!this.isConnected && free) near.find((n) => n.isConnected)?.querySelector("input")?.focus();
    });
  }

  private async toggle(done: boolean): Promise<void> {
    const { view, action, subject, page } = this;
    if (!view || !action) return;
    const mine = { subject, done, stored: null as Page | null };
    this.wanted = mine;
    const all = [...(this.closest("halyard-app") ?? document).querySelectorAll<HycCheck>("hyc-check")];
    const at = all.indexOf(this);
    this.neighbours = [...all.slice(at + 1), ...all.slice(0, at).reverse()];
    this.requestUpdate();
    const out = await view.submit(action, { subject, values: { done: String(done) } });
    if (this.wanted !== mine) return;
    // A page that came with the outcome already holds the state.
    if (out?.outcome === "stored" && this.page?.position === page?.position) mine.stored = this.page;
    else this.wanted = null;
    this.requestUpdate();
  }

  protected override render(): TemplateResult {
    const w = this.wanted;
    if (w && (w.subject !== this.subject || (w.stored && w.stored !== this.page))) this.wanted = null;
    const waiting = !!this.wanted && !this.wanted.stored;
    return html`<input type="checkbox" class="hyc-check" .checked=${live(this.wanted?.done ?? this.on)}
      aria-label=${this.name} title=${this.action?.label ?? nothing} aria-busy=${waiting ? "true" : nothing}
      @click=${(e: Event) => {
        e.stopPropagation();
        if (waiting) e.preventDefault();
      }}
      @change=${(e: Event) => void this.toggle((e.target as HTMLInputElement).checked)} />`;
  }
}
defineOnce("hyc-check", HycCheck);
