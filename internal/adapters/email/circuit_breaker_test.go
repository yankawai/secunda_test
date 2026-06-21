package email

import (
	"errors"
	"testing"
	"time"
)

func TestCircuitBreakerOpensAfterThreshold(t *testing.T) {
	breaker := NewCircuitBreaker(2, time.Minute)

	if err := breaker.Allow(); err != nil {
		t.Fatalf("unexpected initial state: %v", err)
	}
	breaker.Failure()
	breaker.Failure()

	if err := breaker.Allow(); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("expected open circuit, got %v", err)
	}
}

func TestCircuitBreakerSuccessClosesCircuit(t *testing.T) {
	breaker := NewCircuitBreaker(1, time.Millisecond)
	breaker.Failure()
	time.Sleep(2 * time.Millisecond)
	if err := breaker.Allow(); err != nil {
		t.Fatalf("expected half-open request to pass: %v", err)
	}
	breaker.Success()
	if err := breaker.Allow(); err != nil {
		t.Fatalf("expected closed circuit: %v", err)
	}
}
