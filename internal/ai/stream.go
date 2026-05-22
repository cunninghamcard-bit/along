package ai

import (
	"context"
	"errors"
	"sync"
)

type AssistantMessageEventStream struct {
	mu       sync.Mutex
	events   chan AssistantMessageEvent
	resultCh chan AssistantMessage
	closed   bool
}

func NewAssistantMessageEventStream(buffer int) *AssistantMessageEventStream {
	if buffer < 0 {
		buffer = 0
	}
	return &AssistantMessageEventStream{
		events:   make(chan AssistantMessageEvent, buffer),
		resultCh: make(chan AssistantMessage, 1),
	}
}

func (s *AssistantMessageEventStream) Events() <-chan AssistantMessageEvent {
	return s.events
}

func (s *AssistantMessageEventStream) Push(event AssistantMessageEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.events <- event
}

func (s *AssistantMessageEventStream) CloseWithResult(message AssistantMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	s.resultCh <- message
	close(s.resultCh)
	close(s.events)
}

func (s *AssistantMessageEventStream) CloseWithError(message AssistantMessage) {
	s.CloseWithResult(message)
}

func (s *AssistantMessageEventStream) Result(ctx context.Context) (AssistantMessage, error) {
	select {
	case <-ctx.Done():
		return AssistantMessage{}, ctx.Err()
	case result, ok := <-s.resultCh:
		if !ok {
			return AssistantMessage{}, errors.New("assistant message stream closed without result")
		}
		return result, nil
	}
}
