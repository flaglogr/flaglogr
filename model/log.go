package model

import "time"

type AnalyticsEvent struct {
	ID         uint        `gorm:"primaryKey" json:"-"`
	ProjectID  uint        `json:"-"` // The project this belongs to
	Analytics  []EventData `json:"analytics"`
	Identifier string      `json:"identifier"`
	DataType   string      `json:"dataType"` // Can be string, json, number
}

type EventData struct {
	ID               uint      `gorm:"primaryKey" json:"-"`
	AnalyticsEventID uint      `json:"-"`
	SessionID        string    `json:"sessionId"` // ID of the session cookie
	Timestamp        time.Time `json:"timestamp"` // Time of recording
	Data             string    `json:"data"`      // String encoded data
}

type EventIngestionRequestBody struct {
	EventId   string
	Data      string
	Timestamp time.Time
}
