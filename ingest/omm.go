package main

// OMM is one element-set record as published by CelesTrak's
// gp.php?GROUP=active&FORMAT=json endpoint.
//
// CelesTrak emits every numeric value as a JSON number and every id/string as a
// JSON string. We mirror that, with one exception that matters for 6-digit
// safety: NORAD_CAT_ID is decoded as json.Number (see CatalogNumber) so we can
// render it as a lossless decimal string regardless of magnitude.
//
// Field names use the OMM/CCSDS keys exactly as CelesTrak publishes them.
type OMM struct {
	ObjectName      string  `json:"OBJECT_NAME"`
	ObjectID        string  `json:"OBJECT_ID"` // COSPAR intl designator, e.g. "1998-067A"
	Epoch           string  `json:"EPOCH"`     // ISO-8601 UTC, no trailing Z
	MeanMotion      float64 `json:"MEAN_MOTION"`
	Eccentricity    float64 `json:"ECCENTRICITY"`
	Inclination     float64 `json:"INCLINATION"`
	RaOfAscNode     float64 `json:"RA_OF_ASC_NODE"`
	ArgOfPericenter float64 `json:"ARG_OF_PERICENTER"`
	MeanAnomaly     float64 `json:"MEAN_ANOMALY"`
	EphemerisType   int     `json:"EPHEMERIS_TYPE"`
	ClassificationT string  `json:"CLASSIFICATION_TYPE"`
	NoradCatID      jsonNum `json:"NORAD_CAT_ID"` // string-safe; may exceed 99999
	ElementSetNo    int     `json:"ELEMENT_SET_NO"`
	RevAtEpoch      float64 `json:"REV_AT_EPOCH"`
	BStar           float64 `json:"BSTAR"`
	MeanMotionDot   float64 `json:"MEAN_MOTION_DOT"`
	MeanMotionDdot  float64 `json:"MEAN_MOTION_DDOT"`
}

// jsonNum decodes a JSON number-or-string into its raw textual form. CelesTrak
// publishes NORAD_CAT_ID as a number today, but the artifact must keep ids as
// strings end to end (and be safe past 99999). Storing the raw token avoids any
// float64 round-tripping of large integers.
type jsonNum string

func (n *jsonNum) UnmarshalJSON(b []byte) error {
	s := string(b)
	// Strip surrounding quotes if CelesTrak ever switches to a string form.
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	*n = jsonNum(s)
	return nil
}

func (n jsonNum) String() string { return string(n) }
