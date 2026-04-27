package handlers

import (
	"testing"
	"time"
)

func TestWebSocketHandlerCreation(t *testing.T) {
	handler := NewWebSocketHandler()
	if handler == nil {
		t.Error("WebSocket handler should not be nil")
	}
	if handler.GetClientCount() != 0 {
		t.Error("Initial client count should be 0")
	}
	handler.Close()
}

func TestWebSocketBroadcast(t *testing.T) {
	handler := NewWebSocketHandler()

	// Test broadcasting a message (no clients connected, should not block)
	handler.BroadcastMessage(WebSocketMessage{
		Type:      "test",
		Timestamp: time.Now().Unix(),
		Data:      map[string]string{"test": "data"},
	})

	// Give some time for message processing
	time.Sleep(100 * time.Millisecond)

	handler.Close()
}

func TestWebSocketMessageTypes(t *testing.T) {
	handler := NewWebSocketHandler()

	// Test different broadcast methods
	handler.BroadcastBedUpdate("A01", "assign", map[string]string{"status": "occupied"})
	handler.BroadcastPatientUpdate("P001", "create", map[string]string{"name": "Test Patient"})
	handler.BroadcastConflictUpdate([]map[string]string{})
	handler.BroadcastAlertUpdate([]map[string]string{})
	handler.BroadcastGridUpdate("init", map[string]int{"rows": 6, "cols": 8})
	handler.BroadcastSimulationUpdate("start", map[string]bool{"active": true})

	// Give some time for message processing
	time.Sleep(100 * time.Millisecond)

	handler.Close()
}

func TestWebSocketClientCount(t *testing.T) {
	handler := NewWebSocketHandler()

	count := handler.GetClientCount()
	if count != 0 {
		t.Errorf("Expected client count 0, got %d", count)
	}

	handler.Close()
}