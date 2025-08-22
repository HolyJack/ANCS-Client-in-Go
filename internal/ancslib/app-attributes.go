package ancslib

import (
	"bytes"
	"errors"
)

type AppAttributes struct {
	CommandID      CommandID
	AppIndentifier string
	Attributes     []Attribute[AppAttributeID]
}

func NewAppAttributes(data []byte) (AppAttributes, error) {
	if len(data) == 0 {
		return AppAttributes{}, errors.New("empty data")
	}
	offset, commandID := parseCommandID(data, 0)
	offset, appIndentifier := parseTerminatedstring(data, offset)
	offset, attributes, err := parseAttributes[AppAttributeID](data, offset)

	if err != nil {
		return AppAttributes{}, err
	}

	return AppAttributes{
		CommandID:      commandID,
		AppIndentifier: appIndentifier,
		Attributes:     attributes,
	}, nil
}

func GetAppAttributes(appIndentifier string, attributeIDs []AppAttributeID) []byte {
	var buf bytes.Buffer

	buf.WriteByte(byte(GetAppAttributesID))
	buf.Write([]byte(appIndentifier))
	buf.WriteByte(byte(0))

	for _, attributeID := range attributeIDs {
		buf.WriteByte(byte(attributeID))
	}
	return buf.Bytes()
}
