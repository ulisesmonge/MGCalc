import { useId, type Ref } from 'react'

interface NumberFieldProps {
  label: string
  value: string
  error?: string
  inputRef: Ref<HTMLInputElement>
  onChange: (value: string) => void
}

export function NumberField({ label, value, error, inputRef, onChange }: NumberFieldProps) {
  const id = useId()
  const errorId = `${id}-error`

  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      {/* A text input keeps invalid text readable, and the default keyboard has
          a minus key, which the iPhone decimal keypad lacks. */}
      <input
        ref={inputRef}
        id={id}
        type="text"
        autoComplete="off"
        value={value}
        aria-required="true"
        aria-invalid={error !== undefined}
        aria-describedby={error === undefined ? undefined : errorId}
        onChange={(event) => onChange(event.target.value)}
      />
      {error !== undefined && (
        <p id={errorId} className="field-error">
          {error}
        </p>
      )}
    </div>
  )
}
