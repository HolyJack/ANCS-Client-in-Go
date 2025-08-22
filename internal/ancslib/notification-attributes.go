package ancslib

import (
	"bytes"
	"errors"
)

type NotificationAttributes struct {
	CommandID       CommandID
	NotificationUID []byte
	Attributes      []Attribute[NotificationAttributeID]
}

func NewNotificationAttributes(data []byte) (NotificationAttributes, error) {
	if len(data) == 0 {
		return NotificationAttributes{}, errors.New("empty data")
	}

	offset, commandID := parseCommandID(data, 0)
	offset, notificationUID := parseNotificationUID(data, offset)
	offset, attributes, err := parseAttributes[NotificationAttributeID](data, offset)

	if err != nil {
		return NotificationAttributes{}, err
	}
	if offset != len(data) {
		return NotificationAttributes{}, errors.New("errors while parsing NotificationAttributes")
	}
	return NotificationAttributes{
		CommandID:       commandID,
		NotificationUID: notificationUID,
		Attributes:      attributes,
	}, nil
}

func GetNotificationAttributes(
	notificationUID []byte,
	attributeIDs []NotificationAttributeID,
) []byte {
	var buf bytes.Buffer

	buf.WriteByte(byte(GetNotificationAttributesID))
	buf.Write(notificationUID[:])

	for _, attributeID := range attributeIDs {
		buf.WriteByte(byte(attributeID))
		switch attributeID {
		case Title:
			buf.Write([]byte{0x40, 0x00})
		case Message:
			buf.Write([]byte{0x80, 0x00})
		case AppIdentifier:
			buf.Write([]byte{0x80, 0x00})

		}
	}

	return buf.Bytes()
}
