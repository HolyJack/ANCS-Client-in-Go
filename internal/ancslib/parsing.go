package ancslib

import (
	"encoding/binary"
	"errors"
)

type Attribute[T any] struct {
	AttributeID T
	Length      int
	Data        string
}

func parseAttributes[T ~int](data []byte, offset int) (int, []Attribute[T], error) {
	attributesList := make([]Attribute[T], 0)

	for offset < len(data) {
		var attribute Attribute[T]
		var err error
		offset, attribute, err = parseAttribute[T](data, offset)

		if err != nil {
			return offset, nil, err
		}
		attributesList = append(attributesList, attribute)
	}
	return offset, attributesList, nil
}

func parseAttribute[T ~int](data []byte, offset int) (int, Attribute[T], error) {
	attributeID := T(data[offset])
	offset++

	length := int(binary.LittleEndian.Uint16(data[offset : offset+2]))
	offset += 2
	if length+offset > len(data) {
		return offset, Attribute[T]{}, errors.New("data length is out of bounds")
	}

	attributeData := make([]byte, length)
	copy(attributeData, data[offset:offset+length])

	return offset + length, Attribute[T]{
		AttributeID: attributeID,
		Length:      length,
		Data:        string(attributeData),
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

func parseTerminatedstring(data []byte, offset int) (int, string) {
	s := ""
	for offset < len(data) {
		if data[offset] == byte(0) {
			break
		}
		s += string(data[offset])
		offset++
	}
	offset++
	return offset, s
}
