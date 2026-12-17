export type ParsedNumber = { ok: true; value: number } | { ok: false; message: string }

const DECIMAL_NUMBER = /^[+-]?(\d+\.?\d*|\.\d+)(e[+-]?\d+)?$/i

export function parseNumber(input: string): ParsedNumber {
  const text = input.trim()
  if (text === '') {
    return { ok: false, message: 'Enter a number.' }
  }
  if (text.includes(',')) {
    return { ok: false, message: 'Remove the comma. Use a point for decimals, such as 1.5.' }
  }
  if (!DECIMAL_NUMBER.test(text)) {
    return { ok: false, message: 'Enter a valid number, such as 12, -3.5 or 1e6.' }
  }
  const value = Number(text)
  if (!Number.isFinite(value)) {
    return { ok: false, message: 'This number is out of range. Enter one closer to zero.' }
  }
  return { ok: true, value }
}
