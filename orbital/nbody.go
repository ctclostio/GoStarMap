package orbital

import "math"

// NBodyBody holds the state and gravitational parameter of one massive body
// in the symplectic solar-system integrator (barycentric J2000 ecliptic frame).
type NBodyBody struct {
	Name string
	GM   float64    // G * M in AU^3 / day^2
	Pos  [3]float64 // AU (barycentric ecliptic)
	Vel  [3]float64 // AU / day
}

// NBodySystem integrates the Sun + 8 major planets + Pluto using a 4th-order
// Yoshida symplectic integrator, preserving energy and angular momentum over
// long spans without secular drift.
type NBodySystem struct {
	Bodies []NBodyBody
	Time   float64 // days since J2000.0
	acc    [][3]float64
}

// DefaultNBodyOrder lists the bodies initialized from Standish Table 1.
var DefaultNBodyOrder = []string{
	"Mercury", "Venus", "Earth", "Mars", "Jupiter", "Saturn", "Uranus", "Neptune", "Pluto",
}

// NewSolarSystemNBody initializes a barycentric N-body system at daysSinceJ2000
// seeded from JPL Standish Table 1 positions and analytical velocities.
func NewSolarSystemNBody(daysSinceJ2000 float64) *NBodySystem {
	bodies := make([]NBodyBody, 0, 1+len(DefaultNBodyOrder))
	bodies = append(bodies, NBodyBody{
		Name: "Sun",
		GM:   GMSunAU3Day2,
	})

	// Seed heliocentric positions/velocities, then shift to barycentric frame
	// so total linear momentum is zero and the Sun orbits the SSB naturally.
	totalGM := GMSunAU3Day2
	var cmPos, cmVel [3]float64
	for _, name := range DefaultNBodyOrder {
		sec := StandishTable1[name]
		st, _ := CalculatePlanetStateJPL(name, daysSinceJ2000)
		gm := GMSunAU3Day2 * sec.MassRatioToSun
		bodies = append(bodies, NBodyBody{
			Name: name,
			GM:   gm,
			Pos:  st.Position,
			Vel:  st.Velocity,
		})
		totalGM += gm
		for k := 0; k < 3; k++ {
			cmPos[k] += gm * st.Position[k]
			cmVel[k] += gm * st.Velocity[k]
		}
	}
	for k := 0; k < 3; k++ {
		cmPos[k] /= totalGM
		cmVel[k] /= totalGM
	}
	for i := range bodies {
		for k := 0; k < 3; k++ {
			bodies[i].Pos[k] -= cmPos[k]
			bodies[i].Vel[k] -= cmVel[k]
		}
	}

	sys := &NBodySystem{
		Bodies: bodies,
		Time:   daysSinceJ2000,
		acc:    make([][3]float64, len(bodies)),
	}
	sys.computeAccelerations()
	return sys
}

// Yoshida 4th-order symplectic coefficients.
var (
	yoshidaW1 = 1.0 / (2.0 - math.Pow(2.0, 1.0/3.0))
	yoshidaW0 = 1.0 - 2.0*yoshidaW1
	yoshidaC  = [4]float64{
		yoshidaW1 / 2.0,
		(yoshidaW0 + yoshidaW1) / 2.0,
		(yoshidaW0 + yoshidaW1) / 2.0,
		yoshidaW1 / 2.0,
	}
	yoshidaD = [3]float64{yoshidaW1, yoshidaW0, yoshidaW1}
)

func (sys *NBodySystem) computeAccelerations() {
	n := len(sys.Bodies)
	for i := 0; i < n; i++ {
		sys.acc[i] = [3]float64{}
	}
	// Pairwise Newtonian gravity (softening tiny — 1e-12 AU^2 prevents div-by-zero
	// while remaining completely negligible at planetary separations).
	const eps2 = 1e-12
	for i := 0; i < n; i++ {
		pi := sys.Bodies[i].Pos
		gmi := sys.Bodies[i].GM
		for j := i + 1; j < n; j++ {
			pj := sys.Bodies[j].Pos
			gmj := sys.Bodies[j].GM
			dx := pj[0] - pi[0]
			dy := pj[1] - pi[1]
			dz := pj[2] - pi[2]
			r2 := dx*dx + dy*dy + dz*dz + eps2
			invR3 := 1.0 / (r2 * math.Sqrt(r2))
			fi := gmj * invR3
			fj := gmi * invR3
			sys.acc[i][0] += dx * fi
			sys.acc[i][1] += dy * fi
			sys.acc[i][2] += dz * fi
			sys.acc[j][0] -= dx * fj
			sys.acc[j][1] -= dy * fj
			sys.acc[j][2] -= dz * fj
		}
	}
}

