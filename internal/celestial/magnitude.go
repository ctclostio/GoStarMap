package celestial

import "math"

// SunAbsMagV is the Sun's absolute visual magnitude in the Johnson V band.
const SunAbsMagV = 4.83

// SunTeffK is the Sun's effective photospheric temperature (K).
const SunTeffK = 5778.0

// ApparentMagnitude computes apparent magnitude m from absolute magnitude M
// and distance in parsecs: m = M + 5 * log10(d_pc / 10).
func ApparentMagnitude(absMag, distPC float64) float64 {
	if distPC <= 0 {
		return absMag
	}
	return absMag + 5.0*math.Log10(distPC/10.0)
}

// AbsoluteMagnitudeFromLuminosity returns bolometric/visual absolute magnitude
// given luminosity in solar units (L / L_sun).
func AbsoluteMagnitudeFromLuminosity(lumSolar float64) float64 {
	if lumSolar <= 0 {
		return 99.0
	}
	return SunAbsMagV - 2.5*math.Log10(lumSolar)
}

// FluxRatioFromMagnitude returns relative photon flux ratio F / F_ref = 10^(-0.4 * (m - m_ref)).
func FluxRatioFromMagnitude(mag, refMag float64) float64 {
	return math.Pow(10.0, -0.4*(mag-refMag))
}

// StellarRadiusSolar computes stellar radius in solar radii via Stefan-Boltzmann:
// R / R_sun = sqrt(L / L_sun) * (T_sun / T_eff)^2.
func StellarRadiusSolar(lumSolar, teffK float64) float64 {
	if lumSolar <= 0 || teffK <= 0 {
		return 0
	}
	ratio := SunTeffK / teffK
	return math.Sqrt(lumSolar) * ratio * ratio
}

// ParsecsFromLY converts light-years to parsecs.
func ParsecsFromLY(ly float64) float64 {
	return ly / 3.261563777167433
}

// LYFromParsecs converts parsecs to light-years.
func LYFromParsecs(pc float64) float64 {
	return pc * 3.261563777167433
}
