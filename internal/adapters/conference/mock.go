package conference

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/google/uuid"
)

// MockClient simulates a conference service for local development and testing.
// It introduces realistic behaviour: occasional failures and latency.
type MockClient struct {
	// FailureRate controls what fraction of calls return an error (0.0–1.0).
	// Default is 0.1 (10% failure rate) to make fault-tolerance visible.
	FailureRate float64
	// Latency simulates network round-trip.
	Latency time.Duration
}

func NewMockClient() *MockClient {
	return &MockClient{
		FailureRate: 0.1,
		Latency:     50 * time.Millisecond,
	}
}

func (m *MockClient) CreateLink(ctx context.Context, bookingID uuid.UUID) (string, error) {
	// Simulate network latency
	select {
	case <-time.After(m.Latency):
	case <-ctx.Done():
		return "", ctx.Err()
	}

	// Simulate occasional failure
	if rand.Float64() < m.FailureRate {
		log.Printf("[conference/mock] simulated failure for booking %s", bookingID)
		return "", fmt.Errorf("conference service temporarily unavailable (simulated)")
	}

	link := fmt.Sprintf("https://meet.example.com/conf-%s", bookingID.String())
	log.Printf("[conference/mock] created link for booking %s: %s", bookingID, link)
	return link, nil
}
