package service

import "context"

// ConferenceService is an interface for external conference service
type ConferenceService interface {
	CreateConference(ctx context.Context, bookingID string) (string, error)
}

// MockConferenceService mocks Conference Service for testing
type MockConferenceService struct {
	ShouldFail bool
	FailAfter  int // start failing after this many successful calls (0 = never)
	callCount  int
}

func NewMockConferenceService() *MockConferenceService {
	return &MockConferenceService{}
}

func (m *MockConferenceService) CreateConference(ctx context.Context, bookingID string) (string, error) {
	m.callCount++

	if m.ShouldFail {
		return "", &ConferenceServiceError{Msg: "conference service unavailable", Retryable: true}
	}

	if m.FailAfter > 0 && m.callCount > m.FailAfter {
		return "", &ConferenceServiceError{Msg: "conference service error after success", Retryable: false}
	}

	return "https://meet.example.com/" + bookingID, nil
}

func (m *MockConferenceService) Reset() {
	m.callCount = 0
	m.ShouldFail = false
	m.FailAfter = 0
}

func (m *MockConferenceService) CallCount() int {
	return m.callCount
}

// ConferenceServiceError represents a conference service failure
type ConferenceServiceError struct {
	Msg       string
	Retryable bool
}

func (e *ConferenceServiceError) Error() string {
	return e.Msg
}

func (e *ConferenceServiceError) IsRetryable() bool {
	return e.Retryable
}
