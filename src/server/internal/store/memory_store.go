package store

import (
	"errors"
	"sync"
	"time"

	"ugv-pet/server-go/internal/domain"
)

var ErrNoCommand = errors.New("no command available")

type MemoryStore struct {
	mu sync.RWMutex

	robotState    map[string]domain.RobotState
	commandQueues map[string][]domain.Command
	acks          []domain.CommandAck
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		robotState:    map[string]domain.RobotState{},
		commandQueues: map[string][]domain.Command{},
		acks:          []domain.CommandAck{},
	}
}

func (s *MemoryStore) UpsertState(state domain.RobotState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.robotState[state.RobotID] = state
}

func (s *MemoryStore) GetState(robotID string) (domain.RobotState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.robotState[robotID]
	return st, ok
}

func (s *MemoryStore) EnqueueCommand(cmd domain.Command) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.commandQueues[cmd.RobotID] = append(s.commandQueues[cmd.RobotID], cmd)
}

func (s *MemoryStore) DequeueCommand(robotID string, wait time.Duration) (domain.Command, error) {
	deadline := time.Now().Add(wait)

	for {
		s.mu.Lock()
		q := s.commandQueues[robotID]
		if len(q) > 0 {
			cmd := q[0]
			s.commandQueues[robotID] = q[1:]
			s.mu.Unlock()
			return cmd, nil
		}
		s.mu.Unlock()

		if time.Now().After(deadline) {
			return domain.Command{}, ErrNoCommand
		}
		time.Sleep(150 * time.Millisecond)
	}
}

func (s *MemoryStore) AddAck(ack domain.CommandAck) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.acks = append(s.acks, ack)
}
