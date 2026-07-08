package domain

// EstimateTokens returns a rough token count for mixed CJK/English text.
func EstimateTokens(s string) int {
	cjk := 0
	for _, r := range s {
		if (r >= 0x4E00 && r <= 0x9FFF) || (r >= 0x3400 && r <= 0x4DBF) ||
			(r >= 0x3040 && r <= 0x30FF) || (r >= 0xAC00 && r <= 0xD7AF) {
			cjk++
		}
	}
	nonCjk := len([]rune(s)) - cjk
	if cjk == 0 && nonCjk == 0 {
		return 0
	}
	return cjk + nonCjk/4 + 1
}

// EstimateMessageTokens returns the estimated token count for a message
// including its content and any embedded tool calls.
func EstimateMessageTokens(msg Message) int {
	tokens := EstimateTokens(msg.Content)
	for _, tc := range msg.ToolCalls {
		tokens += EstimateTokens(tc.Name)
		tokens += EstimateTokens(tc.Arguments)
	}
	return tokens
}
