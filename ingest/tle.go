package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// alpha5Alphabet maps high-digit pairs 10..33 to single letters, omitting I and O
// (docs/ARCHITECTURE.md §4.2). Index 0 -> 10, ..., index 23 -> 33.
const alpha5Alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ"

// encodeAlpha5 encodes a decimal NORAD id string into its 5-character TLE
// catalog field. Ids < 100000 are zero-padded to 5 digits; ids 100000..339999
// use the letter+4digit Alpha-5 form. Out-of-range ids return an error so the
// caller can omit the convenience TLE rather than emit garbage.
func encodeAlpha5(idDecimal string) (string, error) {
	n, err := strconv.Atoi(strings.TrimSpace(idDecimal))
	if err != nil || n < 0 {
		return "", fmt.Errorf("invalid NORAD id %q", idDecimal)
	}
	if n < 100000 {
		return fmt.Sprintf("%05d", n), nil
	}
	high := n / 10000 // 10..33
	low := n % 10000
	if high < 10 || high > 33 {
		return "", fmt.Errorf("NORAD id %d out of Alpha-5 range (100000..339999)", n)
	}
	return fmt.Sprintf("%c%04d", alpha5Alphabet[high-10], low), nil
}

// buildTLE synthesizes the two 69-char TLE lines for an OMM record using the
// exact column layout in docs/ARCHITECTURE.md §4.3, with an Alpha-5-encoded
// catalog number and a valid mod-10 checksum on each line. These are the
// optional convenience fields (§2.4); the frontend builds its own TLEs.
//
// Returns ("", "", nil) — no error, empty lines — when the record can't be
// represented (e.g. id out of Alpha-5 range or an unparseable epoch); callers
// then omit the convenience pair for that object.
func buildTLE(o OMM, idDecimal string) (l1, l2 string, ok bool) {
	cat, err := encodeAlpha5(idDecimal)
	if err != nil {
		return "", "", false
	}
	epochField, err := epochYYDDD(o.Epoch)
	if err != nil {
		return "", "", false
	}

	// ---- Line 1 ----
	// Build as a rune slice of 68 content chars (cols 1..68), then checksum at 69.
	intl := formatIntlDesignatorTLE(o.ObjectID) // cols 10-17 (8 chars)

	var b1 strings.Builder
	b1.WriteString("1 ")                                                  // col 1-2
	b1.WriteString(cat)                                                   // col 3-7  (5)
	b1.WriteByte(classChar(o.ClassificationT))                            // col 8
	b1.WriteByte(' ')                                                     // col 9
	b1.WriteString(intl)                                                  // col 10-17 (8)
	b1.WriteByte(' ')                                                     // col 18
	b1.WriteString(epochField)                                            // col 19-32 (14)
	b1.WriteByte(' ')                                                     // col 33
	b1.WriteString(formatMMDot(o.MeanMotionDot))                          // col 34-43 (10)
	b1.WriteByte(' ')                                                     // col 44
	b1.WriteString(formatExp(o.MeanMotionDdot))                           // col 45-52 (8)
	b1.WriteByte(' ')                                                     // col 53
	b1.WriteString(formatExp(o.BStar))                                    // col 54-61 (8)
	b1.WriteByte(' ')                                                     // col 62
	b1.WriteString(strconv.Itoa(o.EphemerisType))                         // col 63
	b1.WriteByte(' ')                                                     // col 64
	b1.WriteString(fmt.Sprintf("%4d", clampInt(o.ElementSetNo, 0, 9999))) // col 65-68 (4)
	line1 := b1.String()
	if len(line1) != 68 {
		return "", "", false
	}
	l1 = line1 + strconv.Itoa(checksum(line1))

	// ---- Line 2 ----
	var b2 strings.Builder
	b2.WriteString("2 ")                                                                  // col 1-2
	b2.WriteString(cat)                                                                   // col 3-7 (5)
	b2.WriteByte(' ')                                                                     // col 8
	b2.WriteString(formatAngle(o.Inclination))                                            // col 9-16 (8)
	b2.WriteByte(' ')                                                                     // col 17
	b2.WriteString(formatAngle(o.RaOfAscNode))                                            // col 18-25 (8)
	b2.WriteByte(' ')                                                                     // col 26
	b2.WriteString(formatEcc(o.Eccentricity))                                             // col 27-33 (7)
	b2.WriteByte(' ')                                                                     // col 34
	b2.WriteString(formatAngle(o.ArgOfPericenter))                                        // col 35-42 (8)
	b2.WriteByte(' ')                                                                     // col 43
	b2.WriteString(formatAngle(o.MeanAnomaly))                                            // col 44-51 (8)
	b2.WriteByte(' ')                                                                     // col 52
	b2.WriteString(formatMeanMotion(o.MeanMotion))                                        // col 53-63 (11)
	b2.WriteString(fmt.Sprintf("%5d", clampInt(int(math.Round(o.RevAtEpoch)), 0, 99999))) // col 64-68 (5)
	line2 := b2.String()
	if len(line2) != 68 {
		return "", "", false
	}
	l2 = line2 + strconv.Itoa(checksum(line2))

	return l1, l2, true
}

// classChar returns the single classification character, defaulting to 'U'.
func classChar(s string) byte {
	s = strings.TrimSpace(s)
	if s == "" {
		return 'U'
	}
	return s[0]
}

