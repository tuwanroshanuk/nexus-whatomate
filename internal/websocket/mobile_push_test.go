package websocket

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMobileMessageRecipient(t *testing.T) {
	assigned := uuid.New()
	recipient, ok := mobileMessageRecipient(map[string]any{
		"direction":        "incoming",
		"assigned_user_id": assigned.String(),
	})
	require.True(t, ok)
	assert.Equal(t, assigned, recipient)
}

func TestMobileMessageRecipientSkipsNoise(t *testing.T) {
	assigned := uuid.New().String()
	for _, payload := range []any{
		map[string]any{"direction": "outgoing", "assigned_user_id": assigned},
		map[string]any{"direction": "incoming", "assigned_user_id": ""},
		map[string]any{"direction": "incoming"},
		"invalid",
	} {
		_, ok := mobileMessageRecipient(payload)
		assert.False(t, ok)
	}
}

func TestNewMessagesAreMirroredToMobile(t *testing.T) {
	assert.True(t, shouldMirrorToMobile(TypeNewMessage))
}

func TestMobilePreviewIsBounded(t *testing.T) {
	for _, body := range []string{"🤙", "<", "න"} {
		long := strings.Repeat(body, 6000)
		preview, err := notificationPayload(WSMessage{Type: TypeNewMessage, Payload: map[string]any{
			"id":               "message-id",
			"contact_id":       "contact-id",
			"content":          map[string]string{"body": long},
			"reply_to_message": long,
			"media_url":        "private-media",
		}})
		require.NoError(t, err)
		assert.Less(t, len(preview), 3000)
		assert.Contains(t, string(preview), "contact-id")
		assert.NotContains(t, string(preview), "private-media")
		assert.NotContains(t, string(preview), "reply_to_message")
		assert.Contains(t, string(preview), "…")
	}
}

func TestCallPushPreservesOnlyRoutingAndDisplayFields(t *testing.T) {
	payload, err := notificationPayload(WSMessage{Type: TypeCallTransferWaiting, Payload: map[string]any{
		"id": "transfer", "whatsapp_call_id": "call", "caller_phone": "1234", "sdp_offer": "private",
	}})
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"transfer","whatsapp_call_id":"call","caller_phone":"1234"}`, string(payload))
}

func TestPushDiagnosticsUseCurrentRegistration(t *testing.T) {
	user, org := uuid.New(), uuid.New()
	client := NewClient(nil, nil, user, org)
	client.registerPushFn = func(u, o uuid.UUID, p PushRegistrationPayload) error {
		assert.Equal(t, user, u)
		assert.Equal(t, org, o)
		assert.Equal(t, "this-device", p.Token)
		return nil
	}
	client.unregisterPushFn = func(_, _ uuid.UUID, _ string) error { return nil }
	client.handleMessage([]byte(`{"type":"test_push"}`))
	require.Empty(t, client.send)
	client.handleMessage([]byte(`{"type":"register_push_token","payload":{"token":"this-device"}}`))
	require.Len(t, client.send, 1)
	var ack WSMessage
	require.NoError(t, json.Unmarshal(<-client.send, &ack))
	assert.Equal(t, TypePushRegistered, ack.Type)
	body, ok := ack.Payload.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, true, body["registered"])
	assert.Contains(t, body, "fcm_enabled")

	client.lastPushTest = time.Now()
	client.handleMessage([]byte(`{"type":"test_push","payload":{"token":"other-device"}}`))
	require.Len(t, client.send, 1)
	assert.Contains(t, string(<-client.send), "Wait 30 seconds")
	assert.Equal(t, "this-device", client.pushToken)
	client.handleMessage([]byte(`{"type":"unregister_push_token","payload":{"token":"this-device"}}`))
	client.handleMessage([]byte(`{"type":"test_push"}`))
	assert.Empty(t, client.send)
}
