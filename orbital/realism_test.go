package orbital

import (
	"math"
	"testing"
	"time"
)

func TestJDConversions(t *testing.T) {
	j2000 := time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)
	if got := TimeToJD(j2000); math.Abs(got-J2000JD) > 1e-9 {
		t.Fatalf("TimeToJD(J2000) = %.9f, want %.9f", got, J2000JD)
	}
	if roundTrip := JDToTime(J2000JD); math.Abs(roundTrip.Sub(j2000).Seconds()) > 1e-3 {
		t.Fatalf("JDToTime roundtrip = %v, want %v", roundTrip, j2000)
	}
}

func TestStandishTable1AndVelocity(t *testing.T) {
	// Verify Earth at March equinox 2000 (heliocentric longitude ~180 deg).
	st, ok := CalculatePlanetStateJPL("Earth", 78.816)
	if !ok {
		t.Fatal("Earth missing from StandishTable1")
	}
	lonDeg := math.Atan2(st.Position[1], st.Position[0]) * 180.0 / math.Pi
	if lonDeg < 0 {
		lonDeg += 360
	}
	if math.Abs(lonDeg-180.0) > 0.05 {
		t.Errorf("Earth March equinox longitude = %.3f deg, want ~180", lonDeg)
	}

	// Vis-viva check: v^2 == mu * (2/r - 1/a).
	for name := range StandishTable1 {
		s, ok := CalculatePlanetStateJPL(name, 365.25*10.0)
		if !ok {
			t.Fatalf("%s missing", name)
		}
		r := VectorLength(s.Position)
		v2 := s.Velocity[0]*s.Velocity[0] + s.Velocity[1]*s.Velocity[1] + s.Velocity[2]*s.Velocity[2]
		a, _, _, _, _, _, mu := StandishTable1[name].ElementsAt(365.25 * 10.0)
		wantV2 := mu * (2.0/r - 1.0/a)
		if math.Abs(v2-wantV2)/wantV2 > 1e-9 {
			t.Errorf("%s vis-viva mismatch: got v^2=%g want %g", name, v2, wantV2)
		}
	}
}

func TestNBodyEnergyAndJPLAgreement(t *testing.T) {
	sys := NewSolarSystemNBody(0.0)
	e0 := sys.TotalEnergy()

	// Integrate 1 full Earth year (365.256 days) forward, check energy conservation & JPL agreement.
	sys.Advance(365.256)
	e1 := sys.TotalEnergy()
	if rel := math.Abs(e1-e0) / math.Abs(e0); rel > 1e-9 {
		t.Errorf("Yoshida 4th-order relative energy drift = %e, want < 1e-9", rel)
	}

	for _, name := range []string{"Mercury", "Venus", "Earth", "Mars", "Jupiter", "Saturn"} {
		nb, ok := sys.HeliocentricState(name)
		if !ok {
			t.Fatalf("%s missing from N-body", name)
		}
		jpl, _ := CalculatePlanetStateJPL(name, 365.256)
		miss := VectorLength(VectorSub(nb.Position, jpl.Position))
		// Inner/outer planets stay within ~0.005 AU of Standish Table 1 after 1 year.
		if miss > 0.005 {
			t.Errorf("%s N-body vs JPL mismatch after 1 yr = %.6f AU", name, miss)
		}
	}

	// Reversibility check: integrate back to J2000.0.
	sys.AdvanceTo(0.0)
	e2 := sys.TotalEnergy()
	if rel := math.Abs(e2-e0) / math.Abs(e0); rel > 1e-9 {
		t.Errorf("reverse energy drift = %e, want < 1e-9", rel)
	}
}

func TestLightTimeCorrection(t *testing.T) {
	// Light from the Sun to Earth (1 AU) takes ~499 seconds (~0.0057755 days).
	sampleSun := func(tDays float64) OrbitalState {
		return OrbitalState{Time: tDays}
	}
	_, delayDays := LightTimeCorrectedState(sampleSun, [3]float64{1, 0, 0}, 0)
	delaySec := delayDays * SecondsPerDay
	if math.Abs(delaySec-499.0048) > 0.01 {
		t.Errorf("1 AU light-time = %.4f s, want ~499.0048 s", delaySec)
	}
}

func TestGalacticCoordinateRoundTrip(t *testing.T) {
	v := [3]float64{1.23, -4.56, 7.89}
	rt := GalacticToEcliptic(EclipticToGalactic(v))
	if VectorLength(VectorSub(rt, v)) > 1e-12 {
		t.Errorf("round-trip mismatch: got %v want %v", rt, v)
	}
}

func TestMoonPositionsAndApparentMag(t *testing.T) {
	moons := MajorMoons()
	if len(moons) < 10 {
		t.Fatalf("expected >=10 major moons, got %d", len(moons))
	}
	for _, m := range moons {
		pos := m.RelativePositionAU(0)
		distKm := VectorLength(pos) * AUKm
		minR := m.SemiMajorAxisKm * (1 - m.Eccentricity) * 0.999
		maxR := m.SemiMajorAxisKm * (1 + m.Eccentricity) * 1.001
		if distKm < minR || distKm > maxR {
			t.Errorf("%s distance %.1f km outside [%.1f, %.1f]", m.Name, distKm, minR, maxR)
		}
	}
	// Mars at opposition (1.52 AU from Sun, 0.52 AU from Earth, phase 0) is roughly -2.0..-1.5 mag.
	mag := ApparentMagnitude(-1.601, 1.52, 0.52, 0.0)
	if mag < -3.0 || mag > -1.0 {
		t.Errorf("Mars opposition apparent mag = %.2f, out of realistic range", mag)
	}
}
