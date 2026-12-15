import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { RulesDialog } from "./RulesDialog.tsx";

describe("RulesDialog", () => {
  it("renders a header trigger and complete Capture Go rules inside a native dialog", () => {
    const html = renderToStaticMarkup(<RulesDialog />);
    expect(html).toContain('aria-label="How to play"');
    expect(html).toContain("<dialog");
    expect(html).toContain("Liberties");
    expect(html).toContain("No suicide");
    expect(html).toContain("Simple Ko");
    expect(html).toContain("Double pass");
    expect(html).toContain("Fischer clocks");
  });
});
