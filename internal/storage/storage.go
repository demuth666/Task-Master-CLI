package storage

import (
	"cli/internal/task"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

type Storage struct {
	fileName string
	tasks    map[string]*task.Task
	mu       sync.RWMutex
}

func NewStorage(fileName string) (*Storage, error) {
	//Create directory if not exists
	dir := filepath.Dir(fileName)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	s := &Storage{
		fileName: fileName,
		tasks:    make(map[string]*task.Task),
	}

	//Load existing tasks if file exists
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to load tasks: %w", err)
	}

	return s, nil
}

func (s *Storage) GenerateID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	maxID := 0

	for id := range s.tasks {
		num, err := strconv.Atoi(id)
		if err == nil && num > maxID {
			maxID = num
		}
	}

	return strconv.Itoa(maxID + 1)
}

func (s *Storage) load() error {
	data, err := os.ReadFile(s.fileName)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	return json.Unmarshal(data, &s.tasks)
}

func (s *Storage) save() error {
	s.mu.RLock()
	data, err := json.MarshalIndent(s.tasks, "", "  ")
	s.mu.RUnlock()

	if err != nil {
		return fmt.Errorf("failed to marshal tasks: %w", err)
	}

	return os.WriteFile(s.fileName, data, 0644)
}

func (s *Storage) AddTask(t *task.Task) error {
	s.mu.Lock()
	s.tasks[t.ID] = t
	s.mu.Unlock()

	return s.save()
}

func (s *Storage) GetTask(id string) (*task.Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, exists := s.tasks[id]
	return t, exists
}

func (s *Storage) ListTasks() []*task.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]*task.Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}

	return tasks
}

func (s *Storage) UpdateTask(t *task.Task) error {
	s.mu.Lock()
	s.tasks[t.ID] = t
	s.mu.Unlock()

	return s.save()
}

func (s *Storage) DeleteTask(id string) error {
	s.mu.Lock()
	delete(s.tasks, id)
	s.mu.Unlock()

	return s.save()
}
