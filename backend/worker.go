package main

import (
	"fmt"
	"log"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func worker(ch *amqp.Channel, queueName string) {
	err := ch.Qos(1, 0, false)

	if err != nil {
		fmt.Println("Failed to set QoS")
	}
	msgs, err := ch.Consume(queueName, "", false, false, false, false, nil)

	if err != nil {
		fmt.Println("Failed to register command")
	}

	forever := make(chan struct{})

	go func() {
		for d := range msgs {
			fmt.Printf("Recieved: %s\n", d.Body)

			//Error simulation
			if string(d.Body) == "poison pill" {
				fmt.Println("!!! CRITICAL ERROR: Encountered poison pill. Crashing worker...")
				os.Exit(1) // Simulate a hard crash
			}
			//heavy work simulation

			dotCount := 2
			time.Sleep(time.Duration(dotCount) * time.Second)
			log.Printf("Done with %s", d.Body)
			d.Ack(false)
		}
	}()

	fmt.Println(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever
}
