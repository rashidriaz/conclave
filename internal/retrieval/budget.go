package retrieval

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ContextItem is one piece of content placed in the assembled context
// window.
type ContextItem struct {
	Type    string
	ID      string
	Content string
	Tokens  int
}

// AssembleParams configures one call to AssembleContext.
type AssembleParams struct {
	ProjectID    string
	SeedType     string
	SeedID       string
	Query        string
	MaxHops      int
	RowCap       int
	CandidateCap int
	TokenBudget  int
	Embedder     Embedder
}

// AssembleContext builds the context window for a run: every project
// playbook first, in full (Issue #8's "playbook selection feeds full
// content up front to the main agent"), then graph-traversal and
// similarity-ranked candidates greedily filled by rank until TokenBudget
// runs out.
func AssembleContext(ctx context.Context, pool *pgxpool.Pool, p AssembleParams) ([]ContextItem, error) {
	budget := p.TokenBudget
	var items []ContextItem

	playbooks, err := loadPlaybooks(ctx, pool, p.ProjectID)
	if err != nil {
		return nil, err
	}
	for _, pb := range playbooks {
		if pb.Tokens > budget {
			continue
		}
		items = append(items, pb)
		budget -= pb.Tokens
	}
	if budget <= 0 {
		return items, nil
	}

	nodes, err := TraverseGraph(ctx, pool, p.ProjectID, p.SeedType, p.SeedID, p.MaxHops, p.RowCap)
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		return items, nil
	}

	candidates, err := RankBySimilarity(ctx, pool, p.ProjectID, nodes, p.Embedder.Embed(p.Query), p.CandidateCap)
	if err != nil {
		return nil, err
	}

	for _, c := range candidates {
		tokens := EstimateTokens(c.Content)
		if tokens > budget {
			continue
		}
		items = append(items, ContextItem{Type: c.Type, ID: c.ID, Content: c.Content, Tokens: tokens})
		budget -= tokens
	}

	return items, nil
}

func loadPlaybooks(ctx context.Context, pool *pgxpool.Pool, projectID string) ([]ContextItem, error) {
	rows, err := pool.Query(ctx,
		`SELECT id, title || ': ' || body FROM playbooks WHERE project_id = $1::uuid ORDER BY created_at`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("load playbooks: %w", err)
	}
	defer rows.Close()

	var items []ContextItem
	for rows.Next() {
		var it ContextItem
		it.Type = "playbook"
		if err := rows.Scan(&it.ID, &it.Content); err != nil {
			return nil, fmt.Errorf("scan playbook: %w", err)
		}
		it.Tokens = EstimateTokens(it.Content)
		items = append(items, it)
	}
	return items, rows.Err()
}
