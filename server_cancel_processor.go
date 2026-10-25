package rpc

import (
	"context"
	"fmt"
	"sync"
)

type CancelProcessor struct {
	mu        sync.Mutex
	cancelers map[string]context.CancelFunc
}

func newRpcCancelProcessor() *CancelProcessor {
	return &CancelProcessor{
		cancelers: make(map[string]context.CancelFunc),
	}
}

func (s *CancelProcessor) Cancel(requestId string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn, ok := s.cancelers[requestId]
	if !ok {
		return "", nil
	}
	fn()
	delete(s.cancelers, requestId)
	return fmt.Sprintf("request %s canceled", requestId), nil
}
func (s *CancelProcessor) Register(requestId string, cancel context.CancelFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cancelers[requestId] = cancel
}
func (s *CancelProcessor) Unregister(requestId string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.cancelers, requestId)
}
