package main

import (
	"fmt"
	events "goevents/Event"
)

func main() {
	bus := events.NewEventBus()

	bus.Subscribe("UserRegistered", func(payload any) {
		fmt.Println("Novo usuário:", payload)
	})

	bus.Publish("UserRegistered", "Kiala Emanuel")
}
