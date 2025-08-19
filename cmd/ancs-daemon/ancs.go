package main

import (
	"errors"
	"fmt"
	"holyjack/ancs-in-go/internal/ancslib"
	"log"
	"strings"

	"tinygo.org/x/bluetooth"
)

type ANCSService struct {
	service            *bluetooth.DeviceService
	NotificationSource *bluetooth.DeviceCharacteristic
	ControlPoint       *bluetooth.DeviceCharacteristic
	DataSource         *bluetooth.DeviceCharacteristic
}

func NewANCS(device bluetooth.Device) (ANCSService, error) {
	ancsService := ANCSService{}
	services, err := device.DiscoverServices(nil)
	if err != nil {
		return ANCSService{}, err
	}
	for _, s := range services {
		if strings.ToUpper(s.String()) == ancslib.ANCSID {
			ancsService.service = &s
		}
	}
	if ancsService.service == nil {
		return ANCSService{}, fmt.Errorf("ANCS isn't found on device: %v\n", device.Address)
	}

	characteristics, err := ancsService.service.DiscoverCharacteristics(nil)
	for _, c := range characteristics {
		uuid := strings.ToUpper(c.String())

		switch ancslib.ANCSCharacteristics(uuid) {
		case ancslib.NotificationSourceID:
			ancsService.NotificationSource = &c
		case ancslib.ControlPointID:
			ancsService.ControlPoint = &c
		case ancslib.DataSourceID:
			ancsService.DataSource = &c
		}

		if ancsService.NotificationSource != nil && ancsService.ControlPoint != nil && ancsService.DataSource != nil {
			break
		}
	}

	if ancsService.NotificationSource == nil {
		return ancsService, errors.New("Notification Source not found")
	}
	if ancsService.ControlPoint == nil {
		return ancsService, errors.New("Cointrol Point not found")
	}
	if ancsService.DataSource == nil {
		return ancsService, errors.New("Data source not found")
	}
	return ancsService, nil
}

func (a ANCSService) Enable() error {
	notificationsChan := make(chan ancslib.Notification)

	err := a.DataSource.EnableNotifications(func(data []byte) {
		switch ancslib.CommandID(data[0]) {
		case ancslib.GetNotificationAttributes:
			must("parse notification attributes", handleGetNotificationAttributes(data))
		case ancslib.GetAppAttributes:
			must("parse application attributes", handleGetNotificationAttributes(data))
		case ancslib.PerformNotificationAction:
			log.Println("wow some notification action")
		}
	})

	if err != nil {
		return err
	}

	err = a.NotificationSource.EnableNotifications(func(data []byte) {
		switch ancslib.EventID(data[0]) {
		case ancslib.NotificationAdded:
			notification, err := ancslib.NewNotification(data)
			if err != nil {
				log.Println("Error while parsing notification: ", err)
			}
			notificationsChan <- notification
		case ancslib.NotificationModified:
			log.Println("Notificationn Modified")
		case ancslib.NotificationRemoved:
			log.Println("Notificationn Removed")
		}
	})

	if err != nil {
		return err
	}

	go func() {
		for notification := range notificationsChan {
			log.Printf("Requesting attributes for: %+v\n", notification)
			attributeIDS := make([]ancslib.NotificationAttributeID, 0)
			attributeIDS = append(attributeIDS, ancslib.AppIdentifier)
			attributeIDS = append(attributeIDS, ancslib.Title)
			attributeIDS = append(attributeIDS, ancslib.Message)

			attributesRequest := notification.GetNotificationAttributes(attributeIDS)
			_, err := a.ControlPoint.WriteWithoutResponse(attributesRequest)
			must("write to control point", err)
		}
	}()

	return nil
}
