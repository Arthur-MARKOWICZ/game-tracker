import { expect, it } from "vitest";
import { weekLabel } from "./stats";

it("formata o início da semana como dia/mês", () => {
  expect(weekLabel("2026-12-14")).toBe("14/12");
  expect(weekLabel("2026-01-05")).toBe("05/01");
});
