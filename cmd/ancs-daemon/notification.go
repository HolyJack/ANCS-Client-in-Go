package main

import "github.com/godbus/dbus/v5"

type Notification struct {
	AppDisplayName string
	Title          string
	Message        string
}

func (n Notification) PushDbus() error {
	conn, err := dbus.SessionBus()
	if err != nil {
		return err
	}
	defer conn.Close()
	obj := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")
	var id uint32
	err = obj.Call("org.freedesktop.Notifications.Notify", 0,
		n.AppDisplayName,          // app_name
		uint32(0),                 // replaces_id
		"",                        // app_icon
		n.Title,                   // summary
		n.Message,                 // body
		[]string{},                // actions
		map[string]dbus.Variant{}, // hints
		int32(-1),                 // expire_timeout ms
	).Store(&id)
	if err != nil {
		return err
	}
	return nil
}
