import { readFileSync } from "node:fs";
import { join } from "node:path";
import type { Outcome } from "@sourcehaven/halyard";
import type { HalyardAppElement } from "@sourcehaven/halyard/lit/app";
import { afterEach, describe, expect, it } from "vitest";
import { actionCheck } from "../src/check";
import { channelLinks } from "../src/contact";
import type { Channel } from "../src/vocab";
import { fixturePage } from "./fixtures";
import { FakeServer, mount, settle } from "./harness";

afterEach(() => document.body.replaceChildren());

const box = (app: HalyardAppElement, id: string): HTMLInputElement | null => app.querySelector(`[data-hy-block="${id}"] .hyc-check`);
const page = () => fixturePage("widgets/table-check.json");

describe("record check (vocabulary 5.6)", () => {
  it("draws a box where the class lists the action, with its state, name and no button", async () => {
    const { app } = await mount(page());
    expect(box(app, "t1")!.checked).toBe(false);
    expect(box(app, "t2")!.checked).toBe(true);
    expect(box(app, "t1")!.getAttribute("aria-label")).toBe("Send the quote");
    expect(box(app, "t3")).toBeNull();
    expect(app.querySelector("tbody")!.textContent).not.toContain("Mark as done");
  });

  it("sends the wanted state, shows it at once and ignores a second click", async () => {
    const server = new FakeServer();
    let release: (o: Outcome) => void = () => {};
    server.answer = () => new Promise((r) => (release = r));
    const { app } = await mount(page(), server);
    box(app, "t1")!.click();
    await settle(app);
    box(app, "t1")!.click();
    await settle(app);
    expect(server.submits).toHaveLength(1);
    expect(server.submits[0]).toMatchObject({ action: "done", subject: "t1", values: { done: "true" } });
    expect(box(app, "t1")!.checked).toBe(true);
    // The next page rules, also when it says the task is not done, as for a repeating task.
    server.pages["/w/table-check"] = { ...page(), position: "p2" };
    release({ outcome: "stored" });
    await settle(app);
    expect(server.submits).toHaveLength(1);
  });

  it("shows the old state after a refusal", async () => {
    const server = new FakeServer();
    server.answer = async (s) => ({ outcome: "refused", refused: [{ code: "forbidden", subject: s.subject }] }) as Outcome;
    const { app } = await mount(page(), server);
    box(app, "t2")!.click();
    await settle(app);
    expect(server.submits[0]).toMatchObject({ values: { done: "false" } });
    expect(box(app, "t2")!.checked).toBe(true);
  });

  it("is a plain action with a confirm, a form, many or a bad check", () => {
    const a = page().actions![0]!;
    expect(actionCheck(a)).toEqual({ field: "status", on: "Done" });
    for (const bad of [{ confirm: "Sure?" }, { form: "f" }, { many: true }, { kind: "open" }, { props: { check: "status" } }, { props: { check: { field: "status" } } }])
      expect(actionCheck({ ...a, ...bad })).toBeNull();
  });
});

describe("contact@1 (vocabulary 11.14)", () => {
  const v = JSON.parse(readFileSync(join(import.meta.dirname, "..", "..", "fixtures", "contact", "channels.json"), "utf8")) as {
    cases: { kind: Channel["kind"]; value: string; links: string[] }[];
  };
  for (const c of v.cases) it(`${c.kind} ${c.value}`, () => expect(channelLinks(c)).toEqual(c.links));

  it("never cuts a long value", () => {
    expect(channelLinks({ kind: "email", value: `${"a".repeat(320)}@example.org` })).toEqual([]);
  });

  it("links what it can open and draws the rest as text", async () => {
    const { app } = await mount(fixturePage("widgets/item-contact.json"));
    const el = app.querySelector(".hyc-contact")!;
    expect(el.querySelector("h2")!.textContent).toBe("Noor Smit");
    const hrefs = [...el.querySelectorAll("a[href]")].map((a) => a.getAttribute("href"));
    expect(hrefs).toEqual(["tel:+31655501234", "sms:+31655501234", "tel:+31205550123", "mailto:noor@example.org"]);
    // A web page asks first, so it has no href.
    expect(el.querySelector("[data-kind=web] a")!.getAttribute("data-href")).toBe("https://example.org/lumen");
    expect(el.querySelector("[data-kind=address] a")).toBeNull();
    expect(el.textContent).toContain("020 5550123 / 5550124");
  });
});
