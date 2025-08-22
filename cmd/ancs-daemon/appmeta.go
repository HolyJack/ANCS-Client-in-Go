package main

import "holyjack/ancs-in-go/internal/ancslib"

type AppMeta struct {
	Indentifier string
	DisplayName string
}

func NewAppMeta(appAttributes ancslib.AppAttributes) AppMeta {
	displayName := ""
	for _, attribute := range appAttributes.Attributes {
		switch attribute.AttributeID {
		case ancslib.DisplayName:
			displayName = attribute.Data
		}
	}

	return AppMeta{
		Indentifier: appAttributes.AppIndentifier,
		DisplayName: displayName,
	}
}
