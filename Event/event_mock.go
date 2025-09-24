package events

import "github.com/stretchr/testify/mock"

type MockEventBus struct {
	mock.Mock
}

func (m *MockEventBus) Publish(eventName string, payload any) {
	m.Called(eventName, payload)
}

func (m *MockEventBus) Subscribe(eventName string, handler EventHandler) {
	m.Called(eventName, handler)
}
