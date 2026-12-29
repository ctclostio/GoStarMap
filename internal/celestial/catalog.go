package celestial

import (
	"math"
	"math/rand"
)

// Galactic parameters for the Milky Way (IAU/GRAVITY Collaboration 2019).
const (
	// SunGalactocentricRadiusLY is R0 ~ 8.178 kpc in light-years.
	SunGalactocentricRadiusLY = 26673.0
	// SunGalacticHeightLY is z0 ~ +20 pc above the galactic midplane in light-years.
	SunGalacticHeightLY = 65.2
	// MilkyWayDiskRadiusLY is the approximate stellar disk radius (~52,850 ly).
	MilkyWayDiskRadiusLY = 52850.0
	// ThinDiskScaleLengthLY is h_R ~ 2.6 kpc (~8,480 ly).
	ThinDiskScaleLengthLY = 8480.0
	// ThinDiskScaleHeightLY is h_z ~ 300 pc (~978 ly).
	ThinDiskScaleHeightLY = 978.0
	// ThickDiskScaleLengthLY is h_R ~ 2.0 kpc (~6,523 ly).
	ThickDiskScaleLengthLY = 6523.0
	// ThickDiskScaleHeightLY is h_z ~ 900 pc (~2,935 ly).
	ThickDiskScaleHeightLY = 2935.0
)

// CatalogStar holds real astrophysical and astrometric properties for a named
// star in the J2000.0 ICRS frame (distances in light-years, angles in deg).
type CatalogStar struct {
	Name          string       `json:"name"`
	SpectralClass string       `json:"spectral_class"`
	SpectralType  SpectralType `json:"spectral_type"`
	RAHours       float64      `json:"ra_hours"`
	DecDeg        float64      `json:"dec_deg"`
	DistanceLY    float64      `json:"distance_ly"`
	AppMagV       float64      `json:"app_mag_v"`
	AbsMagV       float64      `json:"abs_mag_v"`
	TeffK         float64      `json:"teff_k"`
	LuminositySol float64      `json:"luminosity_sol"`
	RadiusSol     float64      `json:"radius_sol"`
	MassSol       float64      `json:"mass_sol"`
	ColorRGB      [3]float64   `json:"color_rgb"` // Planckian blackbody RGB [0,1]
	// Heliocentric J2000 ecliptic position in light-years (derived from RA/Dec/Dist).
	EclipticLY [3]float64 `json:"ecliptic_ly"`
	// Heliocentric J2000 ICRS equatorial position in light-years.
	EquatorialLY [3]float64 `json:"equatorial_ly"`
	// Heliocentric galactic position in light-years (+X toward GC).
	GalacticLY [3]float64 `json:"galactic_ly"`
}

// raDecDistToEquatorial converts ICRS J2000 RA (hours), Dec (deg), and distance
// to Cartesian equatorial coordinates.
func raDecDistToEquatorial(raHours, decDeg, dist float64) [3]float64 {
	ra := raHours * 15.0 * math.Pi / 180.0
	dec := decDeg * math.Pi / 180.0
	cosDec := math.Cos(dec)
	return [3]float64{
		dist * cosDec * math.Cos(ra),
		dist * cosDec * math.Sin(ra),
		dist * math.Sin(dec),
	}
}

// eqToEcliptic rotates J2000 equatorial vectors to ecliptic (obliquity 23.439291111°).
func eqToEcliptic(eq [3]float64) [3]float64 {
	eps := 23.439291111 * math.Pi / 180.0
	c, s := math.Cos(eps), math.Sin(eps)
	return [3]float64{
		eq[0],
		c*eq[1] + s*eq[2],
		-s*eq[1] + c*eq[2],
	}
}

