package saga

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/legendaryum-metaverse/saga/event"
	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	sendChannel       *amqp.Channel
	publishConnection *amqp.Connection
)

var publishMu sync.Mutex

func getPublishConnection() (*amqp.Connection, error) {
	if publishConnection != nil && !publishConnection.IsClosed() {
		return publishConnection, nil
	}
	publishConnection = nil
	sendChannel = nil
	if RabbitUri == "" {
		return nil, fmt.Errorf("RabbitUri is not set")
	}
	conn, err := amqp.Dial(RabbitUri)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}
	publishConnection = conn
	return publishConnection, nil
}

func getSendChannel() (*amqp.Channel, error) {
	publishMu.Lock()
	defer publishMu.Unlock()
	if sendChannel != nil && !sendChannel.IsClosed() {
		return sendChannel, nil
	}
	sendChannel = nil
	conn, err := getPublishConnection()
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open a channel: %w", err)
	}
	sendChannel = ch
	return sendChannel, nil
}

func PublishEvent(payload event.PayloadEvent) error {
	return PublishEventWithContext(context.Background(), payload)
}

// PublishEventWithContext publishes an event propagating the operation carried
// by ctx as an AMQP header, so consumers resolve it without extra work.
func PublishEventWithContext(ctx context.Context, payload event.PayloadEvent) error {
	channel, err := getSendChannel()
	if err != nil {
		return fmt.Errorf("error getting send channel: %w", err)
	}

	// Generate UUID v7 for event tracking
	eventID := uuid.Must(uuid.NewV7()).String()

	// Get publisher microservice name from stored config
	config := GetStoredConfig()
	if config == nil {
		return fmt.Errorf("config not initialized - cannot determine publisher microservice")
	}
	publisherMicroservice := string(config.Microservice)

	headerEvent := getEventObject(payload.Type())
	headersArgs := amqp.Table{
		"all-micro": "yes",
	}
	for k, v := range headerEvent {
		headersArgs[k] = v
	}
	headersArgs = applyOperationHeader(ctx, headersArgs)

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	publishCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = channel.PublishWithContext(
		publishCtx,
		string(MatchingExchange),
		"",
		false, // mandatory
		false, // immediate
		amqp.Publishing{
			Headers:      headersArgs,
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent,
			MessageId:    eventID,               // UUID v7 for event tracking
			AppId:        publisherMicroservice, // Publisher microservice name
		},
	)
	if err != nil {
		return fmt.Errorf("error publishing message: %w", err)
	}
	timestamp := uint64(time.Now().UnixMilli())
	auditPayload := event.AuditPublishedPayload{
		PublisherMicroservice: publisherMicroservice,
		PublishedEvent:        string(payload.Type()),
		PublishedAt:           timestamp,
		EventID:               eventID,
	}
	// The goroutine outlives the caller's context, so the operation is captured
	// into a detached context before spawning it.
	auditCtx := detachOperation(ctx)
	// Emit audit.published event (fire-and-forget - never fail the main flow)
	go func() {
		if auditErr := PublishAuditEventWithContext(auditCtx, &auditPayload); auditErr != nil {
			log.Printf("Failed to emit audit.published event: %v", auditErr)
		}
	}()

	return nil
}
