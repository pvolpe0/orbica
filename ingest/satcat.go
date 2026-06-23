package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// SatcatEntry is the subset of SATCAT columns used to enrich OMM records
// (docs/ARCHITECTURE.md §2.3 D). Values are normalized to the contract enums
// here; empty cells become the empty string and are mapped to JSON null
// downstream.
type SatcatEntry struct {
	Owner      string // OWNER  -> operator + country (v1)
	ObjectType string // OBJECT_TYPE, normalized to PAYLOAD/ROCKET BODY/DEBRIS/TBA/UNKNOWN
	OpsStatus  string // OPS_STATUS_CODE (raw code, e.g. "+")
	RCSSize    string // SMALL/MEDIUM/LARGE, derived from the numeric RCS (m^2) column
	LaunchDate string // LAUNCH_DATE (YYYY-MM-DD) -> launchYear fallback
	DecayDate  string // DECAY_DATE
}

// parseSATCAT parses the SATCAT CSV into a map keyed by the *decimal-string*
// NORAD id. The CSV's NORAD_CAT_ID column is treated as a string so 6-digit ids
// join correctly (no integer parsing, no leading-zero loss).
//
// SATCAT is a header-keyed CSV; we resolve columns by header name rather than
// fixed index so the join is robust to CelesTrak adding/reordering columns.
func parseSATCAT(raw []byte) (map[string]SatcatEntry, error) {
	r := csv.NewReader(bytes.NewReader(raw))
	r.FieldsPerRecord = -1 // tolerate ragged rows
	r.ReuseRecord = true

	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read SATCAT header: %w", err)
	}
	col := indexColumns(header)

	// Required columns. NOTE: CelesTrak's live SATCAT CSV publishes a numeric
	// RCS (radar cross-section, m^2) column rather than the categorical
	// RCS_SIZE the contract references; we derive the contract's
	// SMALL/MEDIUM/LARGE bucket from it (see rcsSizeBucket). Accept either a
	// literal RCS_SIZE column (forward-compat) or the numeric RCS column.
	need := []string{"NORAD_CAT_ID", "OWNER", "OBJECT_TYPE", "OPS_STATUS_CODE", "LAUNCH_DATE", "DECAY_DATE"}
	for _, name := range need {
		if _, ok := col[name]; !ok {
			return nil, fmt.Errorf("SATCAT missing expected column %q (header: %v)", name, header)
		}
	}
	rcsSizeIdx, hasRCSSize := col["RCS_SIZE"]
	rcsNumIdx, hasRCSNum := col["RCS"]
	if !hasRCSSize && !hasRCSNum {
		return nil, fmt.Errorf("SATCAT has neither RCS_SIZE nor RCS column (header: %v)", header)
	}
	idIdx := col["NORAD_CAT_ID"]

	out := make(map[string]SatcatEntry, 60000)
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// Skip malformed rows rather than aborting the whole run.
			logf("SATCAT: skipping malformed row: %v", err)
			continue
		}
		id := normID(get(rec, idIdx))
		if id == "" {
			continue
		}

		var rcsSize string
		if hasRCSSize {
			rcsSize = strings.ToUpper(strings.TrimSpace(get(rec, rcsSizeIdx)))
		} else {
			rcsSize = rcsSizeBucket(get(rec, rcsNumIdx))
		}

		out[id] = SatcatEntry{
			Owner:      strings.TrimSpace(get(rec, col["OWNER"])),
			ObjectType: normObjectType(get(rec, col["OBJECT_TYPE"])),
			OpsStatus:  strings.TrimSpace(get(rec, col["OPS_STATUS_CODE"])),
			RCSSize:    rcsSize,
			LaunchDate: strings.TrimSpace(get(rec, col["LAUNCH_DATE"])),
			DecayDate:  strings.TrimSpace(get(rec, col["DECAY_DATE"])),
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("SATCAT parsed to zero entries")
	}
	return out, nil
}

func indexColumns(header []string) map[string]int {
	m := make(map[string]int, len(header))
	for i, h := range header {
		m[strings.TrimSpace(h)] = i
	}
	return m
}

func get(rec []string, i int) string {
	if i < 0 || i >= len(rec) {
		return ""
	}
	return rec[i]
}

// normObjectType maps CelesTrak's SATCAT OBJECT_TYPE codes to the contract enum
// (docs/ARCHITECTURE.md §2.3 D): PAY->PAYLOAD, R/B->ROCKET BODY, DEB->DEBRIS,
// UNK/TBA passthrough to UNKNOWN/TBA. Blank stays blank (-> null downstream).
// Already-expanded values (PAYLOAD, ROCKET BODY, ...) pass through unchanged.
func normObjectType(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	switch s {
	case "":
		return ""
	case "PAY", "PAYLOAD":
		return "PAYLOAD"
	case "R/B", "ROCKET BODY", "ROCKET":
		return "ROCKET BODY"
	case "DEB", "DEBRIS":
		return "DEBRIS"
	case "TBA":
		return "TBA"
	case "UNK", "UNKNOWN":
		return "UNKNOWN"
	default:
		return "UNKNOWN"
	}
}

// rcsSizeBucket converts a numeric radar cross-section (m^2, as published in the
// live SATCAT RCS column) into the contract's categorical rcsSize using
// CelesTrak's standard thresholds: SMALL < 0.1 m^2, MEDIUM 0.1–1.0 m^2,
// LARGE > 1.0 m^2. Blank/unparseable -> "" (=> null downstream).
func rcsSizeBucket(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v <= 0 {
		return ""
	}
	switch {
	case v < 0.1:
		return "SMALL"
	case v <= 1.0:
		return "MEDIUM"
	default:
		return "LARGE"
	}
}

// normID normalizes a NORAD id to its canonical decimal-string form: trim
// whitespace and strip any leading zeros (but keep a single "0" if that's all
// there is). Both OMM and SATCAT ids pass through this so the join keys match.
func normID(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	s = strings.TrimLeft(s, "0")
	if s == "" {
		return "0"
	}
	return s
}
