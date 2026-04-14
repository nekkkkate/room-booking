package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type MockConferenceService struct{}

func NewMockConferenceService() *MockConferenceService {
	return &MockConferenceService{}
}

func (m *MockConferenceService) CreateLink(_ context.Context) (string, error) {
	id := uuid.New()
	timestamp := time.Now().Unix()
	return fmt.Sprintf("https://conference.katusha.makingitswork.com/meeting/%s?t=%d", id, timestamp), nil
}
