import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import axe from 'axe-core'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { App } from './App'

const fetchMock = vi.fn<typeof fetch>()

beforeEach(() => {
  fetchMock.mockReset()
  vi.stubGlobal('fetch', fetchMock)
})

function respondWith(body: unknown, status = 200) {
  fetchMock.mockImplementation(async () => Response.json(body, { status }))
}

function respondLater() {
  let respond!: (response: Response) => void
  fetchMock.mockReturnValue(new Promise((resolve) => (respond = resolve)))
  return (body: unknown, status = 200) => respond(Response.json(body, { status }))
}

const divisionByZero = { error: { code: 'DIVISION_BY_ZERO', field: 'operands[1]' } }
const overflow = { error: { code: 'RESULT_OUT_OF_RANGE' } }

const firstNumber = () => screen.getByRole('textbox', { name: 'First number' })
const secondNumber = () => screen.getByRole('textbox', { name: 'Second number' })
const operation = () => screen.getByRole('combobox', { name: 'Operation' })
const calculateButton = () => screen.getByRole('button', { name: 'Calculate' })
const status = () => screen.getByRole('status')
const alert = () => screen.getByRole('alert')

async function fill(first: string, second: string) {
  const user = userEvent.setup()
  render(<App />)
  if (first) await user.type(firstNumber(), first)
  if (second) await user.type(secondNumber(), second)
  return user
}

describe('calculating', () => {
  it.each([
    ['add', '10 + 4 = 7', '10 plus 4 equals 7'],
    ['subtract', '10 − 4 = 7', '10 minus 4 equals 7'],
    ['multiply', '10 × 4 = 7', '10 times 4 equals 7'],
    ['divide', '10 ÷ 4 = 7', '10 divided by 4 equals 7'],
  ])('sends %s and shows the result', async (name, visual, spoken) => {
    respondWith({ result: 7 })
    const user = await fill('10', '4')
    await user.selectOptions(operation(), name)
    await user.click(calculateButton())

    expect(await within(status()).findByText(visual)).toHaveAttribute('aria-hidden', 'true')
    expect(within(status()).getByText(spoken)).toBeInTheDocument()
    expect(alert()).toBeEmptyDOMElement()
    expect(JSON.parse(fetchMock.mock.calls[0]![1]!.body as string)).toEqual({
      operation: name,
      operands: [10, 4],
    })
  })

  it('spells out negative numbers for screen readers', async () => {
    respondWith({ result: -8 })
    const user = await fill('-5', '-3')
    await user.click(calculateButton())
    expect(
      await within(status()).findByText('negative 5 plus negative 3 equals negative 8'),
    ).toBeInTheDocument()
  })

  it('sends one request when submitted twice, and keeps focus while loading', async () => {
    const respond = respondLater()
    const user = await fill('5', '3')
    await user.click(calculateButton())

    expect(calculateButton()).toHaveAttribute('aria-disabled', 'true')
    expect(calculateButton()).toHaveFocus()
    await user.click(calculateButton())
    respond({ result: 8 })

    expect(await within(status()).findByText('5 + 3 = 8')).toBeInTheDocument()
    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(calculateButton()).toHaveAttribute('aria-disabled', 'false')
  })
})

