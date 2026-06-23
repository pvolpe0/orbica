package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// GCAT (Jonathan McDowell's General Catalog of Artificial Space Objects)
// enrichment. SATCAT gives us country/type/status; GCAT adds the physical and
// organizational data it lacks: mass, manufacturer, and a resolved operator
// (owner) NAME rather than a code. CC-BY — cite GCAT in ATTRIBUTION.md.
//
// We use the full object table (currentcat.tsv is empty upstream) and the orgs
// table to resolve Owner/Manufacturer codes (e.g. "SPX" -> "SpaceX").
const (
	gcatSatcatURL = "https://planet4589.org/space/gcat/tsv/cat/satcat.tsv"
	gcatOrgsURL   = "https://planet4589.org/space/gcat/tsv/tables/orgs.tsv"
)

// GcatEntry is the subset of GCAT we surface, resolved to human-readable names.
type GcatEntry struct {
	Operator     string  // resolved Owner org name (e.g. "SpaceX")
	Manufacturer string  // resolved Manufacturer org name
	MassKg       float64 // best available mass (Tot > Dry > generic), 0 if unknown
	HasMass      bool
}

// fetchGCAT loads + parses the GCAT enrichment. It is NEVER fatal: any network
// or parse failure logs a warning and yields an empty map, so the artifact still
// builds with SATCAT enrichment. File overrides (opts.gcatFile/orgsFile) let CI
// and offline reruns skip the network.
func fetchGCAT(ctx context.Context, client *fetchClient, opts options) map[string]GcatEntry {
	empty := map[string]GcatEntry{}

	orgsRaw, err := loadSource(ctx, client, opts.orgsFile, gcatOrgsURL, opts.cacheDir, "gcat-orgs.tsv")
	var orgs map[string]string
	if err != nil {
		logf("GCAT orgs unavailable (%v); names will fall back to codes", err)
	} else if orgs, err = parseOrgs(orgsRaw); err != nil {
		logf("GCAT orgs parse failed (%v); names will fall back to codes", err)
		orgs = nil
	}

	gcatRaw, err := loadSource(ctx, client, opts.gcatFile, gcatSatcatURL, opts.cacheDir, "gcat-satcat.tsv")
	if err != nil {
		logf("GCAT catalog unavailable (%v); skipping GCAT enrichment", err)
		return empty
	}
	gcat, err := parseGCAT(gcatRaw, orgs)
	if err != nil {
		logf("GCAT catalog parse failed (%v); skipping GCAT enrichment", err)
		return empty
	}
	logf("GCAT entries: %d (orgs resolved: %d)", len(gcat), len(orgs))
	return gcat
}

// loadSource reads from a file override, or fetches a URL once (caching the raw
// pull when cacheDir is set).
func loadSource(ctx context.Context, client *fetchClient, file, url, cacheDir, cacheName string) ([]byte, error) {
	if file != "" {
		logf("reading %s from file: %s", cacheName, file)
		return os.ReadFile(file)
	}
	logf("fetching %s", url)
	raw, err := client.get(ctx, url)
	if err == nil {
		saveCache(cacheDir, cacheName, raw)
	}
	return raw, err
}

// parseOrgs parses orgs.tsv into a code -> display-name map (ShortName, falling
// back to Name). Used to resolve Owner/Manufacturer codes to readable names.
func parseOrgs(raw []byte) (map[string]string, error) {
	t, err := gcatRows(raw)
	if err != nil {
		return nil, fmt.Errorf("orgs: %w", err)
	}
	codeI, ok := t.header["Code"]
	if !ok {
		return nil, fmt.Errorf("orgs.tsv missing Code column")
	}
	shortI, hasShort := t.header["ShortName"]
	nameI, hasName := t.header["Name"]

	out := make(map[string]string, 8000)
	for _, f := range t.data {
		code := strings.TrimSpace(field(f, codeI))
		if code == "" {
			continue
		}
		name := ""
		if hasShort {
			name = clean(field(f, shortI))
		}
		if name == "" && hasName {
			name = clean(field(f, nameI))
		}
		if name != "" {
			out[code] = name
		}
	}
	return out, nil
}

// parseGCAT parses satcat.tsv into a map keyed by the decimal-string NORAD id
// (the Satcat column), resolving org codes via orgs (may be nil).
func parseGCAT(raw []byte, orgs map[string]string) (map[string]GcatEntry, error) {
	t, err := gcatRows(raw)
	if err != nil {
		return nil, fmt.Errorf("satcat.tsv: %w", err)
	}
	satI, ok := t.header["Satcat"]
	if !ok {
		return nil, fmt.Errorf("gcat satcat.tsv missing Satcat column")
	}
	ownerI := t.header["Owner"]
	manI := t.header["Manufacturer"]
	massI := t.header["Mass"]
	dryI := t.header["DryMass"]
	totI := t.header["TotMass"]

	resolve := func(code string) string {
		code = clean(code)
		if code == "" {
			return ""
		}
		if orgs != nil {
			if n, ok := orgs[code]; ok {
				return n
			}
		}
		return code
	}

	out := make(map[string]GcatEntry, 70000)
	for _, f := range t.data {
		id := normID(field(f, satI))
		if id == "" || id == "0" {
			continue
		}
		// Catalog can list multiple pieces per Satcat; keep the first (primary).
		if _, exists := out[id]; exists {
			continue
		}
		mass, hasMass := gcatMass(field(f, totI), field(f, dryI), field(f, massI))
		out[id] = GcatEntry{
			Operator:     resolve(field(f, ownerI)),
			Manufacturer: resolve(field(f, manI)),
			MassKg:       mass,
			HasMass:      hasMass,
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("parsed to zero entries")
	}
	return out, nil
}

// gcatMass picks the best available mass (Total > Dry > generic), parsing GCAT's
// space-padded numeric cells. Returns (kg, ok).
func gcatMass(tot, dry, mass string) (float64, bool) {
	for _, s := range []string{tot, dry, mass} {
		if v, ok := parseMass(s); ok {
			return v, true
		}
	}
	return 0, false
}

func parseMass(s string) (float64, bool) {
	s = strings.TrimRight(clean(s), "?:*")
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v <= 0 {
		return 0, false
	}
	return v, true
}

// clean trims whitespace and treats GCAT's "-" placeholder as empty.
func clean(s string) string {
	s = strings.TrimSpace(s)
	if s == "-" {
		return ""
	}
	return s
}

// gcatTable is a parsed GCAT TSV: a header name->index map and tab-split rows.
type gcatTable struct {
	header map[string]int
	data   [][]string
}

// gcatRows parses a GCAT TSV. The first line is the header ("#JCAT\tSatcat\t…");
// any further '#' lines are comments (e.g. "# Updated …"). Fields are tab-split.
func gcatRows(raw []byte) (gcatTable, error) {
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 0, 1<<20), 16<<20) // GCAT rows can be long
	var header map[string]int
	var data [][]string
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			if header == nil {
				cols := strings.Split(strings.TrimPrefix(line, "#"), "\t")
				header = make(map[string]int, len(cols))
				for i, c := range cols {
					header[strings.TrimSpace(c)] = i
				}
			}
			continue
		}
		data = append(data, strings.Split(line, "\t"))
	}
	if err := sc.Err(); err != nil {
		return gcatTable{}, err
	}
	if header == nil {
		return gcatTable{}, fmt.Errorf("no header row")
	}
	return gcatTable{header: header, data: data}, nil
}

func field(f []string, i int) string {
	if i < 0 || i >= len(f) {
		return ""
	}
	return f[i]
}
