package orbital

import "math"

// SecularElements stores J2000.0 Keplerian elements and linear rates per
// Julian century from E.M. Standish / JPL "Keplerian Elements for Approximate
// Positions of the Major Planets" (Table 1, valid 1800–2050 AD).
type SecularElements struct {
	A0, ADot       float64 // semi-major axis (AU, AU/Cy)
	E0, EDot       float64 // eccentricity (dimensionless, 1/Cy)
	I0, IDot       float64 // inclination (deg, deg/Cy)
	L0, LDot       float64 // mean longitude (deg, deg/Cy)
	LongPeri0      float64 // longitude of perihelion varpi (deg)
	LongPeriDot    float64 // rate of varpi (deg/Cy)
	LongNode0      float64 // longitude of ascending node Omega (deg)
	LongNodeDot    float64 // rate of Omega (deg/Cy)
	MassRatioToSun float64 // M_body / M_sun (used for mu = G*(M_sun+M_body) and N-body)
}

// StandishTable1 holds JPL Table 1 secular elements for the 8 major planets
// (Earth row represents the Earth-Moon barycenter) plus approximate mean
// elements for Pluto. Mass ratios come from IAU/JPL DE440.
var StandishTable1 = map[string]SecularElements{
	"Mercury": {
		A0: 0.38709927, ADot: 0.00000037,
		E0: 0.20563593, EDot: 0.00001906,
		I0: 7.00497902, IDot: -0.00594749,
		L0: 252.25032350, LDot: 149472.67411175,
		LongPeri0: 77.45779628, LongPeriDot: 0.16047689,
		LongNode0: 48.33076593, LongNodeDot: -0.12534081,
		MassRatioToSun: 1.0 / 6023600.0,
	},
	"Venus": {
		A0: 0.72333566, ADot: 0.00000390,
		E0: 0.00677672, EDot: -0.00004107,
		I0: 3.39467605, IDot: -0.00078890,
		L0: 181.97909950, LDot: 58517.81538729,
		LongPeri0: 131.60246718, LongPeriDot: 0.00268329,
		LongNode0: 76.67984255, LongNodeDot: -0.27769418,
		MassRatioToSun: 1.0 / 408523.71,
	},
	"Earth": {
		A0: 1.00000261, ADot: 0.00000562,
		E0: 0.01671123, EDot: -0.00004392,
		I0: -0.00001531, IDot: -0.01294668,
		L0: 100.46457166, LDot: 35999.37244981,
		LongPeri0: 102.93768193, LongPeriDot: 0.32327364,
		LongNode0: 0.0, LongNodeDot: 0.0,
		MassRatioToSun: 1.0 / 332946.0487, // Earth alone (EM bary is 1/328900.56)
	},
	"Mars": {
		A0: 1.52371034, ADot: 0.00001847,
		E0: 0.09339410, EDot: 0.00007882,
		I0: 1.84969142, IDot: -0.00813131,
		L0: -4.55343205, LDot: 19140.30268499,
		LongPeri0: -23.94362959, LongPeriDot: 0.44441088,
		LongNode0: 49.55953891, LongNodeDot: -0.29257343,
		MassRatioToSun: 1.0 / 3098708.0,
	},
	"Jupiter": {
		A0: 5.20288700, ADot: -0.00011607,
		E0: 0.04838624, EDot: -0.00013253,
		I0: 1.30439695, IDot: -0.00183714,
		L0: 34.39644051, LDot: 3034.74612775,
		LongPeri0: 14.72847983, LongPeriDot: 0.21252668,
		LongNode0: 100.47390909, LongNodeDot: 0.20469106,
		MassRatioToSun: 1.0 / 1047.348644,
	},
	"Saturn": {
		A0: 9.53667594, ADot: -0.00125060,
		E0: 0.05386179, EDot: -0.00050991,
		I0: 2.48599187, IDot: 0.00193609,
		L0: 49.95424423, LDot: 1222.49362201,
		LongPeri0: 92.59887831, LongPeriDot: -0.41897216,
		LongNode0: 113.66242448, LongNodeDot: -0.28867794,
		MassRatioToSun: 1.0 / 3497.898,
	},
	"Uranus": {
		A0: 19.18916464, ADot: -0.00196176,
		E0: 0.04725744, EDot: -0.00004397,
		I0: 0.77263783, IDot: -0.00242939,
		L0: 313.23810451, LDot: 428.48202785,
		LongPeri0: 170.95427630, LongPeriDot: 0.40805281,
		LongNode0: 74.01692503, LongNodeDot: 0.04240589,
		MassRatioToSun: 1.0 / 22902.98,
	},
	"Neptune": {
		A0: 30.06992276, ADot: 0.00026291,
		E0: 0.00859048, EDot: 0.00005105,
		I0: 1.77004347, IDot: 0.00035372,
		L0: -55.12002969, LDot: 218.45945325,
		LongPeri0: 44.96476227, LongPeriDot: -0.32241464,
		LongNode0: 131.78422574, LongNodeDot: -0.00508664,
		MassRatioToSun: 1.0 / 19412.24,
	},
	"Pluto": {
		// JPL Horizons J2000.0 osculating-mean approximation for Pluto-Charon system.
		A0: 39.48211675, ADot: -0.00031596,
		E0: 0.24882730, EDot: 0.00005170,
		I0: 17.14001206, IDot: 0.00004818,
		L0: 238.92903833, LDot: 145.20780515,
		LongPeri0: 224.06891629, LongPeriDot: -0.04062942,
		LongNode0: 110.30393684, LongNodeDot: -0.01183482,
		MassRatioToSun: 1.0 / 1.352e8,
	},
}

