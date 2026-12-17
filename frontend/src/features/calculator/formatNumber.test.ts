import { describe, expect, it } from 'vitest'
import { formatNumber, speakNumber } from './formatNumber'

describe('formatNumber', () => {
  it.each([
    [8, '8'],
    [-2.5, '-2.5'],
    [0.1 + 0.2, '0.3'],
    [1.1 * 1.1, '1.21'],
    [1 / 3, '0.333333333333333'],
    [123456789012345, '123456789012345'],
    [1e21, '1e+21'],
    [Number.MAX_VALUE, '1.7976931348623157e+308'],
  ])('formats %d as %s', (value, text) => {
    expect(formatNumber(value)).toBe(text)
  })
})

describe('speakNumber', () => {
  it('spells out only the sign of the number', () => {
    expect(speakNumber('-5')).toBe('negative 5')
    expect(speakNumber('5')).toBe('5')
    expect(speakNumber('1e-7')).toBe('1e-7')
  })
})
