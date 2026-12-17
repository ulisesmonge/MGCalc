import { useEffect, useId, useRef } from 'react'
import type { Operation } from '../../api/calculatorApi'
import { Announcer } from './Announcer'
import { NumberField } from './NumberField'
import { OPERATIONS } from './operations'
import { useCalculator } from './useCalculator'

const FIELD_LABELS = ['First number', 'Second number']
const REFOCUS_DELAY_MS = 50

export function Calculator() {
  const calculator = useCalculator()
  const { focusRequest } = calculator
  const inputRefs = useRef<(HTMLInputElement | null)[]>([])
  const operationId = useId()

  useEffect(() => {
    const input = focusRequest && inputRefs.current[focusRequest.index]
    if (!input) return

    if (document.activeElement !== input) {
      input.focus()
      return
    }
    // Focusing the focused input does nothing, so its new error could go unread.
    // The pause lets screen readers notice that focus left and came back.
    input.blur()
    const timer = setTimeout(() => input.focus(), REFOCUS_DELAY_MS)
    return () => clearTimeout(timer)
  }, [focusRequest])

  return (
    <div className="calculator">
      <form
        aria-label="Calculation"
        noValidate
        onSubmit={(event) => {
          event.preventDefault()
          void calculator.submit()
        }}
      >
        <div className="field">
          <label htmlFor={operationId}>Operation</label>
          <select
            id={operationId}
            value={calculator.operation}
            onChange={(event) => calculator.changeOperation(event.target.value as Operation)}
          >
            {Object.entries(OPERATIONS).map(([value, { label }]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </select>
        </div>

        <div className="operands">
          {FIELD_LABELS.map((label, index) => (
            <NumberField
              key={label}
              label={label}
              value={calculator.inputs[index] ?? ''}
              error={calculator.fieldErrors[index]}
              inputRef={(element) => {
                inputRefs.current[index] = element
              }}
              onChange={(value) => calculator.changeInput(index, value)}
            />
          ))}
        </div>

        {/* aria-disabled instead of disabled, which would drop keyboard focus. */}
        <button type="submit" aria-disabled={calculator.isLoading}>
          Calculate
        </button>
      </form>

      <Announcer outcome={calculator.outcome} />
    </div>
  )
}
