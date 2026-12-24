package reporeview

import (
	"context"
	"fmt"
	"time"

	"conclave/internal/retrieval"
)

// candidateCount is how many top-ranked decision chunks get sent to the
// reviewer per run - decision 0018's budget-bounded retrieval, mirroring
// internal/retrieval.RankBySimilarity's own candidateCap idea (decision
// 0006) so a large decision set can't make a review call unbounded.
const candidateCount = 5

// Pipeline runs one full review: chunk the decisions, rank against diff,
// ask reviewer, filter against the dismissal store, and produce a Report.
// now is injected (not time.Now()) so a caller can make the result
// reproducible in a test.
func Pipeline(ctx context.Context, decisionsDir string, diff, commitSubject string, reviewer Reviewer, store *DismissalStore, now time.Time) (Report, error) {
	chunks, err := ChunkDecisions(decisionsDir)
	if err != nil {
		return Report{}, fmt.Errorf("chunk decisions: %w", err)
	}

	chunkByKey := make(map[string]Chunk, len(chunks))
	for _, c := range chunks {
		chunkByKey[c.File+"\x00"+c.Section] = c
	}

	ranked := RankByRelevance(retrieval.NewLocalEmbedder(), chunks, diff, candidateCount)

	rawFindings, err := reviewer.Review(ctx, diff, ranked)
	if err != nil {
		return Report{}, fmt.Errorf("review diff: %w", err)
	}

	reported := make([]ReportedFinding, 0, len(rawFindings))
	for _, f := range rawFindings {
		chunk, ok := chunkByKey[f.DecisionDoc+"\x00"+f.Section]
		var decisionHash string
		if ok {
			decisionHash = DecisionChunkHash(chunk)
		}
		dismissed := ok && store.IsDismissed(f.ID, decisionHash)
		reported = append(reported, ReportedFinding{Finding: f, Dismissed: dismissed})
	}

	return Report{
		RunAt:         now,
		CommitSubject: commitSubject,
		Findings:      reported,
	}, nil
}
