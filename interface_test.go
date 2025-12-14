package goqueue

import "testing"

// TestBackendInterface verifies that all backends implement the Backend interface
func TestBackendInterface(t *testing.T) {
	var _ Backend = (*MemoryBackend)(nil)
	var _ Backend = (*RedisBackend)(nil)
	var _ Backend = (*RabbitMQBackend)(nil)
}
