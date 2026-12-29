package celestial

import (
	"math"
	"testing"
)

func TestTemperatureToRGB(t *testing.T) {
	cool := TemperatureToRGB(3000)
	sun := TemperatureToRGB(5778)
	hot := TemperatureToRGB(25000)

	if !(cool[0] > cool[2]) {
		t.Errorf("3000K star should be redder than blue: %v", cool)
	}
	if !(hot[2] >= hot[0]) {
		t.Errorf("25000K star should be blue-dominant: %v", hot)
	}
	if sun[0] < 0.9 || sun[1] < 0.85 || sun[2] < 0.75 {
		t.Errorf("5778K Sun color unexpectedly dark: %v", sun)
	}
}

func TestRealStarCatalog(t *testing.T) {
	cat := RealStarCatalog()
	if len(cat) < 25 {
		t.Fatalf("expected >=25 real stars, got %d", len(cat))
	}
	var foundProxima, foundSirius bool
	for _, s := range cat {
		d := math.Sqrt(s.EquatorialLY[0]*s.EquatorialLY[0] + s.EquatorialLY[1]*s.EquatorialLY[1] + s.EquatorialLY[2]*s.EquatorialLY[2])
		if math.Abs(d-s.DistanceLY) > 1e-6 {
			t.Errorf("%s distance norm %.6f != %.6f", s.Name, d, s.DistanceLY)
		}
		if s.Name == "Proxima Centauri" {
			foundProxima = true
			if math.Abs(s.DistanceLY-4.2465) > 0.01 {
				t.Errorf("Proxima distance = %v", s.DistanceLY)
			}
		}
		if s.Name == "Sirius A" {
			foundSirius = true
			// Sirius is ~25 L_sun and ~9940 K -> ~1.7 R_sun.
			if s.RadiusSol < 1.5 || s.RadiusSol > 2.0 {
				t.Errorf("Sirius A radius = %.2f R_sun, want ~1.7", s.RadiusSol)
			}
		}
	}
	if !foundProxima || !foundSirius {
		t.Fatalf("missing Proxima (%v) or Sirius (%v)", foundProxima, foundSirius)
	}
}

func TestGenerateMilkyWayAndMinorBelts(t *testing.T) {
	mw := GenerateMilkyWay(2000, 42)
	counts := map[string]int{}
	var sumX float64
	for _, s := range mw {
		counts[s.Component]++
		sumX += s.GalacticLY[0]
	}
	if counts["bulge"] == 0 || counts["thin_disk"] == 0 || counts["thick_disk"] == 0 {
		t.Fatalf("missing Milky Way component: %v", counts)
	}
	// Mean heliocentric +X should point strongly toward Sgr A* (+26,673 ly).
	meanX := sumX / float64(len(mw))
	if meanX < 20000 || meanX > 33000 {
		t.Errorf("mean Galactic X = %.0f ly, want ~26673 ly", meanX)
	}

	belt := GenerateMinorBelts(500, 200, 7)
	if len(belt) != 700 {
		t.Fatalf("expected 700 minor bodies, got %d", len(belt))
	}
	for _, b := range belt {
		if b.Belt == "main_belt" && isInKirkwoodGap(b.SemiMajorAxisAU) {
			t.Errorf("main belt asteroid fell inside Kirkwood gap at a=%.4f AU", b.SemiMajorAxisAU)
		}
		// Check Kepler's third law: (T/365.256)^2 == a^3.
		tYr := b.OrbitalPeriodDays / 365.256
		if math.Abs(tYr*tYr-b.SemiMajorAxisAU*b.SemiMajorAxisAU*b.SemiMajorAxisAU) > 1e-6 {
			t.Errorf("Kepler 3rd law violated for a=%.4f, T=%.4f yr", b.SemiMajorAxisAU, tYr)
		}
	}
}
