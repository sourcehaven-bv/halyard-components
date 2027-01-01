import { html, nothing } from "lit";
import { live } from "lit/directives/live.js";
import { icon } from "./ui";

export type RowControlStyle = "checkbox" | "completion" | "favourite" | "flag" | "pin" | "switch";

/** Only completion conveys the state of a whole record. Keep the current
 * server state until the host supplies a new value, including after refusal. */
export function rowToggle(style: RowControlStyle, checked: boolean, label: string,
  toggle?: () => void, active = false) {
  const box = style === "checkbox" || style === "completion";
  const role = box ? "checkbox" : style === "switch" ? "switch" : null;
  const glyph = box ? (checked ? icon("check", 15) : nothing) :
    style === "switch" ? nothing : icon(style === "favourite" ? "star" : style, 19);
  return html`<button type="button" class="hyc-row-toggle" data-kind=${style}
    role=${role ?? nothing} aria-label=${label} title=${label}
    aria-checked=${role ? String(checked) : nothing} aria-pressed=${role ? nothing : String(checked)}
    ?data-active=${active} ?disabled=${!toggle}
    @click=${(event: Event) => { event.stopPropagation(); toggle?.(); }}>${glyph}</button>`;
}

/** Give each offered transition a distinct target, even for duplicate labels. */
export function rowChoicePill(label: string, value: string,
  choices: readonly { id: string; label: string }[], choose: (id: string) => void) {
  return html`<select class="hyc-row-pill" aria-label=${label} ?disabled=${!choices.length}
    @click=${(event: Event) => event.stopPropagation()}
    @change=${(event: Event) => {
      event.stopPropagation();
      const el = event.currentTarget as HTMLSelectElement;
      const id = el.value;
      el.value = "";
      if (choices.some(c => c.id === id)) choose(id);
    }}><option value="" .selected=${live(true)}>${value}</option>
    ${choices.map(c => html`<option value=${c.id}>${c.label}</option>`)}</select>`;
}
