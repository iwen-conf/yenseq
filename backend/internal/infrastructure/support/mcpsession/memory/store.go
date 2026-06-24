package memory

import (
	"context"
	"strings"
	"sync"
	"time"

	sessionService "cloudpsi-backend/internal/usecase/mcpsession"
)

type Store struct {
	mu       sync.Mutex
	sessions map[string]*sessionService.StoredSession
}

func NewStore() *Store {
	return &Store{sessions: map[string]*sessionService.StoredSession{}}
}

func (s *Store) Create(_ context.Context, session *sessionService.StoredSession) error {
	if s == nil || session == nil {
		return sessionService.ErrSessionStoreMissing
	}
	id := strings.TrimSpace(session.ID)
	if id == "" {
		return sessionService.ErrSessionIDRequired
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[id] = cloneSession(session)
	return nil
}

func (s *Store) Get(_ context.Context, id string) (*sessionService.StoredSession, error) {
	if s == nil {
		return nil, sessionService.ErrSessionStoreMissing
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, sessionService.ErrSessionIDRequired
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[id]
	if !ok {
		return nil, nil
	}
	return cloneSession(session), nil
}

func (s *Store) UpdateAccessToken(_ context.Context, id string, token string, expiresAt time.Time) (*sessionService.StoredSession, error) {
	if s == nil {
		return nil, sessionService.ErrSessionStoreMissing
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, sessionService.ErrSessionIDRequired
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[id]
	if !ok {
		return nil, nil
	}
	session.AccessToken = strings.TrimSpace(token)
	session.AccessTokenExpiresAt = expiresAt
	return cloneSession(session), nil
}

func (s *Store) Delete(_ context.Context, id string) error {
	if s == nil {
		return sessionService.ErrSessionStoreMissing
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, strings.TrimSpace(id))
	return nil
}

func cloneSession(session *sessionService.StoredSession) *sessionService.StoredSession {
	if session == nil {
		return nil
	}
	copy := *session
	return &copy
}
