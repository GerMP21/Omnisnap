// Package kbassets ships the knowledge base (SPEC-triage.md §1): one JSON
// file per expected-difference entry. internal/triage reads them; each names
// a matching rule written in Go (internal/triage/kbrules.go) and carries its
// thresholds, its texts and the engines it was validated on.
package kbassets

import "embed"

// Files holds K*.json.
//
//go:embed *.json
var Files embed.FS
