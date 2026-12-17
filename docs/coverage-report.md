# Coverage report

Unedited output of both test suites, run on 2026-12-17 on Windows 10 with Go 1.27.5
and Node.js 26.15.0. The code is the one in commit `fd3a018`.

| Layer | Result | Coverage |
|---|---|---|
| Backend: `internal/calculator` | Pass | 100.0% of statements |
| Backend: `internal/httpapi` | Pass | 95.6% of statements |
| Backend: `cmd/server` | No tests | 0.0% of statements |
| Backend: total | Pass | 78.8% of statements |
| Frontend | 72 tests pass | 100% of statements, functions and lines, 96.96% of branches |

## Backend

```sh
go -C backend test ./... -count=1 -cover
```

```text
	github.com/ulisesmonge/MGCalc/backend/cmd/server		coverage: 0.0% of statements
ok  	github.com/ulisesmonge/MGCalc/backend/internal/calculator	0.661s	coverage: 100.0% of statements
ok  	github.com/ulisesmonge/MGCalc/backend/internal/httpapi	0.863s	coverage: 95.6% of statements
```

Coverage by function, and the total:

```sh
go -C backend test ./... -count=1 "-coverprofile=coverage.out"
go -C backend tool cover "-func=coverage.out"
```

```text
github.com/ulisesmonge/MGCalc/backend/cmd/server/main.go:20:			main			0.0%
github.com/ulisesmonge/MGCalc/backend/cmd/server/main.go:27:			run			0.0%
github.com/ulisesmonge/MGCalc/backend/internal/calculator/calculator.go:17:	Valid			100.0%
github.com/ulisesmonge/MGCalc/backend/internal/calculator/calculator.go:27:	Calculate		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/errors.go:65:		invalidOperand		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/errors.go:72:		fromCalculatorError	80.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/handler.go:34:		handleCalculate		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/handler.go:49:		readCalculation		90.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/handler.go:67:		parseCalculation	100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/handler.go:105:		isMissing		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/handler.go:109:		writeError		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/handler.go:113:		writeJSON		75.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/router.go:10:		NewRouter		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/router.go:26:		recoverPanics		100.0%
total:										(statements)		78.8%
```

### What is not covered

- `cmd/server` only starts and stops the server. It was started by hand and answered
  real requests, but it has no automated tests. This lowers the backend total.
- In `internal/httpapi`, the uncovered lines handle a connection that fails while
  reading or writing, and an unknown operation reported by the calculator, which
  request validation rejects earlier.

## Frontend

```sh
npm --prefix frontend run coverage
```

```text
> mgcalc-frontend@0.1.0 coverage
> vitest run --coverage


 RUN  v5.1.2 C:/Users/ulise/Documents/MGCalc/frontend
      Coverage enabled with v8

 ✓ src/features/calculator/parseNumber.test.ts (26 tests) 12ms
 ✓ src/features/calculator/formatNumber.test.ts (9 tests) 6ms
 ✓ src/api/calculatorApi.test.ts (12 tests) 19ms
 ✓ src/App.test.tsx (25 tests) 6126ms
   ✓ calculating (6)
     ✓ sends add and shows the result 381ms
   ✓ field errors (6)
     ✓ leaves and returns to the field each time Enter is pressed inside it 379ms
   ✓ consecutive outcomes (3)
     ✓ replaces a result with an error and back 306ms

 Test Files  4 passed (4)
      Tests  72 passed (72)
   Start at  12:04:53
   Duration  8.72s (tests 44%, environment 39%, setup 11%, transform 2%, import 2%, worker 1%)

 % Coverage report from v8
-------------------|---------|----------|---------|---------|-------------------
File               | % Stmts | % Branch | % Funcs | % Lines | Uncovered Line #s 
-------------------|---------|----------|---------|---------|-------------------
All files          |     100 |    96.96 |     100 |     100 |                   
 src               |     100 |      100 |     100 |     100 |                   
  App.tsx          |     100 |      100 |     100 |     100 |                   
 src/api           |     100 |      100 |     100 |     100 |                   
  calculatorApi.ts |     100 |      100 |     100 |     100 |                   
 ...res/calculator |     100 |    95.65 |     100 |     100 |                   
  Announcer.tsx    |     100 |      100 |     100 |     100 |                   
  Calculator.tsx   |     100 |     87.5 |     100 |     100 | 62                
  NumberField.tsx  |     100 |      100 |     100 |     100 |                   
  formatNumber.ts  |     100 |      100 |     100 |     100 |                   
  operations.ts    |     100 |      100 |     100 |     100 |                   
  parseNumber.ts   |     100 |      100 |     100 |     100 |                   
  useCalculator.ts |     100 |       95 |     100 |     100 | 68                
-------------------|---------|----------|---------|---------|-------------------
```

### What is not covered

- `src/main.tsx` is excluded in `vite.config.ts`. It only mounts the app.
- The two uncovered branches cannot be reached from the interface. One is the fallback
  for a missing input value in `Calculator.tsx`. The other skips invalid operands in
  `useCalculator.ts`, after the form has already rejected them.
