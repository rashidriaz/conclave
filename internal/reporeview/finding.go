package reporeview

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// Finding is one potential contradiction, drift, or silent reversal a
// review surfaced between a diff and a decision already on record.
type Finding struct {
	ID          string // stable - see computeFindingID
	File        string // the changed file this finding is about
	DecisionDoc string // e.g. "0015-native-postgres-required-dependency.md"
	Section     string // the chunk's "## " section, e.g. "Decision"
	Description string // one-line, human-written explanation of the contradiction
}

// computeFindingID derives Finding.ID from file, decisionDoc, section and
// a normalized form of description, so a re-run against an unchanged diff
// produces the exact same id (decision 0018's requirement) - letting the
// dismissal store recognize "the same finding" across runs regardless of
// incidental wording differences an LLM call might introduce between
// calls (extra whitespace, case).
func computeFindingID(file, decisionDoc, section, description string) string {
	normalized := strings.Join(strings.Fields(strings.ToLower(description)), " ")
	sum := sha256.Sum256([]byte(file + "\x00" + decisionDoc + "\x00" + section + "\x00" + normalized))
	return hex.EncodeToString(sum[:])[:16]
}

// NewFinding returns a Finding with its ID computed from its own fields.
func NewFinding(file, decisionDoc, section, description string) Finding {
	return Finding{
		ID:          computeFindingID(file, decisionDoc, section, description),
		File:        file,
		DecisionDoc: decisionDoc,
		Section:     section,
		Description: description,
	}
}
