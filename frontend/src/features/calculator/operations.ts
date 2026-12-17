import type { Operation } from '../../api/calculatorApi'

interface OperationInfo {
  label: string
  symbol: string
  /** How a screen reader should say the symbol. */
  spoken: string
}

export const OPERATIONS: Record<Operation, OperationInfo> = {
  add: { label: 'Addition (+)', symbol: '+', spoken: 'plus' },
  subtract: { label: 'Subtraction (−)', symbol: '−', spoken: 'minus' },
  multiply: { label: 'Multiplication (×)', symbol: '×', spoken: 'times' },
  divide: { label: 'Division (÷)', symbol: '÷', spoken: 'divided by' },
}
