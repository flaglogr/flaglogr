package model

import (
	"gorm.io/gorm"
)

func (db *DBConnector) GetLogEvents(projectid uint, uid uint) ([]AnalyticsEvent, error) {
	// FIX: access control
	return gorm.G[AnalyticsEvent](db.DB).Where("project_id = ?", projectid).Find(ctx)
}

func (db *DBConnector) GetLogs(projectid uint, offset uint, count uint) ([]AnalyticsEvent, error) {
	if count > 100 {
		count = 100
	}
	// FIX: access control
	return gorm.G[AnalyticsEvent](db.DB).Where("project_id = ?", projectid).Offset(int(offset)).Limit(int(count)).Preload("Analytics", nil).Find(ctx)
}

func (db *DBConnector) getLogEventIdentifierToIdMapping(projectid uint) (map[string]uint, error) {
	events, err := gorm.G[AnalyticsEvent](db.DB).Where("project_id = ?", projectid).Find(ctx)
	if err != nil {
		return nil, err
	}

	eventsMap := make(map[string]uint)
	for _, v := range events {
		eventsMap[v.Identifier] = v.ID
	}
	return eventsMap, nil
}

func (db *DBConnector) StoreLogs(apikey string, sessionid string, events []EventIngestionRequestBody) error {
	projectid, err := db.GetProjectIdFromApiKey(apikey)
	if err != nil {
		return err
	}

	// TODO: create a new AnalyticsEvent when it doesn't exist (and guess type?)
	eventsList, err := db.getLogEventIdentifierToIdMapping(projectid)
	if err != nil {
		return err
	}

	eventsData := []EventData{}
	for _, v := range events {
		eventsData = append(eventsData, EventData{
			AnalyticsEventID: eventsList[v.EventId],
			SessionID:        sessionid,
			Timestamp:        v.Timestamp,
			Data:             v.Data,
		})
	}

	if db.DB.Create(eventsData).Error != nil {
		return err
	}

	return nil
}

func (db *DBConnector) DeleteLogs(projectid uint, id uint) {
	gorm.G[AnalyticsEvent](db.DB).Where("project_id = ? AND id = ?", projectid, id).Delete(ctx)
}
