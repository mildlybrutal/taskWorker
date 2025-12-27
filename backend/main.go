package main

import (
	"flag"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	mode := flag.String("mode", "producer", "Run as 'producer' or 'worker'")
	flag.Parse()

	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalf("Failed to connect to rabbitmq: %v", err)
	}

	defer conn.Close()

	ch, err := conn.Channel()

	if err != nil {
		fmt.Println("Failed to open a  channel")
	}

	defer ch.Close()

	q, err := ch.QueueDeclare("task_queue", true, false, false, false, nil)

	if err != nil {
		fmt.Println("Failed to declare task queue")
	}

	if *mode == "producer" {
		produceMessages(ch, q.Name)
	} else {
		worker(ch, q.Name)
	}
}
