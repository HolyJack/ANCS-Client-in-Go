package ancslib

import (
	"errors"
)

type Notification struct {
	EventID         EventID
	EventFlags      EventFlag
	CategoryID      CategoryID
	CategoryCount   int
	NotificationUID []byte
}

func NewNotification(data []byte) (Notification, error) {
	if len(data) != 8 {
		return Notification{}, errors.New("Incorrect data len")
	}

	eventID := EventID(data[0])
	eventFlags := EventFlag(data[1])
	categoryID := CategoryID(data[2])
	categoryCount := int(data[3])
	notificationUID := make([]byte, 4)
	copy(notificationUID, data[4:8])

	return Notification{
		EventID:         eventID,
		EventFlags:      eventFlags,
		CategoryID:      categoryID,
		CategoryCount:   categoryCount,
		NotificationUID: notificationUID,
	}, nil
}
