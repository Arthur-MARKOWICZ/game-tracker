import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it } from "vitest";
import type { Game } from "../lib/games";
import { formatHours, formatPercent, GameRow } from "./GameParts";

const g = (o: Partial<Game> = {}): Game => ({ id: "x", provider: "steam", name: "X", hoursPlayed: 10, playingNow: false, completionPercent: 50, ...o });

describe("formatação coerente com os filtros", () => {
  it("99,6% não vira 100%", () => expect(formatPercent(99.6)).toBe("99%"));
  it("100 continua 100%", () => expect(formatPercent(100)).toBe("100%"));
  it("0,4 h não vira 0 h", () => expect(formatHours(0.4)).toBe("<1 h"));
  it("0 hora exata mostra 0 h", () => expect(formatHours(0)).toBe("0 h"));
});

describe("capa", () => {
  it("usa img com carregamento preguiçoso", () => {
    const { container } = render(<MemoryRouter><ul><GameRow game={g({ imageUrl: "https://x.test/a b(1).jpg" })} /></ul></MemoryRouter>);
    const img = container.querySelector("img")!;
    expect(img).toHaveAttribute("loading", "lazy");
    // URL com espaço/parêntese vai em atributo src, não dentro de url() de CSS.
    expect(img).toHaveAttribute("src", "https://x.test/a b(1).jpg");
    expect(container.querySelector(".cover")).not.toHaveAttribute("style");
    expect(screen.getByRole("progressbar")).toHaveAttribute("aria-valuenow", "50");
  });
});
