# Calculator

A small full-stack calculator with a React + TypeScript frontend and a Go REST API. I took inspiration from the calculator app on mobile devices and i did use the help of ai tools to create this.

The goal was to build a calculator that handles mathematical expressions correctly, has a simple interface, and is easy to understand, test and maintain.

<img width="1142" height="932" alt="sscalc" src="https://github.com/user-attachments/assets/50b1dae1-a397-4210-a8c1-ea183528b65e" />


## Features

- Addition, subtraction, multiplication and division
- Exponentiation (`^`), square roots (`sqrt()`) and percentages (`%`)
- Correct operator precedence and associativity (BODMAS)
- Parentheses for grouping expressions
- Chained calculations
- Input validation and clear error messages
- Responsive layout with an on-screen keypad

The backend evaluates the complete expression, so the frontend does not perform calculations.

## Project structure

```text
.
├── backend/
│   ├── cmd/server/
│   └── internal/
│       ├── calculator/
│       └── handler/
├── frontend/
│   └── src/
│       ├── api/
│       ├── lib/
│       └── App.tsx
└── COVERAGE.md
```

- `calculator/` contains the expression parser and evaluator.
- `handler/` handles HTTP requests, input validation and API responses.
- `api/` contains the frontend API client.
- `lib/` contains frontend expression and input handling.

## Requirements

- Go 1.22 or later
- Node.js 20 or later
- npm

## Running locally

### Backend

```bash
cd backend
go run ./cmd/server
```

The API starts on `http://localhost:8080` by default.

You can change the port using the `PORT` environment variable.

### Frontend

In a separate terminal:

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173` in your browser.

The Vite development server proxies API requests to the backend.

## API

### Calculate an expression

`POST /api/v1/calculate`

Request: $ curl -X POST http://localhost:8080/api/v1/calculate   -H "Content-Type: application/json"   -d '{"expression":"2 + 3 * (4-1)"}'


```json
{
  "expression": "2 + 3 * (4 - 1)"
}
```

Successful response:

```json
{
  "result": 11
}
```

Error example:

request  - curl -X POST http://localhost:8080/api/v1/calculate   -H "Content-Type: application/json"   -d '{"expression":"2 + 3 / (4-4)"}'
response - 
```json
{"error":"invalid_calculation",
"message":"undefined, division by zero is not valid"}
```

Some common API errors:

| HTTP status | Error code | Description |
|---|---|
| 400 | `invalid_json`  |
| 400 | `invalid_expression`|
| 422 | `invalid_calculation`|
| 500 | `internal_error` 

## Supported expressions

| Operation | Example | Result |
|---|---|---|
| Addition | `2 + 3` | `5` |
| Subtraction | `5 - 2` | `3` |
| Multiplication | `4 * 3` | `12` |
| Division | `10 / 2` | `5` |
| Exponentiation | `2 ^ 3` | `8` |
| Square root | `sqrt(9)` | `3` |
| Percentage | `20%` | `0.2` |

Expression rules:

- Standard operator precedence is followed.
- Exponentiation is right-associative: `2^3^2` is evaluated as `2^(3^2)`.
  -consecutive operator inputs arent allowed except for %. Use parentheses to enter negative numbers or negative exponents where needed.
- Percentage is a postfix operator that divides a value by 100 not a modulo. so 100 + 10% would give 100.1. its a postfix operator
- `20% * 3` evaluates to `0.6`.
- Square root requires parentheses, for example `sqrt(9+2)`.
- Implicit multiplication is not supported. Write `2 * (3 + 4)` instead of `2(3 + 4)`.
- Scientific notation is not supported.

The maximum expression length is 256 characters.

## Design decisions

### 1. Send the complete expression to the backend

The frontend sends the entire expression instead of making a separate API call for every operation.

This keeps operator precedence and parentheses handling in one place and avoids duplicating calculation logic between the frontend and backend.

### 2. Use a recursive-descent parser

I used a small recursive-descent parser rather than `eval` or an external expression-evaluation library.

The parser handles operator precedence, associativity, unary operators and parentheses explicitly. This keeps the supported grammar clear and makes it easier to test.

### 3. No operation registry or factory

I considered using an operation registry, but the calculator needs to handle more than mapping an operator to a function. Operator precedence, associativity, unary operators and parentheses are also part of expression evaluation.

A registry would add another layer without simplifying the parser. Adding a new operator still requires updating the grammar and its tests.

I also didn't use a factory because there are no objects or implementations that need to be created dynamically. Keeping the implementation direct felt simpler for this application.

### 4. Keep calculation logic separate from HTTP handling

The calculator package does not depend on HTTP. It evaluates expressions and returns results or errors.

The handler is responsible for validating requests, calling the calculator and converting errors into HTTP responses.

This makes the calculation logic easier to test independently.

### 5. Use floating-point arithmetic

The calculator uses Go's `float64` for arithmetic.

The final result is rounded to 15 significant digits to avoid displaying common floating-point artifacts such as `0.30000000000000004` for `0.1 + 0.2`.

Intermediate calculations are not rounded.

This is intended for everyday arithmetic, not financial calculations that require exact decimal precision.

### 6. Reject invalid mathematical results

The calculator works with real numbers and rejects operations such as:

- Division by zero
- Square root of a negative number
- Operations that produce non-real results
- Results that overflow to infinity

This prevents invalid results from being returned as successful calculations.

### 7. Validate input on both sides

The frontend performs basic checks before sending an expression to the API.

The backend remains responsible for validating the expression and determining whether it can be evaluated. Requests are therefore validated even if they do not come from the frontend.

### 8. Keep the API stateless

The API does not store calculation history or maintain user sessions. Each request contains everything needed to evaluate an expression. 

There is no database or cache because calculations do not require persistent state.

## Input and error handling

The backend applies a 1 KB request body limit and rejects malformed JSON and unknown request fields.

The frontend displays errors returned by the backend rather than trying to reproduce the calculator's mathematical rules.

The server also uses HTTP timeouts and graceful shutdown.

## Testing

The project includes tests for:

- Expression parsing and evaluation
- Mathematical edge cases
- HTTP request validation and error responses
- Frontend expression handling and API requests
- UI behaviour

See [COVERAGE.md](COVERAGE.md) for coverage details.

## Assumptions and limitations

- The calculator is intended for everyday arithmetic.
- Only real-number results are supported.
- Scientific notation and implicit multiplication are not supported.
- The frontend uses an on-screen keypad; physical keyboard input is not supported.
- There is no calculation history or user account functionality.
- The application is set up for local development. Production deployment, authentication etc are not there.
## Possible improvements

- Add scientific notation support.
- Support physical keyboard input.
- Add calculation history.
- Add rate limiting before exposing the API publicly.
- Add Docker support.
