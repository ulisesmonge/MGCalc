# Coverage report

Output of both test suites, run on 2026-12-17 on Windows 10 with Go 1.27.5 and
Node.js 26.15.0. The only edit is the local path of the repository, replaced with
`<repository>`.

| Layer | Coverage |
|---|---|
| Backend: `cmd/server` | 61.9% of statements |
| Backend: `internal/calculator` | 100.0% of statements |
| Backend: `internal/httpapi` | 95.6% of statements |
| Backend: total | 89.6% of statements |
| Frontend (72 tests) | 100% of statements, functions and lines, 96.96% of branches |

All tests pass. These are the versions and the exact commands that produced the table:

| Figures | Version | Command, from the root of the repository |
|---|---|---|
| Backend, by package | `go version go1.27.5 windows/amd64` | `go -C backend test ./... -count=1 -cover` |
| Backend, total | `go version go1.27.5 windows/amd64` | `go -C backend test ./... -count=1 "-coverprofile=coverage.out"`<br>`go -C backend tool cover "-func=coverage.out"` |
| Frontend | Node.js `v26.15.0` | `npm --prefix frontend run coverage` |

## Backend

```sh
go -C backend test ./... -count=1 -cover
```

```text
ok  	github.com/ulisesmonge/MGCalc/backend/cmd/server	1.257s	coverage: 61.9% of statements
ok  	github.com/ulisesmonge/MGCalc/backend/internal/calculator	0.528s	coverage: 100.0% of statements
ok  	github.com/ulisesmonge/MGCalc/backend/internal/httpapi	0.855s	coverage: 95.6% of statements
```

Coverage by function, and the total:

```sh
go -C backend test ./... -count=1 "-coverprofile=coverage.out"
go -C backend tool cover "-func=coverage.out"
```

```text
github.com/ulisesmonge/MGCalc/backend/cmd/server/main.go:23:			main			0.0%
github.com/ulisesmonge/MGCalc/backend/cmd/server/main.go:34:			newServer		100.0%
github.com/ulisesmonge/MGCalc/backend/cmd/server/main.go:46:			run			85.7%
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
total:										(statements)		89.6%
```

### What is not covered

- In `cmd/server`, `main` itself, which connects the operating system signals and
  the exit code, and the failure paths of the shutdown.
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


 RUN  v5.1.2 <repository>/frontend
      Coverage enabled with v8

 ✓ src/features/calculator/formatNumber.test.ts (9 tests) 8ms
 ✓ src/features/calculator/parseNumber.test.ts (26 tests) 14ms
 ✓ src/api/calculatorApi.test.ts (12 tests) 20ms
 ✓ src/App.test.tsx (25 tests) 5925ms
   ✓ calculating (6)
     ✓ sends add and shows the result 351ms
   ✓ field errors (6)
     ✓ leaves and returns to the field each time Enter is pressed inside it 401ms
   ✓ accessibility (6)
     ✓ has no axe violations in the result state 335ms

 Test Files  4 passed (4)
      Tests  72 passed (72)
   Start at  12:27:52
   Duration  8.80s (environment 43%, tests 40%, setup 11%, import 2%, transform 2%, worker 1%)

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
