import { afterEach, describe, expect, it } from "vitest";
import type { Page } from "@sourcehaven/halyard";
import { fixturePage } from "./fixtures";
import { mount, settle } from "./harness";

afterEach(() => {
  document.body.innerHTML = "";
});

const text = (e: Element | null | undefined): string => (e?.textContent ?? "").replace(/\s+/g, " ").trim();
const page = (edit: (p: Page) => void = () => {}): Page => {
  const p = structuredClone(fixturePage("widgets/agenda-day.json"));
  edit(p);
  return p;
};
const row = (app: Element, id: string): Element => app.querySelector(`.hyc-agenda-row[data-hy-block="${id}"], [data-hy-block="${id}"] .hyc-agenda-row`)!;

describe("agenda@1 (vocabulary 11.16)", () => {
  it("gives every row of a group a place for the time and the box, so the labels line up", async () => {
    const { app } = await mount(page());
    for (const id of ["t1", "k1", "t2"]) {
      expect(row(app, id).querySelectorAll(".hyc-agenda-time").length, id).toBe(1);
      expect(row(app, id).querySelectorAll(".hyc-agenda-lead").length, id).toBe(1);
    }
    expect(text(row(app, "t2").querySelector(".hyc-agenda-time"))).toBe("");
    // The other group has no times.
    expect(row(app, "p1").querySelector(".hyc-agenda-time")).toBeNull();
  });

  it("leaves out the field that the check box shows, and keeps it without a box", async () => {
    const { app } = await mount(page());
    expect(text(row(app, "t1"))).not.toContain("todo");
    expect(row(app, "t2").querySelector<HTMLInputElement>("input[type=checkbox]")!.checked).toBe(true);
    document.body.innerHTML = "";
    const plain = await mount(page((p) => { p.classes!["task"] = { actions: [] }; }));
    expect(text(row(plain.app, "t1"))).toContain("todo");
  });

  it("draws a form of one text with a placeholder on one line, and sends it with its own button", async () => {
    const { app, server } = await mount(page());
    const line = app.querySelector(".hyc-line-form")!;
    const input = line.querySelector<HTMLInputElement>("input")!;
    expect(input.placeholder).toBe("Add a topic");
    // The label stays the accessible name.
    expect(text(input.labels?.[0])).toContain("Topic");
    expect(text(line.querySelector("button"))).toBe("Add");
    input.value = "The travel budget";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    line.querySelector("button")!.click();
    await settle(app);
    expect(server.submits.at(-1)).toMatchObject({ action: "add", subject: "form:topic", values: { text: "The travel budget" } });
  });

  it("keeps the focus in a form when a row comes before it", async () => {
    const { app, server } = await mount(page());
    const input = app.querySelector<HTMLInputElement>(".hyc-line-form input")!;
    input.focus();
    server.pages[page().path] = page((p) => {
      p.position = "next";
      const at = p.blocks.findIndex((b) => b.id === "text");
      p.blocks.splice(at, 0, { ...structuredClone(p.blocks.find((b) => b.id === "t2")!), id: "t9" });
    });
    row(app, "t1").querySelector<HTMLInputElement>("input[type=checkbox]")!.click();
    await settle(app);
    expect(row(app, "t9")).not.toBeNull();
    expect(app.querySelector(".hyc-line-form input")).toBe(input);
    expect(document.activeElement).toBe(input);
  });

  it("draws a form without a placeholder as an ordinary form", async () => {
    const { app } = await mount(page((p) => { p.blocks.find((b) => b.id === "text")!.props!["placeholder"] = ""; }));
    expect(app.querySelector(".hyc-line-form")).toBeNull();
    expect(app.querySelector(".hyc-agenda-form input")).not.toBeNull();
  });
});

describe("rhythm@1 (vocabulary 11.15)", () => {
  it("says the summary and hides the dots from assistive technology", async () => {
    const { app } = await mount(page());
    expect(text(app)).toContain("About every week. You last spoke on Thursday 17 December.");
    const dots = [...app.querySelectorAll(".hyc-rhythm-moment")];
    expect(dots.length).toBe(2);
    expect(dots.every((d) => d.getAttribute("aria-hidden") === "true")).toBe(true);
    expect(app.querySelector(".hyc-rhythm-next")!.hasAttribute("data-planned")).toBe(true);
  });

  it("opens the page of a moment in the client", async () => {
    const withPath = page((p) => {
      const props = p.blocks.find((b) => b.id === "rhythm")!.props!;
      props["moments"] = [{ at: "2026-12-10", label: "One-to-one", path: "/talks/k9" }];
    });
    const { app, server } = await mount(withPath, undefined, { setup: (a) => { a.routing = "hash"; } });
    const dot = app.querySelector<HTMLAnchorElement>("a.hyc-rhythm-moment")!;
    const click = new MouseEvent("click", { bubbles: true, cancelable: true, button: 0 });
    dot.dispatchEvent(click);
    await settle(app);
    expect(click.defaultPrevented).toBe(true);
    expect(server.fetched.at(-1)).toBe("/talks/k9");
  });

  it("leaves out moments outside the line or with a broken date, and draws at most 60", async () => {
    const { app } = await mount(page((p) => {
      const props = p.blocks.find((b) => b.id === "rhythm")!.props!;
      props["moments"] = [{ at: "2020-01-01" }, { at: "nonsense" }, ...Array.from({ length: 80 }, () => ({ at: "2026-12-10" }))];
    }));
    expect(app.querySelectorAll(".hyc-rhythm-moment").length).toBeLessThanOrEqual(60);
    expect(app.querySelectorAll(".hyc-rhythm-moment").length).toBeGreaterThan(0);
  });
});

describe("face@1 (vocabulary 8)", () => {
  it("draws initials, hidden from assistive technology, and never loads a picture from another host", async () => {
    const { app } = await mount(page((p) => { p.blocks.find((b) => b.id === "k1")!.decor![0]!.props!["path"] = "https://evil.example/x.png"; }));
    const f = row(app, "k1").querySelector(".hyc-face")!;
    expect(text(f)).toBe("NS");
    expect(f.closest("[aria-hidden=true]")).not.toBeNull();
    expect(f.querySelector("img")).toBeNull();
  });
});
