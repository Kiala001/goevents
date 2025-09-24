package events

type SimpleEventBus struct {
	subscribers map[string][]EventHandler
}

func NewEventBus() *SimpleEventBus {
	return &SimpleEventBus{
		subscribers: make(map[string][]EventHandler),
	}
}

func (e *SimpleEventBus) Publish(eventName string, payload any) {
	if handlers, ok := e.subscribers[eventName]; ok {
		for _, handler := range handlers {
			handler(payload)
		}
	}
}

func (e *SimpleEventBus) Subscribe(eventName string, handler EventHandler) {
	e.subscribers[eventName] = append(e.subscribers[eventName], handler)
}
