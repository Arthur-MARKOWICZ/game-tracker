import { beforeEach, describe, expect, it } from "vitest";
import { loadTheme } from "./theme";

describe("tema", () => {
  beforeEach(() => localStorage.clear());
  it("primeira visita usa steam", () => expect(loadTheme()).toBe("steam"));
  it("lembra midnight entre visitas", () => {
    localStorage.setItem("gt-theme", "midnight");
    expect(loadTheme()).toBe("midnight");
  });
  it("ignora valor salvo inválido", () => {
    localStorage.setItem("gt-theme", "rosa");
    expect(loadTheme()).toBe("steam");
  });
});
