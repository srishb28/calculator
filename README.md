# Clearcut Calculator

A small full-stack calculator: a React + TypeScript frontend and a Go REST API. It looks and behaves like a phone calculator: tap keys to build an expression such as `2 + 3 × (4 − 1)`, press `=`, and the backend evaluates it using **BODMAS** (brackets, orders, division/multiplication, addition/subtraction).

The scope is deliberately small. The effort went into correctness, clear boundaries, predictable errors and tests, not extra infrastructure.

## Features

- Addition, subtraction, multiplication, division, exponentiation (`^`), square root (`sqrt(...)`) and percentage (`%`).
- Correct operator precedence and associativity, brackets, unary minus, decimals.
- Frontend: phone-style display with an on-screen keypad, results you can keep calculating from, client-side validation, loading state, clear error messages, responsive layout, accessible labels.
- Backend: strict JSON validation, 1 KB body limit, JSON errors for every failure (including 404/405), HTTP timeouts, graceful shutdown, structured JSON logs for startup, shutdown and server errors.
- Tests for the parser, the HTTP layer, the API client and the UI. See [COVERAGE.md](COVERAGE.md).

## Repository layout

```text
.
├── backend/
│   ├── cmd/server/main.go            # config, timeouts, graceful shutdown
│   └── internal/
│       ├── calculator/               # pure expression evaluator (no HTTP)
│       └── handler/                  # HTTP: routing, validation, error mapping
├── frontend/
│   └── src/
│       ├── App.tsx                   # UI and state
│       ├── api/calculate.ts          # fetch wrapper, typed errors
│       └── lib/
│           ├── entry.ts              # keypad rules: what each key press does to the expression
│           └── expression.ts         # pre-send validation
└── COVERAGE.md
```

## Prerequisites

Go 1.22+, Node.js 20+ and npm.

## Run locally

Two terminals, from the repository root:

```bash
# 1. Backend on http://localhost:8080
cd backend && go run ./cmd/server

# 2. Frontend on http://localhost:5173
cd frontend && npm install && npm run dev
```

Open http://localhost:5173. The Vite dev server proxies `/api` to the backend, so the browser only ever talks to one origin and **no CORS configuration is needed**. The proxy expects the API on port 8080 (see `frontend/vite.config.ts`).

Health check: `curl localhost:8080/health` returns `{"status":"ok"}`.

### Quick manual check

With both running, try these in the UI:

| Enter | Expect |
|---|---|
| `2 + 3 × 4 =` | `14` (precedence) |
| `( 2 + 3 ) × 4 =` | `20` |
| `0.1 + 0.2 =` | `0.3` |
| `2 + 2 =` then `+ 4 =` | `4`, then `8` (continues from the result) |
| `2 + 2 =` then `5` | display restarts at `5` |
| `1 ÷ 0 =` | error: division by zero |
| `√ ( − 4 ) =` | error: square root of a negative number |
| `( 2 + 3 =` | error: unbalanced bracket (caught in the browser) |
| `2 × =` | error: invalid expression (reported by the API) |

### Configuration

The backend reads one optional environment variable, `PORT` (default `8080`). If you change it, update the proxy target in `frontend/vite.config.ts` to match.

## Where logic lives

| Concern | Frontend | Backend |
|---|---|---|
| Calculation | **None.** It never evaluates anything. | All of it (`calculator.Evaluate`) |
| Input | Keypad only, so illegal characters cannot be entered. A second `.` in a number and keys past the length limit are ignored | Strict JSON shape, size and content type |
| Validation | Quick checks before sending: empty entry, unbalanced brackets, length | Authoritative: the full grammar and mathematical validity (division by zero, negative `sqrt`, overflow) |
| Error handling | Shows the backend's message, or a friendly one if the service is unreachable | Maps every failure to a status code and a stable error code |
| Display | Shows `×` `÷` `−` `√` for readability (presentation only) and otherwise shows the API's value unchanged | Rounds the final result to 15 significant digits |

