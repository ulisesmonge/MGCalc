import type { Operation } from '../../api/calculatorApi'

interface OperationInfo {
  label: string
  /** One label per operand, in the order the API expects them. */
  fields: string[]
  /** Writes the calculation for the screen. */
  write: (...numbers: string[]) => string
  /** Words the calculation for a screen reader. */
  speak: (...numbers: string[]) => string
}

export const OPERATIONS: Record<Operation, OperationInfo> = {
  add: arithmetic('Addition (+)', '+', 'plus'),
  subtract: arithmetic('Subtraction (−)', '−', 'minus'),
  multiply: arithmetic('Multiplication (×)', '×', 'times'),
  divide: arithmetic('Division (÷)', '÷', 'divided by'),
  power: {
    label: 'Power (^)',
    fields: ['Base', 'Exponent'],
    // Without parentheses, -2 ^ 2 would read as -(2 ^ 2).
    write: (base, exponent) => `${base?.startsWith('-') ? `(${base})` : base} ^ ${exponent}`,
    speak: (base, exponent) => `${base} to the power of ${exponent}`,
  },
  sqrt: {
    label: 'Square root (√)',
    fields: ['Number'],
    write: (number) => `√${number}`,
    speak: (number) => `square root of ${number}`,
  },
  percentage: {
    label: 'Percentage (%)',
    fields: ['Percentage', 'Of number'],
    write: (percentage, number) => `${percentage}% of ${number}`,
    speak: (percentage, number) => `${percentage} percent of ${number}`,
  },
}

function arithmetic(label: string, symbol: string, spoken: string): OperationInfo {
  return {
    label,
    fields: ['First number', 'Second number'],
    write: (...numbers) => numbers.join(` ${symbol} `),
    speak: (...numbers) => numbers.join(` ${spoken} `),
  }
}
