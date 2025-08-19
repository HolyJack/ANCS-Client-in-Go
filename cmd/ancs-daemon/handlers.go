package main

import "holyjack/ancs-in-go/internal/ancslib"

func handleGetNotificationAttributes(data []byte) error {
	notificationAttributes, err := ancslib.NewNotificationAttributes(data)
	if err != nil {
		return err
	}
	notification := Notification{}
	for _, attribute := range notificationAttributes.Attributes {
		switch attribute.AttributeID {
		case ancslib.AppIdentifier:
			notification.AppDisplayName = attribute.Data
		case ancslib.Title:
			notification.Title = attribute.Data
		case ancslib.Message:
			notification.Message = attribute.Data
		}
	}
	if err := notification.PushDbus(); err != nil {
		return err
	}
	return nil
}

func handleGetApplicationAttributes(data []byte) error {
	return nil
}
