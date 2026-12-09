package main

import (
	"crypto/rand"
	"errors"
	"math/big"
	"sync"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

type Link struct {
	Original string `json:"original"`
	Clicks   int    `json:"clicks"`
}

type Store struct {
	mu    sync.RWMutex
	links map[string]*Link
}

func NewStore() *Store {
	return &Store{
		links: make(map[string]*Link),
	}
}

func generateCode(length int) (string, error) {
	code := make([]byte, length)
	max := big.NewInt(int64(len(charset)))

	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		code[i] = charset[num.Int64()]
	}

	return string(code), nil
}

func (s *Store) Shorten(original string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// try a few times in case we hit a duplicate code
	for i := 0; i < 5; i++ {
		code, err := generateCode(6)
		if err != nil {
			return "", err
		}

		if _, exists := s.links[code]; !exists {
			s.links[code] = &Link{Original: original}
			return code, nil
		}
	}

	return "", errors.New("could not generate unique short code")
}

func (s *Store) Resolve(code string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	link, ok := s.links[code]
	if !ok {
		return "", false
	}

	link.Clicks++
	return link.Original, true
}

func (s *Store) GetStats(code string) (Link, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	link, ok := s.links[code]
	if !ok {
		return Link{}, false
	}

	// return by value so caller can't mutate map data outside the lock
	return *link, true
}