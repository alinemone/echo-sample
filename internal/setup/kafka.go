package setup

import (
	"github.com/basalam/backbone-kafka-go"
)

// KafkaProducer builds the service's producer. franz-go dials lazily, so
// this is free until the first event is published.
func KafkaProducer(cfg *Settings) (*kafka.Producer, error) {
	return kafka.NewProducer(kafka.ProducerConfig{
		Brokers:  cfg.KafkaBrokers,
		ClientID: cfg.AppName,
	})
}
