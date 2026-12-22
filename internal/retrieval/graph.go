package retrieval

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Node identifies one entity in the document graph.
type Node struct {
	Type string
	ID   string
}

// TraverseGraph returns every node reachable from (seedType, seedID)
// within maxHops of links, excluding the seed itself, capped at rowCap
// rows. Links are undirected for traversal: a hop can cross a link in
// either direction, so a cycle can revisit the seed at a later hop - the
// final filter excludes it by identity, not just at hop 0. Decision 0006:
// a bounded-hop recursive CTE over the relational links table, not a
// graph database; the row cap keeps a high-fan-out neighborhood from
// making retrieval cost unbounded as the corpus grows.
func TraverseGraph(ctx context.Context, pool *pgxpool.Pool, projectID, seedType, seedID string, maxHops, rowCap int) ([]Node, error) {
	rows, err := pool.Query(ctx, `
		WITH RECURSIVE graph(node_type, node_id, hop) AS (
			SELECT $2::text, $3::uuid, 0
			UNION
			SELECT
				CASE WHEN l.src_type = g.node_type AND l.src_id = g.node_id THEN l.dst_type ELSE l.src_type END,
				CASE WHEN l.src_type = g.node_type AND l.src_id = g.node_id THEN l.dst_id ELSE l.src_id END,
				g.hop + 1
			FROM links l
			JOIN graph g
			  ON (l.src_type = g.node_type AND l.src_id = g.node_id)
			  OR (l.dst_type = g.node_type AND l.dst_id = g.node_id)
			WHERE g.hop < $4 AND l.project_id = $1::uuid
		)
		SELECT DISTINCT node_type, node_id FROM graph
		WHERE NOT (node_type = $2::text AND node_id = $3::uuid)
		LIMIT $5`,
		projectID, seedType, seedID, maxHops, rowCap,
	)
	if err != nil {
		return nil, fmt.Errorf("traverse graph: %w", err)
	}
	defer rows.Close()

	var nodes []Node
	for rows.Next() {
		var n Node
		if err := rows.Scan(&n.Type, &n.ID); err != nil {
			return nil, fmt.Errorf("scan graph node: %w", err)
		}
		nodes = append(nodes, n)
	}
	return nodes, rows.Err()
}
