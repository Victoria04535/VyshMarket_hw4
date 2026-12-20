package broker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"
	"unicode/utf8"

	"github.com/nats-io/nats.go"

	"vyshmarket/internal/apperror"
	"vyshmarket/internal/events"
)

const stream = "PAYMENTS"

type Broker struct {
	conn *nats.Conn
	js   nats.JetStreamContext
}

func New(url string) (*Broker, error) {
	conn, err := nats.Connect(url, nats.MaxReconnects(-1))
	if err != nil {
		return nil, err
	}

	js, err := conn.JetStream()
	if err != nil {
		conn.Close()
		return nil, err
	}
	_, err = js.AddStream(&nats.StreamConfig{
		Name:      stream,
		Subjects:  []string{events.PaymentRequested, events.PaymentCompleted},
		Retention: nats.WorkQueuePolicy,
		Storage:   nats.FileStorage,
	})
	if err != nil {
		conn.Close()
		return nil, err
	}
	return &Broker{conn: conn, js: js}, nil
}

func (b *Broker) Close() {
	b.conn.Close()
}

func (b *Broker) Publish(ctx context.Context, subject string, payload []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := b.js.Publish(subject, payload, nats.Context(ctx))
	return err
}

func Subscribe[T any](ctx context.Context, b *Broker, subject, durable string, handle func(context.Context, T) error) error {
	sub, err := b.js.PullSubscribe(subject, durable, nats.BindStream(stream))
	if err != nil {
		return err
	}

	go func() {
		for ctx.Err() == nil {
			messages, err := sub.Fetch(1, nats.MaxWait(time.Second))
			if errors.Is(err, nats.ErrTimeout) {
				continue
			}
			if err != nil {
				log.Printf("fetch %s: %v", subject, err)
				time.Sleep(time.Second)
				continue
			}
			for _, message := range messages {
				err := decodeAndHandle(ctx, message.Data, handle)
				switch {
				case errors.Is(err, apperror.ErrInvalidEvent):
					log.Printf("invalid message on %s: %v", subject, err)
					if err := message.Term(); err != nil {
						log.Printf("term %s: %v", subject, err)
					}
				case err != nil:
					log.Printf("handle %s: %v", subject, err)
					if err := message.NakWithDelay(time.Second); err != nil {
						log.Printf("nak %s: %v", subject, err)
					}
				default:
					if err := message.Ack(); err != nil {
						log.Printf("ack %s: %v", subject, err)
					}
				}
			}
		}
	}()
	return nil
}

func decodeAndHandle[T any](ctx context.Context, payload []byte, handle func(context.Context, T) error) error {
	if !utf8.Valid(payload) {
		return apperror.ErrInvalidEvent
	}

	var event T
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("%w: %v", apperror.ErrInvalidEvent, err)
	}
	return handle(ctx, event)
}
