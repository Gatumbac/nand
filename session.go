package nand

import "context"

type Session struct {
	agent    *Agent
	messages []Message
	turns    int
	usage    Usage
	costUSD  float64
}

func (a *Agent) NewSession() *Session {
	return &Session{agent: a}
}

func (s *Session) Send(ctx context.Context, prompt string) (RunResult, error) {
	history := make([]Message, len(s.messages), len(s.messages)+1)
	copy(history, s.messages)
	history = append(history, Message{Role: RoleUser, Content: prompt})

	res, err := s.agent.runMessages(ctx, history)
	s.turns += res.Turns
	s.usage = addUsage(s.usage, res.Usage)
	s.costUSD += res.CostUSD
	if err == nil {
		s.messages = res.Messages
	}
	return res, err
}

func (s *Session) Reset() {
	s.messages = nil
	s.turns = 0
	s.usage = Usage{}
	s.costUSD = 0
}

func (s *Session) Messages() []Message {
	out := make([]Message, len(s.messages))
	copy(out, s.messages)
	return out
}

func (s *Session) Turns() int {
	return s.turns
}

func (s *Session) Usage() Usage {
	return s.usage
}

func (s *Session) CostUSD() float64 {
	return s.costUSD
}