// Hipparcos/IAU J2000 equatorial-to-galactic matrix (identical to orbital package;
// kept local so internal/celestial remains a leaf package with zero extra deps).
var galMat = [3][3]float64{
	{-0.0548755604162154, -0.8734370902348850, -0.4838350155487132},
	{+0.4941094278755837, -0.4448296299600112, +0.7469822444972189},
	{-0.8676661490190047, -0.1980763734312015, +0.4559837761750669},
}

func eqToGalactic(eq [3]float64) [3]float64 {
	return [3]float64{
		galMat[0][0]*eq[0] + galMat[0][1]*eq[1] + galMat[0][2]*eq[2],
		galMat[1][0]*eq[0] + galMat[1][1]*eq[1] + galMat[1][2]*eq[2],
		galMat[2][0]*eq[0] + galMat[2][1]*eq[1] + galMat[2][2]*eq[2],
	}
}

// RealStarCatalog returns 29 real nearby and prominent stars with J2000 ICRS
// astrometry (RA/Dec/parallax distance), effective temperatures, luminosities,
// and derived 3D equatorial, ecliptic, and galactic positions in light-years.
func RealStarCatalog() []CatalogStar {
	raw := []struct {
		name, sclass                   string
		stype                          SpectralType
		raH, decD, distLY, appV, teffK float64
		lumSol, massSol                float64
	}{
		{"Sun", "G2V", TypeG, 0, 0, 0, -26.74, 5778, 1.0, 1.0},
		{"Proxima Centauri", "M5.5Ve", TypeM, 14 + 29.0/60.0 + 42.95/3600.0, -(62 + 40.0/60.0 + 46.16/3600.0), 4.2465, 11.13, 3042, 0.00155, 0.1221},
		{"Alpha Centauri A", "G2V", TypeG, 14 + 39.0/60.0 + 36.49/3600.0, -(60 + 50.0/60.0 + 2.37/3600.0), 4.344, 0.01, 5790, 1.519, 1.079},
		{"Alpha Centauri B", "K1V", TypeK, 14 + 39.0/60.0 + 35.06/3600.0, -(60 + 50.0/60.0 + 15.10/3600.0), 4.344, 1.33, 5260, 0.500, 0.909},
		{"Barnard's Star", "M4V", TypeM, 17 + 57.0/60.0 + 48.50/3600.0, 4 + 41.0/60.0 + 36.1/3600.0, 5.963, 9.51, 3134, 0.0035, 0.144},
		{"Luhman 16", "L8/T1", TypeM, 10 + 49.0/60.0 + 18.92/3600.0, -(53 + 19.0/60.0 + 10.1/3600.0), 6.503, 14.9, 1300, 0.00002, 0.032},
		{"Wolf 359", "M6V", TypeM, 10 + 56.0/60.0 + 28.92/3600.0, 7 + 0.0/60.0 + 53.0/3600.0, 7.856, 13.54, 2749, 0.0014, 0.11},
		{"Lalande 21185", "M2V", TypeM, 11 + 3.0/60.0 + 20.19/3600.0, 35 + 58.0/60.0 + 11.6/3600.0, 8.304, 7.52, 3601, 0.025, 0.39},
		{"Sirius A", "A1V", TypeA, 6 + 45.0/60.0 + 8.92/3600.0, -(16 + 42.0/60.0 + 58.0/3600.0), 8.60, -1.46, 9940, 25.4, 2.063},
		{"Epsilon Eridani", "K2V", TypeK, 3 + 32.0/60.0 + 55.84/3600.0, -(9 + 27.0/60.0 + 29.7/3600.0), 10.475, 3.73, 5084, 0.34, 0.82},
		{"Lacaille 9352", "M0.5V", TypeM, 23 + 5.0/60.0 + 52.04/3600.0, -(35 + 51.0/60.0 + 11.1/3600.0), 10.724, 7.34, 3688, 0.033, 0.486},
		{"Ross 128", "M4V", TypeM, 11 + 47.0/60.0 + 44.40/3600.0, 0 + 48.0/60.0 + 16.4/3600.0, 11.007, 11.13, 3192, 0.0036, 0.168},
		{"61 Cygni A", "K5V", TypeK, 21 + 6.0/60.0 + 53.94/3600.0, 38 + 44.0/60.0 + 57.9/3600.0, 11.404, 5.21, 4526, 0.153, 0.70},
		{"Procyon A", "F5IV-V", TypeF, 7 + 39.0/60.0 + 18.12/3600.0, 5 + 13.0/60.0 + 30.0/3600.0, 11.46, 0.34, 6530, 6.93, 1.499},
		{"Tau Ceti", "G8.5V", TypeG, 1 + 44.0/60.0 + 4.08/3600.0, -(15 + 56.0/60.0 + 14.9/3600.0), 11.912, 3.50, 5344, 0.52, 0.783},
		{"Altair", "A7V", TypeA, 19 + 50.0/60.0 + 47.0/3600.0, 8 + 52.0/60.0 + 6.0/3600.0, 16.73, 0.76, 7550, 10.6, 1.86},
		{"Fomalhaut", "A3V", TypeA, 22 + 57.0/60.0 + 39.05/3600.0, -(29 + 37.0/60.0 + 20.1/3600.0), 25.13, 1.16, 8590, 16.6, 1.92},
		{"Vega", "A0V", TypeA, 18 + 36.0/60.0 + 56.34/3600.0, 38 + 47.0/60.0 + 1.3/3600.0, 25.04, 0.03, 9602, 40.12, 2.135},
		{"Pollux", "K0III", TypeK, 7 + 45.0/60.0 + 18.95/3600.0, 28 + 1.0/60.0 + 34.3/3600.0, 33.78, 1.14, 4666, 32.7, 1.91},
		{"Arcturus", "K1.5III", TypeK, 14 + 15.0/60.0 + 39.67/3600.0, 19 + 10.0/60.0 + 56.7/3600.0, 36.7, -0.05, 4286, 170.0, 1.08},
		{"Capella", "G8III", TypeG, 5 + 16.0/60.0 + 41.36/3600.0, 45 + 59.0/60.0 + 52.8/3600.0, 42.9, 0.08, 4970, 78.7, 2.57},
		{"Aldebaran", "K5III", TypeK, 4 + 35.0/60.0 + 55.24/3600.0, 16 + 30.0/60.0 + 33.5/3600.0, 65.3, 0.86, 3910, 439.0, 1.16},
		{"Regulus", "B8IVn", TypeB, 10 + 8.0/60.0 + 22.31/3600.0, 11 + 58.0/60.0 + 2.0/3600.0, 79.3, 1.35, 12460, 288.0, 3.8},
		{"Spica", "B1III-IV", TypeB, 13 + 25.0/60.0 + 11.58/3600.0, -(11 + 9.0/60.0 + 40.8/3600.0), 250.0, 0.97, 25300, 20512.0, 11.43},
		{"Canopus", "A9II", TypeA, 6 + 23.0/60.0 + 57.11/3600.0, -(52 + 41.0/60.0 + 44.4/3600.0), 310.0, -0.74, 7400, 10700.0, 8.0},
		{"Polaris", "F7Ib", TypeF, 2 + 31.0/60.0 + 49.09/3600.0, 89 + 15.0/60.0 + 50.8/3600.0, 433.0, 1.98, 6015, 1260.0, 5.4},
		{"Betelgeuse", "M1-M2Ia-ab", TypeM, 5 + 55.0/60.0 + 10.31/3600.0, 7 + 24.0/60.0 + 25.4/3600.0, 548.0, 0.50, 3600, 126000.0, 16.5},
		{"Antares", "M1.5Iab", TypeM, 16 + 29.0/60.0 + 24.46/3600.0, -(26 + 25.0/60.0 + 55.2/3600.0), 550.0, 0.96, 3660, 75900.0, 12.0},
		{"Rigel", "B8Ia", TypeB, 5 + 14.0/60.0 + 32.27/3600.0, -(8 + 12.0/60.0 + 5.9/3600.0), 863.0, 0.13, 12100, 120000.0, 21.0},
		{"Deneb", "A2Ia", TypeA, 20 + 41.0/60.0 + 25.92/3600.0, 45 + 16.0/60.0 + 49.2/3600.0, 2615.0, 1.25, 8525, 196000.0, 19.0},
	}

	out := make([]CatalogStar, len(raw))
	for i, s := range raw {
		eq := raDecDistToEquatorial(s.raH, s.decD, s.distLY)
		ecl := eqToEcliptic(eq)
		gal := eqToGalactic(eq)
		absV := AbsoluteMagnitudeFromLuminosity(s.lumSol)
		if s.distLY > 0 {
			absV = s.appV - 5.0*math.Log10(ParsecsFromLY(s.distLY)/10.0)
		}
		out[i] = CatalogStar{
			Name:          s.name,
			SpectralClass: s.sclass,
			SpectralType:  s.stype,
			RAHours:       s.raH,
			DecDeg:        s.decD,
			DistanceLY:    s.distLY,
			AppMagV:       s.appV,
			AbsMagV:       absV,
			TeffK:         s.teffK,
			LuminositySol: s.lumSol,
			RadiusSol:     StellarRadiusSolar(s.lumSol, s.teffK),
			MassSol:       s.massSol,
			ColorRGB:      TemperatureToRGB(s.teffK),
			EquatorialLY:  eq,
			EclipticLY:    ecl,
			GalacticLY:    gal,
		}
	}
	return out
}

