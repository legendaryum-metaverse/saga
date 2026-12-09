package saga

import (
	"bytes"
	"encoding/json"
	"log"
	"sync"
	"testing"

	"github.com/legendaryum-metaverse/saga/event"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNextRetryCountToleratesMissingOrForeignHeaders(t *testing.T) {
	tests := []struct {
		name    string
		headers amqp.Table
		want    int32
	}{
		{name: "nil headers", headers: nil, want: 1},
		{name: "absent", headers: amqp.Table{}, want: 1},
		{name: "int32", headers: amqp.Table{"x-retry-count": int32(2)}, want: 3},
		{name: "int64", headers: amqp.Table{"x-retry-count": int64(2)}, want: 3},
		{name: "string", headers: amqp.Table{"x-retry-count": "2"}, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotPanics(t, func() {
				assert.Equal(t, tt.want, nextRetryCount(tt.headers))
			})
		})
	}
}

func TestNextOccurrenceToleratesMissingHeaders(t *testing.T) {
	assert.Equal(t, int32(1), nextOccurrence(nil, 19))
	assert.Equal(t, int32(3), nextOccurrence(amqp.Table{"x-occurrence": int32(2)}, 19))
	assert.Equal(t, int32(1), nextOccurrence(amqp.Table{"x-occurrence": int32(19)}, 19))
	assert.Equal(t, int32(1), nextOccurrence(amqp.Table{"x-occurrence": "x"}, 19))
}

func TestMaxRetriesLogOmitsBody(t *testing.T) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	logMaxRetriesReached("queue-a", 3)

	out := buf.String()
	assert.Contains(t, out, "queue-a")
	assert.NotContains(t, out, "secret@example.com")
}

func TestConcurrentPublishConnectionIsRaceFree(t *testing.T) {
	prevURI := RabbitUri
	RabbitUri = "amqp://guest:guest@127.0.0.1:1/"
	defer func() { RabbitUri = prevURI }()

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = getSendChannel()
		}()
	}
	wg.Wait()
}

func TestAuthNewUserPayloadCreatedAtIsOptional(t *testing.T) {
	var old event.AuthNewUserPayload
	require.NoError(t, json.Unmarshal([]byte(`{"id":"1","email":"a@b.c","username":"u","userlastname":"l"}`), &old))
	assert.Empty(t, old.CreatedAt)

	raw, err := json.Marshal(event.AuthNewUserPayload{ID: "1"})
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "createdAt")

	var withDate event.AuthNewUserPayload
	require.NoError(t, json.Unmarshal([]byte(`{"id":"1","createdAt":"2026-12-09T10:00:00Z"}`), &withDate))
	assert.Equal(t, "2026-12-09T10:00:00Z", withDate.CreatedAt)
}

func TestPlayerRegisteredAmountKeepsDoublePrecision(t *testing.T) {
	var p event.LegendEventsPlayerRegisteredPayload
	require.NoError(t, json.Unmarshal([]byte(`{"eventId":1,"userId":"u","amountPaid":19.99}`), &p))
	require.NotNil(t, p.AmountPaid)
	assert.InDelta(t, 19.99, *p.AmountPaid, 1e-9)
}
