package controller

import (
	"strconv"

	"github.com/flaglogr/flaglogr/model"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// Gin handler to ingest logs
//
// @Summary		Ingest logs
// @Description	Retrieve a list of all projects of all groups of the current user
// @Tags		client
// @Produce		json
// @Success		201	{object}		nil
// @Failure		401	{object}		nil
// @Failure		403	{object}		nil
// @Failure		500	{object}		nil
// @Router		/api/v1/client/log/create [put]
func (m *Controller) LogData(c *gin.Context) {
	key := c.Request.Header.Get("X-Api-Key")

	sess := sessions.Default(c)

	err := m.db.StoreLogs(key, sess.ID(), []model.EventIngestionRequestBody{})
	if err != nil {
		c.AbortWithStatus(403)
	} else {
		c.JSON(200, nil)
	}
}

// Gin handler to get all log events for a given project
//
// @Summary		get all log events
// @Description	Retrieve a list of log events for the specified project
// @Tags		abtesting
// @Produce		json
// @Success		200	{object}		[]model.AnalyticsEvent
// @Failure		401	{object}		nil
// @Failure		403	{object}		nil
// @Failure		500	{object}		nil
// @Router		/api/v1/projects/logs/{projectId}/events [get]
func (m *Controller) GetAllLogEvents(c *gin.Context) {
	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.AbortWithStatus(400)
		return
	}

	events, err := m.db.GetLogEvents(uint(id), uid)
	if err != nil {
		c.AbortWithStatus(404)
	} else {
		c.JSON(200, events)
	}
}

// Gin handler to get all log events for a given project
//
// @Summary		get all log events
// @Description	Retrieve a list of log events for the specified project
// @Tags		abtesting
// @Produce		json
// @Success		200	{object}		[]model.AnalyticsEvent
// @Failure		401	{object}		nil
// @Failure		403	{object}		nil
// @Failure		500	{object}		nil
// @Router		/api/v1/projects/logs/{projectId}/event/{eventId} [get]
func (m *Controller) GetLogDataForEvent(c *gin.Context) {
	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}

	projectId, err := strconv.ParseUint(c.Param("projectId"), 10, 32)
	if err != nil {
		c.AbortWithStatus(400)
		return
	}
	eventId, err := strconv.ParseUint(c.Param("eventId"), 10, 32)
	if err != nil {
		c.AbortWithStatus(400)
		return
	}

	// TODO: offset and limit
	logs, err := m.db.GetLogs(uint(projectId), uid, uint(eventId), 0, 50)
	if err != nil {
		c.AbortWithStatus(404)
	} else {
		c.JSON(200, logs)
	}
}