// normalizeDeg wraps an angle in degrees to [-180, +180).
func normalizeDeg(deg float64) float64 {
	d := math.Mod(deg+180.0, 360.0)
	if d < 0 {
		d += 360.0
	}
	return d - 180.0
}

// ElementsAt returns the osculating Keplerian elements and mu for a named body
// evaluated at daysSinceJ2000 using JPL Standish Table 1 secular rates.
func (s SecularElements) ElementsAt(daysSinceJ2000 float64) (a, e, incRad, nodeRad, argPeriRad, meanAnomRad, mu float64) {
	t := daysSinceJ2000 / DaysPerJulianCentury
	const degToRad = math.Pi / 180.0

	a = s.A0 + s.ADot*t
	e = s.E0 + s.EDot*t
	incDeg := s.I0 + s.IDot*t
	lDeg := s.L0 + s.LDot*t
	longPeriDeg := s.LongPeri0 + s.LongPeriDot*t
	longNodeDeg := s.LongNode0 + s.LongNodeDot*t

	argPeriDeg := longPeriDeg - longNodeDeg
	meanAnomDeg := normalizeDeg(lDeg - longPeriDeg)

	return a, e, incDeg * degToRad, longNodeDeg * degToRad, argPeriDeg * degToRad, meanAnomDeg * degToRad, GMSunAU3Day2 * (1.0 + s.MassRatioToSun)
}

// CalculatePlanetStateJPL computes heliocentric ecliptic position (AU) and
// exact analytical two-body velocity (AU/day) at daysSinceJ2000 using JPL
// Standish Table 1 secular elements.
func CalculatePlanetStateJPL(name string, daysSinceJ2000 float64) (OrbitalState, bool) {
	sec, ok := StandishTable1[name]
	if !ok {
		return OrbitalState{}, false
	}
	a, e, inc, node, argPeri, m, mu := sec.ElementsAt(daysSinceJ2000)

	eccAnom := SolveKeplerEquation(m, e)
	nu := CalculateTrueAnomaly(eccAnom, e)

	p := a * (1.0 - e*e) // semi-latus rectum (AU)
	r := p / (1.0 + e*math.Cos(nu))

	// Position and velocity in the perifocal frame (z' = 0, vz' = 0).
	cosNu, sinNu := math.Cos(nu), math.Sin(nu)
	xp, yp := r*cosNu, r*sinNu

	vFactor := math.Sqrt(mu / p)
	vxp := -vFactor * sinNu
	vyp := vFactor * (e + cosNu)

	// Rotate from perifocal frame to J2000 ecliptic via Rz(Omega)*Rx(i)*Rz(omega).
	cosW, sinW := math.Cos(argPeri), math.Sin(argPeri)
	cosI, sinI := math.Cos(inc), math.Sin(inc)
	cosO, sinO := math.Cos(node), math.Sin(node)

	px := cosO*cosW - sinO*sinW*cosI
	py := sinO*cosW + cosO*sinW*cosI
	pz := sinW * sinI

	qx := -cosO*sinW - sinO*cosW*cosI
	qy := -sinO*sinW + cosO*cosW*cosI
	qz := cosW * sinI

	pos := [3]float64{
		px*xp + qx*yp,
		py*xp + qy*yp,
		pz*xp + qz*yp,
	}
	vel := [3]float64{
		px*vxp + qx*vyp,
		py*vxp + qy*vyp,
		pz*vxp + qz*vyp,
	}
	return OrbitalState{
		Position: pos,
		Velocity: vel,
		Time:     daysSinceJ2000,
	}, true
}

// LightTimeCorrectedState solves the retarded-time equation
// t_r = observerTimeDays - |r(t_r) - observerPosAU| / c
// using fixed-point iteration (converges to sub-millimeter precision in 3–4 steps).
func LightTimeCorrectedState(sample func(tDays float64) OrbitalState, observerPosAU [3]float64, observerTimeDays float64) (OrbitalState, float64) {
	tRet := observerTimeDays
	var st OrbitalState
	var delayDays float64
	for i := 0; i < 6; i++ {
		st = sample(tRet)
		dist := VectorLength(VectorSub(st.Position, observerPosAU))
		delayDays = LightTimeDays(dist)
		nextT := observerTimeDays - delayDays
		if math.Abs(nextT-tRet) < 1e-11 { // < 1 microsecond
			tRet = nextT
			st = sample(tRet)
			break
		}
		tRet = nextT
	}
	return st, delayDays
}
