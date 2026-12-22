package retrieval

import (
	"context"
	"fmt"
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
// content and pgvector cosine distance. Content is the column(s) actually
// shown to the agent, kept in sync with what Issue #7's token-budget fill
// writes into the context window.
var selectors = map[string]string{
	"decision":    `SELECT id, title || ': ' || context, embedding <=> $2 FROM decisions WHERE id = ANY($1::uuid[]) AND embedding IS NOT NULL`,
	"requirement": `SELECT id, title || ': ' || body, embedding <=> $2 FROM requirements WHERE id = ANY($1::uuid[]) AND embedding IS NOT NULL`,
	"ticket":      `SELECT id, title, embedding <=> $2 FROM tickets WHERE id = ANY($1::uuid[]) AND embedding IS NOT NULL`,
	"sub_task":    `SELECT id, title, embedding <=> $2 FROM sub_tasks WHERE id = ANY($1::uuid[]) AND embedding IS NOT NULL`,
}

// RankBySimilarity scores nodes against queryEmbedding using pgvector
// cosine distance and returns the candidateCap closest across all types
// combined. Decision 0006: the candidate-row count is capped before
// ranking, on top of TraverseGraph's own row cap, so a high-fan-out
// neighborhood can't make retrieval cost unbounded.
func RankBySimilarity(ctx context.Context, pool *pgxpool.Pool, nodes []Node, queryEmbedding []float32, candidateCap int) ([]Candidate, error) {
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
			rows, err := pool.Query(ctx, sel, ids, q)
			if err != nil {
				return fmt.Errorf("rank %s candidates: %w", nodeType, err)
			}
			defer rows.Close()
			for rows.Next() {
				c := Candidate{Type: nodeType}
				if err := rows.Scan(&c.ID, &c.Content, &c.Distance); err != nil {
					return fmt.Errorf("scan %s candidate: %w", nodeType, err)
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
