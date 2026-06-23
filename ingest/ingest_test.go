package main

import "testing"

func TestEncodeAlpha5(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"25544", "25544"},  // ISS, 5-digit
		{"1", "00001"},      // low id zero-padded
		{"99999", "99999"},  // last 5-digit
		{"100000", "A0000"}, // first Alpha-5
		{"123456", "C3456"}, // contract §4.1 example -> "C3456"
		{"339999", "Z9999"}, // Alpha-5 ceiling
	}
	for _, c := range cases {
		got, err := encodeAlpha5(c.in)
		if err != nil {
			t.Fatalf("encodeAlpha5(%q) error: %v", c.in, err)
		}
		if got != c.want {
			t.Errorf("encodeAlpha5(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	// Out-of-range / invalid.
	if _, err := encodeAlpha5("340000"); err == nil {
		t.Error("expected error for id 340000 (above Alpha-5 ceiling)")
	}
	if _, err := encodeAlpha5("notanumber"); err == nil {
		t.Error("expected error for non-numeric id")
	}
}

// issOMM is the contract's §2.5 example record (OMM portion).
func issOMM() OMM {
	return OMM{
		ObjectName:      "ISS (ZARYA)",
		ObjectID:        "1998-067A",
		Epoch:           "2026-06-19T13:36:09.123456",
		MeanMotion:      15.50103472,
		Eccentricity:    0.0006703,
		Inclination:     51.6400,
		RaOfAscNode:     208.0000,
		ArgOfPericenter: 130.0000,
		MeanAnomaly:     325.0000,
		BStar:           0.00010270,
		MeanMotionDot:   0.00016717,
		MeanMotionDdot:  0,
		EphemerisType:   0,
		ClassificationT: "U",
		NoradCatID:      jsonNum("25544"),
		ElementSetNo:    999,
		RevAtEpoch:      12345,
	}
}

func TestBuildTLE_WidthsAndChecksum(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   string
	}{
		{"iss-5digit", "25544"},
		{"alpha5-6digit", "123456"},
	} {
		o := issOMM()
		l1, l2, ok := buildTLE(o, tc.id)
		if !ok {
			t.Fatalf("%s: buildTLE returned ok=false", tc.name)
		}
		if len(l1) != 69 {
			t.Errorf("%s: line1 len = %d, want 69: %q", tc.name, len(l1), l1)
		}
		if len(l2) != 69 {
			t.Errorf("%s: line2 len = %d, want 69: %q", tc.name, len(l2), l2)
		}
		if l1[0] != '1' || l2[0] != '2' {
			t.Errorf("%s: line number chars wrong: %q / %q", tc.name, l1[:1], l2[:1])
		}
		// Verify the embedded checksum matches a recompute of cols 1..68.
		if got := checksum(l1[:68]); int(l1[68]-'0') != got {
			t.Errorf("%s: line1 checksum %c != computed %d", tc.name, l1[68], got)
		}
		if got := checksum(l2[:68]); int(l2[68]-'0') != got {
			t.Errorf("%s: line2 checksum %c != computed %d", tc.name, l2[68], got)
		}
	}
}

func TestBuildTLE_CatalogColumns(t *testing.T) {
	o := issOMM()
	l1, l2, _ := buildTLE(o, "123456")
	// Cols 3-7 (0-indexed 2..7) must be the Alpha-5 catalog "C3456".
	if l1[2:7] != "C3456" {
		t.Errorf("line1 cols 3-7 = %q, want C3456", l1[2:7])
	}
	if l2[2:7] != "C3456" {
		t.Errorf("line2 cols 3-7 = %q, want C3456", l2[2:7])
	}
	// Intl designator cols 10-17 (0-indexed 9..17) -> "98067A  ".
	if l1[9:17] != "98067A  " {
		t.Errorf("line1 intl designator = %q, want %q", l1[9:17], "98067A  ")
	}
	// Epoch cols 19-32 (0-indexed 18..32): 2026 -> YY=26.
	if l1[18:20] != "26" {
		t.Errorf("line1 epoch YY = %q, want 26", l1[18:20])
	}
}

func TestFormatExp(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0, " 00000+0"},
		{0.00010270, " 10270-3"}, // contract §4.3 bstar example
	}
	for _, c := range cases {
		if got := formatExp(c.in); got != c.want {
			t.Errorf("formatExp(%g) = %q, want %q", c.in, got, c.want)
		}
		if len(formatExp(c.in)) != 8 {
			t.Errorf("formatExp(%g) width != 8", c.in)
		}
	}
}

