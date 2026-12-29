package celestial

import "math"

// TemperatureToRGB converts a blackbody effective temperature in Kelvin
// (clamped to [1000, 40000] K) into linear-ish sRGB components in [0, 1]
// using Charity / Tanner Helland's Planckian locus approximation.
func TemperatureToRGB(kelvin float64) [3]float64 {
	if kelvin < 1000 {
		kelvin = 1000
	} else if kelvin > 40000 {
		kelvin = 40000
	}
	t := kelvin / 100.0

	var r, g, b float64
	if t <= 66.0 {
		r = 255.0
		g = 99.4708025861*math.Log(t) - 161.1195681661
	} else {
		r = 329.698727446 * math.Pow(t-60.0, -0.1332047592)
		g = 288.1221695283 * math.Pow(t-60.0, -0.0755148492)
	}

	if t >= 66.0 {
		b = 255.0
	} else if t <= 19.0 {
		b = 0.0
	} else {
		b = 138.5177312231*math.Log(t-10.0) - 305.0447927307
	}

	return [3]float64{
		clamp01(r / 255.0),
		clamp01(g / 255.0),
		clamp01(b / 255.0),
	}
}

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

// TypicalEffectiveTempK returns a representative effective temperature (K)
// for a Morgan-Keenan spectral class (main-sequence mid-type).
func TypicalEffectiveTempK(stype SpectralType) float64 {
	switch stype {
	case TypeO:
		return 35000
	case TypeB:
		return 18000
	case TypeA:
		return 8800
	case TypeF:
		return 6700
	case TypeG:
		return 5600
	case TypeK:
		return 4400
	default:
		return 3100
	}
}
