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
// @Router		/api/v1/projects/logs/:id/events [get]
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

	project, err := m.db.GetLogEvents(uint(id), uid)
	if err != nil {
		c.AbortWithStatus(404)
	} else {
		c.JSON(200, project)
	}
}
