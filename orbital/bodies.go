package orbital

import "math"

// RingSpec describes a planetary ring system in physical kilometers.
type RingSpec struct {
	InnerRadiusKm float64    `json:"inner_radius_km"`
	OuterRadiusKm float64    `json:"outer_radius_km"`
	OpticalDepth  float64    `json:"optical_depth"`  // typical peak normal optical depth
	ColorRGB      [3]float64 `json:"color_rgb"`      // linear base tint
	HasCassiniGap bool       `json:"has_cassini_gap"`
	CassiniInKm   float64    `json:"cassini_in_km"`
	CassiniOutKm  float64    `json:"cassini_out_km"`
	Texture       string     `json:"texture"` // optional texture filename under assets/textures
}

// AtmosphereSpec describes scattering parameters for planetary atmospheres.
type AtmosphereSpec struct {
	HasAtmosphere      bool       `json:"has_atmosphere"`
	ScaleHeightKm      float64    `json:"scale_height_km"`
	TopRadiusFactor    float64    `json:"top_radius_factor"`    // multiplier of equatorial radius for rendering shell
	SurfacePressureBar float64    `json:"surface_pressure_bar"`
	RayleighRGB        [3]float64 `json:"rayleigh_rgb"` // linear scattering tint
	MieStrength        float64    `json:"mie_strength"`
}

// BodySpec holds comprehensive physical, rotational, and visual parameters
// from NASA Planetary Fact Sheets and IAU 2015 conventions.
type BodySpec struct {
	Name               string         `json:"name"`
	Parent             string         `json:"parent"` // empty for Sun, "Sun" for planets/Pluto, planet name for moons
	Kind               string         `json:"kind"`   // "star", "planet", "dwarf_planet", "moon"
	EquatorialRadiusKm float64        `json:"equatorial_radius_km"`
	Flattening         float64        `json:"flattening"` // (R_eq - R_pol) / R_eq
	MassKg             float64        `json:"mass_kg"`
	BondAlbedo         float64        `json:"bond_albedo"`
	GeometricAlbedo    float64        `json:"geometric_albedo"`
	AbsMagnitudeH      float64        `json:"abs_magnitude_h"`      // standard H magnitude (1 AU from Sun & observer, phase 0)
	RotationPeriodDays float64        `json:"rotation_period_days"` // positive sidereal period (retrograde expressed via ObliquityDeg > 90)
	PrimeMeridianJ2000 float64        `json:"prime_meridian_j2000"` // W0 deg at J2000.0
	ObliquityDeg       float64        `json:"obliquity_deg"`        // axial tilt to orbital plane (deg)
	SurfaceTempK       float64        `json:"surface_temp_k"`
	BaseColorRGB       [3]float64     `json:"base_color_rgb"` // fallback linear albedo
	TextureDay         string         `json:"texture_day"`
	TextureNight       string         `json:"texture_night"`
	TextureClouds      string         `json:"texture_clouds"`
	TextureNormal      string         `json:"texture_normal"`
	TextureSpecular    string         `json:"texture_specular"`
	Atmosphere         AtmosphereSpec `json:"atmosphere"`
	Rings              *RingSpec      `json:"rings,omitempty"`
	Description        string         `json:"description"`
}

