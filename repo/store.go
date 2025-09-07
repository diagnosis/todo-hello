package repo

import (
	"sort"
	"sync"

	"github.com/diagnosis/todo-hello/models"
)

type Store struct {
	Tasks map[int64]models.Task
	Next  int64
	Mu    sync.RWMutex
}

func NewStore() *Store {
	return &Store{Tasks: make(map[int64]models.Task), Next: 1}
}

// Prefer returning values from repo methods to avoid pointer-to-copy confusion.
func (s *Store) Create(title, description string) models.Task {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	id := s.Next
	s.Next++
	t := models.Task{ID: id, Title: title, Description: description, Done: false}
	s.Tasks[id] = t
	return t
}
func (s *Store) List(done *bool) []models.Task {
	s.Mu.RLock()
	defer s.Mu.RUnlock()

	ids := make([]int, 0, len(s.Tasks))
	for k := range s.Tasks {
		ids = append(ids, int(k))
	}
	sort.Ints(ids)

	out := make([]models.Task, 0, len(ids))
	if done == nil {
		for _, id := range ids {
			out = append(out, s.Tasks[int64(id)])
		}
		return out
	}
	want := *done
	for _, id := range ids {
		t := s.Tasks[int64(id)]
		if t.Done == want {
			out = append(out, t)
		}
	}
	return out
}
func (s *Store) Get(id int64) (models.Task, bool) {
	s.Mu.RLock()
	defer s.Mu.RUnlock()
	t, ok := s.Tasks[id]
	return t, ok
}

func (s *Store) Update(id int64, title, description string, done bool) (models.Task, bool) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	t, ok := s.Tasks[id]
	if !ok {
		return models.Task{}, false
	}
	if title != "" {
		t.Title = title
	}
	if description != "" {
		t.Description = description
	}
	// simple rule: empty title means “don’t change”
	t.Done = done
	s.Tasks[id] = t
	return t, true
}
func (s *Store) Delete(id int64) bool {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	_, ok := s.Tasks[id]
	if !ok {
		return false
	}
	delete(s.Tasks, id)
	return true
}
