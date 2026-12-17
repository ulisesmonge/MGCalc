# Coverage report

Output of both test suites, run on 2026-12-17 on Windows 10 with Go 1.27.5 and
Node.js 26.15.0. The only edit is the local path of the repository, replaced with
`<repository>`.

| Layer | Coverage |
|---|---|
| Backend: `cmd/server` | 61.9% of statements |
| Backend: `internal/calculator` | 100.0% of statements |
| Backend: `internal/httpapi` | 96.1% of statements |
| Backend: total | 91.7% of statements |
| Frontend (85 tests) | 100% of statements, functions and lines, 97.14% of branches |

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
ok  	github.com/ulisesmonge/MGCalc/backend/cmd/server	1.167s	coverage: 61.9% of statements
ok  	github.com/ulisesmonge/MGCalc/backend/internal/calculator	0.440s	coverage: 100.0% of statements
ok  	github.com/ulisesmonge/MGCalc/backend/internal/httpapi	0.779s	coverage: 96.1% of statements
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
github.com/ulisesmonge/MGCalc/backend/internal/calculator/calculator.go:20:	Valid			100.0%
github.com/ulisesmonge/MGCalc/backend/internal/calculator/calculator.go:25:	OperandCount		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/calculator/calculator.go:37:	Calculate		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/calculator/calculator.go:50:	squareRoot		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/calculator/calculator.go:57:	calculateBinary		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/calculator/calculator.go:90:	finite			100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/errors.go:70:		invalidOperandCount	100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/errors.go:81:		invalidOperand		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/errors.go:88:		fromCalculatorError	85.7%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/handler.go:31:		handleCalculate		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/handler.go:46:		readCalculation		90.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/handler.go:64:		parseCalculation	100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/handler.go:104:		isMissing		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/handler.go:108:		writeError		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/handler.go:112:		writeJSON		75.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/router.go:10:		NewRouter		100.0%
github.com/ulisesmonge/MGCalc/backend/internal/httpapi/router.go:26:		recoverPanics		100.0%
total:										(statements)		91.7%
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

 ✓ src/features/calculator/formatNumber.test.ts (9 tests) 7ms
 ✓ src/features/calculator/parseNumber.test.ts (26 tests) 11ms
 ✓ src/api/calculatorApi.test.ts (12 tests) 20ms
 ✓ src/App.test.tsx (38 tests) 8962ms
   ✓ calculating (6)
     ✓ sends add and shows the result 335ms
     ✓ sends one request when submitted twice, and keeps focus while loading 323ms
   ✓ operations with their own fields (13)
     ✓ ignores the hidden value in a square root and restores it afterwards 391ms
     ✓ discards an answer that arrives after the operation changed 433ms
   ✓ field errors (6)
     ✓ leaves and returns to the field each time Enter is pressed inside it 399ms
     ✓ clears a division by zero when the operation changes 302ms
   ✓ consecutive outcomes (3)
     ✓ replaces a result with an error and back 333ms

 Test Files  4 passed (4)
      Tests  85 passed (85)
   Start at  12:40:50
   Duration  11.60s (tests 53%, environment 34%, setup 9%, import 2%, transform 1%, worker 1%)

 % Coverage report from v8
-------------------|---------|----------|---------|---------|-------------------
File               | % Stmts | % Branch | % Funcs | % Lines | Uncovered Line #s 
-------------------|---------|----------|---------|---------|-------------------
All files          |     100 |    97.14 |     100 |     100 |                   
 src               |     100 |      100 |     100 |     100 |                   
  App.tsx          |     100 |      100 |     100 |     100 |                   
 src/api           |     100 |      100 |     100 |     100 |                   
  calculatorApi.ts |     100 |      100 |     100 |     100 |                   
 ...res/calculator |     100 |       96 |     100 |     100 |                   
  Announcer.tsx    |     100 |      100 |     100 |     100 |                   
  Calculator.tsx   |     100 |     87.5 |     100 |     100 | 61                
  NumberField.tsx  |     100 |      100 |     100 |     100 |                   
  formatNumber.ts  |     100 |      100 |     100 |     100 |                   
  operations.ts    |     100 |      100 |     100 |     100 |                   
  parseNumber.ts   |     100 |      100 |     100 |     100 |                   
  useCalculator.ts |     100 |    95.45 |     100 |     100 | 83                
-------------------|---------|----------|---------|---------|-------------------
```

### What is not covered

- `src/main.tsx` is excluded in `vite.config.ts`. It only mounts the app.
- The two uncovered branches cannot be reached from the interface. One is the fallback
  for a missing input value in `Calculator.tsx`. The other skips invalid operands in
  `useCalculator.ts`, after the form has already rejected them.
