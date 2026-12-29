// Command ephemeris-server exposes GoStarMap's physics engine (JPL Standish
// Table 1 secular elements, 4th-order Yoshida symplectic N-body integrator,
// light-time correction, major moons, asteroid/Kuiper belts, real J2000 star
// catalog, and galactocentric Milky Way model) over localhost HTTP+JSON for
// Unreal Engine 5.8 and other frontends.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/ctclostio/GoStarMap/internal/celestial"
	"github.com/ctclostio/GoStarMap/orbital"
)

type Server struct {
	mu    sync.Mutex
	nbody *orbital.NBodySystem
}

func NewServer() *Server {
	return &Server{
		nbody: orbital.NewSolarSystemNBody(0.0),
	}
}

type BodyStateDTO struct {
	Name          string     `json:"name"`
	Parent        string     `json:"parent"`
	Kind          string     `json:"kind"`
	PosAU         [3]float64 `json:"pos_au"`
	PosKm         [3]float64 `json:"pos_km"`
	VelAUDay      [3]float64 `json:"vel_au_day"`
	RotationDeg   float64    `json:"rotation_deg"`
	ObliquityDeg  float64    `json:"obliquity_deg"`
	RadiusKm      float64    `json:"radius_km"`
	DistSunAU     float64    `json:"dist_sun_au"`
	DistObsAU     float64    `json:"dist_obs_au"`
	IrradianceWM2 float64    `json:"irradiance_wm2"`
	ApparentMag   float64    `json:"apparent_mag"`
	LightDelaySec float64    `json:"light_delay_sec"`
}

type StateResponse struct {
	JD               float64        `json:"jd"`
	UTC              string         `json:"utc"`
	DaysSinceJ2000   float64        `json:"days_since_j2000"`
	Mode             string         `json:"mode"`
	LightTimeEnabled bool           `json:"light_time_enabled"`
	EnergyDriftRel   float64        `json:"energy_drift_rel,omitempty"`
	Bodies           []BodyStateDTO `json:"bodies"`
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func rotationAngleDeg(w0, periodDays, daysSinceJ2000 float64) float64 {
	if math.Abs(periodDays) < 1e-9 {
		return 0
	}
	turns := math.Mod(daysSinceJ2000/periodDays, 1.0)
	if turns < 0 {
		turns += 1.0
	}
	ang := math.Mod(w0+turns*360.0, 360.0)
	if ang < 0 {
		ang += 360.0
	}
	return ang
}

func phaseAngle(bodyPos, obsPos, sunPos [3]float64) float64 {
	toSun := orbital.VectorSub(sunPos, bodyPos)
	toObs := orbital.VectorSub(obsPos, bodyPos)
	ls := orbital.VectorLength(toSun)
	lo := orbital.VectorLength(toObs)
	if ls < 1e-12 || lo < 1e-12 {
		return 0
	}
	cosA := (toSun[0]*toObs[0] + toSun[1]*toObs[1] + toSun[2]*toObs[2]) / (ls * lo)
	if cosA > 1 {
		cosA = 1
	} else if cosA < -1 {
		cosA = -1
	}
	return math.Acos(cosA)
}

func (s *Server) computeBodyState(name string, days float64, mode string) (orbital.OrbitalState, bool) {
	if name == "Sun" {
		if mode == "nbody" {
			return s.nbody.StateByName("Sun")
		}
		return orbital.OrbitalState{Time: days}, true
	}
	if mode == "nbody" {
		return s.nbody.StateByName(name)
	}
	return orbital.CalculatePlanetStateJPL(name, days)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"status":   "ok",
		"engine":   "GoStarMap",
		"j2000_jd": orbital.J2000JD,
		"now_jd":   orbital.TimeToJD(time.Now().UTC()),
	})
}

func (s *Server) handleCatalog(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"constants": map[string]float64{
			"au_km":                    orbital.AUKm,
			"speed_of_light_km_s":      orbital.SpeedOfLightKmS,
			"light_year_au":            orbital.LightYearAU,
			"parsec_au":                orbital.ParsecAU,
			"solar_irradiance_1au_wm2": orbital.SolarIrradianceAt1AU,
			"solar_radius_km":          orbital.SolarRadiusKm,
			"solar_mass_kg":            orbital.SolarMassKg,
			"j2000_jd":                 orbital.J2000JD,
			"obliquity_j2000_deg":      orbital.ObliquityJ2000Deg,
		},
		"bodies": orbital.SolarSystemBodies(),
		"moons":  orbital.MajorMoons(),
		"stars":  celestial.RealStarCatalog(),
	})
}

