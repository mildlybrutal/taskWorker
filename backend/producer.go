package main

import (
	"context"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func produceMessages(ch *amqp.Channel, queueName string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	for i := 1; i <= 10; i++ {

		body := fmt.Sprintf("Processing data #%d", i)

		if i == 3 {
			body = "poison pill"
		}

		err := ch.PublishWithContext(ctx, "", queueName, false, false, amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "text/plain",
			Body:         []byte(body),
		})

		if err != nil {
			fmt.Println("Failed to public a message")
		}
		fmt.Printf("[x] Sent %s\n", body)
	}
}
