import { useRef, useState } from 'react'
import { calculate, type CalculationError, type Operation } from '../../api/calculatorApi'
import { formatNumber, speakNumber } from './formatNumber'
import { OPERATIONS } from './operations'
import { parseNumber } from './parseNumber'

export type Outcome =
  | { kind: 'result'; visual: string; spoken: string }
  | { kind: 'error'; message: string }

type FieldErrors = (string | undefined)[]

const ERROR_MESSAGES: Record<string, string> = {
  DIVISION_BY_ZERO: 'Cannot divide by zero. Enter a different number.',
  INVALID_OPERAND: 'Enter a valid number.',
  RESULT_OUT_OF_RANGE: 'The result is too large to show. Try different numbers.',
  NETWORK_ERROR: 'Cannot reach the calculator service. Check your connection and try again.',
  TIMEOUT: 'The calculator service took too long to respond. Try again.',
}
const DEFAULT_ERROR_MESSAGE = 'Something went wrong. Try again.'

export function useCalculator() {
  const [operation, setOperation] = useState<Operation>('add')
  const [inputs, setInputs] = useState(['', ''])
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>([])
  const [outcome, setOutcome] = useState<Outcome | null>(null)
  const [isLoading, setIsLoading] = useState(false)
  // A new object per failure, so repeating the same error moves focus again.
  const [focusRequest, setFocusRequest] = useState<{ index: number } | null>(null)
  const isSubmitting = useRef(false)

  function changeOperation(next: Operation) {
    setOperation(next)
    setFieldErrors([])
  }

  function changeInput(index: number, value: string) {
    setInputs((current) => current.with(index, value))
    setFieldErrors((current) => current.map((error, i) => (i === index ? undefined : error)))
  }

  function showFieldErrors(errors: FieldErrors) {
    setFieldErrors(errors)
    setFocusRequest({ index: errors.findIndex((error) => error !== undefined) })
  }

  function showError({ code, operandIndex }: CalculationError) {
    const message = ERROR_MESSAGES[code] ?? DEFAULT_ERROR_MESSAGE
    if (operandIndex !== undefined && operandIndex < inputs.length) {
      showFieldErrors(inputs.map((_, i) => (i === operandIndex ? message : undefined)))
    } else {
      setOutcome({ kind: 'error', message })
    }
  }

  async function submit() {
    if (isSubmitting.current) return

    // Emptying the live regions first makes a repeated message be announced again.
    setOutcome(null)
    setFieldErrors([])

    const parsed = inputs.map(parseNumber)
    if (parsed.some((number) => !number.ok)) {
      showFieldErrors(parsed.map((number) => (number.ok ? undefined : number.message)))
      return
    }
    const operands = parsed.flatMap((number) => (number.ok ? [number.value] : []))

    isSubmitting.current = true
    setIsLoading(true)
    const response = await calculate(operation, operands)
    isSubmitting.current = false
    setIsLoading(false)

    if (response.ok) {
      setOutcome(describeResult(operation, inputs, response.result))
    } else {
      showError(response.error)
    }
  }

  return {
    operation,
    inputs,
    fieldErrors,
    outcome,
    isLoading,
    focusRequest,
    changeOperation,
    changeInput,
    submit,
  }
}

function describeResult(operation: Operation, inputs: string[], result: number): Outcome {
  const { symbol, spoken } = OPERATIONS[operation]
  const numbers = inputs.map((input) => input.trim())
  const formatted = formatNumber(result)
  return {
    kind: 'result',
    visual: `${numbers.join(` ${symbol} `)} = ${formatted}`,
    spoken: `${numbers.map(speakNumber).join(` ${spoken} `)} equals ${speakNumber(formatted)}`,
  }
}
