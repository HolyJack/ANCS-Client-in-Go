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

	NotificationChan           chan ancslib.Notification
	NotificationAttributesChan chan ancslib.NotificationAttributes
	AppAttributesChan          chan ancslib.AppAttributes
}

var (
	notificationAttributesList = []ancslib.NotificationAttributeID{
		ancslib.Title,
		ancslib.Message,
		ancslib.Date,
		ancslib.AppIdentifier,
	}
	appAttributesList = []ancslib.AppAttributeID{
		ancslib.DisplayName,
	}
)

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
		return ANCSService{}, fmt.Errorf("ANCS isn't found on device: %v\rawNotification", device.Address)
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

	ancsService.NotificationChan = make(chan ancslib.Notification)
	ancsService.NotificationAttributesChan = make(chan ancslib.NotificationAttributes)
	ancsService.AppAttributesChan = make(chan ancslib.AppAttributes)

	return ancsService, nil
}

func (a ANCSService) NotificationSourceHandler(data []byte) {
	switch ancslib.EventID(data[0]) {
	case ancslib.NotificationAdded:
		log.Println("Added Notification")
		notification, err := ancslib.NewNotification(data)
		if err != nil {
			log.Println("ancslib.NewNotification: ", err)
		}
		a.NotificationChan <- notification
	case ancslib.NotificationModified:
		log.Println("Modified Notificationn")
	case ancslib.NotificationRemoved:
		log.Println("Removed Notificationn")
	}
}

func (a ANCSService) DataSourceHandler(data []byte) {
	switch ancslib.CommandID(data[0]) {
	case ancslib.GetNotificationAttributesID:
		log.Println("Received GetNotificationAttributes")
		notificationAttributes, err := ancslib.NewNotificationAttributes(data)
		if err != nil {
			log.Println("Parsing error: ", err)
			return
		}
		a.NotificationAttributesChan <- notificationAttributes
	case ancslib.GetAppAttributesID:
		log.Println("Received GetAppAttributes")
		appAttributes, err := ancslib.NewAppAttributes(data)
		if err != nil {
			log.Println("Parsing error: ", err)
			return
		}
		a.AppAttributesChan <- appAttributes
	case ancslib.PerformNotificationActionID:
		log.Println("wow some notification action")
	}
}

func (a ANCSService) DataHandler() {
	appMetaCache := make(map[string]AppMeta)
	waitList := make(map[string][]PendingNotification)
	for {
		select {
		case notification := <-a.NotificationChan:
			log.Println("Handling notification")
			notificationAttributesListCopy := make([]ancslib.NotificationAttributeID, len(notificationAttributesList))
			copy(notificationAttributesListCopy, notificationAttributesList)

			if notification.EventFlags&ancslib.PositiveAction != 0 {
				notificationAttributesListCopy = append(notificationAttributesListCopy, ancslib.PositiveActionLabel)
			}
			if notification.EventFlags&ancslib.NegativeAction != 0 {
				notificationAttributesListCopy = append(notificationAttributesListCopy, ancslib.NegativeActionLabel)
			}

			notificationAttributesRequest := ancslib.GetNotificationAttributes(
				notification.NotificationUID,
				notificationAttributesListCopy,
			)
			_, err := a.ControlPoint.WriteWithoutResponse(notificationAttributesRequest)
			if err != nil {
				log.Println("An error while writing to ControlPoint: ", err)
			}

		case notificationAttributes := <-a.NotificationAttributesChan:
			log.Println("Handling notification attributes")
			pendingNotification := NewPedingNotification(notificationAttributes)
			log.Printf("PendingNotification: %+v\n", pendingNotification)

			if appAttributes, ok := appMetaCache[pendingNotification.AppIdentifier]; ok {
				pendingNotification.AppDisplayName = appAttributes.DisplayName
				go pendingNotification.PushDbus()
				continue
			}

			l, ok := waitList[pendingNotification.AppIdentifier]
			if !ok {
				l := make([]PendingNotification, 0)
				waitList[pendingNotification.AppIdentifier] = l
			}
			waitList[pendingNotification.AppIdentifier] = append(l, pendingNotification)

			appAttributesRequest := ancslib.GetAppAttributes(
				pendingNotification.AppIdentifier,
				appAttributesList,
			)
			_, err := a.ControlPoint.WriteWithoutResponse(appAttributesRequest)
			if err != nil {
				log.Println("An error while writing to ControlPoint: ", err)
			}

		case appAttributes := <-a.AppAttributesChan:
			log.Println("Handling app attributes")
			log.Printf("appAttributes: %+v\n", appAttributes)
			appMeta := NewAppMeta(appAttributes)
			log.Printf("appAttributes: %+v\n", appMeta)
			appMetaCache[appMeta.Indentifier] = appMeta

			l, ok := waitList[appMeta.Indentifier]
			if !ok {
				continue
			}
			delete(waitList, appMeta.Indentifier)

			for _, pendingNotification := range l {
				pendingNotification.AppDisplayName = appMeta.DisplayName
				go pendingNotification.PushDbus()
			}
			log.Printf("waitList: %+v\n", l)
		}
	}
}

func (a ANCSService) Enable() error {
	err := a.DataSource.EnableNotifications(a.DataSourceHandler)
	if err != nil {
		return err
	}
	err = a.NotificationSource.EnableNotifications(a.NotificationSourceHandler)
	if err != nil {
		return err
	}
	go a.DataHandler()
	return nil
}
