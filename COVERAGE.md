# Test Coverage

This document describes how to run the tests and generate coverage reports for the backend and frontend.

## Backend (Go)

Run from the `backend` directory:

```bash
go test ./... -coverprofile=coverage.out
```

### Coverage results

| Package | Coverage |
|---|---:|
| `cmd/server` | 0.0% |
| `internal/calculator` | 96.3% |
| `internal/handler` | 96.0% |

The server startup package is not currently covered by unit tests. The calculator and HTTP handler packages have high test coverage.

## Frontend (React + TypeScript)

Run from the `frontend` directory:

```bash
npm run test -- --coverage
```
Test Files  5 passed (5)
      Tests  51 passed (51)
   Start at  21:43:50
   Duration  9.34s (transform 214ms, setup 2.09s, collect 715ms, tests 7.17s, environment 6.79s, prepare 976ms)

 % Coverage report from v8
----------------|---------|----------|---------|---------|-------------------
File            | % Stmts | % Branch | % Funcs | % Lines | Uncovered Line #s 
----------------|---------|----------|---------|---------|-------------------
All files       |     100 |      100 |     100 |     100 |                   
 src            |     100 |      100 |     100 |     100 |                   
  App.tsx       |     100 |      100 |     100 |     100 |                   
 src/api        |     100 |      100 |     100 |     100 |                   
  calculate.ts  |     100 |      100 |     100 |     100 |                   
 src/lib        |     100 |      100 |     100 |     100 |                   
  entry.ts      |     100 |      100 |     100 |     100 |                   
  expression.ts |     100 |      100 |     100 |     100 |                   
----------------|---------|----------|---------|---------|-------------------



