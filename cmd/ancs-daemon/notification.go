package main

import (
	"holyjack/ancs-in-go/internal/ancslib"
	"time"

	"github.com/godbus/dbus/v5"
)

type PendingNotification struct {
	Title               string
	Message             string
	Date                string
	AppIdentifier       string
	AppDisplayName      string
	PositiveActionLabel string
	NegativeActionLabel string
}

func NewPedingNotification(
	notificationAttributes ancslib.NotificationAttributes,
) PendingNotification {
	pendingNotification := PendingNotification{}
	var attrMap = map[ancslib.NotificationAttributeID]*string{
		ancslib.AppIdentifier:       &pendingNotification.AppIdentifier,
		ancslib.Title:               &pendingNotification.Title,
		ancslib.Message:             &pendingNotification.Message,
		ancslib.Date:                &pendingNotification.Date,
		ancslib.PositiveActionLabel: &pendingNotification.PositiveActionLabel,
		ancslib.NegativeActionLabel: &pendingNotification.NegativeActionLabel,
	}

	for _, attribute := range notificationAttributes.Attributes {
		if ptr, ok := attrMap[attribute.AttributeID]; ok {
			*ptr = attribute.Data
		}
	}

	return pendingNotification
}

func parseCustomTimestamp(ts string) (time.Time, error) {
	layout := "20060102T150405" // layout matching your format
	return time.Parse(layout, ts)
}

func (n PendingNotification) PushDbus() error {
	conn, err := dbus.SessionBus()
	hints := make(map[string]dbus.Variant)
	hints["desktop-entry"] = dbus.MakeVariant(n.AppDisplayName)
	hints["timestamp"] = dbus.MakeVariant(n.Date)

	actions := make([]string, 0)

	if len(n.PositiveActionLabel) > 0 {
		actions = append(actions, n.PositiveActionLabel)
	}
	if len(n.NegativeActionLabel) > 0 {
		actions = append(actions, n.NegativeActionLabel)
	}
	if err != nil {
		return err
	}
	defer conn.Close()
	obj := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")
	var id uint32
	err = obj.Call("org.freedesktop.Notifications.Notify", 0,
		n.AppDisplayName, // app_name
		uint32(0),        // replaces_id
		"",               // app_icon
		n.Title,          // summary
		n.Message,        // body
		actions,          // actions
		hints,            // hints
		int32(-1),        // expire_timeout ms
	).Store(&id)
	if err != nil {
		return err
	}
	return nil
}