func parseFloatQuery(r *http.Request, key string, fallback float64) float64 {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return fallback
	}
	return v
}

func parseIntQuery(r *http.Request, key string, fallback, minV, maxV int) int {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	jd := parseFloatQuery(r, "jd", orbital.TimeToJD(time.Now().UTC()))
	days := jd - orbital.J2000JD
	if rawDays := r.URL.Query().Get("days"); rawDays != "" {
		if d, err := strconv.ParseFloat(rawDays, 64); err == nil {
			days = d
			jd = orbital.J2000JD + d
		}
	}
	mode := r.URL.Query().Get("mode")
	if mode != "nbody" {
		mode = "kepler"
	}
	lightTime := r.URL.Query().Get("lighttime") == "1" || r.URL.Query().Get("lighttime") == "true"
	obsPos := [3]float64{
		parseFloatQuery(r, "obs_x", 0),
		parseFloatQuery(r, "obs_y", 0),
		parseFloatQuery(r, "obs_z", 0),
	}

	var eDrift float64
	if mode == "nbody" {
		s.mu.Lock()
		// Keep jumps bounded in a single request to avoid stalling HTTP.
		if math.Abs(days-s.nbody.Time) > 36525.0*5.0 {
			s.nbody = orbital.NewSolarSystemNBody(days)
		} else {
			e0 := s.nbody.TotalEnergy()
			s.nbody.AdvanceTo(days)
			e1 := s.nbody.TotalEnergy()
			if e0 != 0 {
				eDrift = math.Abs(e1-e0) / math.Abs(e0)
			}
		}
		s.mu.Unlock()
	}

	sunSt, _ := s.computeBodyState("Sun", days, mode)
	sunPos := sunSt.Position

	specs := orbital.SolarSystemBodies()
	moons := orbital.MajorMoons()
	bodiesOut := make([]BodyStateDTO, 0, len(specs)+len(moons))
	parentPos := make(map[string][3]float64, len(specs))
	parentVel := make(map[string][3]float64, len(specs))

	for _, b := range specs {
		var st orbital.OrbitalState
		var delayDays float64
		if lightTime && mode == "kepler" {
			st, delayDays = orbital.LightTimeCorrectedState(func(t float64) orbital.OrbitalState {
				s2, _ := s.computeBodyState(b.Name, t, mode)
				return s2
			}, obsPos, days)
		} else {
			st, _ = s.computeBodyState(b.Name, days, mode)
			delayDays = orbital.LightTimeDays(orbital.VectorLength(orbital.VectorSub(st.Position, obsPos)))
		}
		parentPos[b.Name] = st.Position
		parentVel[b.Name] = st.Velocity

		distSun := orbital.VectorLength(orbital.VectorSub(st.Position, sunPos))
		distObs := orbital.VectorLength(orbital.VectorSub(st.Position, obsPos))
		alpha := phaseAngle(st.Position, obsPos, sunPos)
		appMag := -26.74
		if b.Name != "Sun" {
			appMag = orbital.ApparentMagnitude(b.AbsMagnitudeH, distSun, distObs, alpha)
		} else if distObs > 0 {
			appMag = -26.74 + 5.0*math.Log10(distObs)
		}

		bodiesOut = append(bodiesOut, BodyStateDTO{
			Name:          b.Name,
			Parent:        b.Parent,
			Kind:          b.Kind,
			PosAU:         st.Position,
			PosKm:         [3]float64{st.Position[0] * orbital.AUKm, st.Position[1] * orbital.AUKm, st.Position[2] * orbital.AUKm},
			VelAUDay:      st.Velocity,
			RotationDeg:   rotationAngleDeg(b.PrimeMeridianJ2000, b.RotationPeriodDays, days-delayDays),
			ObliquityDeg:  b.ObliquityDeg,
			RadiusKm:      b.EquatorialRadiusKm,
			DistSunAU:     distSun,
			DistObsAU:     distObs,
			IrradianceWM2: orbital.IrradianceAtAU(distSun),
			ApparentMag:   appMag,
			LightDelaySec: delayDays * orbital.SecondsPerDay,
		})
	}

	for _, m := range moons {
		pPos := parentPos[m.Parent]
		pVel := parentVel[m.Parent]
		rel := m.RelativePositionAU(days)
		pos := orbital.VectorAdd(pPos, rel)
		distSun := orbital.VectorLength(orbital.VectorSub(pos, sunPos))
		distObs := orbital.VectorLength(orbital.VectorSub(pos, obsPos))
		alpha := phaseAngle(pos, obsPos, sunPos)
		delayDays := orbital.LightTimeDays(distObs)
		bodiesOut = append(bodiesOut, BodyStateDTO{
			Name:          m.Name,
			Parent:        m.Parent,
			Kind:          m.Kind,
			PosAU:         pos,
			PosKm:         [3]float64{pos[0] * orbital.AUKm, pos[1] * orbital.AUKm, pos[2] * orbital.AUKm},
			VelAUDay:      pVel,
			RotationDeg:   rotationAngleDeg(m.PrimeMeridianJ2000, m.RotationPeriodDays, days),
			ObliquityDeg:  m.ObliquityDeg,
			RadiusKm:      m.EquatorialRadiusKm,
			DistSunAU:     distSun,
			DistObsAU:     distObs,
			IrradianceWM2: orbital.IrradianceAtAU(distSun),
			ApparentMag:   orbital.ApparentMagnitude(m.AbsMagnitudeH, distSun, distObs, alpha),
			LightDelaySec: delayDays * orbital.SecondsPerDay,
		})
	}

	writeJSON(w, StateResponse{
		JD:               jd,
		UTC:              orbital.JDToTime(jd).Format(time.RFC3339),
		DaysSinceJ2000:   days,
		Mode:             mode,
		LightTimeEnabled: lightTime,
		EnergyDriftRel:   eDrift,
		Bodies:           bodiesOut,
	})
}

