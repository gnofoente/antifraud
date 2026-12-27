package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gnofoente/antifraud/internal/events"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/twmb/franz-go/pkg/kgo"
	"golang.org/x/sync/singleflight"
)

type rankingEntry struct {
	CustomerID    uuid.UUID `json:"customer_id"`
	PurchaseCount int64     `json:"purchase_count"`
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

func handlePurchaseRanking(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	var sf singleflight.Group

	return func(w http.ResponseWriter, r *http.Request) {
		val, err := rdb.Get(r.Context(), "purchases:ranking:1h").Result()

		if err == nil {
			w.Header().Set("Content-Type", "application/json")
			if _, err := w.Write([]byte(val)); err != nil {
				fmt.Fprintf(os.Stderr, "error writing to response: %v\n", err)
			}
			return
		}

		if err != nil && !errors.Is(err, redis.Nil) {
			fmt.Fprintf(os.Stderr, "error finding in cache: %v\n", err)
		}

		result, err, _ := sf.Do("purchases:ranking:1h", func() (any, error) {
			queryCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			rows, err := pool.Query(
				queryCtx,
				`SELECT customer_id, COUNT(*) AS purchase_count
				 FROM purchases
				 WHERE timestamp >= NOW() - INTERVAL '1 hour'
				 GROUP BY customer_id
				 ORDER BY purchase_count DESC
				 LIMIT 100`,
			)
			if err != nil {
				return nil, fmt.Errorf("query purchase ranking: %w", err)
			}
			defer rows.Close()

			ranking := make([]rankingEntry, 0)
			for rows.Next() {
				var entry rankingEntry
				if err := rows.Scan(&entry.CustomerID, &entry.PurchaseCount); err != nil {
					return nil, fmt.Errorf("scan ranking row: %w", err)
				}
				ranking = append(ranking, entry)
			}
			if err := rows.Err(); err != nil {
				return nil, fmt.Errorf("iterate ranking rows: %w", err)
			}

			rankingJsonBytes, err := json.Marshal(ranking)
			if err != nil {
				return nil, fmt.Errorf("encode payload: %w", err)
			}

			if err := rdb.Set(queryCtx, "purchases:ranking:1h", rankingJsonBytes, 30*time.Second).Err(); err != nil {
				fmt.Fprintf(os.Stderr, "set cache: %v\n", err)
			}

			return rankingJsonBytes, nil
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			http.Error(w, "failed to load ranking", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write(result.([]byte)); err != nil {
			fmt.Fprintf(os.Stderr, "write: %v\n", err)
		}
	}
}