### Phone-style behaviour

- `=` replaces the display with the result and shows the expression above it in small text.
- Pressing an **operator** (`+ − × ÷ xʸ %` or `)`) after a result continues from it: `2+2`, `=`, `+`, `4` gives `4+4`, and `=` gives `8`.
- Pressing a **digit, `.`, `(` or `√`** after a result starts a new calculation.
- A **negative result** is bracketed when you continue from it, so `−2` then `xʸ` `2` is `(−2)^2 = 4`, not `−4`.
- An operator pressed on an empty display works on zero (`×` gives `0*`).
- `⌫` deletes the last character (`√(` counts as one) and `C` clears everything and cancels a request in flight.
- Continuing from a result uses the value the API returned, which is what the display shows.
- **Known limitation:** the API does not accept scientific notation, so a result shown that way (below `1e-6` or from `1e21`, e.g. `4e-7`) cannot be continued from; pressing `=` reports an invalid expression. Press `C` to start again.
- The calculator is operated with the on-screen keypad only; there is no keyboard input.

## API

### `POST /api/v1/calculate`

`Content-Type: application/json`

```bash
curl -s -X POST localhost:8080/api/v1/calculate \
  -H 'Content-Type: application/json' \
  -d '{"expression":"2 + 3 * (4 - 1)"}'
# {"result":11}
```

```bash
curl -s -X POST localhost:8080/api/v1/calculate \
  -H 'Content-Type: application/json' \
  -d '{"expression":"1 / 0"}'
# 422 {"error":"invalid_calculation","message":"division by zero"}
```

### Expression syntax

| Syntax | Meaning | Example | Result |
|---|---|---|---|
| `+ - * /` | arithmetic | `10-6/2` | `7` |
| `( )` | brackets | `(2+3)*4` | `20` |
| `^` | power, right-associative | `2^3^2` | `512` |
| `sqrt(x)` | square root | `sqrt(9+16)` | `5` |
| `x%` | postfix, divides by 100 | `20%*200` | `40` |
| `-x` | unary minus (looser than `^`) | `-2^2` | `-4` |


Whitespace is ignored. Maximum length is 256 characters. Not supported: scientific notation (`1e5`; see the known limitation above), implicit multiplication (`2(3)`) and Unicode symbols such as `×` or `÷` (the keypad shows them but sends `*` and `/`).

Results are rounded to 15 significant digits (see design decision 4).

### Errors

Every error is JSON: `{"error": "<stable_code>", "message": "<human readable>"}`.

| Status | `error` | When |
|---|---|---|
| 400 | `invalid_json` | Malformed JSON, unknown field, wrong type, trailing data |
| 400 | `invalid_expression` | Syntax error (such as `2*`), empty or too-long expression |
| 404 | `not_found` | Unknown path |
| 405 | `method_not_allowed` | Wrong method (an `Allow` header is set) |
| 413 | `request_too_large` | Body over 1 KB |
| 415 | `unsupported_media_type` | Content-Type is not `application/json` |
| 422 | `invalid_calculation` | Division by zero, `sqrt` of a negative, non-real result such as `(-2)^0.5` |
| 422 | `result_out_of_range` | Result or intermediate step is infinite, e.g. `10^1000` or `0^-1` |
| 500 | `internal_error` | Unexpected failure; details are logged, never returned |

## Design decisions and assumptions

### Decisions