// SolarSystemBodies returns physical & visual specs for the Sun, 8 planets, and Pluto.
func SolarSystemBodies() []BodySpec {
	return []BodySpec{
		{
			Name: "Sun", Kind: "star",
			EquatorialRadiusKm: 695700, Flattening: 9e-6, MassKg: SolarMassKg,
			RotationPeriodDays: 25.38, PrimeMeridianJ2000: 84.176, ObliquityDeg: 7.25,
			SurfaceTempK: 5778, BaseColorRGB: [3]float64{1.0, 0.96, 0.88},
			TextureDay:  "2k_sun.jpg",
			Description: "G2V main-sequence star containing 99.86% of the Solar System's mass",
		},
		{
			Name: "Mercury", Parent: "Sun", Kind: "planet",
			EquatorialRadiusKm: 2439.7, Flattening: 0.0, MassKg: 3.3011e23,
			BondAlbedo: 0.088, GeometricAlbedo: 0.142, AbsMagnitudeH: -0.613,
			RotationPeriodDays: 58.6462, PrimeMeridianJ2000: 329.5469, ObliquityDeg: 0.034,
			SurfaceTempK: 440, BaseColorRGB: [3]float64{0.48, 0.45, 0.42},
			TextureDay:  "2k_mercury.jpg",
			Description: "Smallest, innermost rocky planet; heavily cratered in a 3:2 spin-orbit resonance",
		},
		{
			Name: "Venus", Parent: "Sun", Kind: "planet",
			EquatorialRadiusKm: 6051.8, Flattening: 0.0, MassKg: 4.8675e24,
			BondAlbedo: 0.76, GeometricAlbedo: 0.689, AbsMagnitudeH: -4.384,
			RotationPeriodDays: 243.0185, PrimeMeridianJ2000: 160.20, ObliquityDeg: 177.36,
			SurfaceTempK: 737, BaseColorRGB: [3]float64{0.85, 0.76, 0.56},
			TextureDay: "2k_venus_surface.jpg", TextureClouds: "2k_venus_atmosphere.jpg",
			Atmosphere: AtmosphereSpec{
				HasAtmosphere: true, ScaleHeightKm: 15.9, TopRadiusFactor: 1.025,
				SurfacePressureBar: 92.0, RayleighRGB: [3]float64{0.92, 0.78, 0.52}, MieStrength: 0.85,
			},
			Description: "Thick CO2 greenhouse world with retrograde rotation",
		},
		{
			Name: "Earth", Parent: "Sun", Kind: "planet",
			EquatorialRadiusKm: 6378.137, Flattening: 1.0 / 298.257223563, MassKg: 5.972168e24,
			BondAlbedo: 0.306, GeometricAlbedo: 0.434, AbsMagnitudeH: -3.99,
			RotationPeriodDays: 0.99726968, PrimeMeridianJ2000: 190.147, ObliquityDeg: 23.439281,
			SurfaceTempK: 288, BaseColorRGB: [3]float64{0.18, 0.36, 0.68},
			TextureDay: "2k_earth_daymap.jpg", TextureNight: "2k_earth_nightmap.jpg",
			TextureClouds: "2k_earth_clouds.jpg", TextureNormal: "2k_earth_normal_map.tif",
			TextureSpecular: "2k_earth_specular_map.tif",
			Atmosphere: AtmosphereSpec{
				HasAtmosphere: true, ScaleHeightKm: 8.5, TopRadiusFactor: 1.025,
				SurfacePressureBar: 1.013, RayleighRGB: [3]float64{0.24, 0.52, 1.0}, MieStrength: 0.35,
			},
			Description: "Oceanic terrestrial planet with nitrogen-oxygen atmosphere and active biosphere",
		},
		{
			Name: "Mars", Parent: "Sun", Kind: "planet",
			EquatorialRadiusKm: 3396.2, Flattening: 0.00589, MassKg: 6.4171e23,
			BondAlbedo: 0.250, GeometricAlbedo: 0.170, AbsMagnitudeH: -1.601,
			RotationPeriodDays: 1.025957, PrimeMeridianJ2000: 176.630, ObliquityDeg: 25.19,
			SurfaceTempK: 210, BaseColorRGB: [3]float64{0.72, 0.34, 0.20},
			TextureDay: "2k_mars.jpg",
			Atmosphere: AtmosphereSpec{
				HasAtmosphere: true, ScaleHeightKm: 11.1, TopRadiusFactor: 1.018,
				SurfacePressureBar: 0.00636, RayleighRGB: [3]float64{0.82, 0.50, 0.32}, MieStrength: 0.45,
			},
			Description: "Iron-oxide desert world with polar ice caps and tenuous CO2 atmosphere",
		},
		{
			Name: "Jupiter", Parent: "Sun", Kind: "planet",
			EquatorialRadiusKm: 71492, Flattening: 0.06487, MassKg: 1.898125e27,
			BondAlbedo: 0.503, GeometricAlbedo: 0.538, AbsMagnitudeH: -9.395,
			RotationPeriodDays: 0.41354, PrimeMeridianJ2000: 284.95, ObliquityDeg: 3.13,
			SurfaceTempK: 165, BaseColorRGB: [3]float64{0.78, 0.65, 0.52},
			TextureDay: "2k_jupiter.jpg",
			Atmosphere: AtmosphereSpec{
				HasAtmosphere: true, ScaleHeightKm: 27.0, TopRadiusFactor: 1.015,
				SurfacePressureBar: 1.0, RayleighRGB: [3]float64{0.85, 0.72, 0.58}, MieStrength: 0.30,
			},
			Rings: &RingSpec{
				InnerRadiusKm: 92000, OuterRadiusKm: 226000, OpticalDepth: 0.0001,
				ColorRGB: [3]float64{0.6, 0.52, 0.44},
			},
			Description: "Largest planet; banded hydrogen-helium gas giant with rapid 9.9h spin",
		},
		{
			Name: "Saturn", Parent: "Sun", Kind: "planet",
			EquatorialRadiusKm: 60268, Flattening: 0.09796, MassKg: 5.6834e26,
			BondAlbedo: 0.342, GeometricAlbedo: 0.499, AbsMagnitudeH: -8.914,
			RotationPeriodDays: 0.44401, PrimeMeridianJ2000: 38.90, ObliquityDeg: 26.73,
			SurfaceTempK: 134, BaseColorRGB: [3]float64{0.85, 0.77, 0.58},
			TextureDay: "2k_saturn.jpg",
			Atmosphere: AtmosphereSpec{
				HasAtmosphere: true, ScaleHeightKm: 59.5, TopRadiusFactor: 1.015,
				SurfacePressureBar: 1.0, RayleighRGB: [3]float64{0.88, 0.80, 0.62}, MieStrength: 0.25,
			},
			Rings: &RingSpec{
				InnerRadiusKm: 74500, OuterRadiusKm: 136775, OpticalDepth: 0.75,
				ColorRGB: [3]float64{0.88, 0.82, 0.70}, HasCassiniGap: true,
				CassiniInKm: 117580, CassiniOutKm: 122170, Texture: "2k_saturn_ring_alpha.png",
			},
			Description: "Oblate gas giant encircled by expansive water-ice rings and the Cassini Division",
		},
		{
			Name: "Uranus", Parent: "Sun", Kind: "planet",
			EquatorialRadiusKm: 25559, Flattening: 0.02293, MassKg: 8.6810e25,
			BondAlbedo: 0.300, GeometricAlbedo: 0.488, AbsMagnitudeH: -7.110,
			RotationPeriodDays: 0.71833, PrimeMeridianJ2000: 203.81, ObliquityDeg: 97.77,
			SurfaceTempK: 76, BaseColorRGB: [3]float64{0.58, 0.82, 0.86},
			TextureDay: "2k_uranus.jpg",
			Atmosphere: AtmosphereSpec{
				HasAtmosphere: true, ScaleHeightKm: 27.7, TopRadiusFactor: 1.018,
				SurfacePressureBar: 1.0, RayleighRGB: [3]float64{0.50, 0.82, 0.90}, MieStrength: 0.20,
			},
			Rings: &RingSpec{
				InnerRadiusKm: 41837, OuterRadiusKm: 51149, OpticalDepth: 0.08,
				ColorRGB: [3]float64{0.42, 0.45, 0.48},
			},
			Description: "Ice giant tilted on its side (97.77 deg) with faint narrow dark rings",
		},
		{
			Name: "Neptune", Parent: "Sun", Kind: "planet",
			EquatorialRadiusKm: 24764, Flattening: 0.01708, MassKg: 1.02409e26,
			BondAlbedo: 0.290, GeometricAlbedo: 0.442, AbsMagnitudeH: -7.00,
			RotationPeriodDays: 0.67125, PrimeMeridianJ2000: 253.18, ObliquityDeg: 28.32,
			SurfaceTempK: 72, BaseColorRGB: [3]float64{0.24, 0.42, 0.88},
			TextureDay: "2k_neptune.jpg",
			Atmosphere: AtmosphereSpec{
				HasAtmosphere: true, ScaleHeightKm: 19.7, TopRadiusFactor: 1.018,
				SurfacePressureBar: 1.0, RayleighRGB: [3]float64{0.22, 0.45, 0.95}, MieStrength: 0.22,
			},
			Rings: &RingSpec{
				InnerRadiusKm: 41900, OuterRadiusKm: 62932, OpticalDepth: 0.01,
				ColorRGB: [3]float64{0.35, 0.38, 0.45},
			},
			Description: "Outermost major ice giant with supersonic winds and methane-tinted clouds",
		},
		{
			Name: "Pluto", Parent: "Sun", Kind: "dwarf_planet",
			EquatorialRadiusKm: 1188.3, Flattening: 0.0, MassKg: 1.303e22,
			BondAlbedo: 0.52, GeometricAlbedo: 0.58, AbsMagnitudeH: -0.7,
			RotationPeriodDays: 6.38723, PrimeMeridianJ2000: 302.695, ObliquityDeg: 122.53,
			SurfaceTempK: 44, BaseColorRGB: [3]float64{0.76, 0.66, 0.56},
			Atmosphere: AtmosphereSpec{
				HasAtmosphere: true, ScaleHeightKm: 50.0, TopRadiusFactor: 1.03,
				SurfacePressureBar: 1e-5, RayleighRGB: [3]float64{0.45, 0.65, 0.95}, MieStrength: 0.15,
			},
			Description: "Kuiper Belt dwarf planet tidally locked with Charon in a 3:2 resonance with Neptune",
		},
	}
}

