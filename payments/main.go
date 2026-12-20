package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"vyshmarket/internal/broker"
	"vyshmarket/internal/events"
	"vyshmarket/internal/outbox"
	"vyshmarket/internal/worker"
	"vyshmarket/payments/internal/httpapi"
	"vyshmarket/payments/internal/repository"
	"vyshmarket/payments/internal/service"
)

func main() {
	ctx := context.Background()

	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	store, err := repository.NewPaymentStore(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	svc := service.NewService(store)

	mq, err := broker.New(os.Getenv("NATS_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer mq.Close()

	if err := broker.Subscribe(ctx, mq, events.PaymentRequested, "payments", svc.ReceivePayment); err != nil {
		log.Fatal(err)
	}
	go worker.Run(ctx, "payments inbox", svc.ProcessNext)
	go worker.Run(ctx, "payments outbox", func(ctx context.Context) (bool, error) {
		return outbox.PublishNext(ctx, db, func(ctx context.Context, payload []byte) error {
			return mq.Publish(ctx, events.PaymentCompleted, payload)
		})
	})

	server := &http.Server{
		Addr:              os.Getenv("HTTP_ADDR"),
		Handler:           httpapi.NewHandler(svc),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
