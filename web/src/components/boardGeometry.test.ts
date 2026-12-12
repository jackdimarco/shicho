import { describe, expect, it } from "vitest";
import {
  formatCoordLabel,
  hoshiPoints,
  stepGridPoint,
} from "./boardGeometry.ts";

describe("boardGeometry", () => {
  it("formats Go coordinates skipping I and inverting rank from top", () => {
    expect(formatCoordLabel(9, 0)).toBe("A9");
    expect(formatCoordLabel(9, 8)).toBe("J9");
    expect(formatCoordLabel(9, 80)).toBe("J1");
    expect(formatCoordLabel(13, 12)).toBe("N13");
  });

  it("returns canonical hoshi star points for all supported sizes", () => {
    expect(hoshiPoints(5)).toHaveLength(1);
    expect(hoshiPoints(7)).toHaveLength(5);
    expect(hoshiPoints(9)).toHaveLength(5);
    expect(hoshiPoints(13)).toHaveLength(5);
  });

  it("navigates grid focus with arrow keys and clamps at edges", () => {
    expect(stepGridPoint(9, null, "ArrowUp")).toBe(3 * 9 + 4);
    expect(stepGridPoint(9, 0, "ArrowUp")).toBe(0);
    expect(stepGridPoint(9, 0, "ArrowLeft")).toBe(0);
    expect(stepGridPoint(9, 0, "ArrowRight")).toBe(1);
    expect(stepGridPoint(9, 80, "ArrowDown")).toBe(80);
    expect(stepGridPoint(9, 40, "Enter")).toBeNull();
  });
});