// MoonSpec holds Keplerian orbital parameters for major natural satellites
// around their parent body (semi-major axis in km, angles in degrees).
type MoonSpec struct {
	BodySpec
	SemiMajorAxisKm    float64
	Eccentricity       float64
	InclinationDeg     float64
	LongAscNodeDeg     float64
	ArgPeriapsisDeg    float64
	MeanAnomalyJ2000Deg float64
	OrbitalPeriodDays  float64
}

// MajorMoons returns validated mean orbital elements for 12 major moons.
func MajorMoons() []MoonSpec {
	return []MoonSpec{
		{
			BodySpec: BodySpec{
				Name: "Moon", Parent: "Earth", Kind: "moon",
				EquatorialRadiusKm: 1737.4, MassKg: 7.342e22, BondAlbedo: 0.11, GeometricAlbedo: 0.12,
				AbsMagnitudeH: 0.28, RotationPeriodDays: 27.321661, ObliquityDeg: 6.68, SurfaceTempK: 220,
				BaseColorRGB: [3]float64{0.62, 0.61, 0.59}, TextureDay: "2k_moon.jpg",
				Description: "Earth's only natural satellite, tidally locked",
			},
			SemiMajorAxisKm: 384400, Eccentricity: 0.0549, InclinationDeg: 5.145,
			LongAscNodeDeg: 125.08, ArgPeriapsisDeg: 318.15, MeanAnomalyJ2000Deg: 135.27,
			OrbitalPeriodDays: 27.321661,
		},
		{
			BodySpec: BodySpec{
				Name: "Phobos", Parent: "Mars", Kind: "moon",
				EquatorialRadiusKm: 11.267, MassKg: 1.0659e16, BondAlbedo: 0.021, GeometricAlbedo: 0.071,
				AbsMagnitudeH: 11.8, RotationPeriodDays: 0.31891, ObliquityDeg: 0.0, SurfaceTempK: 233,
				BaseColorRGB: [3]float64{0.42, 0.36, 0.32}, Description: "Inner Martian moon orbiting below synchronous altitude",
			},
			SemiMajorAxisKm: 9376, Eccentricity: 0.0151, InclinationDeg: 1.093,
			LongAscNodeDeg: 49.0, ArgPeriapsisDeg: 150.0, MeanAnomalyJ2000Deg: 10.0,
			OrbitalPeriodDays: 0.31891,
		},
		{
			BodySpec: BodySpec{
				Name: "Deimos", Parent: "Mars", Kind: "moon",
				EquatorialRadiusKm: 6.2, MassKg: 1.4762e15, BondAlbedo: 0.027, GeometricAlbedo: 0.068,
				AbsMagnitudeH: 12.89, RotationPeriodDays: 1.263, ObliquityDeg: 0.0, SurfaceTempK: 233,
				BaseColorRGB: [3]float64{0.48, 0.43, 0.37}, Description: "Outer Martian moon",
			},
			SemiMajorAxisKm: 23463.2, Eccentricity: 0.00033, InclinationDeg: 0.93,
			LongAscNodeDeg: 316.0, ArgPeriapsisDeg: 260.0, MeanAnomalyJ2000Deg: 205.0,
			OrbitalPeriodDays: 1.263,
		},
		{
			BodySpec: BodySpec{
				Name: "Io", Parent: "Jupiter", Kind: "moon",
				EquatorialRadiusKm: 1821.6, MassKg: 8.9319e22, BondAlbedo: 0.52, GeometricAlbedo: 0.63,
				AbsMagnitudeH: -1.68, RotationPeriodDays: 1.769138, ObliquityDeg: 0.05, SurfaceTempK: 110,
				BaseColorRGB: [3]float64{0.88, 0.78, 0.32}, Description: "Most volcanically active body in the Solar System",
			},
			SemiMajorAxisKm: 421700, Eccentricity: 0.0041, InclinationDeg: 0.05,
			LongAscNodeDeg: 43.977, ArgPeriapsisDeg: 84.129, MeanAnomalyJ2000Deg: 342.021,
			OrbitalPeriodDays: 1.769138,
		},
		{
			BodySpec: BodySpec{
				Name: "Europa", Parent: "Jupiter", Kind: "moon",
				EquatorialRadiusKm: 1560.8, MassKg: 4.7998e22, BondAlbedo: 0.64, GeometricAlbedo: 0.67,
				AbsMagnitudeH: -1.41, RotationPeriodDays: 3.551181, ObliquityDeg: 0.1, SurfaceTempK: 102,
				BaseColorRGB: [3]float64{0.82, 0.78, 0.72}, Description: "Icy Galilean moon concealing a global subsurface ocean",
			},
			SemiMajorAxisKm: 671034, Eccentricity: 0.009, InclinationDeg: 0.47,
			LongAscNodeDeg: 219.106, ArgPeriapsisDeg: 88.970, MeanAnomalyJ2000Deg: 171.016,
			OrbitalPeriodDays: 3.551181,
		},
		{
			BodySpec: BodySpec{
				Name: "Ganymede", Parent: "Jupiter", Kind: "moon",
				EquatorialRadiusKm: 2634.1, MassKg: 1.4819e23, BondAlbedo: 0.43, GeometricAlbedo: 0.43,
				AbsMagnitudeH: -2.09, RotationPeriodDays: 7.154553, ObliquityDeg: 0.2, SurfaceTempK: 110,
				BaseColorRGB: [3]float64{0.58, 0.54, 0.48}, Description: "Largest moon in the Solar System; larger than Mercury",
			},
			SemiMajorAxisKm: 1070412, Eccentricity: 0.0013, InclinationDeg: 0.2,
			LongAscNodeDeg: 63.552, ArgPeriapsisDeg: 192.417, MeanAnomalyJ2000Deg: 317.540,
			OrbitalPeriodDays: 7.154553,
		},
		{
			BodySpec: BodySpec{
				Name: "Callisto", Parent: "Jupiter", Kind: "moon",
				EquatorialRadiusKm: 2410.3, MassKg: 1.0759e23, BondAlbedo: 0.17, GeometricAlbedo: 0.22,
				AbsMagnitudeH: -1.05, RotationPeriodDays: 16.689018, ObliquityDeg: 0.19, SurfaceTempK: 134,
				BaseColorRGB: [3]float64{0.38, 0.35, 0.32}, Description: "Ancient heavily cratered outermost Galilean moon",
			},
			SemiMajorAxisKm: 1882709, Eccentricity: 0.0074, InclinationDeg: 0.192,
			LongAscNodeDeg: 298.848, ArgPeriapsisDeg: 52.643, MeanAnomalyJ2000Deg: 181.408,
			OrbitalPeriodDays: 16.689018,
		},
		{
			BodySpec: BodySpec{
				Name: "Enceladus", Parent: "Saturn", Kind: "moon",
				EquatorialRadiusKm: 252.1, MassKg: 1.0802e20, BondAlbedo: 0.81, GeometricAlbedo: 1.375,
				AbsMagnitudeH: 1.7, RotationPeriodDays: 1.370218, ObliquityDeg: 0.0, SurfaceTempK: 75,
				BaseColorRGB: [3]float64{0.92, 0.94, 0.96}, Description: "Cryovolcanic Saturnian moon feeding the E ring",
			},
			SemiMajorAxisKm: 237948, Eccentricity: 0.0047, InclinationDeg: 0.019,
			LongAscNodeDeg: 169.5, ArgPeriapsisDeg: 180.0, MeanAnomalyJ2000Deg: 20.0,
			OrbitalPeriodDays: 1.370218,
		},
		{
			BodySpec: BodySpec{
				Name: "Rhea", Parent: "Saturn", Kind: "moon",
				EquatorialRadiusKm: 763.8, MassKg: 2.3065e21, BondAlbedo: 0.65, GeometricAlbedo: 0.949,
				AbsMagnitudeH: 0.1, RotationPeriodDays: 4.518212, ObliquityDeg: 0.0, SurfaceTempK: 76,
				BaseColorRGB: [3]float64{0.72, 0.72, 0.70}, Description: "Second-largest Saturnian moon",
			},
			SemiMajorAxisKm: 527108, Eccentricity: 0.0012583, InclinationDeg: 0.345,
			LongAscNodeDeg: 351.0, ArgPeriapsisDeg: 241.0, MeanAnomalyJ2000Deg: 90.0,
			OrbitalPeriodDays: 4.518212,
		},
		{
			BodySpec: BodySpec{
				Name: "Titan", Parent: "Saturn", Kind: "moon",
				EquatorialRadiusKm: 2574.7, MassKg: 1.3452e23, BondAlbedo: 0.22, GeometricAlbedo: 0.22,
				AbsMagnitudeH: -1.28, RotationPeriodDays: 15.945, ObliquityDeg: 0.3, SurfaceTempK: 94,
				BaseColorRGB: [3]float64{0.82, 0.62, 0.28},
				Atmosphere: AtmosphereSpec{
					HasAtmosphere: true, ScaleHeightKm: 40.0, TopRadiusFactor: 1.045,
					SurfacePressureBar: 1.45, RayleighRGB: [3]float64{0.88, 0.62, 0.24}, MieStrength: 0.75,
				},
				Description: "Only moon with a dense atmosphere and surface hydrocarbon lakes",
			},
			SemiMajorAxisKm: 1221870, Eccentricity: 0.0288, InclinationDeg: 0.34854,
			LongAscNodeDeg: 28.06, ArgPeriapsisDeg: 180.532, MeanAnomalyJ2000Deg: 163.310,
			OrbitalPeriodDays: 15.945,
		},
		{
			BodySpec: BodySpec{
				Name: "Triton", Parent: "Neptune", Kind: "moon",
				EquatorialRadiusKm: 1353.4, MassKg: 2.139e22, BondAlbedo: 0.76, GeometricAlbedo: 0.76,
				AbsMagnitudeH: -1.24, RotationPeriodDays: 5.876854, ObliquityDeg: 156.885, SurfaceTempK: 38,
				BaseColorRGB: [3]float64{0.78, 0.72, 0.68}, Description: "Captured Kuiper Belt object in retrograde orbit around Neptune",
			},
			SemiMajorAxisKm: 354759, Eccentricity: 0.000016, InclinationDeg: 156.885,
			LongAscNodeDeg: 177.6, ArgPeriapsisDeg: 66.1, MeanAnomalyJ2000Deg: 35.0,
			OrbitalPeriodDays: 5.876854,
		},
		{
			BodySpec: BodySpec{
				Name: "Charon", Parent: "Pluto", Kind: "moon",
				EquatorialRadiusKm: 606.0, MassKg: 1.586e21, BondAlbedo: 0.37, GeometricAlbedo: 0.38,
				AbsMagnitudeH: 1.0, RotationPeriodDays: 6.38723, ObliquityDeg: 0.0, SurfaceTempK: 53,
				BaseColorRGB: [3]float64{0.56, 0.54, 0.53}, Description: "Mutually tidally locked companion of Pluto",
			},
			SemiMajorAxisKm: 19591.4, Eccentricity: 0.0002, InclinationDeg: 0.08,
			LongAscNodeDeg: 223.0, ArgPeriapsisDeg: 0.0, MeanAnomalyJ2000Deg: 15.0,
			OrbitalPeriodDays: 6.38723,
		},
	}
}

