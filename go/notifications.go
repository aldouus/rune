//go:build cgo && !js

package rune

/*
#include "bridge.h"
extern void runeGoNotification(unsigned char *, size_t, unsigned char *, size_t, unsigned char *, size_t);
extern void runeGoNotifyPermission(uintptr_t, uint8_t);
static inline char *prepareNotifications(void) {
    return rune_go_notifications(runeGoNotification);
}
static inline void checkNotifications(bool prompt, bool sound, uintptr_t token) {
    rune_go_notify_permission(prompt, sound, token, runeGoNotifyPermission);
}
*/
import "C"

import (
	"encoding/json"
	"errors"
	"runtime/cgo"
	"strings"
	"sync"
	"unsafe"
)

type Notification struct {
	ID             string               `json:"id"`
	Title          string               `json:"title"`
	Body           string               `json:"body,omitempty"`
	Group          string               `json:"group,omitempty"`
	Payload        string               `json:"payload,omitempty"`
	Actions        []NotificationAction `json:"actions,omitempty"`
	Sound          bool                 `json:"sound,omitempty"`
	ExpiresSeconds uint32               `json:"expires,omitempty"`
}

type NotificationAction struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type NotificationClick struct{ ID, Action, Payload string }

type NotificationPermission uint8

const (
	NotificationsUnavailable NotificationPermission = iota
	NotificationsUndetermined
	NotificationsDenied
	NotificationsAllowed
	NotificationsProvisional
)

var clicks = make(chan NotificationClick, 128)
var prepareNotifications = sync.OnceValue(func() error { return result(C.prepareNotifications()) })

// PrepareNotifications installs the process-wide delegate. Call it once on
// the main thread before launching the window. Drain the channel promptly.
// The platform callback drops new clicks if 128 are already waiting.
func PrepareNotifications() (<-chan NotificationClick, error) {
	if err := prepareNotifications(); err != nil {
		return nil, err
	}
	return clicks, nil
}

//export runeGoNotification
func runeGoNotification(id *C.uchar, n C.size_t, action *C.uchar, m C.size_t, data *C.uchar, size C.size_t) {
	click := NotificationClick{
		ID:      C.GoStringN((*C.char)(unsafe.Pointer(id)), C.int(n)),
		Action:  C.GoStringN((*C.char)(unsafe.Pointer(action)), C.int(m)),
		Payload: C.GoStringN((*C.char)(unsafe.Pointer(data)), C.int(size)),
	}
	select {
	case clicks <- click:
	default:
	}
}

// CheckNotifications reads permission without prompting.
func CheckNotifications() <-chan NotificationPermission { return notificationPermission(false, false) }

// RequestNotifications requests permission after an explicit user action.
func RequestNotifications(sound bool) <-chan NotificationPermission {
	return notificationPermission(true, sound)
}

func notificationPermission(prompt, sound bool) <-chan NotificationPermission {
	done := make(chan NotificationPermission, 1)
	C.checkNotifications(C.bool(prompt), C.bool(sound), C.uintptr_t(cgo.NewHandle(done)))
	return done
}

//export runeGoNotifyPermission
func runeGoNotifyPermission(token C.uintptr_t, permission C.uint8_t) {
	id := cgo.Handle(token)
	defer id.Delete()
	id.Value().(chan NotificationPermission) <- NotificationPermission(permission)
}

func notify(command uint8, value string, count uint32) error {
	if strings.IndexByte(value, 0) >= 0 {
		return errors.New("rune: invalid notification argument")
	}
	arg := C.CString(value)
	defer C.free(unsafe.Pointer(arg))
	return result(C.rune_go_notify(C.uint8_t(command), arg, C.uint32_t(count)))
}

func validID(s string) bool { return strings.TrimSpace(s) != "" && strings.IndexByte(s, 0) < 0 }

// PostNotification submits a native notification. A nil error indicates
// submission. The system can defer or suppress delivery. Treat all click
// data as untrusted and revalidate the action before performing it.
func PostNotification(n Notification) error {
	if !validID(n.ID) || !validID(n.Title) || strings.IndexByte(n.Group, 0) >= 0 {
		return errors.New("rune: invalid notification ID, title or group")
	}
	seen := make(map[string]bool)
	for _, a := range n.Actions {
		if !validID(a.ID) || !validID(a.Label) || seen[a.ID] {
			return errors.New("rune: invalid or duplicate notification action")
		}
		seen[a.ID] = true
	}
	b, err := json.Marshal(n)
	if err != nil {
		return err
	}
	if len(b) > 65536 {
		return errors.New("rune: notification exceeds 64 KiB")
	}
	return notify(0, string(b), 0)
}

func RemoveNotification(id string) error {
	if !validID(id) {
		return errors.New("rune: invalid notification ID")
	}
	return notify(1, id, 0)
}
func RemoveNotificationGroup(group string) error {
	if !validID(group) {
		return errors.New("rune: invalid notification group")
	}
	return notify(2, group, 0)
}

// SetBadge sets the app badge. Zero removes it.
func SetBadge(count uint32) error { return notify(3, "", count) }
