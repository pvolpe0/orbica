package main

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Physical constants (docs/ARCHITECTURE.md §3, identical to the prototype worker).
const (
	mu      = 398600.4418 // km^3 / s^2 (standard gravitational parameter)
	earthR  = 6371.0      // km (mean Earth radius used by prototype)
	twoPi   = 2 * math.Pi
	secsDay = 86400.0
)

// Category ids in fixed palette order (docs/ARCHITECTURE.md §3.1). Index = palette
// index = position in meta.categories. Do not reorder.
var categoryIDs = []string{
	"STARLINK",  // 0
	"ONEWEB",    // 1
	"GNSS",      // 2
	"GEO",       // 3
	"HEO",       // 4
	"LEO_OTHER", // 5
	"MEO_OTHER", // 6
}

// gnssRe matches GNSS constellation name tokens (case-insensitive on the
// uppercased name). Mirrors the prototype regex exactly.
var gnssRe = regexp.MustCompile(`GPS|NAVSTAR|GALILEO|GLONASS|BEIDOU|QZS|IRNSS|NVS`)

// derived holds the ingester-computed fields for one object.
type derived struct {
	Category       string
	OrbitShell     string
	LaunchYear     *int
	AltitudeKm     *int
	PeriodMin      *float64
	InclinationDeg float64
}

// deriveFields computes orbit shell, category, altitude, period, and launch year
// from the OMM mean elements (+ SATCAT launch-date fallback). Shell is computed
// first because category depends on it (§3).
func deriveFields(o OMM, sat *SatcatEntry) derived {
	d := derived{InclinationDeg: o.Inclination}

	// Mean semi-major axis from mean motion: n[rad/s] = MEAN_MOTION * 2pi / 86400,
	// a = (mu / n^2)^(1/3), altitude = a - Re.
	var altKm float64
	haveAlt := false
	if o.MeanMotion > 0 {
		n := o.MeanMotion * twoPi / secsDay
		a := math.Cbrt(mu / (n * n))
		altKm = a - earthR
		haveAlt = true

		altInt := int(math.Round(altKm))
		d.AltitudeKm = &altInt

		period := 1440.0 / o.MeanMotion
		d.PeriodMin = &period
	}

	d.OrbitShell = orbitShell(o.Eccentricity, altKm, haveAlt)
	d.Category = category(o.ObjectName, d.OrbitShell)
	d.LaunchYear = launchYear(o.ObjectID, sat)
	return d
}

// orbitShell classifies into LEO/MEO/GEO/HEO. Eccentricity gate first (captures
// Molniya-type HEO regardless of mean altitude), then mean-altitude bands.
// Identical thresholds to the prototype (shell 0/1/2/3 -> LEO/MEO/GEO/HEO).
func orbitShell(ecc, altKm float64, haveAlt bool) string {
	if ecc > 0.25 {
		return "HEO"
	}
	if !haveAlt {
		// Without a valid mean motion we can't band by altitude; the prototype
		// would treat such a record as unusable, but classify defensively.
		return "HEO"
	}
	switch {
	case altKm < 2000:
		return "LEO"
	case altKm < 31000:
		return "MEO"
	case altKm < 40000:
		return "GEO"
	default:
		return "HEO"
	}
}

// category applies the fixed evaluation order: name-based STARLINK/ONEWEB/GNSS,
// then shell-based GEO/HEO/LEO_OTHER/MEO_OTHER. Returns a category id (not index).
func category(name, shell string) string {
	up := strings.ToUpper(name)
	switch {
	case strings.Contains(up, "STARLINK"):
		return "STARLINK"
	case strings.Contains(up, "ONEWEB"):
		return "ONEWEB"
	case gnssRe.MatchString(up):
		return "GNSS"
	}
	switch shell {
	case "GEO":
		return "GEO"
	case "HEO":
		return "HEO"
	case "MEO":
		return "MEO_OTHER"
	default: // LEO
		return "LEO_OTHER"
	}
}

// launchYear prefers the COSPAR intl designator's 4-digit year prefix
// ("1998-067A" -> 1998), falling back to SATCAT LAUNCH_DATE's year. nil if
// neither is parseable.
func launchYear(intlDesignator string, sat *SatcatEntry) *int {
	if y, ok := yearFromDesignator(intlDesignator); ok {
		return &y
	}
	if sat != nil {
		if y, ok := yearFromDate(sat.LaunchDate); ok {
			return &y
		}
	}
	return nil
}

// yearFromDesignator parses the 4-digit year prefix of a COSPAR id. CelesTrak's
// OMM OBJECT_ID is already the full "YYYY-NNNP" form.
func yearFromDesignator(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 4 {
		return 0, false
	}
	y, err := strconv.Atoi(s[:4])
	if err != nil || y < 1957 || y > 2100 {
		return 0, false
	}
	return y, true
}

// yearFromDate parses the year from a SATCAT LAUNCH_DATE ("YYYY-MM-DD" or just
// "YYYY"). Blank or unparseable -> not ok.
func yearFromDate(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 4 {
		return 0, false
	}
	y, err := strconv.Atoi(s[:4])
	if err != nil || y < 1957 || y > 2100 {
		return 0, false
	}
	return y, true
}
