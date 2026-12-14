package kit

import (
	"math/big"
	"slices"
	"testing"
)

func TestModAndDivMod(t *testing.T) {
	for _, tt := range []struct {
		a, b, q, r int
	}{
		{7, 3, 2, 1},
		{-7, 3, -3, 2},
		{7, -3, -3, -2},
		{-7, -3, 2, -1},
		{-6, 3, -2, 0},
		{0, -3, 0, 0},
	} {
		if got := Mod(tt.a, tt.b); got != tt.r {
			t.Errorf("Mod(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.r)
		}
		if q, r := DivMod(tt.a, tt.b); q != tt.q || r != tt.r {
			t.Errorf("DivMod(%d, %d) = (%d, %d), want (%d, %d)", tt.a, tt.b, q, r, tt.q, tt.r)
		}
	}
	minInt := -int(^uint(0)>>1) - 1
	if got := Mod(minInt, -1); got != 0 {
		t.Errorf("Mod(minInt, -1) = %d, want 0", got)
	}
	if q, r := DivMod(minInt, 1); q != minInt || r != 0 {
		t.Errorf("DivMod(minInt, 1) = (%d, %d)", q, r)
	}
	if q, r := DivMod(1, minInt); q != -1 || r != minInt+1 {
		t.Errorf("DivMod(1, minInt) = (%d, %d)", q, r)
	}
}

func TestModAndDivModPanics(t *testing.T) {
	minInt := -int(^uint(0)>>1) - 1
	for _, tt := range []struct {
		name string
		call func()
	}{
		{"Mod zero divisor", func() { Mod(1, 0) }},
		{"DivMod zero divisor", func() { DivMod(1, 0) }},
		{"DivMod overflow", func() { DivMod(minInt, -1) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			tt.call()
		})
	}
}

func TestIntegerMath(t *testing.T) {
	if got := ISqrt(50); got != 7 {
		t.Errorf("ISqrt(50) = %d, want 7", got)
	}
	maxInt := int(^uint(0) >> 1)
	if got := ISqrt(maxInt); got != int(new(big.Int).Sqrt(big.NewInt(int64(maxInt))).Int64()) {
		t.Errorf("ISqrt(maxInt) = %d", got)
	}
	if got := ModPow(-2, 5, 13); got != 7 {
		t.Errorf("ModPow(-2, 5, 13) = %d, want 7", got)
	}
	if got := ModPow(99, 0, 7); got != 1 {
		t.Errorf("ModPow(99, 0, 7) = %d, want 1", got)
	}
	if got := ModInverse(3, 7); got != 5 {
		t.Errorf("ModInverse(3, 7) = %d, want 5", got)
	}
	if !IsPrime(97) || IsPrime(1) || IsPrime(100) {
		t.Error("IsPrime returned incorrect results")
	}
	if got, want := Primes(20), []int{2, 3, 5, 7, 11, 13, 17, 19}; !slices.Equal(got, want) {
		t.Errorf("Primes(20) = %v, want %v", got, want)
	}
	if got := Primes(1); len(got) != 0 {
		t.Errorf("Primes(1) = %v, want empty", got)
	}
	if got := Factorial(5); got != 120 {
		t.Errorf("Factorial(5) = %d, want 120", got)
	}
	if got := Choose(5, 2); got != 10 {
		t.Errorf("Choose(5, 2) = %d, want 10", got)
	}
	if got := Choose(100, 1); got != 100 {
		t.Errorf("Choose(100, 1) = %d, want 100", got)
	}
	if got := Choose(100, 0); got != 1 {
		t.Errorf("Choose(100, 0) = %d, want 1", got)
	}
}

func TestIntegerMathPanics(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	for _, tt := range []struct {
		name string
		call func()
	}{
		{"negative isqrt", func() { ISqrt(-1) }},
		{"negative exponent", func() { ModPow(2, -1, 5) }},
		{"zero modulus", func() { ModPow(2, 1, 0) }},
		{"bad inverse modulus", func() { ModInverse(1, 1) }},
		{"non-invertible", func() { ModInverse(2, 4) }},
		{"prime limit", func() { Primes(maxPrimeLimit + 1) }},
		{"negative factorial", func() { Factorial(-1) }},
		{"factorial overflow", func() { Factorial(maxInt) }},
		{"bad choose", func() { Choose(2, 3) }},
		{"choose overflow", func() { Choose(maxInt, 2) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			tt.call()
		})
	}
}
