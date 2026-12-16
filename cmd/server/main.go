package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gnofoente/antifraud/internal/events"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"
)

type rankingEntry struct {
	CustomerID    uuid.UUID `json:"customer_id"`
	PurchaseCount int64     `json:"purchase_count"`
}

func main() {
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
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create kafka client: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /purchases", handleCreatePurchase(client))
	mux.HandleFunc("GET /purchases/ranking", handlePurchaseRanking(pool))

	port := envOrDefault("PORT", "8080")
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			fmt.Fprintf(os.Stderr, "shutdown server: %v\n", err)
		}
	}()

	log.Printf("antifraud server listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintf(os.Stderr, "listen: %v\n", err)
		os.Exit(1)
	}
}

func handleCreatePurchase(client *kgo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		ev, err := events.DecodePurchaseEvent(body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		payload, err := json.Marshal(ev)
		if err != nil {
			http.Error(w, "failed to encode event", http.StatusInternalServerError)
			return
		}

		record := &kgo.Record{
			Topic: events.TopicAntifraudEvents,
			Key:   []byte(ev.CustomerID.String()),
			Value: payload,
		}
		if err := client.ProduceSync(r.Context(), record).FirstErr(); err != nil {
			fmt.Fprintf(os.Stderr, "produce purchase %s: %v\n", ev.PurchaseID, err)
			http.Error(w, "failed to publish event", http.StatusBadGateway)
			return
		}

		w.WriteHeader(http.StatusAccepted)
	}
}

func handlePurchaseRanking(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := pool.Query(
			r.Context(),
			`SELECT customer_id, COUNT(*) AS purchase_count
			 FROM purchases
			 WHERE timestamp >= NOW() - INTERVAL '1 hour'
			 GROUP BY customer_id
			 ORDER BY purchase_count DESC
			 LIMIT 100`,
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "query purchase ranking: %v\n", err)
			http.Error(w, "failed to query ranking", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		ranking := make([]rankingEntry, 0)
		for rows.Next() {
			var entry rankingEntry
			if err := rows.Scan(&entry.CustomerID, &entry.PurchaseCount); err != nil {
				fmt.Fprintf(os.Stderr, "scan ranking row: %v\n", err)
				http.Error(w, "failed to read ranking", http.StatusInternalServerError)
				return
			}
			ranking = append(ranking, entry)
		}
		if err := rows.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "iterate ranking rows: %v\n", err)
			http.Error(w, "failed to read ranking", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(ranking); err != nil {
			fmt.Fprintf(os.Stderr, "encode ranking response: %v\n", err)
		}
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
