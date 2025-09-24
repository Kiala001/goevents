package events

type EventHandler func(payload any)

type EventBus interface {
	Publish(eventName string, payload any)
	Subscribe(eventName string, handler EventHandler)
}
