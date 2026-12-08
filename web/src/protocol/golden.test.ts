import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";
import {
  DEFAULT_PRESETS,
  PROTOCOL_VERSION,
  validateGameConfig,
} from "./types.ts";

interface GoldenConfigFixture {
  protocolVersion: number;
  presets: unknown[];
  invalidConfigs: Array<{ name: string; config: unknown }>;
}

describe("Go <-> TypeScript golden config contract", () => {
  const fixturePath = resolve(
    import.meta.dirname,
    "../../../protocol/golden/config_presets.json",
  );
  const fixture = JSON.parse(
    readFileSync(fixturePath, "utf-8"),
  ) as GoldenConfigFixture;

  it("matches protocol version and canonical presets exactly", () => {
    expect(PROTOCOL_VERSION).toBe(fixture.protocolVersion);
    expect(DEFAULT_PRESETS).toEqual(fixture.presets);
  });

  it("accepts every golden preset config", () => {
    for (const preset of DEFAULT_PRESETS) {
      const res = validateGameConfig(preset.config);
      expect(res.ok, `preset ${preset.id} should be valid`).toBe(true);
    }
  });

  it("rejects every invalid golden config", () => {
    for (const tc of fixture.invalidConfigs) {
      const res = validateGameConfig(tc.config);
      expect(res.ok, `invalid config ${tc.name} should fail`).toBe(false);
    }
  });
});
