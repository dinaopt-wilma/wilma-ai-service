package service

import (
	amqp "github.com/rabbitmq/amqp091-go"
	"time"
)

type RabbitMQService struct {
	url             string
	queueName       string
	reconnectDelay  time.Duration
	conn            *amqp.Connection
	channel         *amqp.Channel
	provider        LLMProvider
	notifyConnClose chan *amqp.Error
	notifyChanClose chan *amqp.Error
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
