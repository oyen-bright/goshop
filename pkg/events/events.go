package events

import (
	"encoding/json"

	"github.com/nats-io/nats.go"
)

type EventPublisher struct {
	conn *nats.Conn
}

type EventSubscriber struct {
	conn *nats.Conn
}

func NewEventPublisher(natsURL string) (*EventPublisher, error) {
	nc, err := nats.Connect(natsURL)
	if err != nil {
		return nil, err
	}

	return &EventPublisher{conn: nc}, nil
}

func NewEventSubscriber(natsURL string) (*EventSubscriber, error) {
	nc, err := nats.Connect(natsURL)
	if err != nil {
		return nil, err
	}

	return &EventSubscriber{conn: nc}, nil
}

func (ep *EventPublisher) Publish(subject string, data interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return ep.conn.Publish(subject, jsonData)
}

func (es *EventSubscriber) Subscribe(subject string, handler func([]byte)) error {
	_, err := es.conn.Subscribe(subject, func(msg *nats.Msg) {
		handler(msg.Data)
	})
	return err
}

func (ep *EventPublisher) Close() {
	ep.conn.Close()
}

func (es *EventSubscriber) Close() {
	es.conn.Close()
}

// Event types
type OrderCreatedEvent struct {
	OrderID   uint    `json:"order_id"`
	UserID    uint    `json:"user_id"`
	ProductID uint    `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Total     float64 `json:"total"`
	Email     string  `json:"email"`
}
