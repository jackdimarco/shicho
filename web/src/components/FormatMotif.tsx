import type { DEFAULT_PRESETS } from "../protocol/types.ts";

type PresetId = (typeof DEFAULT_PRESETS)[number]["id"];

const motifs: Record<PresetId, React.ReactElement> = {
  "standard-9": (
    <>
      <circle cx="29.5" cy="8" r="4" stroke="none" fill="currentColor" />
      <path d="M1 25c7-3 12-10 15.5-18h5C25 15 30 22 37 25H1ZM12 15l4-1.5 3 2 2.5-3 4.5 2.8M5 28h28" />
    </>
  ),
  "classic-atari": (
    <path d="M2 4q17 4 34 0l-2 4Q19 11 4 8ZM5 13h28v2H5ZM11 9 9 28h3l2-19m10 0 2 19h3L27 9M18 10v3m2-3v3" />
  ),
  "crosscut-duel": (
    <>
      <circle cx="12.5" cy="9.5" r="5.2" fill="currentColor" />
      <circle cx="25.5" cy="9.5" r="5.2" />
      <circle cx="12.5" cy="22.5" r="5.2" />
      <circle cx="25.5" cy="22.5" r="5.2" fill="currentColor" />
    </>
  ),
  "quick-7": (
    <path d="M4 12h12a4 4 0 1 0-4-4M2 16h28a4.5 4.5 0 1 0-4.5-4.5M8 20h12a4 4 0 1 1-4 4M1 20h3" />
  ),
  "starter-7": (
    <>
      {[0, 72, 144, 216, 288].map((angle) => (
        <path key={angle} transform={`rotate(${String(angle)} 19 16)`} d="M16 12Q12 6 17 2l2 2 2-2q5 4 1 10" />
      ))}
      <circle cx="19" cy="16" r="2.3" fill="currentColor" />
    </>
  ),
  "deep-13": (
    <path d="M1 23q7 0 11-9C16 4 26 1 33 10c-8-3-13 4-10 9 3 4 8 4 13 3M1 27q8 0 13-9t9-10M10 27c5-2 6-7 9-11-1 7 4 11 10 11M29 15l4-1m-3 4h2M6 12l2-1M10 6h1" />
  ),
};

export function FormatMotif({ id }: { id: PresetId }) {
  return (
    <svg
      width="38"
      height="32"
      viewBox="0 0 38 32"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.65"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {motifs[id]}
    </svg>
  );
}
