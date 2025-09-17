package internal

import (
	"log"

	"github.com/rabbitmq/amqp091-go"
	amqp "github.com/rabbitmq/amqp091-go"
)

type (
	//interface con los metodos connect to channel, publish, consume, close
	RabbitMQInterface interface {
		Connect() error
		Channel() error
		DeclareQueue(queueName string) (amqp.Queue, error)
		Publish(queueName string, body string) error
		Consume(queueName string) (<-chan amqp.Delivery, error)
		Close() error
	}

	//implementacion de la interfaz
	RabbitMQ struct {
		config     RabbitMQConfig
		connection *amqp.Connection
		channel    *amqp.Channel
	}
)

func NewRabbitMQ(config RabbitMQConfig) *RabbitMQ {
	return &RabbitMQ{
		config: config,
	}
}

func (rc *RabbitMQ) Connect() error {
	conn, err := amqp091.Dial(rc.config.GetDSN())
	if err != nil {
		log.Println("Failed to connect to RabbitMQ:", err)
		return err
	}
	rc.connection = conn
	return nil
}

func (rc *RabbitMQ) Channel() error {
	if rc.connection == nil {
		return amqp.ErrClosed
	}
	ch, err := rc.connection.Channel()
	if err != nil {
		log.Println("Failed to open a channel:", err)
		return err
	}
	rc.channel = ch
	return nil
}

func (rc *RabbitMQ) DeclareQueue(queueName string) (amqp.Queue, error) {
	if rc.channel == nil {
		return amqp.Queue{}, amqp.ErrClosed
	}
	q, err := rc.channel.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Println("Failed to declare a queue:", err)
		return amqp.Queue{}, err
	}
	return q, nil
}

func (rc *RabbitMQ) Publish(queueName string, body string) error {
	if rc.channel == nil {
		return amqp.ErrClosed
	}
	err := rc.channel.Publish(
		"", //directo
		queueName,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        []byte(body),
		},
	)
	if err != nil {
		log.Println("Failed to publish a message:", err)
		return err
	}
	return nil
}

/*
Metodo para consumir mensajes de la cola
Devuelve un channel porque internamente consume crea un channel para enviar los mensajes.
Un canal permite comunicar diferentes goroutines de manera segura y eficiente.
En donde use el consume, yo debo crear una goroutine que escuche en ese canal y procese los mensajes a medida que llegan e que bloquee el hilo principal sin que se termine el programa.
A medida que lleguen mensajes a  el resultado del consume, la goroutine los va a ir procesando.
*/
func (rc *RabbitMQ) Consume(queueName string) (<-chan amqp.Delivery, error) {
	if rc.channel == nil {
		return nil, amqp.ErrClosed
	}
	msgs, err := rc.channel.Consume(
		queueName,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Println("Failed to consume messages:", err)
		return nil, err
	}
	return msgs, nil
}

func (rc *RabbitMQ) Close() error {
	var err error
	if rc.channel != nil {
		if e := rc.channel.Close(); e != nil {
			log.Println("Failed to close channel:", e)
			err = e
		}
	}
	if rc.connection != nil {
		if e := rc.connection.Close(); e != nil {
			log.Println("Failed to close connection:", e)
			err = e
		}
	}
	return err
}
