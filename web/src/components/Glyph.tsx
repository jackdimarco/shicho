const glyphs = {
  more: <><circle cx="4" cy="12" r="1.1" /><circle cx="12" cy="12" r="1.1" /><circle cx="20" cy="12" r="1.1" /></>,
  grid: (
    <>
      <rect x="3" y="3" width="18" height="18" rx="1" />
      <path d="M9 3v18m6-18v18M3 9h18M3 15h18" />
    </>
  ),
  stones: (
    <>
      <circle cx="8" cy="15" r="5" fill="currentColor" />
      <path d="M11 7a5.2 5.2 0 1 1 5 7" />
    </>
  ),
  clock: (
    <>
      <circle cx="12" cy="12" r="9" />
      <path d="M12 6.5V12l3.5 2" />
    </>
  ),
  rules: <path d="M3 7h4m5 0h9M3 17h9m5 0h4M7 7a2.5 2.5 0 1 0 5 0 2.5 2.5 0 1 0-5 0ZM12 17a2.5 2.5 0 1 0 5 0 2.5 2.5 0 1 0-5 0Z" />,
  friends: (
    <>
      <circle cx="9" cy="7.5" r="3.5" />
      <path d="M2 20v-1.5A4.5 4.5 0 0 1 6.5 14h5a4.5 4.5 0 0 1 4.5 4.5V20M16 4.3a3.5 3.5 0 0 1 0 6.4M18 14.5c3 .5 4 2.2 4 5.5" />
    </>
  ),
  next: <path d="M4 12h16m-7-7 7 7-7 7" />,
  down: <path d="m6 9 6 6 6-6" />,
  check: <path d="m5 12 5 5 9-10" strokeWidth="2.6" />,
  close: <path d="m5 5 14 14M5 19 19 5" />,
};

export function Glyph({ name, size = 18 }: { name: keyof typeof glyphs; size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {glyphs[name]}
    </svg>
  );
}
