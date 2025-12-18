package deepgram

import (
	"testing"
)

func TestNewManager(t *testing.T) {
	t.Run("creates manager with valid API key", func(t *testing.T) {
		manager, err := NewManager("test-api-key")
		if err != nil {
			t.Errorf("NewManager() error = %v, want nil", err)
		}
		if manager == nil {
			t.Fatal("NewManager() returned nil")
		}
		if manager.apiKey != "test-api-key" {
			t.Errorf("NewManager().apiKey = %q, want %q", manager.apiKey, "test-api-key")
		}
		if manager.conns == nil {
			t.Error("NewManager().conns is nil")
		}
		if len(manager.conns) != 0 {
			t.Errorf("NewManager().conns length = %d, want %d", len(manager.conns), 0)
		}
	})

	t.Run("returns error with empty API key", func(t *testing.T) {
		manager, err := NewManager("")
		if err == nil {
			t.Error("NewManager() error = nil, want error")
		}
		if manager != nil {
			t.Errorf("NewManager() returned %v, want nil", manager)
		}
	})
}

func TestManagerEnsure(t *testing.T) {
	// Note: This test is minimal because Ensure requires a real Deepgram connection
	// In a full test suite, we'd mock the NewConn function
	t.Run("returns error when API key is invalid", func(t *testing.T) {
		manager, err := NewManager("invalid-key")
		if err != nil {
			t.Fatalf("NewManager() error = %v", err)
		}

		// Ensure will fail because we can't actually connect to Deepgram
		// This is expected behavior - the test verifies the error path
		_, err = manager.Ensure("test-call-sid")
		if err == nil {
			t.Error("Ensure() error = nil, want error (expected for invalid key)")
		}
	})
}

func TestManagerClose(t *testing.T) {
	manager, err := NewManager("test-key")
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}

	callSid := "test-call-sid"

	// Close should not panic even if connection doesn't exist
	manager.Close(callSid)

	// Verify connection was removed (or never existed)
	if _, ok := manager.conns[callSid]; ok {
		t.Error("Close() did not remove connection")
	}
}

func TestManagerCloseAll(t *testing.T) {
	manager, err := NewManager("test-key")
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}

	// CloseAll should not panic even with no connections
	manager.CloseAll()

	if len(manager.conns) != 0 {
		t.Errorf("CloseAll() did not clear connections, length = %d", len(manager.conns))
	}
}

func TestManagerConcurrency(t *testing.T) {
	manager, err := NewManager("test-key")
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}

	// Test that manager can handle concurrent access
	// This is a basic concurrency test - the mutex should prevent race conditions
	done := make(chan bool)

	go func() {
		manager.Close("call-1")
		done <- true
	}()

	go func() {
		manager.Close("call-2")
		done <- true
	}()

	<-done
	<-done

	// If we get here without a race condition, the mutex is working
	manager.CloseAll()
}
