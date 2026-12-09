package store

import (
	"context"
	"sync"
)

type memoryStore struct {
	mu     sync.RWMutex
	byID   map[string]*User
	byName map[string]string
}

func NewMemory() Store {
	return &memoryStore{byID: map[string]*User{}, byName: map[string]string{}}
}

func (s *memoryStore) Create(_ context.Context, u *User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u.UsernameKey = Key(u.Username)
	if _, ok := s.byName[u.UsernameKey]; ok {
		return ErrExists
	}
	cp := *u
	s.byID[u.ID] = &cp
	s.byName[u.UsernameKey] = u.ID
	return nil
}

func (s *memoryStore) ByUsername(_ context.Context, username string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.byName[Key(username)]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *s.byID[id]
	return &cp, nil
}

func (s *memoryStore) ByID(_ context.Context, id string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (s *memoryStore) Upsert(_ context.Context, u *User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u.UsernameKey = Key(u.Username)
	if id, ok := s.byName[u.UsernameKey]; ok {
		cur := s.byID[id]
		cur.Username, cur.DisplayName, cur.PasswordHash, cur.Role = u.Username, u.DisplayName, u.PasswordHash, u.Role
		return nil
	}
	cp := *u
	s.byID[u.ID] = &cp
	s.byName[u.UsernameKey] = u.ID
	return nil
}
