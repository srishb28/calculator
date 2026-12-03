package calculator

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func TestEvaluateValid(t *testing.T) {
	tests := []struct {
		name, expr string
		want       float64
	}{
		// Basic operations
		{"addition", "10+5", 15},
		{"subtraction", "10-5", 5},
		{"multiplication", "10*5", 50},
		{"division", "10/5", 2},
		{"decimals", "1.5+2.5", 4},
		{"leading dot", ".5+.5", 1},
		{"float noise is tolerated", "0.1+0.2", 0.3},

		// BODMAS
		{"multiplication before addition", "2+3*4", 14},
		{"division before subtraction", "10-6/2", 7},
		{"brackets first", "(2+3)*4", 20},
		{"nested brackets", "2*(3+(4-1))", 12},
		{"orders before multiplication", "2*3^2", 18},
		{"orders before division", "100/10^2", 1},
		{"sqrt before addition", "sqrt(16)+9", 13},
		{"sqrt of expression", "sqrt(9+16)", 5},
		{"sqrt then power", "sqrt(4)^3", 8},

		// Associativity
		{"subtraction is left associative", "10-4-3", 3},
		{"division is left associative", "100/10/5", 2},
		{"power is right associative", "2^3^2", 512},

		// Signs
		{"minus binds looser than power", "-2^2", -4},
		{"bracketed negative base", "(-2)^2", 4},
		{"negative exponent", "2^-1", 0.5},
		{"negate bracket", "-(3+4)", -7},
		{"double negative", "--3", 3},
		{"multiply by negative", "2*-3", -6},
		{"leading plus", "+3", 3},
		{"negative odd power", "(-2)^3", -8},

		// Percentage
		{"percentage", "50%", 0.5},
		{"percent of", "20%*200", 40},
		{"percent float noise", "7%*100", 7},
		{"chained percent", "50%%", 0.005},

		// Whitespace
		{"whitespace is ignored", "  2 * ( 3 + 4 )  ", 14},
		{"tabs are ignored", "2\t+\t3", 5},

		// Zero handling
		{"zero operand", "0*5", 0},
		{"underflow is finite zero", "0.0000000001^40", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Evaluate(tt.expr)
			if err != nil {
				t.Fatalf("Evaluate(%q) unexpected error: %v", tt.expr, err)
			}
			if math.Abs(got-tt.want) > 1e-9*math.Max(1, math.Abs(tt.want)) {
				t.Errorf("Evaluate(%q) = %.17g, want %.17g", tt.expr, got, tt.want)
			}
		})
	}
}

func TestEvaluateErrors(t *testing.T) {
	tests := []struct {
		name, expr string
		wantErr    error
	}{
		{"division by zero", "1/0", ErrDivisionByZero},
		{"division by computed zero", "1/(2-2)", ErrDivisionByZero},
		{"division by negative zero", "1/-0", ErrDivisionByZero},
		{"negative square root", "sqrt(-4)", ErrNegativeSqrt},
		{"negative base fractional power", "(-2)^0.5", ErrNonRealResult},
		{"zero to negative power", "0^-1", ErrResultOverflow},
		{"power overflow", "10^1000", ErrResultOverflow},
		{"multiplication overflow", "10^308*10", ErrResultOverflow},
		{"addition overflow", "10^308+10^308", ErrResultOverflow},
		{"subtraction overflow", "0-10^308-10^308", ErrResultOverflow},
		{"overflow is not hidden by later division", "1/(10^308*10)", ErrResultOverflow},

		{"empty", "", ErrSyntax},
		{"whitespace only", "   ", ErrSyntax},
		{"trailing operator", "2+", ErrSyntax},
		{"leading operator", "*3", ErrSyntax},
		{"missing close bracket", "(2+3", ErrSyntax},
		{"missing close bracket in sqrt", "sqrt(4", ErrSyntax},
		{"unexpected close bracket", "2+3)", ErrSyntax},
		{"empty brackets", "()", ErrSyntax},
		{"double decimal point", "1.2.3", ErrSyntax},
		{"lone decimal point", ".", ErrSyntax},
		{"letters", "abc", ErrSyntax},
		{"sqrt without brackets", "sqrt 4", ErrSyntax},
		{"missing operator", "2 3", ErrSyntax},
		{"implicit multiplication", "2(3)", ErrSyntax},
		{"trailing operator after sign", "2++", ErrSyntax},
		{"scientific notation is not supported", "1e5", ErrSyntax},
		{"too long", strings.Repeat("1+", 200) + "1", ErrSyntax},
		{"NUL byte", "1\x00+1", ErrSyntax},
		{"error inside brackets", "(1/0)+1", ErrDivisionByZero},
		{"error in right operand", "1+(1/0)", ErrDivisionByZero},
		{"error in power exponent", "2^(1/0)", ErrDivisionByZero},
		{"error in sign operand", "-(1/0)", ErrDivisionByZero},
		{"syntax error in sqrt", "sqrt()", ErrSyntax},
		{"error in postfix operand", "(1/0)%", ErrDivisionByZero},
		{"syntax error after multiply", "2*", ErrSyntax},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Evaluate(tt.expr)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Evaluate(%q) error = %v, want %v", tt.expr, err, tt.wantErr)
			}
			if got != 0 {
				t.Errorf("Evaluate(%q) = %v on error, want 0", tt.expr, got)
			}
		})
	}
}

func TestEvaluateRoundsToFifteenSignificantDigits(t *testing.T) {
	tests := []struct {
		expr string
		want float64
	}{
		{"0.1+0.2", 0.3},
		{"0.1*3", 0.3},
		{"7%*100", 7},
		{"1/3", 0.333333333333333},
		{"2/3", 0.666666666666667},
		{"1-0.9", 0.1},
		{"123456789012345678", 123456789012346000},
	}
	for _, tt := range tests {
		got, err := Evaluate(tt.expr)
		if err != nil {
			t.Fatalf("Evaluate(%q) unexpected error: %v", tt.expr, err)
		}
		if got != tt.want {
			t.Errorf("Evaluate(%q) = %.17g, want %.17g", tt.expr, got, tt.want)
		}
	}
}

func TestRoundSignificantKeepsExactValueWhenRoundingWouldOverflow(t *testing.T) {
	if got := roundResult(math.MaxFloat64); got != math.MaxFloat64 {
		t.Fatalf("roundResult(MaxFloat64) = %v, want MaxFloat64", got)
	}
}

func TestEvaluateNeverReturnsNegativeZero(t *testing.T) {
	for _, expr := range []string{"-1*0", "-0", "0*-5", "-(0)"} {
		got, err := Evaluate(expr)
		if err != nil {
			t.Fatalf("Evaluate(%q) unexpected error: %v", expr, err)
		}
		if got != 0 || math.Signbit(got) {
			t.Errorf("Evaluate(%q) = %v (signbit=%v), want +0", expr, got, math.Signbit(got))
		}
	}
}

func TestEvaluateAtMaxLength(t *testing.T) {
	expr := strings.Repeat("(", 127) + "1" + strings.Repeat(")", 127)
	got, err := Evaluate(expr)
	if err != nil || got != 1 {
		t.Fatalf("Evaluate(deeply nested) = %v, %v; want 1, nil", got, err)
	}
}