1. **Expression in, number out.** The UI is an expression field with a keypad, so precedence must be applied somewhere. It lives in exactly one place, the backend, and the frontend never evaluates anything. An earlier "one operation per request" design could not express BODMAS.
2. **A small hand-written recursive-descent parser.** Precedence and associativity are encoded in the grammar (documented on `calculator.Evaluate`), so behaviour is easy to read and test. I avoided `eval`-style libraries (a security surface) and a pluggable operation registry (more machinery than four operators need; see decision 13). Adding a new operator means adding one grammar rule and its tests.
3. **Layered backend.** `calculator` knows nothing about HTTP and returns sentinel errors; `handler` maps them to status codes and owns validation of the request itself. Each layer is tested on its own.
4. **float64, rounded to 15 significant digits.** float64 cannot represent most decimal fractions exactly, so `0.1+0.2` is `0.30000000000000004` internally. Because a calculator should answer `0.3`, the backend rounds the *final* result to 15 significant digits, the precision float64 holds reliably (intermediate steps are not rounded). Consequences to be aware of: errors can still show up beyond the 15th digit and in cancellation cases such as `(1e16+1)-1e16`; integers longer than 15 digits are rounded (`123456789012345678` returns `123456789012346000`); and it is not suitable for money. Exact decimal arithmetic (`math/big` or a decimal library) would remove these limits at the cost of much more complexity for `^` and `sqrt`, so it is listed under next steps. Rounding happens in the backend so every API consumer gets the same answer and the frontend does no processing.
5. **Every step must be finite.** NaN and infinity are rejected after each operation, so an overflow cannot be hidden by a later step (`1/(10^308*10)` is an error, not `0`). A finite underflow to zero is accepted.
6. **Real numbers only.** `sqrt(-1)` and `(-2)^0.5` are rejected rather than producing complex values. `0^-1` is reported as out of range because the result is infinite.
7. **Conventions worth knowing.** `-2^2` is `-4` (unary minus is below `^`); `^` is right-associative; `%` is a postfix "divide by 100", so `20%*200` is `40` but `50+10%` is `50.1`, not the `55` some phone calculators show. Negative zero is normalised so `-1*0` returns `0`, never `-0`.
8. **Status codes.** `400` means the request is malformed or the expression is not valid syntax. `422` means the expression is valid but mathematically undefined or out of range.
9. **Validation on both sides, calculation on one.** With a keypad the frontend cannot produce illegal characters; it checks what can still go wrong (empty entry, unbalanced brackets, length) and avoids pointless requests. It deliberately does not re-implement the grammar or do any maths, so a mistake like `2*` is reported by the backend and the UI shows its message.
10. **Hardening that fits the scope.** 1 KB body limit (checked even if only trailing whitespace exceeds it), 256-character expression limit (which also bounds parser recursion), strict JSON, server timeouts, graceful shutdown on SIGINT/SIGTERM and structured JSON logs for startup, shutdown and server errors. Per-request logging and panic-recovery middleware are left out to keep the scope small.
11. **Same origin through a dev proxy, so no CORS.** Vite proxies `/api` to the Go server, so the browser only talks to one origin and there is no CORS allow-list to misconfigure. Production hosting (and therefore Docker) is out of scope for this exercise.
12. **Stateless and idempotent by nature.** There is no database or cache, and repeating a request has no side effects, so no idempotency keys are needed. Instances can sit behind a load balancer. Rate limiting is the first thing I would add before exposing this publicly.

13. **Why not a registry or a factory pattern.** My first version had an operation registry (a map from operation name to a function, with a `Register` method). I removed it, and I did not use a factory, for these reasons:
    - **A registry cannot express what matters here.** Operators differ in precedence, associativity, and whether they are binary, unary or postfix. A `name -> func([]float64)` table has no place for that, so adding `*` or `^` through a registry would still need parser changes. The grammar is the real extension point, and it is already documented and tested.
    - **It promised extensibility the design could not deliver.** The API takes an expression string, not an operation name, so nothing looks operations up by name at runtime. The registry was indirection with no caller.
    - **It added mutable state and failure modes.** Registration order, duplicate names silently overwriting built-ins, and a "register only before serving" rule. A fixed grammar has none of these.
    - **A factory solves a problem we do not have.** Factories help when construction varies by type or needs wiring (dependencies, configuration). Here the operators are a small, fixed set known at compile time, and none needs construction logic, so a `switch` or grammar rule is simpler and easier to read.
    - **Cost and scope.** More types, more tests and more documentation for no current benefit, against the brief's "clarity and maintainability over extra features".

    **When I would revisit it:** if many named functions with the same call syntax (`sin(x)`, `log(x)`, `abs(x)`) were added, a small function table inside the parser's `primary` rule would be reasonable, and `sqrt` could move into it. New operators with new precedence would still be grammar changes. Today, adding an operator is one grammar rule plus tests, and adding a function is one case plus tests.

