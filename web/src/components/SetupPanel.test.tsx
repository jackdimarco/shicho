import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { DEFAULT_PRESETS, VALID_BOARD_SIZES } from "../protocol/types.ts";
import { SetupPanel, DIFFICULTIES, type SetupPanelProps } from "./SetupPanel.tsx";

const setup: SetupPanelProps = {
  expanded: true,
  selectedPresetId: "crosscut-duel",
  draftConfig: {
    boardSize: 9,
    captureTarget: 1,
    opening: "crosscut",
    timeControl: { kind: "fischer", baseMs: 180_000, incrementMs: 2_000 },
    hostColor: "random",
  },
  difficulty: "strong",
  starting: false,
  error: null,
  onSelectPreset: vi.fn(),
  onSelectCustom: vi.fn(),
  onUpdateCustom: vi.fn(),
  onSetDifficulty: vi.fn(),
  onStartMatch: vi.fn(),
  onCreateRoom: vi.fn(),
  onClearError: vi.fn(),
};

describe.each([true, false])("match setup with expanded controls %s", (expanded) => {
  it("shows all presets, rules, tiers and opponents", () => {
    const html = renderToStaticMarkup(<SetupPanel {...setup} expanded={expanded} />);
    const tiles = html.match(/<button [^>]*title="[^"]+"[^>]*>.*?<\/button>/g) ?? [];
    for (const preset of DEFAULT_PRESETS) {
      const tile = tiles.find((button) => button.includes(`title="${preset.name}"`));
      expect(tile).toContain('aria-hidden="true"');
      expect(tile).toContain(`aria-pressed="${String(preset.id === setup.selectedPresetId)}"`);
      expect(tile).toContain(`First to ${String(preset.config.captureTarget)}`);
    }
    for (const tier of DIFFICULTIES) expect(html).toContain(tier.label);
    expect(html).toContain(">5×5<");
    expect(html).toContain(">7×7<");
    expect(html).toContain(">9×9<");
    expect(html).toContain(">13×13<");
    expect(html).toContain(">First to 5<");
    expect(html).toContain(">First to 10<");
    expect(html).toContain("Play vs. Bot");
    expect(html).toContain("Play a friend");
    expect(html.includes("<dialog")).toBe(!expanded);
  });

  it("exposes custom rules and Fischer controls", () => {
    const html = renderToStaticMarkup(
      <SetupPanel {...setup} expanded={expanded} selectedPresetId="custom" />,
    );
    for (const size of VALID_BOARD_SIZES) {
      expect(html).toContain(`${String(size)}×${String(size)}`);
    }
    expect(html).toContain('type="range"');
    expect(html).toContain("Cross-Cut");
    expect(html).toContain("Random");
    expect(html).toContain("Fischer");
    expect(html).toContain("3 min");
    expect(html).toContain("+2s");
  });
});
