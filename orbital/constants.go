package orbital

import (
	"math"
	"time"
)

// Exact IAU 2012/2015 and CODATA physical constants.
const (
	// AUKm is the exact IAU 2012 definition of the astronomical unit in km.
	AUKm = 149597870.7
	// SpeedOfLightKmS is the exact speed of light in vacuum (km/s).
	SpeedOfLightKmS = 299792.458
	// SecondsPerDay is the length of a Julian day in SI seconds.
	SecondsPerDay = 86400.0
	// SpeedOfLightAUDay is the speed of light in AU per day.
	SpeedOfLightAUDay = SpeedOfLightKmS * SecondsPerDay / AUKm
	// LightYearKm is one IAU Julian light-year (365.25 d * c) in km.
	LightYearKm = 9460730472580.8
	// LightYearAU is one light-year in astronomical units (~63,241.077 AU).
	LightYearAU = LightYearKm / AUKm
	// ParsecAU is one parsec in astronomical units (648000 / pi).
	ParsecAU = 648000.0 / math.Pi
	// ParsecLY is one parsec in light-years (~3.26156 ly).
	ParsecLY = ParsecAU / LightYearAU

	// GaussianK is the Gaussian gravitational constant (AU^(3/2) / day).
	GaussianK = 0.01720209895
	// GMSunAU3Day2 is the solar standard gravitational parameter in AU^3/day^2.
	GMSunAU3Day2 = GaussianK * GaussianK

	// J2000JD is the Julian Date of the J2000.0 epoch (2000-01-01 12:00:00 TT/TDB).
	J2000JD = 2451545.0
	// DaysPerJulianCentury is the number of days in a Julian century.
	DaysPerJulianCentury = 36525.0
	// ObliquityJ2000Deg is the IAU mean obliquity of the ecliptic at J2000.0 (degrees).
	ObliquityJ2000Deg = 23.439291111

	// SolarIrradianceAt1AU is the total solar irradiance at 1 AU (W/m^2).
	SolarIrradianceAt1AU = 1361.0
	// SolarLuminosityW is the nominal IAU 2015 solar luminosity (W).
	SolarLuminosityW = 3.828e26
	// SolarRadiusKm is the nominal IAU 2015 solar equatorial radius (km).
	SolarRadiusKm = 695700.0
	// SolarMassKg is the solar mass (kg).
	SolarMassKg = 1.98847e30
	// GravitationalConstSI is the CODATA 2018 Newtonian gravitational constant (m^3 kg^-1 s^-2).
	GravitationalConstSI = 6.67430e-11
)

// TimeToJD converts a UTC time.Time into a Julian Date.
func TimeToJD(t time.Time) float64 {
	// Unix epoch (1970-01-01T00:00:00Z) is JD 2440587.5.
	return 2440587.5 + float64(t.UTC().UnixNano())/1e9/SecondsPerDay
}

// JDToTime converts a Julian Date into a UTC time.Time.
func JDToTime(jd float64) time.Time {
	unixSec := (jd - 2440587.5) * SecondsPerDay
	sec := math.Floor(unixSec)
	nsec := (unixSec - sec) * 1e9
	return time.Unix(int64(sec), int64(math.Round(nsec))).UTC()
}

// J2000DaysFromTime returns days elapsed since J2000.0 (negative before 2000-01-01 12:00 UTC).
func J2000DaysFromTime(t time.Time) float64 {
	return TimeToJD(t) - J2000JD
}

// IrradianceAtAU returns total solar irradiance in W/m^2 at heliocentric distance distAU.
func IrradianceAtAU(distAU float64) float64 {
	if distAU <= 0 {
		return 0
	}
	return SolarIrradianceAt1AU / (distAU * distAU)
}

// LightTimeDays returns the light travel time in days for a distance in AU.
func LightTimeDays(distAU float64) float64 {
	if distAU <= 0 {
		return 0
	}
	return distAU / SpeedOfLightAUDay
}

// EclipticToEquatorial converts J2000 heliocentric ecliptic Cartesian coordinates
// into ICRS/J2000 equatorial Cartesian coordinates.
func EclipticToEquatorial(pos [3]float64) [3]float64 {
	eps := ObliquityJ2000Deg * math.Pi / 180.0
	c, s := math.Cos(eps), math.Sin(eps)
	return [3]float64{
		pos[0],
		c*pos[1] - s*pos[2],
		s*pos[1] + c*pos[2],
	}
}

// EquatorialToEcliptic converts ICRS/J2000 equatorial Cartesian coordinates
// into J2000 ecliptic Cartesian coordinates.
func EquatorialToEcliptic(pos [3]float64) [3]float64 {
	eps := ObliquityJ2000Deg * math.Pi / 180.0
	c, s := math.Cos(eps), math.Sin(eps)
	return [3]float64{
		pos[0],
		c*pos[1] + s*pos[2],
		-s*pos[1] + c*pos[2],
	}
}

// galacticFromEquatorial is the exact Hipparcos / IAU J2000 transformation
// matrix from ICRS equatorial Cartesian coordinates to galactic coordinates
// (+X toward Galactic Center l=0 b=0, +Y toward l=90 b=0, +Z toward NGP b=+90).
var galacticFromEquatorial = [3][3]float64{
	{-0.0548755604162154, -0.8734370902348850, -0.4838350155487132},
	{+0.4941094278755837, -0.4448296299600112, +0.7469822444972189},
	{-0.8676661490190047, -0.1980763734312015, +0.4559837761750669},
}

// EquatorialToGalactic transforms a J2000/ICRS equatorial vector to galactic coordinates.
func EquatorialToGalactic(eq [3]float64) [3]float64 {
	m := galacticFromEquatorial
	return [3]float64{
		m[0][0]*eq[0] + m[0][1]*eq[1] + m[0][2]*eq[2],
		m[1][0]*eq[0] + m[1][1]*eq[1] + m[1][2]*eq[2],
		m[2][0]*eq[0] + m[2][1]*eq[1] + m[2][2]*eq[2],
	}
}

// GalacticToEquatorial transforms a galactic Cartesian vector to J2000/ICRS equatorial
// coordinates (transpose of the orthonormal Hipparcos matrix).
func GalacticToEquatorial(gal [3]float64) [3]float64 {
	m := galacticFromEquatorial
	return [3]float64{
		m[0][0]*gal[0] + m[1][0]*gal[1] + m[2][0]*gal[2],
		m[0][1]*gal[0] + m[1][1]*gal[1] + m[2][1]*gal[2],
		m[0][2]*gal[0] + m[1][2]*gal[1] + m[2][2]*gal[2],
	}
}

// GalacticToEcliptic converts galactic Cartesian coordinates to J2000 ecliptic coordinates.
func GalacticToEcliptic(gal [3]float64) [3]float64 {
	return EquatorialToEcliptic(GalacticToEquatorial(gal))
}

// EclipticToGalactic converts J2000 ecliptic Cartesian coordinates to galactic coordinates.
func EclipticToGalactic(ecl [3]float64) [3]float64 {
	return EquatorialToGalactic(EclipticToEquatorial(ecl))
}

// VectorLength returns the Euclidean norm of a 3D float64 vector.
func VectorLength(v [3]float64) float64 {
	return math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
}

// VectorSub returns a - b.
func VectorSub(a, b [3]float64) [3]float64 {
	return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
}

// VectorAdd returns a + b.
func VectorAdd(a, b [3]float64) [3]float64 {
	return [3]float64{a[0] + b[0], a[1] + b[1], a[2] + b[2]}
}