// GalacticStar represents a star sampled from the physically-modeled Milky Way.
// Coordinates are heliocentric galactic in light-years (+X toward Galactic Center).
type GalacticStar struct {
	GalacticLY   [3]float64
	SpectralType SpectralType
	TeffK        float64
	AbsMagV      float64
	AppMagV      float64
	ColorRGB     [3]float64
	Component    string // "bulge", "thin_disk", "thick_disk"
}

// sampleExponential draws from an exponential distribution p(x) ~ exp(-x/scale).
func sampleExponential(rng *rand.Rand, scale float64) float64 {
	u := 1.0 - rng.Float64()
	if u < 1e-12 {
		u = 1e-12
	}
	return -scale * math.Log(u)
}

// GenerateMilkyWay samples count stars from a physically-motivated galactocentric
// Milky Way model:
//   - Triaxial barred central bulge (~18%) tilted ~27° from the Sun-GC line
//   - Exponential thin disk with 4 logarithmic spiral arms (~68%, pitch ~12°)
//   - Exponential thick disk (~14%)
//
// Returned positions are shifted to heliocentric galactic coordinates (Sol at
// origin, Sgr A* at (+26,673, 0, -65.2) ly).
func GenerateMilkyWay(count int, seed int64) []GalacticStar {
	rng := rand.New(rand.NewSource(seed))
	out := make([]GalacticStar, count)

	// Bar angle ~27° relative to the Sun-GC axis.
	const barAngle = 27.0 * math.Pi / 180.0
	cosB, sinB := math.Cos(barAngle), math.Sin(barAngle)
	// 4 logarithmic spiral arms (Scutum-Centaurus, Perseus, Sagittarius, Norma).
	const armCount = 4
	pitchK := 1.0 / math.Tan(12.0*math.Pi/180.0) // ~4.70 for 12° pitch angle

	for i := 0; i < count; i++ {
		var gx, gy, gz float64 // galactocentric (ly), +X from GC toward anti-Sol
		var comp string
		p := rng.Float64()

		switch {
		case p < 0.18:
			comp = "bulge"
			// Triaxial Gaussian bar (axis ratio roughly 1 : 0.45 : 0.35).
			bx := rng.NormFloat64() * 5200.0
			by := rng.NormFloat64() * 2340.0
			bz := rng.NormFloat64() * 1820.0
			gx = bx*cosB - by*sinB
			gy = bx*sinB + by*cosB
			gz = bz
		case p < 0.86:
			comp = "thin_disk"
			// Approximate exponential disk radial density r * exp(-r/h_R) via sum of 2 exponentials (Gamma(2, h_R)).
			r := sampleExponential(rng, ThinDiskScaleLengthLY) + sampleExponential(rng, ThinDiskScaleLengthLY)
			if r > MilkyWayDiskRadiusLY {
				r = MilkyWayDiskRadiusLY * math.Sqrt(rng.Float64())
			}
			arm := rng.Intn(armCount)
			armBase := float64(arm) * (2.0 * math.Pi / armCount)
			// Logarithmic spiral angle plus realistic arm dispersion.
			rRef := 4000.0
			theta := armBase + pitchK*math.Log(math.Max(r, rRef)/rRef)
			if rng.Float64() < 0.72 {
				theta += rng.NormFloat64() * 0.28
			} else {
				theta = rng.Float64() * 2.0 * math.Pi // inter-arm field star
			}
			gx = r * math.Cos(theta)
			gy = r * math.Sin(theta)
			// Vertical sech^2-like exponential profile.
			sign := 1.0
			if rng.Float64() < 0.5 {
				sign = -1.0
			}
			gz = sign * sampleExponential(rng, ThinDiskScaleHeightLY)
		default:
			comp = "thick_disk"
			r := sampleExponential(rng, ThickDiskScaleLengthLY) + sampleExponential(rng, ThickDiskScaleLengthLY)
			if r > MilkyWayDiskRadiusLY {
				r = MilkyWayDiskRadiusLY * math.Sqrt(rng.Float64())
			}
			theta := rng.Float64() * 2.0 * math.Pi
			gx = r * math.Cos(theta)
			gy = r * math.Sin(theta)
			sign := 1.0
			if rng.Float64() < 0.5 {
				sign = -1.0
			}
			gz = sign * sampleExponential(rng, ThickDiskScaleHeightLY)
		}

		// Shift from galactocentric to heliocentric galactic coordinates (+X toward Sgr A*).
		hx := SunGalactocentricRadiusLY - gx
		hy := gy
		hz := gz - SunGalacticHeightLY
		distPC := ParsecsFromLY(math.Sqrt(hx*hx + hy*hy + hz*hz))

		st := typeForDraw(rng.Float32())
		teff := TypicalEffectiveTempK(st) * (0.9 + 0.2*rng.Float64())
		// Approximate main-sequence absolute V magnitude band per spectral class.
		var absMag float64
		switch st {
		case TypeO:
			absMag = -5.0 + rng.Float64()*2.0
		case TypeB:
			absMag = -3.0 + rng.Float64()*2.5
		case TypeA:
			absMag = 0.5 + rng.Float64()*2.0
		case TypeF:
			absMag = 2.5 + rng.Float64()*1.8
		case TypeG:
			absMag = 4.3 + rng.Float64()*1.4
		case TypeK:
			absMag = 5.8 + rng.Float64()*2.4
		default:
			absMag = 8.5 + rng.Float64()*5.5
		}
		// Bulge & thick disk contain slightly older, warmer-tinted giants.
		if comp == "bulge" && rng.Float64() < 0.25 {
			teff = 3800 + rng.Float64()*1400
			absMag = -1.5 + rng.Float64()*3.0
		}

		out[i] = GalacticStar{
			GalacticLY:   [3]float64{hx, hy, hz},
			SpectralType: st,
			TeffK:        teff,
			AbsMagV:      absMag,
			AppMagV:      ApparentMagnitude(absMag, distPC),
			ColorRGB:     TemperatureToRGB(teff),
			Component:    comp,
		}
	}
	return out
}