### Assumptions

- **Use case:** everyday arithmetic for one person at a time. This is not a financial, scientific or exact-decimal calculator, and 15 significant digits of precision is enough (see decision 4).
- **Numbers:** real numbers only (no complex results), written in plain decimal form with a `.` as the decimal separator. Scientific notation, locale formats such as `1,5` and implicit multiplication are out of scope.
- **Maths conventions:** standard BODMAS; `^` is right-associative; unary minus binds looser than `^` (`-2^2 = -4`); `%` means "divide by 100".
- **Size:** expressions are short (at most 256 characters) and requests are tiny (at most 1 KB), so a human-entered calculation is never rejected for size.
- **Behaviour like a phone calculator:** an operator after `=` continues from the shown result and a digit starts a new calculation. Continuing uses the value the API returned.
- **Stateless:** no accounts, history or persistence. Every request is independent and safe to repeat.
- **Environment:** a modern browser with JavaScript, the frontend and API running together on one machine (API on port 8080, UI through the Vite dev proxy). Production hosting, authentication, TLS, CORS and rate limiting are out of scope.
- **Load:** low traffic. Go's standard `net/http` concurrency is sufficient, and there is no need to scale beyond running more identical instances.
- **Mobile:** "basic mobile support" is taken to mean a responsive layout with touch-sized keys, not a native app.
- **Language:** error messages are in English only.

## Tests and coverage

```bash
cd backend  && go vet ./... && go test ./... -race -cover
cd frontend && npm install && npm test && npm run test:coverage && npm run build
```

Results (full output in [COVERAGE.md](COVERAGE.md)):

| Area | Coverage |
|---|---|
| `internal/calculator` | 100% of statements |
| `internal/handler` | 100% of statements |
| `cmd/server` (process wiring) | not unit tested |
| Frontend (`App`, `api`, `lib`) | 100% statements / branches / functions / lines |

- **Parser:** table tests for precedence, associativity, unary operators, percentages, whitespace, every error class, and a regression test that negative zero never leaks.
- **Handler:** `httptest` tests for every status code in the table above, the body limit (including the trailing-whitespace case), JSON 404/405 and the hidden 500 response.
- **Frontend:** unit tests for the key-press rules (`entry.ts`), validation, and Testing Library tests for the keypad, phone-style chaining, client validation, backend and network errors, loading state, clear/backspace and request cancellation. The API client is tested against a mocked `fetch`.

## Possible next steps

Scientific-notation input, physical-keyboard input, per-request logging and panic recovery, implicit multiplication, calculation history, rate limiting, a Dockerfile, and decimal arithmetic if exactness ever matters.

## AI assistance disclosure

I used AI assistance to scaffold the project, propose edge cases and review design choices, then reviewed, ran and adjusted the result myself. Prompts used:

- "Build a full-stack calculator application with a React frontend and a Go REST backend, prioritizing clean design, maintainability, tests, and documentation."
- "What edge cases should a float64 calculator handle, including negative values, overflow, underflow, and precision?"
- "Review the API design for request validation, body-size limits, HTTP errors, concurrency, and idempotency."
- "Suggest unit tests for the calculation engine, HTTP handlers, and React interactions."
- "The calculator doesn't follow BODMAS. Make it a simple design first rather than an extensible one, and rewrite the assignment the way a senior engineer would."