describe('field errors', () => {
  it('describes every invalid field, focuses the first and sends nothing', async () => {
    const user = await fill('abc', '')
    await user.click(calculateButton())

    expect(firstNumber()).toHaveFocus()
    expect(firstNumber()).toBeInvalid()
    expect(firstNumber()).toHaveAccessibleDescription(/valid number/)
    expect(secondNumber()).toBeInvalid()
    expect(secondNumber()).toHaveAccessibleDescription('Enter a number.')
    expect(alert()).toBeEmptyDOMElement()
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('focuses the second field when only that one is invalid', async () => {
    const user = await fill('5', '1,5')
    await user.click(calculateButton())
    expect(secondNumber()).toHaveFocus()
    expect(firstNumber()).toBeValid()
  })

  it('treats a division by zero from the API as a field error', async () => {
    respondWith(divisionByZero, 422)
    const user = await fill('5', '0')
    await user.selectOptions(operation(), 'divide')
    await user.click(calculateButton())

    await waitFor(() => expect(secondNumber()).toHaveFocus())
    expect(secondNumber()).toHaveAccessibleDescription(/cannot divide by zero/i)
    expect(firstNumber()).toBeValid()
    expect(alert()).toBeEmptyDOMElement()
  })

  it('leaves and returns to the field each time Enter is pressed inside it', async () => {
    const user = await fill('5', 'abc')
    const onFocus = vi.fn()
    secondNumber().addEventListener('focus', onFocus)

    await user.keyboard('{Enter}')
    await waitFor(() => expect(onFocus).toHaveBeenCalledTimes(1))
    expect(secondNumber()).toHaveFocus()

    await user.keyboard('{Enter}')
    await waitFor(() => expect(onFocus).toHaveBeenCalledTimes(2))
    expect(secondNumber()).toHaveFocus()
  })

  it('clears the error of a field when it is edited', async () => {
    const user = await fill('', '')
    await user.click(calculateButton())
    await user.type(firstNumber(), '5')
    expect(firstNumber()).toBeValid()
    expect(firstNumber()).not.toHaveAttribute('aria-describedby')
    expect(secondNumber()).toBeInvalid()
  })

  it('clears a division by zero when the operation changes', async () => {
    respondWith(divisionByZero, 422)
    const user = await fill('5', '0')
    await user.selectOptions(operation(), 'divide')
    await user.click(calculateButton())
    await waitFor(() => expect(secondNumber()).toBeInvalid())
    await user.selectOptions(operation(), 'add')
    expect(secondNumber()).toBeValid()
  })
})

describe('general errors', () => {
  it.each([
    ['overflow', async () => Response.json(overflow, { status: 422 }), /too large/],
    ['network failure', () => Promise.reject(new TypeError('Failed')), /cannot reach/i],
    ['timeout', () => Promise.reject(new DOMException('', 'TimeoutError')), /too long/],
    ['unreadable response', async () => new Response('<h1>502</h1>'), /something went wrong/i],
  ])('announces: %s, without moving focus', async (_, response, message) => {
    fetchMock.mockImplementation(response)
    const user = await fill('5', '3')
    await user.click(calculateButton())

    expect(await within(alert()).findByText(message)).toBeInTheDocument()
    expect(calculateButton()).toHaveFocus()
    expect(firstNumber()).toBeValid()
    expect(secondNumber()).toBeValid()
  })
})

describe('consecutive outcomes', () => {
  it('replaces a result with an error and back', async () => {
    respondWith({ result: 8 })
    const user = await fill('5', '3')
    await user.click(calculateButton())
    await within(status()).findByText('5 + 3 = 8')

    respondWith(overflow, 422)
    await user.click(calculateButton())
    await within(alert()).findByText(/too large/)
    expect(status()).toBeEmptyDOMElement()

    respondWith({ result: 8 })
    await user.click(calculateButton())
    await within(status()).findByText('5 + 3 = 8')
    expect(alert()).toBeEmptyDOMElement()
  })

  it.each([
    ['result', { result: 8 }, 200, status],
    ['general error', overflow, 422, alert],
  ])('empties the region so an identical %s is announced again', async (_, body, code, region) => {
    respondWith(body, code)
    const user = await fill('5', '3')
    await user.click(calculateButton())
    await waitFor(() => expect(region()).not.toBeEmptyDOMElement())

    const respond = respondLater()
    await user.click(calculateButton())
    expect(region()).toBeEmptyDOMElement()

    respond(body, code)
    await waitFor(() => expect(region()).not.toBeEmptyDOMElement())
  })
})

describe('accessibility', () => {
  it('has landmarks and a single main heading', () => {
    render(<App />)
    for (const landmark of ['banner', 'main', 'contentinfo']) {
      expect(screen.getByRole(landmark)).toBeInTheDocument()
    }
    expect(screen.getByRole('form', { name: 'Calculation' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Result' })).toBeInTheDocument()
    expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1)
  })

  it('can be used with the keyboard alone', async () => {
    respondWith({ result: 8 })
    const user = userEvent.setup()
    render(<App />)

    await user.tab()
    expect(operation()).toHaveFocus()
    await user.tab()
    expect(firstNumber()).toHaveFocus()
    await user.keyboard('5')
    await user.tab()
    expect(secondNumber()).toHaveFocus()
    await user.keyboard('3')
    await user.tab()
    expect(calculateButton()).toHaveFocus()
    await user.keyboard('{Enter}')
    expect(await within(status()).findByText('5 + 3 = 8')).toBeInTheDocument()
  })

  it.each([
    ['initial', { result: 8 }, 200, () => expect(status()).toBeEmptyDOMElement()],
    ['result', { result: 8 }, 200, () => expect(status()).not.toBeEmptyDOMElement()],
    ['field error', divisionByZero, 422, () => expect(secondNumber()).toBeInvalid()],
    ['general error', overflow, 422, () => expect(alert()).not.toBeEmptyDOMElement()],
  ])('has no axe violations in the %s state', async (state, body, code, assertState) => {
    respondWith(body, code)
    const user = await fill('5', '0')
    if (state !== 'initial') await user.click(calculateButton())
    await waitFor(assertState)

    // jsdom has no layout, so contrast has to be checked in a real browser.
    const { violations } = await axe.run(document.body, {
      rules: { 'color-contrast': { enabled: false } },
    })
    expect(violations).toEqual([])
  })
})
