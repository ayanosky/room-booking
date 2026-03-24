package conference

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/google/uuid"
)

type MockClient struct {
	FailureRate float64
	Latency     time.Duration
}

func NewMockClient() *MockClient {
	return &MockClient{
		FailureRate: 0.1,
		Latency:     50 * time.Millisecond,
	}
}

func (m *MockClient) CreateLink(ctx context.Context, bookingID uuid.UUID) (string, error) {
	select {
	case <-time.After(m.Latency):
	case <-ctx.Done():
		return "", ctx.Err()
	}

	if rand.Float64() < m.FailureRate {
		log.Printf("[conference/mock] simulated failure for booking %s", bookingID)
		return "", fmt.Errorf("conference service temporarily unavailable (simulated)")
	}

	link := fmt.Sprintf("https://meet.example.com/conf-%s", bookingID.String())
	log.Printf("[conference/mock] created link for booking %s: %s", bookingID, link)
	return link, nil
}
