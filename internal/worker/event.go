package worker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"

	"sociomile/internal/domain"
)

func StartEventWorker(redis *redis.Client) {

	ctx := context.Background()

	sub := redis.Subscribe(ctx, "sociomile.events")

	ch := sub.Channel()

	for msg := range ch {

		var event domain.ActivityLog

		err := json.Unmarshal([]byte(msg.Payload), &event)
		if err != nil {
			fmt.Println("event parse error:", err)
			continue
		}

		fmt.Println("Event received:", event.Event)

		switch event.Event {

		case "ticket_created":
			fmt.Println("Process ticket created")

		case "conversation_escalated":
			fmt.Println("Notify developer")

		case "message_received":
			fmt.Println("New message event")

		}
	}
}