package orbital

import (
	"math"
	"testing"
)

// planetReference holds values derived from JPL's "Keplerian Elements for
// Approximate Positions of the Major Planets" (table 1, 1800-2050), not from
// the elements in this package: the heliocentric ecliptic position at J2000.0
// and the period implied by the rate of the mean longitude.
var planetReference = []struct {
	name       string
	position   [3]float64 // AU
	semiMajor  float64    // AU
	periodDays float64
}{
	{"Mercury", [3]float64{-0.1301, -0.4473, -0.0246}, 0.38710, 87.969},
	{"Venus", [3]float64{-0.7183, -0.0327, 0.0410}, 0.72334, 224.701},
	{"Earth", [3]float64{-0.1772, 0.9672, 0.0000}, 1.00000, 365.256},
	{"Mars", [3]float64{1.3907, -0.0134, -0.0345}, 1.52371, 686.980},
	{"Jupiter", [3]float64{3.9983, 2.9457, -0.1017}, 5.20289, 4332.82},
	{"Saturn", [3]float64{6.4148, 6.5457, -0.3691}, 9.53668, 10755.9},
	{"Uranus", [3]float64{14.4255, -13.7376, -0.2380}, 19.18916, 30687.4},
	{"Neptune", [3]float64{16.8048, -24.9927, 0.1274}, 30.06992, 60190.0},
}

func TestPlanetsMatchReference(t *testing.T) {
	for _, ref := range planetReference {
		t.Run(ref.name, func(t *testing.T) {
			// 2.5% of the semi-major axis is about 1.4 degrees of arc: wide
			// enough for rounded mean elements, too narrow for a mistyped one.
			pos := CalculatePlanetPosition(ref.name, 0)
			dx, dy, dz := pos[0]-ref.position[0], pos[1]-ref.position[1], pos[2]-ref.position[2]
			if miss := math.Sqrt(dx*dx + dy*dy + dz*dz); miss > 0.025*ref.semiMajor {
				t.Errorf("position at J2000.0 = %v, want %v (off by %.4f AU)", pos, ref.position, miss)
			}

			period := GetPlanetaryElements(ref.name).OrbitalPeriod
			if math.Abs(period-ref.periodDays) > 0.001*ref.periodDays {
				t.Errorf("OrbitalPeriod = %v days, want %v (±0.1%%)", period, ref.periodDays)
			}
		})
	}
}