type BeltBodyDTO struct {
	Belt     string     `json:"belt"`
	PosAU    [3]float64 `json:"pos_au"`
	RadiusKm float64    `json:"radius_km"`
	Albedo   float64    `json:"albedo"`
}

func (s *Server) handleBelts(w http.ResponseWriter, r *http.Request) {
	mainCount := parseIntQuery(r, "main", 1500, 0, 20000)
	kuiperCount := parseIntQuery(r, "kuiper", 800, 0, 20000)
	seed := int64(parseIntQuery(r, "seed", 42, 0, 1<<30))
	days := parseFloatQuery(r, "days", 0)

	bodies := celestial.GenerateMinorBelts(mainCount, kuiperCount, seed)
	out := make([]BeltBodyDTO, len(bodies))
	for i, b := range bodies {
		pos := orbital.OrbitalElementsToPosition(orbital.OrbitalElements{
			SemiMajorAxis:          b.SemiMajorAxisAU,
			Eccentricity:           b.Eccentricity,
			Inclination:            b.InclinationRad,
			LongitudeAscendingNode: b.LongAscNodeRad,
			ArgumentOfPeriapsis:    b.ArgPeriapsisRad,
			MeanAnomalyAtEpoch:     b.MeanAnomalyRad,
			OrbitalPeriod:          b.OrbitalPeriodDays,
		}, days)
		out[i] = BeltBodyDTO{
			Belt:     b.Belt,
			PosAU:    pos,
			RadiusKm: b.RadiusKm,
			Albedo:   b.Albedo,
		}
	}
	writeJSON(w, map[string]any{
		"count":  len(out),
		"days":   days,
		"bodies": out,
	})
}

type MilkyWayStarDTO struct {
	EclipticLY [3]float64 `json:"ecliptic_ly"`
	ColorRGB   [3]float64 `json:"color_rgb"`
	AppMagV    float64    `json:"app_mag_v"`
	TeffK      float64    `json:"teff_k"`
	Component  string     `json:"component"`
}

func (s *Server) handleMilkyWay(w http.ResponseWriter, r *http.Request) {
	count := parseIntQuery(r, "count", 25000, 100, 200000)
	seed := int64(parseIntQuery(r, "seed", 42, 0, 1<<30))
	stars := celestial.GenerateMilkyWay(count, seed)
	out := make([]MilkyWayStarDTO, len(stars))
	for i, st := range stars {
		out[i] = MilkyWayStarDTO{
			EclipticLY: orbital.GalacticToEcliptic(st.GalacticLY),
			ColorRGB:   st.ColorRGB,
			AppMagV:    st.AppMagV,
			TeffK:      st.TeffK,
			Component:  st.Component,
		}
	}
	writeJSON(w, map[string]any{
		"count": len(out),
		"stars": out,
	})
}

func main() {
	addr := flag.String("addr", "127.0.0.1:18420", "HTTP listen address")
	flag.Parse()

	srv := NewServer()
	mux := http.NewServeMux()
	mux.HandleFunc("/health", srv.handleHealth)
	mux.HandleFunc("/catalog", srv.handleCatalog)
	mux.HandleFunc("/state", srv.handleState)
	mux.HandleFunc("/belts", srv.handleBelts)
	mux.HandleFunc("/milkyway", srv.handleMilkyWay)

	fmt.Printf("GoStarMap Ephemeris Server listening on http://%s\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
