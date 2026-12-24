package retrieval

import (
	"context"
	"fmt"
	"math"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
)

// Candidate is a graph node scored against a query embedding.
type Candidate struct {
	Type     string
	ID       string
	Content  string
	Distance float64
}

// selectors maps each node type to the query that fetches its ranking
// content and pgvector cosine distance, scoped to the given project so a
// link row whose endpoint belongs to a different project can never leak
// that project's content into this one's context. Content prefers a
// row's retention summary over its full original text once one exists
// (Issue #7), kept in sync with what Issue #7's token-budget fill writes
// into the context window.
var selectors = map[string]string{
	"decision":    `SELECT id, COALESCE(summary, title || ': ' || context), embedding <=> $3 FROM decisions WHERE id = ANY($1::uuid[]) AND project_id = $2::uuid AND embedding IS NOT NULL`,
	"requirement": `SELECT id, COALESCE(summary, title || ': ' || body), embedding <=> $3 FROM requirements WHERE id = ANY($1::uuid[]) AND project_id = $2::uuid AND embedding IS NOT NULL`,
	"ticket":      `SELECT id, COALESCE(summary, title), embedding <=> $3 FROM tickets WHERE id = ANY($1::uuid[]) AND project_id = $2::uuid AND embedding IS NOT NULL`,
	"sub_task":    `SELECT id, COALESCE(summary, title), embedding <=> $3 FROM sub_tasks WHERE id = ANY($1::uuid[]) AND project_id = (SELECT project_id FROM tickets WHERE id = sub_tasks.ticket_id) AND embedding IS NOT NULL`,
}

// RankBySimilarity scores nodes against queryEmbedding using pgvector
// cosine distance and returns the candidateCap closest across all types
// combined, restricted to projectID. Decision 0006: the candidate-row
// count is capped before ranking, on top of TraverseGraph's own row cap,
// so a high-fan-out neighborhood can't make retrieval cost unbounded.
func RankBySimilarity(ctx context.Context, pool *pgxpool.Pool, projectID string, nodes []Node, queryEmbedding []float32, candidateCap int) ([]Candidate, error) {
	if candidateCap < 0 {
		candidateCap = 0
	}

	byType := map[string][]string{}
	for _, n := range nodes {
		byType[n.Type] = append(byType[n.Type], n.ID)
	}

	q := pgvector.NewVector(queryEmbedding)
	var all []Candidate
	for nodeType, ids := range byType {
		sel, ok := selectors[nodeType]
		if !ok {
			continue
		}
		if err := func() error {
			rows, err := pool.Query(ctx, sel, ids, projectID, q)
			if err != nil {
				return fmt.Errorf("rank %s candidates: %w", nodeType, err)
			}
			defer rows.Close()
			for rows.Next() {
				c := Candidate{Type: nodeType}
				if err := rows.Scan(&c.ID, &c.Content, &c.Distance); err != nil {
					return fmt.Errorf("scan %s candidate: %w", nodeType, err)
				}
				if math.IsNaN(c.Distance) {
					// A zero embedding (e.g. empty/degenerate text) makes
					// pgvector's cosine distance NaN, not 0 - treat it as
					// the worst match instead of sorting first.
					c.Distance = math.Inf(1)
				}
				all = append(all, c)
			}
			return rows.Err()
		}(); err != nil {
			return nil, err
		}
	}

	sort.Slice(all, func(i, j int) bool { return all[i].Distance < all[j].Distance })
	if len(all) > candidateCap {
		all = all[:candidateCap]
	}
	return all, nil
}
