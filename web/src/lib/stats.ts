import type { components } from "../api/schema";

export type PlaytimeStats = components["schemas"]["PlaytimeStats"];

// "2026-12-14" -> "14/12"; sem Date para não deslocar o dia por fuso.
export const weekLabel = (weekStart: string) => weekStart.slice(5).split("-").reverse().join("/");