// formatIntlDesignatorTLE converts "1998-067A" -> "98067A  " (cols 10-17, 8
// chars, left-justified, blank-padded). The TLE form is the 2-digit year + the
// launch number + piece, with the dash removed.
func formatIntlDesignatorTLE(objectID string) string {
	s := strings.TrimSpace(objectID)
	if len(s) < 4 {
		return "        " // 8 blanks
	}
	// Year: last two digits of the 4-digit prefix.
	yy := ""
	if y, err := strconv.Atoi(s[:4]); err == nil {
		yy = fmt.Sprintf("%02d", y%100)
	}
	// Remainder after "YYYY-": launch number + piece.
	rest := ""
	if len(s) > 5 && s[4] == '-' {
		rest = s[5:]
	}
	field := yy + rest
	if len(field) > 8 {
		field = field[:8]
	}
	return field + strings.Repeat(" ", 8-len(field))
}

// epochYYDDD formats an OMM EPOCH (ISO-8601 UTC, no Z) as "YYDDD.DDDDDDDD"
// (cols 19-32, 14 chars). DDD.DDDDDDDD is the fractional day-of-year with Jan 1
// 00:00 UTC = day 1.0.
func epochYYDDD(epoch string) (string, error) {
	t, err := parseEpoch(epoch)
	if err != nil {
		return "", err
	}
	t = t.UTC()
	yy := t.Year() % 100
	yearStart := time.Date(t.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	dayOfYear := t.Sub(yearStart).Seconds()/secsDay + 1.0 // 1-based
	// "%05d" for YY won't fit; YY is two digits, DOY is "DDD.DDDDDDDD".
	s := fmt.Sprintf("%02d%012.8f", yy, dayOfYear)
	if len(s) != 14 {
		return "", fmt.Errorf("epoch field wrong width: %q", s)
	}
	return s, nil
}

// parseEpoch parses CelesTrak's OMM EPOCH which is ISO-8601 UTC without a
// trailing Z, with variable fractional-second precision. We try a few layouts.
func parseEpoch(epoch string) (time.Time, error) {
	epoch = strings.TrimSpace(epoch)
	epoch = strings.TrimSuffix(epoch, "Z")
	layouts := []string{
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, epoch); err == nil {
			return t.UTC(), nil
		}
	}
	// Last resort: RFC3339 (with Z/offset).
	if t, err := time.Parse(time.RFC3339Nano, epoch); err == nil {
		return t.UTC(), nil
	}
	return time.Time{}, fmt.Errorf("unparseable epoch %q", epoch)
}

// formatMMDot formats the first derivative of mean motion (ndot) for cols 34-43
// (10 chars): sign + leading-dot, no integer part, e.g. " .00016717" or
// "-.00016717". The OMM value is already ndot (not ndot/2) per the contract; TLE
// line 1 carries ndot/2.
func formatMMDot(v float64) string {
	half := v / 2.0
	sign := " "
	if half < 0 {
		sign = "-"
		half = -half
	}
	// 8 fractional digits, drop the leading "0".
	s := fmt.Sprintf("%.8f", half) // e.g. "0.00016717"
	s = strings.TrimPrefix(s, "0") // ".00016717"
	if len(s) > 9 {                // safety: cap to 9 (dot + 8 digits)
		s = s[:9]
	}
	for len(s) < 9 {
		s += "0"
	}
	return sign + s
}

// formatExp formats a value in TLE "assumed-decimal exponential" notation for
// cols 45-52 / 54-61 (8 chars): sign, 5-digit mantissa (implied leading "0."),
// exponent sign, one exponent digit. 0 -> " 00000+0".
func formatExp(v float64) string {
	if v == 0 {
		return " 00000+0"
	}
	sign := " "
	if v < 0 {
		sign = "-"
		v = -v
	}
	// Normalize so mantissa is in [0.1, 1): v = m * 10^exp, 0.1 <= m < 1.
	exp := 0
	for v >= 1.0 {
		v /= 10.0
		exp++
	}
	for v < 0.1 {
		v *= 10.0
		exp--
	}
	mant := int(math.Round(v * 100000)) // 5 digits
	if mant >= 100000 {                 // rounding pushed to 1.0
		mant = 10000
		exp++
	}
	expSign := "+"
	if exp < 0 {
		expSign = "-"
		exp = -exp
	}
	if exp > 9 {
		exp = 9
	}
	return fmt.Sprintf("%s%05d%s%d", sign, mant, expSign, exp)
}

// formatAngle formats a 0..360 (or 0..180) degree value as "NNN.NNNN" right-
// justified to 8 chars (cols 9-16, 18-25, 35-42, 44-51).
func formatAngle(v float64) string {
	v = math.Mod(v, 360.0)
	if v < 0 {
		v += 360.0
	}
	return fmt.Sprintf("%8.4f", v)
}

// formatEcc formats eccentricity as 7 digits with an implied leading "0."
// (cols 27-33). 0.0006703 -> "0006703".
func formatEcc(e float64) string {
	if e < 0 {
		e = 0
	}
	if e >= 1 {
		e = 0.9999999
	}
	n := int(math.Round(e * 1e7))
	if n > 9999999 {
		n = 9999999
	}
	return fmt.Sprintf("%07d", n)
}

// formatMeanMotion formats mean motion as "NN.NNNNNNNN" right-justified to 11
// chars (cols 53-63).
func formatMeanMotion(mm float64) string {
	if mm < 0 {
		mm = 0
	}
	return fmt.Sprintf("%11.8f", mm)
}

// checksum computes the TLE mod-10 checksum over a 68-char line: sum of digits,
// each '-' counts as 1, everything else 0; result mod 10.
func checksum(line string) int {
	sum := 0
	for _, c := range line {
		switch {
		case c >= '0' && c <= '9':
			sum += int(c - '0')
		case c == '-':
			sum++
		}
	}
	return sum % 10
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
