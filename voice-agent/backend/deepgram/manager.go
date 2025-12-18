package deepgram

import (
	"fmt"
	"log"
	"sync"
)

type Manager struct {
	apiKey string
	conns  map[string]*Conn
	mu     sync.Mutex
}

func NewManager(apiKey string) (*Manager, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("deepgram: empty API key")
	}
	return &Manager{
		apiKey: apiKey,
		conns:  make(map[string]*Conn),
	}, nil
}

func (m *Manager) Ensure(callSid string) (*Conn, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if conn, ok := m.conns[callSid]; ok && conn != nil {
		return conn, nil
	}

	conn, err := NewConn(m.apiKey)
	if err != nil {
		return nil, fmt.Errorf("deepgram: failed to create conn for %s: %w", callSid, err)
	}
	m.conns[callSid] = conn
	log.Printf("[Deepgram] new connection for %s", callSid)
	return conn, nil
}

func (m *Manager) Close(callSid string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if conn, ok := m.conns[callSid]; ok {
		_ = conn.Close()
		delete(m.conns, callSid)
		log.Printf("[Deepgram] closed connection for %s", callSid)
	}
}

func (m *Manager) CloseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for sid, conn := range m.conns {
		_ = conn.Close()
		delete(m.conns, sid)
	}
	log.Printf("[Deepgram] closed all connections")
}