func (sys *NBodySystem) stepSingle(dt float64) {
	n := len(sys.Bodies)
	for stage := 0; stage < 3; stage++ {
		dc := yoshidaC[stage] * dt
		for i := 0; i < n; i++ {
			b := &sys.Bodies[i]
			b.Pos[0] += b.Vel[0] * dc
			b.Pos[1] += b.Vel[1] * dc
			b.Pos[2] += b.Vel[2] * dc
		}
		sys.computeAccelerations()
		dd := yoshidaD[stage] * dt
		for i := 0; i < n; i++ {
			b := &sys.Bodies[i]
			a := sys.acc[i]
			b.Vel[0] += a[0] * dd
			b.Vel[1] += a[1] * dd
			b.Vel[2] += a[2] * dd
		}
	}
	dc := yoshidaC[3] * dt
	for i := 0; i < n; i++ {
		b := &sys.Bodies[i]
		b.Pos[0] += b.Vel[0] * dc
		b.Pos[1] += b.Vel[1] * dc
		b.Pos[2] += b.Vel[2] * dc
	}
	sys.Time += dt
}

// Advance integrates the system forward or backward by deltaDays using
// sub-steps no larger than maxStep (0.5 days ensures high accuracy for Mercury).
func (sys *NBodySystem) Advance(deltaDays float64) {
	if deltaDays == 0 {
		return
	}
	const maxStep = 0.5
	steps := int(math.Ceil(math.Abs(deltaDays) / maxStep))
	dt := deltaDays / float64(steps)
	for i := 0; i < steps; i++ {
		sys.stepSingle(dt)
	}
}

// AdvanceTo integrates from the current simulation time to targetDaysSinceJ2000.
func (sys *NBodySystem) AdvanceTo(targetDaysSinceJ2000 float64) {
	sys.Advance(targetDaysSinceJ2000 - sys.Time)
}

// TotalEnergy returns specific-scaled total mechanical energy (T + U) in
// AU^4 / day^4 (using GM as mass proxy, invariant for constant G).
func (sys *NBodySystem) TotalEnergy() float64 {
	var kinetic, potential float64
	n := len(sys.Bodies)
	for i := 0; i < n; i++ {
		b := sys.Bodies[i]
		v2 := b.Vel[0]*b.Vel[0] + b.Vel[1]*b.Vel[1] + b.Vel[2]*b.Vel[2]
		kinetic += 0.5 * b.GM * v2
		for j := i + 1; j < n; j++ {
			c := sys.Bodies[j]
			r := VectorLength(VectorSub(c.Pos, b.Pos))
			if r > 0 {
				potential -= b.GM * c.GM / r
			}
		}
	}
	return kinetic + potential
}

// StateByName returns a body's current barycentric state.
func (sys *NBodySystem) StateByName(name string) (OrbitalState, bool) {
	for _, b := range sys.Bodies {
		if b.Name == name {
			return OrbitalState{Position: b.Pos, Velocity: b.Vel, Time: sys.Time}, true
		}
	}
	return OrbitalState{}, false
}

// HeliocentricState returns a body's state relative to the Sun.
func (sys *NBodySystem) HeliocentricState(name string) (OrbitalState, bool) {
	sun := sys.Bodies[0]
	for _, b := range sys.Bodies {
		if b.Name == name {
			return OrbitalState{
				Position: VectorSub(b.Pos, sun.Pos),
				Velocity: VectorSub(b.Vel, sun.Vel),
				Time:     sys.Time,
			}, true
		}
	}
	return OrbitalState{}, false
}
