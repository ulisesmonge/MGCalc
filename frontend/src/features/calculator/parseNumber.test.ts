import { describe, expect, it } from 'vitest'
import { parseNumber } from './parseNumber'

describe('parseNumber', () => {
  it.each([
    ['5', 5],
    ['-5', -5],
    ['+5', 5],
    ['1.5', 1.5],
    ['.5', 0.5],
    ['5.', 5],
    ['007', 7],
    ['1e3', 1000],
    ['1E-3', 0.001],
    ['  5  ', 5],
  ])('accepts %j', (input, value) => {
    expect(parseNumber(input)).toEqual({ ok: true, value })
  })

  it.each([
    ['', /enter a number/i],
    ['   ', /enter a number/i],
    ['1,5', /comma/i],
    ['1,000', /comma/i],
    ['abc', /valid number/i],
    ['--5', /valid number/i],
    ['1.2.3', /valid number/i],
    ['1 2', /valid number/i],
    ['.', /valid number/i],
    ['-', /valid number/i],
    ['1e', /valid number/i],
    ['0x10', /valid number/i],
    ['Infinity', /valid number/i],
    ['NaN', /valid number/i],
    ['1e999', /out of range/i],
    ['-1e999', /out of range/i],
  ])('rejects %j', (input, message) => {
    expect(parseNumber(input)).toEqual({ ok: false, message: expect.stringMatching(message) })
  })
})
