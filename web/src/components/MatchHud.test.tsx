import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { buildPreviewSnapshot } from "../protocol/snapshot.ts";
import { MatchHud, type MatchHudProps } from "./MatchHud.tsx";

const snapshot = buildPreviewSnapshot({
  boardSize: 9,
  captureTarget: 5,
  timeControl: { kind: "fischer", baseMs: 180_000, incrementMs: 2_000 },
  hostColor: "black",
  opening: "empty",
});

const props: MatchHudProps = {
  mode: "local",
  phase: "playing",
  snapshot: { ...snapshot, captures: { black: 2, white: 1 } },
  playerColor: "white",
  difficulty: "club",
  clocks: { blackMs: 125_000, whiteMs: 9_800, activeColor: "black" },
  botThinking: true,
  room: null,
  error: null,
  onPass: vi.fn(),
  onResign: vi.fn(),
  onRematch: vi.fn(),
  onReturnToSetup: vi.fn(),
  onClearError: vi.fn(),
};

describe("MatchHud", () => {
  it("keeps the player's clock and captures first when playing white", () => {
    const html = renderToStaticMarkup(<MatchHud {...props} />);
    expect(html).toMatch(/You.*0:09\.8.*>1<.*Club Bot.*02:05.*>2</);
    expect(html).toContain("Bot thinking");
    expect(html).toMatch(/disabled=""[^>]*>Pass</);
    expect(html).toMatch(/<dialog.*>Resign<.*<\/dialog>/);
  });

  it("offers a pass on the player's turn and explains a consecutive pass", () => {
    const html = renderToStaticMarkup(
      <MatchHud
        {...props}
        snapshot={{ ...snapshot, turn: "white", consecutivePasses: 1 }}
        clocks={null}
        botThinking={false}
      />,
    );
    expect(html).toContain("Your turn");
    expect(html).toContain("Opponent passed");
    expect(html).not.toContain("disabled");
  });

  it("replaces play controls with the result and replay actions", () => {
    const html = renderToStaticMarkup(
      <MatchHud
        {...props}
        snapshot={{ ...snapshot, status: "finished", winner: "white", endReason: "resign" }}
        phase="finished"
        botThinking={false}
      />,
    );
    expect(html).toContain("Victory");
    expect(html).toContain("Black resigned");
    expect(html).toContain("Rematch");
    expect(html).toContain("Change format");
    expect(html).not.toContain("Match options");
  });
});
