import { parseQuery, Resolver, type Action, type Page } from "@sourcehaven/halyard";
import { periodBindings, periodForm, isToolbarForm, pageForms, type FormField, type PageForm } from "./forms";
import { pathOnly } from "./paths";
import { dayAt, parseDay } from "./calendar";
import { T } from "./vocab";

export function formsOf(page: Page): PageForm[] {
  const r = new Resolver(page);
  return pageForms(r, r.root);
}

/** Only remove the two actions actually used by the period buttons. */
export function periodControls(page: Page, forms: readonly PageForm[], actions: readonly Action[]) {
  const period = periodForm(forms);
  const fields = period && periodBindings(period);
  const anchor = fields?.anchor.name ?? "anchor";
  const view = fields?.view.name ?? "view";
  const query = new URLSearchParams(parseQuery(page.path));
  const here = query.get(anchor) || String(fields?.anchor.value ?? "");
  const mode = query.get(view) ?? String(fields?.view.value ?? "");
  const shown = page.lens === T.calendar ? page.props?.["anchor"] : here;
  const current = typeof shown === "string" && parseDay(shown) ? shown : dayAt(Date.now());
  let prev: Action | undefined;
  let next: Action | undefined;
  for (const a of actions) {
    if (a.kind !== "open" || a.form || a.region || !a.to || a.to.includes("{") || pathOnly(a.to) !== pathOnly(page.path)) continue;
    const target = new URLSearchParams(parseQuery(a.to));
    const date = target.get(anchor);
    if (!date || !parseDay(date) || target.getAll(anchor).length !== 1) continue;
    const keys = new Set([...target.keys(), ...query.keys()]);
    keys.delete(anchor);
    if ([...keys].some(k => {
      const x = query.getAll(k), y = target.getAll(k);
      return x.length !== y.length || x.some((v, i) => v !== y[i]);
    })) continue;
    if (date < current) prev ??= a;
    if (date > current) next ??= a;
  }
  return { period, fields, here, mode, prev, next };
}

export function claimedActions(lens: string, page: Page): Set<string> {
  if (lens === T.calendar || lens === T.timeline) {
    const r = new Resolver(page);
    const { prev, next } = periodControls(page, pageForms(r, r.root), r.pageActions());
    return new Set([prev, next].flatMap(a => a ? [a.id] : []));
  }
  return new Set(lens === T.nav ? (page.actions ?? []).filter(a => a.scope.level === "page").map(a => a.id) : []);
}

/** A toolbar input that sorts a list: its choices are fields, `-` first for descending. */
export interface SortInput {
  form: PageForm;
  input: FormField;
  /** The sortable fields. */
  fields: Set<string>;
}

/**
 * Returns the sort input of the page's toolbar forms: the first `choice`
 * input of a toolbar form whose choice values name fields (`field`
 * ascending, `-field` descending). With fields, the table's column fields,
 * a value names a field when it is one of them; the table draws the input
 * as sortable column headers. Without fields, for a lens without columns,
 * every value but the empty one must come with its other direction.
 */
export function sortInput(forms: readonly PageForm[], fields?: readonly string[]): SortInput | null {
  const want = fields ? new Set(fields) : null;
  for (const f of forms) {
    if (!isToolbarForm(f)) continue;
    for (const i of f.fields) {
      if (i.type !== "choice") continue;
      const values = i.choices.map((c) => c.value).filter((v) => v !== "");
      const named = new Set(values.map((v) => v.replace(/^-/, "")).filter((v) => (want ? want.has(v) : true)));
      if (!want && !values.every((v) => values.includes(v.startsWith("-") ? v.slice(1) : `-${v}`))) continue;
      if (named.size > 0) return { form: f, input: i, fields: named };
    }
  }
  return null;
}
