package helpers

import (
	"github.com/9Dot_Assessment/types"
	"github.com/nats-io/nats.go"
)

func NatsPublisher(js nats.JetStreamContext, subject string, msg []byte) error {
	_, pbErr := js.Publish(types.Nats_File_Subject, msg)
	return pbErr
}

func NatsSubscriber(js nats.JetStreamContext, subject, durable string, handler func(m *nats.Msg)) (*nats.Subscription, error) {
	sub, err := js.Subscribe(subject, func(m *nats.Msg) {
		handler(m)
		// ACK the message so it’s not redelivered
		m.Ack()
	}, nats.Durable(durable), nats.ManualAck())
	return sub, err
}
