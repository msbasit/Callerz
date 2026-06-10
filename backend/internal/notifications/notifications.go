package notifications

// Package notifications provides in-app notification helpers.
// MVP: notifications are delivered via WebSocket events in the ws hub.
// Future: Web Push (VAPID), email digests, local-only AI summaries.

import "github.com/callerz/callerz/internal/models"

func Toast(title, body string) models.WSMessage {
	return models.WSMessage{
		Type: "notification",
		Payload: map[string]string{
			"title": title,
			"body":  body,
		},
	}
}

func RoomJoined(displayName string) models.WSMessage {
	return models.WSMessage{
		Type: "room.invite",
		Payload: map[string]string{
			"event":        "joined",
			"display_name": displayName,
		},
	}
}
