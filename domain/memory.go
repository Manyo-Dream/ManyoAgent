// Package domain defines the core domain types for agent communication.
package domain

type Memory struct {
	Messages   []Message
	MaxHistory int
	MaxTokens  int
}

func (m *Memory) Add(msg Message) {
	m.Messages = append(m.Messages, msg)
	m.trimByTokens()
	if m.MaxHistory > 0 && len(m.Messages) > m.MaxHistory {
		keep := m.Messages[0]
		m.Messages = append([]Message{keep}, m.Messages[len(m.Messages)-m.MaxHistory:]...)
	}
}

func (m *Memory) All() []Message {
	return m.Messages
}

func (m *Memory) TotalTokens() int {
	total := 0
	for _, msg := range m.Messages {
		total += EstimateMessageTokens(msg)
	}
	return total
}

func (m *Memory) trimByTokens() {
	if m.MaxTokens <= 0 {
		return
	}
	for m.TotalTokens() > m.MaxTokens && len(m.Messages) > 1 {
		keep := m.Messages[0]
		nonSys := m.Messages[1:]
		if len(nonSys) <= 1 {
			return
		}
		dropCount := 1
		if len(nonSys) > 2 {
			dropCount = len(nonSys) / 4
		}
		if dropCount < 1 {
			dropCount = 1
		}
		m.Messages = append([]Message{keep}, nonSys[dropCount:]...)
	}
}
