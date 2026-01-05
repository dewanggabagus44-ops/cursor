package todo

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrNotFound = errors.New("todo not found")
	ErrInvalid  = errors.New("invalid input")
)

type Store interface {
	Create(title string) (Todo, error)
	List() ([]Todo, error)
	Get(id int64) (Todo, error)
	Update(id int64, patch Patch) (Todo, error)
	Delete(id int64) error
}

type Patch struct {
	Title *string
	Done  *bool
}

type MemoryStore struct {
	now func() time.Time

	mu    sync.RWMutex
	seq   atomic.Int64
	items map[int64]Todo
}

func NewMemoryStore(now func() time.Time) *MemoryStore {
	if now == nil {
		now = time.Now
	}
	return &MemoryStore{
		now:   now,
		items: make(map[int64]Todo),
	}
}

func (s *MemoryStore) Create(title string) (Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Todo{}, ErrInvalid
	}

	id := s.seq.Add(1)
	t := s.now().UTC()
	item := Todo{
		ID:        id,
		Title:     title,
		Done:      false,
		CreatedAt: t,
		UpdatedAt: t,
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[id] = item
	return item, nil
}

func (s *MemoryStore) List() ([]Todo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Todo, 0, len(s.items))
	for _, t := range s.items {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *MemoryStore) Get(id int64) (Todo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.items[id]
	if !ok {
		return Todo{}, ErrNotFound
	}
	return t, nil
}

func (s *MemoryStore) Update(id int64, patch Patch) (Todo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, ok := s.items[id]
	if !ok {
		return Todo{}, ErrNotFound
	}

	if patch.Title != nil {
		title := strings.TrimSpace(*patch.Title)
		if title == "" {
			return Todo{}, ErrInvalid
		}
		t.Title = title
	}
	if patch.Done != nil {
		t.Done = *patch.Done
	}

	t.UpdatedAt = s.now().UTC()
	s.items[id] = t
	return t, nil
}

func (s *MemoryStore) Delete(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}
