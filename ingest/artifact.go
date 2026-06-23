package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Meta mirrors docs/ARCHITECTURE.md §2.2.
type Meta struct {
	SchemaVersion string   `json:"schemaVersion"`
	GeneratedAt   string   `json:"generatedAt"`
	Source        string   `json:"source"`
	OmmGroup      string   `json:"ommGroup"`
	OmmEpochMin   *string  `json:"ommEpochMin"`
	OmmEpochMax   *string  `json:"ommEpochMax"`
	Count         int      `json:"count"`
	SatcatCount   int      `json:"satcatCount"`
	GcatCount     int      `json:"gcatCount"`
	Categories    []string `json:"categories"`
	Generator     string   `json:"generator"`
}

// Record mirrors docs/ARCHITECTURE.md §2.3 (+ §2.4 convenience TLE). Field order
// follows the contract's example record. Pointers/`*string` are used wherever the
// contract says a value may be null so that "unknown" serializes as JSON null
// rather than a zero/empty sentinel.
type Record struct {
	// A. Identity
	NoradID        string  `json:"noradId"`
	Name           string  `json:"name"`
	IntlDesignator *string `json:"intlDesignator"`

	// B. OMM mean elements (verbatim)
	Epoch           string  `json:"epoch"`
	MeanMotion      float64 `json:"meanMotion"`
	Eccentricity    float64 `json:"eccentricity"`
	Inclination     float64 `json:"inclination"`
	RaOfAscNode     float64 `json:"raOfAscNode"`
	ArgOfPericenter float64 `json:"argOfPericenter"`
	MeanAnomaly     float64 `json:"meanAnomaly"`
	BStar           float64 `json:"bstar"`
	MeanMotionDot   float64 `json:"meanMotionDot"`
	MeanMotionDdot  float64 `json:"meanMotionDdot"`
	EphemerisType   int     `json:"ephemerisType"`
	ElementSetNo    int     `json:"elementSetNo"`
	RevAtEpoch      int     `json:"revAtEpoch"`
	Classification  string  `json:"classification"`

	// C. Derived
	Category       string   `json:"category"`
	OrbitShell     string   `json:"orbitShell"`
	LaunchYear     *int     `json:"launchYear"`
	AltitudeKm     *int     `json:"altitudeKm"`
	PeriodMin      *float64 `json:"periodMin"`
	InclinationDeg float64  `json:"inclinationDeg"`

	// D. SATCAT enrichment
	Operator   *string `json:"operator"` // resolved org NAME (from GCAT); null if unknown
	Country    *string `json:"country"`  // SATCAT owner code (drives the country filter)
	ObjectType *string `json:"objectType"`
	OpsStatus  *string `json:"opsStatus"`
	RCSSize    *string `json:"rcsSize"`
	DecayDate  *string `json:"decayDate"`

	// E. GCAT enrichment (General Catalog of Artificial Space Objects).
	Manufacturer *string  `json:"manufacturer"`
	MassKg       *float64 `json:"massKg"`

	// §2.4 optional convenience TLE (Alpha-5, valid checksum). Omitted when the
	// object can't be represented as a TLE.
	TLELine1 *string `json:"tleLine1,omitempty"`
	TLELine2 *string `json:"tleLine2,omitempty"`
}

// Artifact is the top-level catalog.json document (§2.1).
type Artifact struct {
	Meta    Meta     `json:"meta"`
	Objects []Record `json:"objects"`
}

// Summary is the tiny meta.json the landing page fetches to render live numbers
// without downloading the full catalog: the total, a few headline aggregates,
// and a launch-year histogram (drives the growth chart).
type Summary struct {
	SchemaVersion string         `json:"schemaVersion"`
	GeneratedAt   string         `json:"generatedAt"`
	Count         int            `json:"count"`
	LeoCount      int            `json:"leoCount"`
	StarlinkCount int            `json:"starlinkCount"`
	CountryCount  int            `json:"countryCount"`
	LaunchYears   map[string]int `json:"launchYears"`
	StarlinkYears map[string]int `json:"starlinkYears"`
}

func summarize(a *Artifact) Summary {
	s := Summary{
		SchemaVersion: "1.0.0",
		GeneratedAt:   a.Meta.GeneratedAt,
		Count:         len(a.Objects),
		LaunchYears:   make(map[string]int),
		StarlinkYears: make(map[string]int),
	}
	countries := make(map[string]struct{})
	for i := range a.Objects {
		o := &a.Objects[i]
		isStarlink := o.Category == "STARLINK"
		if o.OrbitShell == "LEO" {
			s.LeoCount++
		}
		if isStarlink {
			s.StarlinkCount++
		}
		if o.Country != nil && *o.Country != "" {
			countries[*o.Country] = struct{}{}
		}
		if o.LaunchYear != nil {
			y := strconv.Itoa(*o.LaunchYear)
			s.LaunchYears[y]++
			if isStarlink {
				s.StarlinkYears[y]++
			}
		}
	}
	s.CountryCount = len(countries)
	return s
}

// writeMeta writes the small meta.json summary next to the catalog.
func writeMeta(distDir string, s Summary) error {
	data, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("marshal meta: %w", err)
	}
	if err := os.WriteFile(filepath.Join(distDir, "meta.json"), data, 0o644); err != nil {
		return fmt.Errorf("write meta.json: %w", err)
	}
	return nil
}

// writeArtifact writes catalog.json and a gzipped catalog.json.gz to distDir,
// creating the directory if needed. Returns the plain-file path and both sizes.
func writeArtifact(distDir string, a *Artifact) (jsonPath string, jsonSize, gzSize int64, err error) {
	if err = os.MkdirAll(distDir, 0o755); err != nil {
		return "", 0, 0, fmt.Errorf("mkdir %s: %w", distDir, err)
	}

	data, err := json.Marshal(a)
	if err != nil {
		return "", 0, 0, fmt.Errorf("marshal artifact: %w", err)
	}

	jsonPath = filepath.Join(distDir, "catalog.json")
	if err = os.WriteFile(jsonPath, data, 0o644); err != nil {
		return "", 0, 0, fmt.Errorf("write %s: %w", jsonPath, err)
	}

	gzPath := filepath.Join(distDir, "catalog.json.gz")
	if err = writeGzip(gzPath, data); err != nil {
		return "", 0, 0, fmt.Errorf("write %s: %w", gzPath, err)
	}

	ji, err := os.Stat(jsonPath)
	if err != nil {
		return "", 0, 0, err
	}
	gi, err := os.Stat(gzPath)
	if err != nil {
		return "", 0, 0, err
	}
	return jsonPath, ji.Size(), gi.Size(), nil
}

func writeGzip(path string, data []byte) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	zw, err := gzip.NewWriterLevel(f, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err := zw.Write(data); err != nil {
		zw.Close()
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return f.Sync()
}

// nowUTC is overridable in tests; returns ISO-8601 UTC.
var nowUTC = func() string { return time.Now().UTC().Format("2006-01-02T15:04:05Z") }
