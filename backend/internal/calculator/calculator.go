// this package provides a simple calculator that can evaluate mathematical expressions. It follows the BODMAS order of operations and supports basic arithmetic operations, exponentiation, square roots, and percentages. It does not support scientific notation or implicit multiplication.
package calculator

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"unicode"
)

const (
	MaxExpressionLength = 256
	significantDigits   = 15
)

var (
	ErrSyntax           = errors.New("invalid expression")
	ErrSyntaxPercentage = errors.New("invalid percentage expression, this is not a modulo operation, if you want to calculate a percentage, use 20%*200 for example")
	ErrDivisionByZero   = errors.New("undefined, division by zero is not valid")
	ErrNegativeSqrt     = errors.New("cannot calculate square root of a negative number")
	ErrNonRealResult    = errors.New("calculation does not produce a real number")
	ErrResultOverflow   = errors.New("calculation produced a result outside the supported range")
)

// Evaluate parses and calculates a math expression string following BODMAS
// (brackets, orders, division/multiplication, addition/subtraction).
// It supports +, -, *, /, ^, sqrt(...), and % (divides by 100).
// Scientific notation (like 1e5) and implicit multiplication (like 2(3)) are not supported.
func Evaluate(expression string) (float64, error) {
	if len(expression) > MaxExpressionLength || strings.IndexByte(expression, 0) >= 0 {
		return 0, ErrSyntax
	}

	p := &parser{input: expression}
	val, err := p.parseAddSub()
	if err != nil {
		return 0, err
	}
	p.skipSpaces()
	if p.pos != len(p.input) {
		if p.sawPercent {
			return 0, ErrSyntaxPercentage
		}
		return 0, ErrSyntax
	}

	val = roundResult(val)
	if val == 0 {
		val = 0
	}
	return val, nil
}

type parser struct {
	input      string
	pos        int
	sawPercent bool
}

// skipSpaces advances the parser's position past any whitespace characters (spaces or tabs) in the input string.
func (p *parser) skipSpaces() {
	for p.pos < len(p.input) && (p.input[p.pos] == ' ' || p.input[p.pos] == '\t') {
		p.pos++
	}
}

// peek returns the next non-space character in the input string without advancing the parser's position.
// If the end of the input is reached, it returns 0.
func (p *parser) peek() byte {
	p.skipSpaces()
	if p.pos >= len(p.input) {
		return 0
	}
	return p.input[p.pos]
}

// parseAddSub handles addition and subtraction, which have the lowest precedence in the order of operations.
//
//	It calls parseMulDiv to handle higher-precedence operations first.
func (p *parser) parseAddSub() (float64, error) {
	left, err := p.parseMulDiv()
	if err != nil {
		return 0, err
	}

	for {
		op := p.peek()
		if op != '+' && op != '-' {
			return left, nil
		}
		p.pos++
		p.sawPercent = false

		right, err := p.parseMulDiv()
		if err != nil {
			return 0, err
		}

		if op == '+' {
			left, err = checkFinite(left + right)
		} else {
			left, err = checkFinite(left - right)
		}
		if err != nil {
			return 0, err
		}
	}
}

// parseMulDiv handles multiplication and division, which have higher precedence than addition and subtraction.
func (p *parser) parseMulDiv() (float64, error) {
	left, err := p.parseSigned()
	if err != nil {
		return 0, err
	}

	for {
		op := p.peek()
		if op != '*' && op != '/' {
			return left, nil
		}
		p.pos++
		p.sawPercent = false

		right, err := p.parseSigned()
		if err != nil {
			return 0, err
		}

		if op == '*' {
			left, err = checkFinite(left * right)
		} else {
			if right == 0 {
				return 0, ErrDivisionByZero
			}
			left, err = checkFinite(left / right)
		}
		if err != nil {
			return 0, err
		}
	}
}

// Handles leading + or - signs (such as -5 or -(2+3)).
func (p *parser) parseSigned() (float64, error) {
	switch p.peek() {
	case '-':
		p.pos++
		v, err := p.parseSigned()
		if err != nil {
			return 0, err
		}
		return checkFinite(-v)
	case '+':
		p.pos++
		return p.parseSigned()
	default:
		return p.parsePower()
	}
}

// parsePower handles exponentiation, which has higher precedence than multiplication and division. It calls parsePercent to handle percentages and factors.
func (p *parser) parsePower() (float64, error) {
	base, err := p.parsePercent()
	if err != nil {
		return 0, err
	}

	if p.peek() != '^' {
		return base, nil
	}
	p.pos++
	p.sawPercent = false

	exp, err := p.parseSigned()
	if err != nil {
		return 0, err
	}
	return checkFinite(math.Pow(base, exp))
}

// % turns a value into a percentage by dividing by 100. This is not a modulo operation.
func (p *parser) parsePercent() (float64, error) {
	v, err := p.parseFactor()
	if err != nil {
		return 0, err
	}

	for p.peek() == '%' {
		p.pos++
		p.sawPercent = true
		var okErr error
		v, okErr = checkFinite(v / 100)
		if okErr != nil {
			return 0, okErr
		}
	}
	return v, nil
}

// Reads numbers, parenthesized expressions, and sqrt(...).
func (p *parser) parseFactor() (float64, error) {
	c := p.peek()
	switch {
	case c == '%':
		return 0, ErrSyntaxPercentage

	case c == '(':
		p.pos++
		v, err := p.parseAddSub()
		if err != nil {
			return 0, err
		}
		if p.peek() != ')' {
			if p.sawPercent {
				return 0, ErrSyntaxPercentage
			}
			return 0, ErrSyntax
		}
		p.pos++
		return v, nil

	case c == '.' || unicode.IsDigit(rune(c)):
		return p.parseNumber()

	case strings.HasPrefix(p.input[p.pos:], "sqrt"):
		p.pos += len("sqrt")
		if p.peek() != '(' {
			return 0, ErrSyntax
		}
		p.pos++
		v, err := p.parseAddSub()
		if err != nil {
			return 0, err
		}
		if p.peek() != ')' {
			if p.sawPercent {
				return 0, ErrSyntaxPercentage
			}
			return 0, ErrSyntax
		}
		p.pos++
		if v < 0 {
			return 0, ErrNegativeSqrt
		}
		return checkFinite(math.Sqrt(v))

	default:
		return 0, ErrSyntax
	}
}

// parseNumber reads a floating-point number from the input string, starting at the current position. It returns an error if the number is not valid.
func (p *parser) parseNumber() (float64, error) {
	start := p.pos
	for p.pos < len(p.input) && (p.input[p.pos] == '.' || unicode.IsDigit(rune(p.input[p.pos]))) {
		p.pos++
	}
	v, err := strconv.ParseFloat(p.input[start:p.pos], 64)
	if err != nil {
		return 0, ErrSyntax
	}
	return v, nil
}

// roundResult rounds a floating-point number to a specified number of significant digits. If the rounding results in an overflow or underflow, it returns the original value.
func roundResult(v float64) float64 {
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(v, 'g', significantDigits, 64), 64)
	if err != nil || math.IsInf(rounded, 0) {
		return v
	}
	return rounded
}

// checkFinite checks if a floating-point number is finite (not NaN or infinite). If the number is not finite, it returns an appropriate error.
func checkFinite(v float64) (float64, error) {
	if math.IsNaN(v) {
		return 0, ErrNonRealResult
	}
	if math.IsInf(v, 0) {
		return 0, ErrResultOverflow
	}
	return v, nil
}