func TestDeriveFields_ISS(t *testing.T) {
	o := issOMM()
	d := deriveFields(o, nil)
	if d.OrbitShell != "LEO" {
		t.Errorf("shell = %q, want LEO", d.OrbitShell)
	}
	if d.Category != "LEO_OTHER" {
		t.Errorf("category = %q, want LEO_OTHER", d.Category)
	}
	if d.LaunchYear == nil || *d.LaunchYear != 1998 {
		t.Errorf("launchYear = %v, want 1998", d.LaunchYear)
	}
	if d.AltitudeKm == nil || *d.AltitudeKm < 400 || *d.AltitudeKm > 440 {
		t.Errorf("altitudeKm = %v, want ~421", d.AltitudeKm)
	}
	if d.PeriodMin == nil || *d.PeriodMin < 92 || *d.PeriodMin > 94 {
		t.Errorf("periodMin = %v, want ~92.9", d.PeriodMin)
	}
}

func TestCategoryRules(t *testing.T) {
	cases := []struct {
		name  string
		shell string
		want  string
	}{
		{"STARLINK-1234", "LEO", "STARLINK"},
		{"ONEWEB-0042", "LEO", "ONEWEB"},
		{"GPS BIIR-2", "MEO", "GNSS"},
		{"GALILEO 5", "MEO", "GNSS"},
		{"SOME GEO SAT", "GEO", "GEO"},
		{"MOLNIYA 3-50", "HEO", "HEO"},
		{"RANDOM LEO CUBESAT", "LEO", "LEO_OTHER"},
		{"RANDOM MEO THING", "MEO", "MEO_OTHER"},
	}
	for _, c := range cases {
		if got := category(c.name, c.shell); got != c.want {
			t.Errorf("category(%q,%q) = %q, want %q", c.name, c.shell, got, c.want)
		}
	}
}

func TestOrbitShellThresholds(t *testing.T) {
	cases := []struct {
		ecc  float64
		alt  float64
		want string
	}{
		{0.3, 500, "HEO"},     // eccentricity gate
		{0.001, 550, "LEO"},   // Starlink-ish
		{0.001, 20200, "MEO"}, // GPS-ish
		{0.0002, 35786, "GEO"},
		{0.0, 45000, "HEO"},
	}
	for _, c := range cases {
		if got := orbitShell(c.ecc, c.alt, true); got != c.want {
			t.Errorf("orbitShell(ecc=%g, alt=%g) = %q, want %q", c.ecc, c.alt, got, c.want)
		}
	}
}

func TestNormObjectType(t *testing.T) {
	cases := map[string]string{
		"PAY":         "PAYLOAD",
		"PAYLOAD":     "PAYLOAD",
		"R/B":         "ROCKET BODY",
		"ROCKET BODY": "ROCKET BODY",
		"DEB":         "DEBRIS",
		"UNK":         "UNKNOWN",
		"TBA":         "TBA",
		"":            "",
		"weird":       "UNKNOWN",
	}
	for in, want := range cases {
		if got := normObjectType(in); got != want {
			t.Errorf("normObjectType(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRcsSizeBucket(t *testing.T) {
	cases := map[string]string{
		"399.0524": "LARGE",  // ISS
		"1.0000":   "MEDIUM", // boundary inclusive
		"0.5000":   "MEDIUM",
		"0.1000":   "MEDIUM", // boundary inclusive
		"0.0500":   "SMALL",
		"":         "",
		"0":        "",
		"junk":     "",
	}
	for in, want := range cases {
		if got := rcsSizeBucket(in); got != want {
			t.Errorf("rcsSizeBucket(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormID(t *testing.T) {
	cases := map[string]string{
		"25544":   "25544",
		" 00123 ": "123",
		"0":       "0",
		"000":     "0",
		"":        "",
		"100000":  "100000",
	}
	for in, want := range cases {
		if got := normID(in); got != want {
			t.Errorf("normID(%q) = %q, want %q", in, got, want)
		}
	}
}
