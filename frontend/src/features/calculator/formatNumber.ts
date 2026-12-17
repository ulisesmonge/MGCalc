const SIGNIFICANT_DIGITS = 15

/** Hides binary rounding noise, so 0.1 + 0.2 reads as 0.3. */
export function formatNumber(value: number): string {
  const rounded = Number(value.toPrecision(SIGNIFICANT_DIGITS))
  // Rounding up the largest representable numbers overflows to Infinity.
  return String(Number.isFinite(rounded) ? rounded : value)
}

/** Screen readers often skip a leading hyphen, so the sign is spelled out. */
export function speakNumber(text: string): string {
  return text.replace(/^-/, 'negative ')
}
