# MGCalc

A full-stack calculator: a React and TypeScript frontend that uses a Go REST API
to add, subtract, multiply, divide, raise to a power, and find square roots and
percentages. It is designed to work with a keyboard and a screen reader.

![The calculator after dividing 10 by 4. The form shows Division, 10 and 4, and the result reads 10 ÷ 4 = 2.5.](docs/screenshot.jpg)

The optional Dockerfile in the assignment is not included.

## Setup

You need:

- [Go](https://go.dev/dl/) 1.27 or later
- [Node.js](https://nodejs.org/) 22.22.2 or later in the 22 line, 24.15 or later in the 24 line, or 26 and later

```sh
git clone https://github.com/ulisesmonge/MGCalc.git
cd MGCalc
npm --prefix frontend ci
```

The backend uses only the Go standard library, so it has nothing to install.

> On Windows, if PowerShell blocks `npm` because of its execution policy, use `npm.cmd`.

## Running the app

Use two terminals, both at the root of the repository.

**Backend**, at http://localhost:8080:

```sh
go -C backend run ./cmd/server
```

**Frontend**, at http://localhost:5173:

```sh
npm --prefix frontend run dev
```

Open http://localhost:5173. The development server forwards `/api` to the backend.

The `ADDR` environment variable changes the backend address, for example
`ADDR=:9000`. If you change the port, update the proxy in
[vite.config.ts](frontend/vite.config.ts) too.

## Running the tests

```sh
go -C backend test ./... -cover
npm --prefix frontend test
npm --prefix frontend run coverage
```

The [coverage report](docs/coverage-report.md) contains the output of a real run.

## API

### `POST /api/v1/calculate`

| Property | Type | Value |
|---|---|---|
| `operation` | string | One of the operations below |
| `operands` | number[] | The numbers the operation needs, in order |

| `operation` | `operands` | Result |
|---|---|---|
| `add` | `[a, b]` | a + b |
| `subtract` | `[a, b]` | a − b |
| `multiply` | `[a, b]` | a × b |
| `divide` | `[a, b]` | a ÷ b |
| `power` | `[base, exponent]` | base raised to exponent. `0` to the power of `0` is `1` |
| `sqrt` | `[a]` | Square root of a |
| `percentage` | `[a, b]` | a% of b, so `[20, 50]` gives `10` |

The request needs `Content-Type: application/json` and a body of at most 1 KB.

**Successful calculation**

```sh
curl -i http://localhost:8080/api/v1/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"divide","operands":[10,4]}'
```

`200 OK`

```json
{"result":2.5}
```

The same call in PowerShell:

```powershell
Invoke-RestMethod http://localhost:8080/api/v1/calculate -Method Post -ContentType application/json -Body '{"operation":"divide","operands":[10,4]}'
```

**Square root**, which takes one operand

```sh
curl -i http://localhost:8080/api/v1/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"sqrt","operands":[9]}'
```

`200 OK`

```json
{"result":3}
```

**Power that is not supported**

```sh
curl -i http://localhost:8080/api/v1/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"power","operands":[-8,0.5]}'
```

`422 Unprocessable Entity`

```json
{"error":{"code":"UNDEFINED_RESULT","message":"A negative base with a fractional exponent is not supported."}}
```

**Division by zero**

```sh
curl -i http://localhost:8080/api/v1/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"divide","operands":[5,0]}'
```

`422 Unprocessable Entity`

```json
{"error":{"code":"DIVISION_BY_ZERO","message":"Cannot divide by zero.","field":"operands[1]"}}
```

**Invalid operand**

```sh
curl -i http://localhost:8080/api/v1/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"add","operands":["5",3]}'
```

`400 Bad Request`

```json
{"error":{"code":"INVALID_OPERAND","message":"Operands must be numbers within the supported range.","field":"operands[0]"}}
```

### Errors

Every error under `/api/` has this shape. `field` is present only when a specific
part of the request caused the error.

| Status | `code` | Cause |
|---|---|---|
| 400 | `INVALID_JSON` | Malformed or empty body, unknown property, or more than one JSON value |
| 400 | `INVALID_OPERATION` | Missing or unknown operation |
| 400 | `INVALID_OPERAND_COUNT` | Too few or too many operands for the operation |
| 400 | `INVALID_OPERAND` | An operand is not a number, is `null`, or is out of range |
| 404 | `NOT_FOUND` | Unknown route |
| 405 | `METHOD_NOT_ALLOWED` | Any method other than `POST` |
| 413 | `BODY_TOO_LARGE` | Body larger than 1 KB |
| 415 | `UNSUPPORTED_MEDIA_TYPE` | Content type other than JSON |
| 422 | `DIVISION_BY_ZERO` | The divisor is zero, or zero is raised to a negative power |
| 422 | `NEGATIVE_SQUARE_ROOT` | Square root of a negative number |
| 422 | `UNDEFINED_RESULT` | A negative base with a fractional exponent. This is a limitation of the implementation, not a rule of mathematics: Go's `math.Pow` returns `NaN` here, even when a real result exists, such as the cube root of -8, which is -2 |
| 422 | `RESULT_OUT_OF_RANGE` | The result is too large for a 64-bit float |
| 500 | `INTERNAL_ERROR` | Unexpected failure |

### `GET /healthz`

```sh
curl http://localhost:8080/healthz
```

```json
{"status":"ok"}
```

## Project structure

```text
backend/
  cmd/server/             Configuration, startup and shutdown
  internal/calculator/    Arithmetic, with no knowledge of HTTP
  internal/httpapi/       Routes, validation and JSON responses
frontend/
  src/api/                API client
  src/features/calculator/  Form, validation, formatting and announcements
docs/
  coverage-report.md      Test and coverage output
  screenshot.jpg          Image used in this file
PROMPTS.md                Prompts used with Claude Code (in Spanish)
```

## Design decisions

| Decision | Reason | Trade-off |
|---|---|---|
| **One endpoint** with an `operation` property | Validation and error handling exist once, and a new operation does not need a new route | The URL alone does not show which operation runs |
| **Arithmetic separate from HTTP** | The rules can be tested without a server, and either side can change alone | One more package |
| **400 and 422 are different** | 400 means the request is wrong. 422 means it is valid, but has no result that can be returned | Clients handle two status codes |
| **Stable error codes and `field`** | The frontend decides what to say and where to move focus without parsing messages | The codes become part of the contract |
| **64-bit floats** | They are native to Go, JavaScript and JSON, and enough for a general calculator | Not exact for decimals, so not suitable for money |
| **Results rounded to 15 digits on screen** | `0.1 + 0.2` shows `0.3`. The API still returns the unrounded value | Error that subtraction amplifies can still be visible |
| **Math rules only in the backend** | The frontend checks number format, and the API checks everything. Rules such as division by zero cannot drift apart | Division by zero needs a request |
| **A form instead of a keypad** | Few Tab stops, native controls and a direct match with the API | Less like a physical calculator |
| **Percentage means "a% of b"** | It is a complete calculation with one clear reading | It does not cover "add 10%" in one step |
| **Fields follow the operation** | Each operation shows only the fields it needs, with names such as Base and Exponent. The operation comes first, so a screen reader meets the new fields after changing it | The second value is hidden during a square root, and returns afterwards |
| **Text inputs instead of `type="number"`** | Invalid text stays visible and can be explained, and the mouse wheel cannot change a value | The app does its own validation |
| **Commas are rejected** | `1,000` means different numbers in different countries. The error explains what to type | Users of decimal commas must use a point |
| **Standard library, plain CSS** | Two routes and one screen do not justify a web framework or a component library | A larger app might need them |
| **Vite proxy in development** | The browser sees a single origin, so the API needs no CORS configuration | A deployment must also serve both from one origin |

## Accessibility

Accessibility was a requirement added to the original assignment.

- **Structure:** header, main and footer landmarks, a named form, a named result
  region and a label for every control.
- **Keyboard:** everything works with the keyboard, and focus stays on the button
  during a calculation.
- **Results** are announced through `role="status"` as a full sentence, such as
  "negative 5 plus 3 equals negative 2". Repeating a calculation announces it again.
- **Field errors**, such as an invalid number, a zero divisor or a negative square
  root, move focus to the field, which is linked to its message with `aria-describedby`. They do not use
  `role="alert"`, which could read the message twice.
- **General errors**, such as a network failure or an unsupported power, use
  `role="alert"` and leave focus where it is.
- **Enter inside an invalid field:** focus is already there, so moving it would do
  nothing. The app takes focus away and returns it 50 ms later so the error can be read.

### What was tested

- **Screen reader:** the app was tested manually with NVDA, successfully:
  - Tab moves through the controls correctly.
  - Enter runs the calculation and NVDA announces the result, for example
    "10 divided by 5 equals 2".
  - Dividing by zero announces the error and moves focus to the second number.
  - With the backend stopped, the general error is announced.
  - Changing the operation shows and hides the fields as expected, including power,
    square root and percentage.
  - The square root of -1 announces that negative numbers are not allowed.
  - In a power, negative numbers are read as negative.
- **Automated tests:** landmarks, labels, keyboard-only use, focus movement, error
  descriptions, fields that change with the operation, repeated announcements and double
  submission. axe reports no violations in the initial, result, field error and general error states.
- **Real browser with the real API:** a decimal sum, division by zero, overflow,
  a stopped backend, and the results and errors of power, square root and
  percentage. axe found no violations in those states, including color contrast, and the page does not scroll sideways at 320 px wide.
