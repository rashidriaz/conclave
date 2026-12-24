package retrieval

// EstimateTokens approximates a token count from character length.
// ponytail: chars/4 heuristic, not a real tokenizer; swap to a
// tiktoken-compatible counter if budget accuracy becomes a real
// complaint.
func EstimateTokens(text string) int {
	if text == "" {
		return 0
	}
	if n := len(text) / 4; n > 0 {
		return n
	}
	return 1
}
