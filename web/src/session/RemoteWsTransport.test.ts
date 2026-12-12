import { describe, expect, it } from "vitest";
import { parseRoomCodeFromPath } from "./RemoteWsTransport.ts";

describe("parseRoomCodeFromPath", () => {
  it("extracts and normalizes valid /room/:code routes", () => {
    expect(parseRoomCodeFromPath("/room/ab34cd")).toBe("AB34CD");
    expect(parseRoomCodeFromPath("/room/XYZ987/")).toBe("XYZ987");
  });

  it("ignores non-room paths", () => {
    expect(parseRoomCodeFromPath("/")).toBeNull();
    expect(parseRoomCodeFromPath("/room/")).toBeNull();
    expect(parseRoomCodeFromPath("/room/AB34CD/extra")).toBeNull();
    expect(parseRoomCodeFromPath("/api/rooms")).toBeNull();
  });
});
