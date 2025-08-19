package ancslib

import (
	"bytes"
	"encoding/binary"
	"errors"
)

type Notification struct {
	EventID         EventID
	EventFlags      byte
	CategoryID      CategoryID
	CategoryCount   int
	NotificationUID []byte
}

type NotificationAttributes struct {
	CommandID       CommandID
	NotificationUID []byte
	Attributes      []Attribute
}

type Attribute struct {
	AttributeID NotificationAttributeID
	Length      int
	Data        string
}

func NewNotification(data []byte) (Notification, error) {
	if len(data) != 8 {
		return Notification{}, errors.New("Incorrect data len")
	}

	eventID := EventID(data[0])
	eventFlags := data[1]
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

func (n Notification) GetNotificationAttributes(
	attributeIDs []NotificationAttributeID,
) []byte {
	var buf bytes.Buffer

	buf.WriteByte(byte(GetNotificationAttributes))
	buf.Write(n.NotificationUID[:])

	for _, attributeID := range attributeIDs {
		buf.WriteByte(byte(attributeID))
		buf.Write([]byte{0x80, 0x00})
	}

	return buf.Bytes()
}

func (a NotificationAttributes) GetAppAttributes() []byte {
	var buf bytes.Buffer
	return buf.Bytes()
}

func NewNotificationAttributes(data []byte) (NotificationAttributes, error) {
	if len(data) == 0 {
		return NotificationAttributes{}, errors.New("empty data")
	}

	offset, commandID := parseCommandID(data, 0)
	offset, notificationUID := parseNotificationUID(data, offset)
	offset, attributes, err := parseAttributes(data, offset)

	if err != nil {
		return NotificationAttributes{}, err
	}
	if offset != len(data) {
		return NotificationAttributes{}, errors.New("errors while parsing GetNotificationAttributes")
	}
	return NotificationAttributes{
		CommandID:       commandID,
		NotificationUID: notificationUID,
		Attributes:      attributes,
	}, nil
}

func parseCommandID(data []byte, offset int) (int, CommandID) {
	commandID := CommandID(data[offset])
	offset++
	return offset, commandID
}

func parseNotificationUID(data []byte, offset int) (int, []byte) {
	notificationUID := make([]byte, 4)
	copy(notificationUID, data[offset:offset+4])
	offset += 4
	return offset, notificationUID
}

func parseAttributes(data []byte, offset int) (int, []Attribute, error) {
	attributesList := make([]Attribute, 0)

	for offset < len(data) {
		var attribute Attribute
		var err error

		offset, attribute, err = parseAttribute(data, offset)

		attributesList = append(attributesList, attribute)
		if err != nil {
			return offset, nil, err
		}
	}
	return offset, attributesList, nil
}

func parseAttribute(data []byte, offset int) (int, Attribute, error) {
	attributeID := NotificationAttributeID(data[offset])
	offset++

	length := int(binary.LittleEndian.Uint16(data[offset : offset+2]))
	offset += 2
	if length+offset > len(data) {
		return offset, Attribute{}, errors.New("data lenght is out of bounds")
	}

	attributeData := make([]byte, length)
	copy(attributeData, data[offset:])

	return offset + length, Attribute{
		AttributeID: attributeID,
		Length:      length,
		Data:        string(attributeData),
	}, nil
}
