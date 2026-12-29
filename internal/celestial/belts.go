package celestial

import (
	"math"
	"math/rand"
)

// MinorBody represents one procedural Main Belt or Kuiper Belt object with
// Keplerian orbital elements (AU, radians, days).
type MinorBody struct {
	Belt              string  // "main_belt" or "kuiper_belt"
	SemiMajorAxisAU   float64
	Eccentricity      float64
	InclinationRad    float64
	LongAscNodeRad    float64
	ArgPeriapsisRad   float64
	MeanAnomalyRad    float64
	OrbitalPeriodDays float64
	RadiusKm          float64
	Albedo            float64
}

// isInKirkwoodGap excludes the prominent Jovian mean-motion resonances in the
// main asteroid belt (3:1 at 2.50 AU, 5:2 at 2.82 AU, 7:3 at 2.95 AU, 2:1 at 3.27 AU).
func isInKirkwoodGap(a float64) bool {
	gaps := [][2]float64{
		{2.48, 2.52}, // 3:1
		{2.80, 2.84}, // 5:2
		{2.93, 2.97}, // 7:3
		{3.25, 3.30}, // 2:1
	}
	for _, g := range gaps {
		if a >= g[0] && a <= g[1] {
			return true
		}
	}
	return false
}

// GenerateMinorBelts returns deterministic procedural Main Asteroid Belt
// (2.06–3.35 AU with Kirkwood gaps) and Kuiper Belt (30–50 AU) bodies.
// Periods obey Kepler's third law T_years = a^(3/2).
func GenerateMinorBelts(mainCount, kuiperCount int, seed int64) []MinorBody {
	rng := rand.New(rand.NewSource(seed))
	out := make([]MinorBody, 0, mainCount+kuiperCount)
	const degToRad = math.Pi / 180.0

	// Main Belt (Mars to Jupiter)
	for i := 0; i < mainCount; {
		a := 2.06 + rng.Float64()*(3.35-2.06)
		if isInKirkwoodGap(a) {
			continue
		}
		e := math.Min(0.32, math.Abs(rng.NormFloat64()*0.08))
		inc := math.Min(28.0, math.Abs(rng.NormFloat64()*7.5)) * degToRad
		periodDays := math.Pow(a, 1.5) * 365.256
		// Power-law-like size distribution weighted toward small bodies.
		radiusKm := 0.5 + math.Pow(rng.Float64(), 4.0)*260.0
		out = append(out, MinorBody{
			Belt:              "main_belt",
			SemiMajorAxisAU:   a,
			Eccentricity:      e,
			InclinationRad:    inc,
			LongAscNodeRad:    rng.Float64() * 2.0 * math.Pi,
			ArgPeriapsisRad:   rng.Float64() * 2.0 * math.Pi,
			MeanAnomalyRad:    rng.Float64() * 2.0 * math.Pi,
			OrbitalPeriodDays: periodDays,
			RadiusKm:          radiusKm,
			Albedo:            0.05 + rng.Float64()*0.18,
		})
		i++
	}

	// Kuiper Belt (classical + scattered disk, 30–50 AU)
	for i := 0; i < kuiperCount; i++ {
		a := 30.0 + rng.Float64()*20.0
		e := math.Min(0.28, math.Abs(rng.NormFloat64()*0.07))
		inc := math.Min(35.0, math.Abs(rng.NormFloat64()*10.0)) * degToRad
		periodDays := math.Pow(a, 1.5) * 365.256
		radiusKm := 5.0 + math.Pow(rng.Float64(), 4.0)*600.0
		out = append(out, MinorBody{
			Belt:              "kuiper_belt",
			SemiMajorAxisAU:   a,
			Eccentricity:      e,
			InclinationRad:    inc,
			LongAscNodeRad:    rng.Float64() * 2.0 * math.Pi,
			ArgPeriapsisRad:   rng.Float64() * 2.0 * math.Pi,
			MeanAnomalyRad:    rng.Float64() * 2.0 * math.Pi,
			OrbitalPeriodDays: periodDays,
			RadiusKm:          radiusKm,
			Albedo:            0.08 + rng.Float64()*0.35,
		})
	}

	return out
}
