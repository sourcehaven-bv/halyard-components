import { expect, it } from "vitest";
import { render } from "lit";
import { rowChoicePill, rowToggle } from "../src/row-control";

it("keeps field state separate from selection and refuses disabled clicks", () => {
  const node = document.createElement("div");
  let clicks = 0;
  render(rowToggle("pin", true, "Pinned", () => clicks++), node);
  expect(node.querySelector("button")?.getAttribute("aria-pressed")).toBe("true");
  node.querySelector("button")!.click();
  render(rowToggle("switch", false, "Online"), node);
  expect(node.querySelector("button")?.getAttribute("aria-checked")).toBe("false");
  node.querySelector("button")!.click();
  expect(clicks).toBe(1);
});

it("submits a specific choice and waits for the server", () => {
  const node = document.createElement("div");
  let selected = "";
  render(rowChoicePill("Phase", "A", [{id:"id-b",label:"B"}], id => selected = id), node);
  const el = node.querySelector("select")!;
  el.value = "id-b";
  el.dispatchEvent(new Event("change"));
  expect(selected).toBe("id-b");
  expect(el.value).toBe("");
});
