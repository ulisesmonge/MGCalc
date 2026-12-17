export type Operation =
  | 'add'
  | 'subtract'
  | 'multiply'
  | 'divide'
  | 'power'
  | 'sqrt'
  | 'percentage'

export interface CalculationError {
  /** A code from the API, or NETWORK_ERROR, TIMEOUT or INVALID_RESPONSE. */
  code: string
  /** Position of the operand that caused the error. Absent for general errors. */
  operandIndex?: number
}

export type CalculationResponse =
  | { ok: true; result: number }
  | { ok: false; error: CalculationError }

const TIMEOUT_MS = 10_000

export async function calculate(
  operation: Operation,
  operands: number[],
): Promise<CalculationResponse> {
  let body: unknown
  try {
    const response = await fetch('/api/v1/calculate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ operation, operands }),
      signal: AbortSignal.timeout(TIMEOUT_MS),
    })
    body = await response.json()
  } catch (error) {
    return { ok: false, error: { code: failureCode(error) } }
  }
  return parseBody(body)
}

function failureCode(error: unknown): string {
  if (error instanceof SyntaxError) return 'INVALID_RESPONSE'
  if (error instanceof DOMException && error.name === 'TimeoutError') return 'TIMEOUT'
  return 'NETWORK_ERROR'
}

function parseBody(body: unknown): CalculationResponse {
  if (isRecord(body)) {
    if (typeof body.result === 'number') return { ok: true, result: body.result }
    if (isRecord(body.error) && typeof body.error.code === 'string') {
      const { code, field } = body.error
      return { ok: false, error: { code, operandIndex: parseOperandIndex(field) } }
    }
  }
  return { ok: false, error: { code: 'INVALID_RESPONSE' } }
}

/** Reads the position from a field such as "operands[1]". */
function parseOperandIndex(field: unknown): number | undefined {
  const match = typeof field === 'string' ? /^operands\[(\d+)\]$/.exec(field) : null
  return match ? Number(match[1]) : undefined
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}
