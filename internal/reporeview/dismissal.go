package reporeview

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Dismissal records that a specific Finding was explicitly judged not a
// real problem, so a later run never resurfaces it - unless the decision
// chunk it concerns has itself changed since, in which case it's a
// genuinely new situation and must be treated as new (decision 0018).
type Dismissal struct {
	FindingID    string    `json:"findingId"`
	DecisionHash string    `json:"decisionHash"`
	By           string    `json:"by"`
	When         time.Time `json:"when"`
	Why          string    `json:"why"`
}

// DismissalStore is the persisted, shared (committed, not gitignored -
// decision 0018's open question on this, resolved by the user wanting a
// durable shared review history rather than a per-machine one) record of
// every dismissed Finding.
type DismissalStore struct {
	path       string
	dismissals map[string]Dismissal
}

// LoadDismissalStore reads path, or returns an empty store if path
// doesn't exist yet (a fresh clone, or the very first review run).
func LoadDismissalStore(path string) (*DismissalStore, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &DismissalStore{path: path, dismissals: map[string]Dismissal{}}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read dismissal store: %w", err)
	}

	var list []Dismissal
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("parse dismissal store %s: %w", path, err)
	}
	byID := make(map[string]Dismissal, len(list))
	for _, d := range list {
		byID[d.FindingID] = d
	}
	return &DismissalStore{path: path, dismissals: byID}, nil
}

// IsDismissed reports whether findingID was dismissed and the decision
// chunk it concerned still has the same content (currentDecisionHash) as
// it did at dismissal time. A changed decision chunk means the context
// that made the dismissal valid no longer holds, so the finding is
// treated as new again.
func (s *DismissalStore) IsDismissed(findingID, currentDecisionHash string) bool {
	d, ok := s.dismissals[findingID]
	if !ok {
		return false
	}
	return d.DecisionHash == currentDecisionHash
}

// Dismiss records findingID as dismissed, overwriting any prior
// dismissal of the same id.
func (s *DismissalStore) Dismiss(findingID, decisionHash, by, why string, when time.Time) {
	s.dismissals[findingID] = Dismissal{
		FindingID:    findingID,
		DecisionHash: decisionHash,
		By:           by,
		When:         when,
		Why:          why,
	}
}

// Save writes the store back to its path, sorted by FindingID so the
// committed file has a stable, reviewable diff instead of map-order
// churn on every save.
func (s *DismissalStore) Save() error {
	list := make([]Dismissal, 0, len(s.dismissals))
	for _, d := range s.dismissals {
		list = append(list, d)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].FindingID < list[j].FindingID })

	raw, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal dismissal store: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create dismissal store dir: %w", err)
	}
	if err := os.WriteFile(s.path, append(raw, '\n'), 0o644); err != nil {
		return fmt.Errorf("write dismissal store: %w", err)
	}
	return nil
}

// DecisionChunkHash hashes a chunk's content, for recording and later
// comparing what a dismissal was made against.
func DecisionChunkHash(c Chunk) string {
	sum := sha256.Sum256([]byte(c.File + "\x00" + c.Section + "\x00" + c.Content))
	return hex.EncodeToString(sum[:])[:16]
}
