# Go Events  
### Event Bus leve, testável e fácil de integrar

O go-events é um pacote simples e leve para gerenciamento de eventos em memória em aplicações Go. Ele implementa o padrão Event Bus, permitindo que diferentes partes da aplicação se comuniquem de forma desacoplada através da publicação e subscrição de eventos.

Com ele, você pode:

* Criar um barramento de eventos (EventBus) onde serviços publicam e consomem eventos.

* Substituir chamadas diretas entre componentes por eventos, reduzindo acoplamento.

* Facilitar testes unitários usando um MockEventBus integrado com testify/mock.

* Estender o pacote para suportar execução assíncrona, concorrência segura (thread-safe) e cancelamento de handlers.

* Ideal para cenários como:

* Domínio orientado a eventos (DDD + Event-Driven)

* Arquitetura em camadas com injeção de dependências

* Testes unitários com mocks

## Requisitos

Go 1.18+


Instalação rápida
```bash
go get github.com/Kiala001/goevents
go get github.com/stretchr/testify/mock
go mod tidy
```

Ou, se for clonar localmente para contribuir:

```bash
git clone git@github.com:Kiala001/goevents.git
cd goevents
go get github.com/stretchr/testify/mock
go mod tidy
```

## API — referência

Use isto como referência rápida das entidades exportadas.

```go
type EventHandler func(payload any)

// Assinatura de função para lidar com o payload do evento.
type EventBus interface

type EventBus interface {
    Publish(eventName string, payload any)
    Subscribe(eventName string, handler EventHandler)
}

func NewEventBus() EventBus
```

## Uso — exemplos práticos
```go
package main

import (
    "fmt"
    events "goevents/events"
)

func main() {
    bus := events.NewEventBus()

    bus.Subscribe("UserRegistered", func(payload any) {
        fmt.Println("Handler A: novo usuário:", payload)
    })

    bus.Subscribe("UserRegistered", func(payload any) {
        fmt.Println("Handler B: enviar email para:", payload)
    })

    bus.Publish("UserRegistered", "kiala@example.com")
}
```

Saída esperada:
```bash
Handler A: novo usuário: kiala@example.com
Handler B: enviar email para: kiala@example.com
```