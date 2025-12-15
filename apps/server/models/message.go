package models

import (
	"sync"
	"time"
)

type Message struct {
	ID        int       `json:"id"`
	Text      string    `json:"text"`
	Timestamp time.Time `json:"timestamp"`
}

type MessageStore struct {
	messages []Message
	mu       sync.RWMutex
	nextID   int
}

var Store *MessageStore

func init() {
	Store = &MessageStore{
		messages: make([]Message, 0),
		nextID:   1,
	}
}

func (s *MessageStore) GetAll() []Message {
	s.mu.RLock()
	defer s.mu.RUnlock()

	messagesCopy := make([]Message, len(s.messages))
	copy(messagesCopy, s.messages)
	return messagesCopy
}

func (s *MessageStore) Add(text string) Message {
	s.mu.Lock()
	defer s.mu.Unlock()

	msg := Message{
		ID:        s.nextID,
		Text:      text,
		Timestamp: time.Now(),
	}

	s.messages = append(s.messages, msg)
	s.nextID++

	return msg
}

func (s *MessageStore) GetByID(id int) *Message {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, msg := range s.messages {
		if msg.ID == id {
			return &msg
		}
	}
	return nil
}

func (s *MessageStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.messages = make([]Message, 0)
	s.nextID = 1
}
