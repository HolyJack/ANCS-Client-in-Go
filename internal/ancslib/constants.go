package ancslib

const (
	// ANCS - Apple Notification Center Service
	ANCSID = "7905F431-B5CE-4E99-A40F-4B1E122D00D0"
)

type ANCSCharacteristics string

const (
	NotificationSourceID ANCSCharacteristics = "9FBF120D-6301-42D9-8C58-25E699A21DBD"
	ControlPointID       ANCSCharacteristics = "69D1D8F3-45E1-49A8-9821-9BBDFDAAD9D9"
	DataSourceID         ANCSCharacteristics = "22EAC6E9-24D6-4BB5-BE44-B36ACE7C7BFB"
)

type CategoryID int

const (
	Other CategoryID = iota
	IcomingCall
	MissedCall
	Voicemail
	Social
	Schedule
	Email
	News
	HeathAndFitness
	BusinessAndFinance
	Location
	Entertainment
)

type EventID int

const (
	NotificationAdded EventID = iota
	NotificationModified
	NotificationRemoved
)

type EventFlag uint

const (
	Silent EventFlag = 1 << iota
	Important
	PreExisting
	PositiveAction
	NegativeAction
)

type CommandID int

const (
	GetNotificationAttributesID CommandID = iota
	GetAppAttributesID
	PerformNotificationActionID
)

type NotificationAttributeID int

const (
	AppIdentifier NotificationAttributeID = iota
	Title
	Subtitle
	Message
	MessageSize
	Date
	PositiveActionLabel
	NegativeActionLabel
)

type ActionID int

const (
	Positive ActionID = iota
	Negative
)

type AppAttributeID int

const (
	DisplayName AppAttributeID = iota
)
