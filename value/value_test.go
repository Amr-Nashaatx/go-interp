package value_test

import (
	"math"
	"testing"

	"github.com/Amr-Nashaatx/go-interp/value"
)

// Every value reports its type, and a type's text is its lowercase name.
func TestType(t *testing.T) {
	tests := []struct {
		name string
		v    value.Value
		want value.Type
	}{
		{"number", value.WrapNum(0), value.NumberType},
		{"boolean", value.False, value.BooleanType},
		{"null", value.Null, value.NullType},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.v.Type()
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if string(got) != tt.name {
				t.Errorf("type text %q, want %q", got, tt.name)
			}
		})
	}
}

// Each value renders the way it would be written in source.
func TestString(t *testing.T) {
	tests := []struct {
		name string
		v    value.Value
		want string
	}{
		{"integer", value.WrapNum(3), "3"},
		{"fraction", value.WrapNum(0.1), "0.1"},
		{"large", value.WrapNum(16777217), "16777217"},
		{"true", value.True, "true"},
		{"false", value.WrapBool(false), "false"},
		{"null", value.Null, "null"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// AsNumber unwraps a number and refuses every other type.
func TestAsNumber(t *testing.T) {
	tests := []struct {
		name   string
		v      value.Value
		want   float64
		wantOK bool
	}{
		{"number", value.WrapNum(2.5), 2.5, true},
		{"boolean", value.True, 0, false},
		{"null", value.Null, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := value.UnwrapNum(tt.v)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("got (%v, %v), want (%v, %v)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

// Only false and null are falsy.
func TestTruthy(t *testing.T) {
	tests := []struct {
		name string
		v    value.Value
		want bool
	}{
		{"zero", value.WrapNum(0), true},
		{"true", value.True, true},
		{"false", value.False, false},
		{"bool-false", value.WrapBool(false), false},
		{"null", value.Null, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := value.Truthy(tt.v); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// Two values are equal when their types match and their payloads match.
// Each pair is checked in both orders.
func TestEqual(t *testing.T) {
	tests := []struct {
		name string
		a, b value.Value
		want bool
	}{
		{"same-number", value.WrapNum(1), value.WrapNum(1), true},
		{"different-numbers", value.WrapNum(1), value.WrapNum(2), false},
		{"number-and-boolean", value.WrapNum(1), value.True, false},
		{"null-and-null", value.Null, value.Null, true},
		{"null-and-false", value.Null, value.False, false},
		{"bool-and-true", value.WrapBool(true), value.True, true},
		{"nan", value.WrapNum(math.NaN()), value.WrapNum(math.NaN()), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := value.Equal(tt.a, tt.b); got != tt.want {
				t.Errorf("Equal(a, b) = %v, want %v", got, tt.want)
			}
			if got := value.Equal(tt.b, tt.a); got != tt.want {
				t.Errorf("Equal(b, a) = %v, want %v", got, tt.want)
			}
		})
	}
}

var sink value.Value

// A running total: unwrap two numbers, add them, wrap the result.
func BenchmarkAdd(b *testing.B) {
	sum, one := value.WrapNum(0), value.WrapNum(1)
	for b.Loop() {
		x, _ := value.UnwrapNum(sum)
		y, _ := value.UnwrapNum(one)
		sum = value.WrapNum(x + y)
	}
	sink = sum
}
