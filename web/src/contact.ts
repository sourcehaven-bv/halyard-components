import type { Block } from "@sourcehaven/halyard";
import { html, nothing, type TemplateResult } from "lit";
import { face } from "./face";
import { t } from "./i18n";
import { actionBar, fieldValue, icon } from "./ui";
import type { ViewContext } from "./view";
import { faceOf, fieldLinkKind, type Channel, type ContactV1 } from "./vocab";

/** Limits of contact@1 (vocabulary 13). A longer value opens nothing. */
const MAX_CHANNELS = 20;
const MAX_VALUE = 320;

const ICONS: Record<Channel["kind"], string> = { phone: "phone", mobile: "phone", email: "mail", web: "external", address: "map" };

/**
 * The links offered for a channel (vocabulary 11.14): a call, for a mobile
 * a text message too, a mail, or a web page. Empty when the value breaks
 * the rules of its kind, and for an address: then it is drawn as text.
 */
export function channelLinks(c: Pick<Channel, "kind" | "value">): string[] {
  const v = c.value;
  if (c.kind === "web") return fieldLinkKind(v) === "web" ? [v] : [];
  if ([...v].length > MAX_VALUE) return [];
  if (c.kind === "email") return /^[A-Za-z0-9._+-]+@[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$/.test(v) ? [`mailto:${v}`] : [];
  if (c.kind !== "phone" && c.kind !== "mobile") return [];
  const n = (v.startsWith("+") ? v.replace("(0)", "") : v).replace(/[ .()-]/g, "");
  if (!/^\+?[0-9]{5,15}$/.test(n)) return [];
  return c.kind === "mobile" ? [`tel:${n}`, `sms:${n}`] : [`tel:${n}`];
}

/** One channel: its value as a link, or as text. A web address asks first; the others are the value itself. */
function channel(c: Channel): TemplateResult {
  const [main, text] = channelLinks(c);
  const value = !main
    ? html`<span dir="auto">${c.value}</span>`
    : c.kind === "web"
      ? fieldValue(c.value, { link: { href: main, kind: "web" } })
      : html`<a class="hy-field-link" href=${main} aria-label=${t(c.kind === "email" ? "contactMail" : "contactCall", c.value)}>${c.value}</a>`;
  return html`<div class="hyc-channel" data-kind=${c.kind}>
    <dt>${icon(ICONS[c.kind], 16)}<span>${c.label}</span></dt>
    <dd>${value}${text ? html`<a class="hyc-channel-text" href=${text} aria-label=${t("contactText", c.value)} title=${t("contactText", c.value)}>${icon("message", 16)}</a>` : nothing}</dd>
  </div>`;
}

/** A `halyard-components.contact@1`: the name, the detail and each way to reach them (vocabulary 11.14). */
export function contact(view: ViewContext, block: Block, p: ContactV1): TemplateResult {
  const name = block.label ?? "";
  return html`<section class="hyc-contact ${name && name === view.page.title ? "hyc-contact--titled" : ""}" data-hy-block=${block.id} tabindex="0" aria-label=${name || nothing} @focusin=${() => view.select(block.id)}>
    <header>
      ${face(view, faceOf(block) ?? { name, path: "" })}
      <div>${name ? html`<h2>${name}</h2>` : nothing}${p.detail ? html`<p>${p.detail}</p>` : nothing}</div>
    </header>
    <dl>${p.channels.slice(0, MAX_CHANNELS).filter((c) => c.value).map(channel)}</dl>
    ${actionBar(view, view.resolver.blockActions(block.id), { subject: block.id }, true)}
  </section>`;
}
