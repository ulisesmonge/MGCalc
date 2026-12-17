import { describe, expect, it, vi } from 'vitest'
import { calculate } from './calculatorApi'

function stubFetch(implementation: () => Promise<Response>) {
  const fetchMock = vi.fn<typeof fetch>(implementation)
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

describe('calculate', () => {
  it('sends the operation and returns the result', async () => {
    const fetchMock = stubFetch(async () => Response.json({ result: 2.5 }))

    expect(await calculate('divide', [10, 4])).toEqual({ ok: true, result: 2.5 })

    const [url, init] = fetchMock.mock.calls[0]!
    expect(url).toBe('/api/v1/calculate')
    expect(init).toMatchObject({
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: '{"operation":"divide","operands":[10,4]}',
    })
  })

  it('returns the position of the operand at fault', async () => {
    stubFetch(async () =>
      Response.json({ error: { code: 'DIVISION_BY_ZERO', field: 'operands[1]' } }, { status: 422 }),
    )
    expect(await calculate('divide', [5, 0])).toEqual({
      ok: false,
      error: { code: 'DIVISION_BY_ZERO', operandIndex: 1 },
    })
  })

  it.each([undefined, 'operation', 'operands'])('treats field %s as general', async (field) => {
    stubFetch(async () => Response.json({ error: { code: 'SOME_ERROR', field } }, { status: 400 }))
    expect(await calculate('add', [1, 2])).toEqual({
      ok: false,
      error: { code: 'SOME_ERROR', operandIndex: undefined },
    })
  })

  it.each([
    ['network failure', new TypeError('Failed to fetch'), 'NETWORK_ERROR'],
    ['timeout', new DOMException('Timed out', 'TimeoutError'), 'TIMEOUT'],
  ])('reports a %s', async (_, failure, code) => {
    stubFetch(() => Promise.reject(failure))
    expect(await calculate('add', [1, 2])).toEqual({ ok: false, error: { code } })
  })

  it.each([
    ['HTML', '<h1>Bad gateway</h1>'],
    ['an empty body', ''],
    ['null', 'null'],
    ['a result that is not a number', '{"result":"8"}'],
    ['an error without a code', '{"error":{}}'],
  ])('rejects %s', async (_, body) => {
    stubFetch(async () => new Response(body))
    expect(await calculate('add', [1, 2])).toEqual({
      ok: false,
      error: { code: 'INVALID_RESPONSE' },
    })
  })
})
