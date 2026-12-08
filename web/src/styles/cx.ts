export function cx(
  ...names: ReadonlyArray<string | false | null | undefined>
): string {
  return names.filter((n): n is string => Boolean(n)).join(" ");
}
