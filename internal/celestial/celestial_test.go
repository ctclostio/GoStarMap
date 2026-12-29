package celestial

import (
	"math"
	"math/rand"
	"testing"
)

func TestFormatNumber(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0, "0"},
		{1, "1"},
		{999, "999"},
		{1000, "1,000"},
		{1234567, "1,234,567"},
		{1234.5, "1,234.5"},
		{1234.50, "1,234.5"},
		{1234.56, "1,234.56"},
		{-1, "-1"},
		{-1234, "-1,234"},
		{-1234.5, "-1,234.5"},
		{-0.004, "0"}, // rounds to zero: no sign
		{-0.01, "-0.01"},
		{12742, "12,742"},   // Earth diameter km
		{139820, "139,820"}, // Jupiter diameter km
	}
	for _, c := range cases {
		got := FormatNumber(c.in)
		if got != c.want {
			t.Errorf("FormatNumber(%v) = %q; want %q", c.in, got, c.want)
		}
	}
}

func TestRandomTypeDistribution(t *testing.T) {
	// Cumulative thresholds in RandomType target observed Milky Way ratios.
	// With 1M samples each bin should land within five standard deviations of
	// its share. That is tight enough that even type O must turn up, at a low
	// expected count.
	rng := rand.New(rand.NewSource(1))
	const samples = 1_000_000

	counts := map[SpectralType]int{}
	for i := 0; i < samples; i++ {
		counts[typeForDraw(rng.Float32())]++
	}

	expected := map[SpectralType]float64{
		TypeO: 0.00003,
		TypeB: 0.00130,
		TypeA: 0.00600,
		TypeF: 0.03000,
		TypeG: 0.07600,
		TypeK: 0.12100,
		TypeM: 0.76567,
	}

	for st, frac := range expected {
		want := frac * samples
		tol := 5 * math.Sqrt(want*(1-frac))
		if got := float64(counts[st]); math.Abs(got-want) > tol {
			t.Errorf("type %v: got %.0f draws, want %.0f ±%.0f", st, got, want, tol)
		}
	}

	// All draws must land in some declared bin — no leakage.
	for st, c := range counts {
		if _, ok := expected[st]; !ok {
			t.Errorf("%d draws returned undeclared type %v", c, st)
		}
	}
}
