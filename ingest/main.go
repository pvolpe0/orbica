// Command ingest is the Orbital Atlas data ingester.
//
// It pulls the active OMM JSON and the SATCAT CSV from CelesTrak (one polite
// request per endpoint per run, with a descriptive User-Agent and bounded
// retries), joins them on the NORAD id, derives the contract's category / orbit
// shell / altitude / period / launch year fields, and writes a single static
// artifact (catalog.json + catalog.json.gz) to ./dist. The browser never talks
// to CelesTrak — it only ever reads this artifact.
//
// Contract: docs/ARCHITECTURE.md. If code and that doc disagree, the doc wins.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// options configures a run. The *-file overrides let a run consume already
// downloaded payloads instead of hitting CelesTrak — used for CI source caching,
// offline reruns, and to respect CelesTrak's "active updates only every 2h"
// block (a 403 there is expected if you re-pull within the window). When a file
// override is set, that endpoint is NOT fetched.
type options struct {
	distDir    string
	ommFile    string
	satcatFile string
	gcatFile   string // GCAT satcat.tsv override (skip fetch)
	orgsFile   string // GCAT orgs.tsv override (skip fetch)
	cacheDir   string // if set, successful network pulls are saved here (raw)
}

func main() {
	opts := options{}
	flag.StringVar(&opts.distDir, "dist", defaultDistDir(), "output directory for catalog.json(.gz)")
	flag.StringVar(&opts.ommFile, "omm-file", "", "read OMM JSON from this file instead of fetching CelesTrak")
	flag.StringVar(&opts.satcatFile, "satcat-file", "", "read SATCAT CSV from this file instead of fetching CelesTrak")
	flag.StringVar(&opts.gcatFile, "gcat-file", "", "read GCAT satcat.tsv from this file instead of fetching planet4589.org")
	flag.StringVar(&opts.orgsFile, "orgs-file", "", "read GCAT orgs.tsv from this file instead of fetching planet4589.org")
	flag.StringVar(&opts.cacheDir, "cache-dir", "", "if set, save successful raw network pulls here")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := run(ctx, opts); err != nil {
		log.Fatalf("ingest failed: %v", err)
	}
}

func run(ctx context.Context, opts options) error {
	start := time.Now()
	client := newFetchClient()

	// --- OMM (from file, or one fetch) ---
	var ommRaw []byte
	var err error
	if opts.ommFile != "" {
		logf("reading OMM from file: %s", opts.ommFile)
		ommRaw, err = os.ReadFile(opts.ommFile)
	} else {
		logf("fetching OMM: %s", ommURL)
		ommRaw, err = client.get(ctx, ommURL)
		if err == nil {
			saveCache(opts.cacheDir, "omm-active.json", ommRaw)
		}
	}
	if err != nil {
		return fmt.Errorf("OMM source: %w", err)
	}
	omm, err := decodeOMM(ommRaw)
	if err != nil {
		return err
	}
	logf("OMM records: %d", len(omm))

	// --- SATCAT (from file, or one fetch) ---
	var satcatRaw []byte
	if opts.satcatFile != "" {
		logf("reading SATCAT from file: %s", opts.satcatFile)
		satcatRaw, err = os.ReadFile(opts.satcatFile)
	} else {
		logf("fetching SATCAT: %s", satcatURL)
		satcatRaw, err = client.fetchSATCAT(ctx)
		if err == nil {
			saveCache(opts.cacheDir, "satcat.csv", satcatRaw)
		}
	}
	if err != nil {
		return fmt.Errorf("SATCAT source: %w", err)
	}
	satcat, err := parseSATCAT(satcatRaw)
	if err != nil {
		return err
	}
	logf("SATCAT entries: %d", len(satcat))

	// --- GCAT (mass / manufacturer / operator name); never fatal ---
	gcat := fetchGCAT(ctx, client, opts)

	// --- Join + derive + build records ---
	art := buildArtifact(omm, satcat, gcat)
	logf("built %d records (%d SATCAT, %d GCAT enriched) in %s",
		art.Meta.Count, art.Meta.SatcatCount, art.Meta.GcatCount,
		time.Since(start).Round(time.Millisecond))

	// --- Emit ---
	jsonPath, jsonSize, gzSize, err := writeArtifact(opts.distDir, art)
	if err != nil {
		return err
	}
	if err := writeMeta(opts.distDir, summarize(art)); err != nil {
		return err
	}

	// Final summary (parsed by callers / CI).
	fmt.Printf("OK  records=%d satcat=%d gcat=%d  %s (%s)  %s.gz (%s)  epoch=%s..%s  elapsed=%s\n",
		art.Meta.Count, art.Meta.SatcatCount, art.Meta.GcatCount,
		jsonPath, humanBytes(jsonSize),
		jsonPath, humanBytes(gzSize),
		derefOr(art.Meta.OmmEpochMin, "?"), derefOr(art.Meta.OmmEpochMax, "?"),
		time.Since(start).Round(time.Millisecond))
	return nil
}

