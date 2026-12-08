package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gnofoente/antifraud/internal/events"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {
	log.Printf("antifraud.events worker started at %s", time.Now().Format(time.RFC3339))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dsn := envOrDefault("DATABASE_URL", "postgres://antifraud:antifraud@postgres:5432/antifraud?sslmode=disable")
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect postgres: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "ping postgres: %v\n", err)
		os.Exit(1)
	}

	brokers := envOrDefault("KAFKA_BROKERS", "kafka:9092")
	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers),
		kgo.ConsumeTopics(events.TopicAntifraudEvents),
		kgo.ConsumerGroup("antifraud-worker"),
		kgo.DisableAutoCommit(),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create kafka client: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	for {
		fetches := client.PollFetches(ctx)
		if ctx.Err() != nil {
			log.Println("shutting down worker")
			return
		}
		if errs := fetches.Errors(); len(errs) > 0 {
			fmt.Fprintf(os.Stderr, "error consuming: %v\n", errs)
			continue
		}

		iter := fetches.RecordIter()
		for !iter.Done() {
			record := iter.Next()

			ev, err := events.DecodePurchaseEvent(record.Value)
			if err != nil {
				fmt.Fprintf(os.Stderr, "skipping invalid event (offset %d): %v\n", record.Offset, err)
				if commitErr := client.CommitRecords(ctx, record); commitErr != nil {
					fmt.Fprintf(os.Stderr, "commit invalid record offset: %v\n", commitErr)
				}
				continue
			}

			if err := insertPurchase(ctx, pool, ev); err != nil {
				fmt.Fprintf(os.Stderr, "insert purchase %s: %v\n", ev.PurchaseID, err)
				time.Sleep(time.Second)
				break
			}

			if err := client.CommitRecords(ctx, record); err != nil {
				fmt.Fprintf(os.Stderr, "commit offset %d: %v\n", record.Offset, err)
			} else {
				log.Printf("persisted purchase %s", ev.PurchaseID)
			}
		}
	}
}

func insertPurchase(ctx context.Context, pool *pgxpool.Pool, ev events.PurchaseEvent) error {
	_, err := pool.Exec(
		ctx,
		`INSERT INTO purchases (purchase_id, customer_id, merchant_id, timestamp)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (purchase_id) DO NOTHING`,
		ev.PurchaseID,
		ev.CustomerID,
		ev.MerchantID,
		ev.Timestamp,
	)
	return err
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
