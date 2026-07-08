// Package workers holds the service's background consumers and sharded
// loops, all run by cmd/worker.
package workers

import (
	"context"

	kafka "github.com/basalam/backbone-kafka-go"
	"github.com/basalam/go-service-template/internal/services"
	"github.com/basalam/go-service-template/internal/setup"
)

// NewOrderEventsConsumer consumes order.created events — the template's
// example of a Kafka consumer. Handler errors are logged and the message is
// committed (at-least-once, log-and-continue), matching the Python workers.
func NewOrderEventsConsumer(app *setup.App) (*kafka.Consumer, error) {
	return kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers:  app.Cfg.KafkaBrokers,
		GroupID:  app.Cfg.KafkaGroupID,
		Topics:   []string{app.Cfg.TopicOrderCreated},
		ClientID: app.Cfg.AppName,
		Logger:   app.Log,
	}, func(ctx context.Context, m kafka.Message) error {
		event, err := kafka.DecodeJSON[services.OrderCreatedEvent](m)
		if err != nil {
			return err
		}
		// Real services would enrich, notify, sync a projection, ...
		app.Log.Info("order.created consumed",
			"order_id", event.OrderID, "user_id", event.UserID, "amount", event.Amount)
		return nil
	})
}
