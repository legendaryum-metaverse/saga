package saga

import (
	"context"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type ConsumeChannel struct {
	channel   *amqp.Channel
	msg       *amqp.Delivery
	queueName string
}

const (
	NACKING_DELAY_MS = 5000 // 5 seconds
	MAX_NACK_RETRIES = 3
	// MAX_OCCURRENCE
	/**
	 * Define the maximum occurrence in a fail saga step of the nack delay with fibonacci strategy
	 * | Occurrence | Delay in the next nack |
	 * |------------|------------------------|
	 * | 17         | 0.44 hours  |
	 * | 18         | 0.72 hours  |
	 * | 19         | 1.18 hours  |
	 * | 20         | 1.88 hours  |
	 * | 21         | 3.04 hours  |
	 * | 22         | 4.92 hours  |
	 * | 23         | 7.96 hours  |
	 * | 24         | 12.87 hours |
	 * | 25         | 20.84 hours |
	 */
	MAX_OCCURRENCE = 19
)

// math.MaxInt8.
func (c *ConsumeChannel) NackWithDelay(delay time.Duration, maxRetries int32) (int32, time.Duration, error) {
	err := c.channel.Nack(c.msg.DeliveryTag, false, false)
	if err != nil {
		return 0, 0, fmt.Errorf("error nacking message: %w", err)
	}

	count := nextRetryCount(c.msg.Headers)

	if count > maxRetries {
		logMaxRetriesReached(c.queueName, maxRetries)
		return count, delay, nil
	}

	if c.msg.Headers == nil {
		c.msg.Headers = amqp.Table{}
	}
	c.msg.Headers["x-retry-count"] = count
	err = c.publishNackEvent(delay)
	if err != nil {
		return 0, 0, fmt.Errorf("error publishing nack event: %w", err)
	}
	return count, delay, nil
}

// NackWithFibonacciStrategy is a function that handles the nack of a message with a delay that increases with the fibonacci sequence.
// The delay is calculated as the fibonacci sequence of the occurrence of the message.
// The occurrence is the number of times the message has been nacked.
// The function returns the number of retries, the delay and the occurrence of the message.
func (c *ConsumeChannel) NackWithFibonacciStrategy(maxOccurrence, maxRetries int32) (int32, time.Duration, int32, error) {
	err := c.channel.Nack(c.msg.DeliveryTag, false, false)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("error nacking message: %w", err)
	}

	count := nextRetryCount(c.msg.Headers)

	occurrence := nextOccurrence(c.msg.Headers, maxOccurrence)

	delay := time.Duration(fibonacci(int(occurrence))) * time.Second

	if count > maxRetries {
		logMaxRetriesReached(c.queueName, maxRetries)
		return count, delay, occurrence, nil
	}

	if c.msg.Headers == nil {
		c.msg.Headers = amqp.Table{}
	}
	c.msg.Headers["x-retry-count"] = count
	c.msg.Headers["x-occurrence"] = occurrence

	err = c.publishNackEvent(delay)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("error publishing nack event: %w", err)
	}
	return count, delay, occurrence, nil
}

func (c *ConsumeChannel) publishNackEvent(delay time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if c.msg.Exchange == string(MatchingExchange) {
		// the header that is deleted is the one that has all the micros listening to a certain event,
		// otherwise the nacking reaches everyone.
		delete(c.msg.Headers, "all-micro")
		// deliver to one micro in particular, the one that is nacking
		c.msg.Headers["micro"] = c.queueName
		err := c.channel.PublishWithContext(
			ctx,
			string(MatchingRequeueExchange),
			"",
			false, // mandatory
			false, // immediate
			amqp.Publishing{
				Expiration:   fmt.Sprintf("%d", delay.Milliseconds()),
				Headers:      c.msg.Headers,
				Body:         c.msg.Body,
				DeliveryMode: amqp.Persistent,
				AppId:        c.msg.AppId,
				MessageId:    c.msg.MessageId,
			},
		)
		if err != nil {
			return fmt.Errorf("error publishing message: %w", err)
		}

	} else {
		// is a saga event
		err := c.channel.PublishWithContext(
			ctx,
			string(RequeueExchange),
			fmt.Sprintf("%s_routing_key", c.queueName),
			false,
			false,
			amqp.Publishing{
				Expiration:   fmt.Sprintf("%d", delay.Milliseconds()),
				Headers:      c.msg.Headers,
				Body:         c.msg.Body,
				DeliveryMode: amqp.Persistent,
				AppId:        c.msg.AppId,
				MessageId:    c.msg.MessageId,
			},
		)
		if err != nil {
			return fmt.Errorf("error publishing message: %w", err)
		}
	}
	return nil
}

func headerInt32(headers amqp.Table, key string) int32 {
	switch v := headers[key].(type) {
	case int32:
		return v
	case int64:
		return int32(v)
	case int:
		return int32(v)
	default:
		return 0
	}
}

func nextRetryCount(headers amqp.Table) int32 {
	return headerInt32(headers, "x-retry-count") + 1
}

func nextOccurrence(headers amqp.Table, maxOccurrence int32) int32 {
	occurrence := headerInt32(headers, "x-occurrence")
	if occurrence >= maxOccurrence {
		occurrence = 0
	}
	return occurrence + 1
}

func logMaxRetriesReached(queueName string, maxRetries int32) {
	log.Printf("MAX NACK RETRIES REACHED: %d - NACKING %s", maxRetries, queueName)
}
