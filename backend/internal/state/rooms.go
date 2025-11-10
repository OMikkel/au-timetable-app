package state

import "sync"

// RoomState manages the subscription state of rooms
type RoomState struct {
	mu    sync.RWMutex
	Rooms map[string]string
}

func NewRoomState() *RoomState {
	return &RoomState{
		mu:    sync.RWMutex{},
		Rooms: make(map[string]string),
	}
}

func (s *RoomState) IsSubscribed(room string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, exists := s.Rooms[room]
	return exists
}

func (s *RoomState) Subscribe(room string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Rooms[room] = "subscribed"
}

func (s *RoomState) Unsubscribe(room string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Rooms, room)
}
