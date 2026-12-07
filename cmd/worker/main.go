package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {
	log.Printf("antifraud.events worker started at %s \n", time.Now())
	client, err := kgo.NewClient(
		kgo.SeedBrokers("kafka:9092"),
		kgo.ConsumeTopics("antifraud.events"),
		kgo.ConsumerGroup("antifraud-worker"),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	ctx := context.Background()

	for {
		fetches := client.PollFetches(ctx)
		if errs := fetches.Errors(); len(errs) > 0 {
			fmt.Fprintf(os.Stderr, "error consuming: %v\n", errs)
			continue
		}

		iter := fetches.RecordIter()
		for !iter.Done() {
			record := iter.Next()
			fmt.Println("event: ", string(record.Value))
		}
	}
}