// RelativePositionAU computes a moon's position relative to its parent planet
// in AU (J2000 ecliptic axes approximation).
func (m MoonSpec) RelativePositionAU(daysSinceJ2000 float64) [3]float64 {
	const degToRad = math.Pi / 180.0
	elems := OrbitalElements{
		SemiMajorAxis:          m.SemiMajorAxisKm / AUKm,
		Eccentricity:           m.Eccentricity,
		Inclination:            m.InclinationDeg * degToRad,
		LongitudeAscendingNode: m.LongAscNodeDeg * degToRad,
		ArgumentOfPeriapsis:    m.ArgPeriapsisDeg * degToRad,
		MeanAnomalyAtEpoch:     m.MeanAnomalyJ2000Deg * degToRad,
		OrbitalPeriod:          m.OrbitalPeriodDays,
	}
	return OrbitalElementsToPosition(elems, daysSinceJ2000)
}

// ApparentMagnitude estimates a Solar System body's visual apparent magnitude V
// from its absolute magnitude H, Sun distance r (AU), observer distance delta (AU),
// and phase angle alpha (radians, 0 = full, pi = new) using a Lambertian phase function.
func ApparentMagnitude(absMagH, rSunAU, distObsAU, phaseAngleRad float64) float64 {
	if rSunAU <= 0 || distObsAU <= 0 {
		return 99.0
	}
	alpha := phaseAngleRad
	if alpha < 0 {
		alpha = 0
	} else if alpha > math.Pi {
		alpha = math.Pi
	}
	// Lambertian sphere phase integral q(alpha) = (sin(alpha) + (pi - alpha)*cos(alpha)) / pi
	q := (math.Sin(alpha) + (math.Pi-alpha)*math.Cos(alpha)) / math.Pi
	if q < 1e-6 {
		q = 1e-6
	}
	return absMagH + 5.0*math.Log10(rSunAU*distObsAU) - 2.5*math.Log10(q)
}
