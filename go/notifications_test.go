//go:build cgo && !js

package rune

import (
	"strings"
	"testing"
)

func TestHeadlessNotifications(t *testing.T) {
	t.Setenv("RUNE_NOTIFY", "memory")
	if _, err := PrepareNotifications(); err != nil {
		t.Fatal(err)
	}
	if <-CheckNotifications() != NotificationsUnavailable || <-RequestNotifications(true) != NotificationsUnavailable {
		t.Fatal("unexpected system notification permission")
	}
	note := Notification{ID: "n1", Title: "Hello", Actions: []NotificationAction{{ID: "read", Label: "Mark read"}}}
	if err := PostNotification(note); err == nil || !strings.Contains(err.Error(), "unavailable") {
		t.Fatal(err)
	}
	note.Actions = append(note.Actions, note.Actions[0])
	if err := PostNotification(note); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatal(err)
	}
	if SetBadge(0) != nil || RemoveNotification("n1") != nil || RemoveNotificationGroup("inbox") != nil {
		t.Fatal("headless cleanup failed")
	}
	if RemoveNotification("") == nil || RemoveNotificationGroup("a\x00b") == nil {
		t.Fatal("empty notification key")
	}
}