// buildArtifact performs the join (OMM left-joined to SATCAT on NORAD id),
// derives all contract fields, and assembles the Artifact with meta.
func buildArtifact(omm []OMM, satcat map[string]SatcatEntry, gcat map[string]GcatEntry) *Artifact {
	objects := make([]Record, 0, len(omm))
	satcatHits := 0
	gcatHits := 0

	var epochMin, epochMax string

	for _, o := range omm {
		id := normID(o.NoradCatID.String())
		if id == "" {
			// No usable identity; skip (cannot key the join or build a TLE).
			continue
		}

		var sat *SatcatEntry
		if s, ok := satcat[id]; ok {
			sat = &s
			satcatHits++
		}

		d := deriveFields(o, sat)

		rec := Record{
			NoradID:        id,
			Name:           strings.TrimSpace(o.ObjectName),
			IntlDesignator: nilIfEmpty(o.ObjectID),

			Epoch:           o.Epoch,
			MeanMotion:      o.MeanMotion,
			Eccentricity:    o.Eccentricity,
			Inclination:     o.Inclination,
			RaOfAscNode:     o.RaOfAscNode,
			ArgOfPericenter: o.ArgOfPericenter,
			MeanAnomaly:     o.MeanAnomaly,
			BStar:           o.BStar,
			MeanMotionDot:   o.MeanMotionDot,
			MeanMotionDdot:  o.MeanMotionDdot,
			EphemerisType:   o.EphemerisType,
			ElementSetNo:    o.ElementSetNo,
			RevAtEpoch:      int(o.RevAtEpoch),
			Classification:  normClassification(o.ClassificationT),

			Category:       d.Category,
			OrbitShell:     d.OrbitShell,
			LaunchYear:     d.LaunchYear,
			AltitudeKm:     d.AltitudeKm,
			PeriodMin:      d.PeriodMin,
			InclinationDeg: d.InclinationDeg,
		}

		if sat != nil {
			rec.Country = nilIfEmpty(sat.Owner) // SATCAT owner code -> country filter
			rec.ObjectType = nilIfEmpty(sat.ObjectType)
			rec.OpsStatus = nilIfEmpty(sat.OpsStatus)
			rec.RCSSize = nilIfEmpty(sat.RCSSize)
			rec.DecayDate = nilIfEmpty(sat.DecayDate)
		}

		// GCAT enrichment: resolved operator NAME, manufacturer, mass.
		if g, ok := gcat[id]; ok {
			gcatHits++
			if g.Operator != "" {
				op := g.Operator
				rec.Operator = &op
			}
			if g.Manufacturer != "" {
				man := g.Manufacturer
				rec.Manufacturer = &man
			}
			if g.HasMass {
				m := g.MassKg
				rec.MassKg = &m
			}
		}

		// §2.4 optional convenience TLE (Alpha-5).
		if l1, l2, ok := buildTLE(o, id); ok {
			rec.TLELine1 = &l1
			rec.TLELine2 = &l2
		}

		// Track element-set epoch range for meta (string compare works on
		// zero-padded ISO-8601).
		if e := strings.TrimSpace(o.Epoch); e != "" {
			if epochMin == "" || e < epochMin {
				epochMin = e
			}
			if epochMax == "" || e > epochMax {
				epochMax = e
			}
		}

		objects = append(objects, rec)
	}

	meta := Meta{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   nowUTC(),
		Source:        "CelesTrak",
		OmmGroup:      "active",
		OmmEpochMin:   isoOrNil(epochMin),
		OmmEpochMax:   isoOrNil(epochMax),
		Count:         len(objects),
		SatcatCount:   satcatHits,
		GcatCount:     gcatHits,
		Categories:    categoryIDs,
		Generator:     GeneratorName,
	}

	return &Artifact{Meta: meta, Objects: objects}
}

// --- small helpers ---

// saveCache writes a raw network payload to cacheDir for later reuse (no-op when
// cacheDir is empty). Best-effort: a cache write failure is logged, not fatal —
// it must never block a successful run.
func saveCache(cacheDir, name string, data []byte) {
	if cacheDir == "" {
		return
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		logf("cache: mkdir %s failed: %v", cacheDir, err)
		return
	}
	p := filepath.Join(cacheDir, name)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		logf("cache: write %s failed: %v", p, err)
		return
	}
	logf("cached raw pull -> %s (%d bytes)", p, len(data))
}

func defaultDistDir() string {
	// Resolve ./dist relative to the executable's working dir; `make run`/`go run`
	// from the ingest module root yields ./ingest/dist as the canonical output.
	wd, err := os.Getwd()
	if err != nil {
		return "dist"
	}
	return filepath.Join(wd, "dist")
}

func nilIfEmpty(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

// isoOrNil converts CelesTrak's epoch (no trailing Z) into an explicit-UTC
// ISO-8601 string for meta, or nil if empty.
func isoOrNil(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	// Normalize to a trailing Z so meta is unambiguous UTC. Epoch already lacks
	// any offset per the contract.
	if !strings.HasSuffix(s, "Z") {
		s += "Z"
	}
	return &s
}

func normClassification(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "U"
	}
	return s
}

func derefOr(p *string, fallback string) string {
	if p == nil {
		return fallback
	}
	return *p
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for x := n / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

// logf writes a timestamped line to stderr so the final stdout summary stays
// clean for parsing.
func logf(format string, args ...any) {
	log.Printf(format, args...)
}
