const expanded = typeof window === "undefined"
  ? null
  : window.matchMedia("(min-width: 841px) and (min-height: 704px) and (orientation: landscape)");

export function subscribeScreen(listener: () => void) {
  expanded?.addEventListener("change", listener);
  return () => { expanded?.removeEventListener("change", listener); };
}

export function hasExpandedSetup() {
  return expanded?.matches ?? false;
}
