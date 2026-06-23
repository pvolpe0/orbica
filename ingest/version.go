package main

// Build/identity constants for the ingester. These mirror the artifact schema
// version and are surfaced in meta.generator and the outbound User-Agent so
// CelesTrak (and us) can identify the client per their usage policy.
const (
	// SchemaVersion is the catalog.json contract version (docs/ARCHITECTURE.md §2.2).
	SchemaVersion = "1.0.0"

	// GeneratorName is written to meta.generator and used as the User-Agent.
	GeneratorName = "orbica-ingest/1.0.0"

	// UserAgent is the descriptive User-Agent sent to CelesTrak (etiquette §6).
	// CelesTrak asks for a descriptive UA with a contact/repo URL.
	UserAgent = "orbica-ingest/1.0.0 (+https://github.com/pvolpe0/orbica)"
)
