package controller

import (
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
	c.JSON(200, nil)
}

// Gin handler to get all log events for a given project
//
// @Summary		get all A/B tests
// @Description	Retrieve a list of all A/B tests of the current project of the current user
// @Tags		abtesting
// @Produce		json
// @Success		200	{object}		[]model.AnalyticsEvent
// @Failure		401	{object}		nil
// @Failure		403	{object}		nil
// @Failure		500	{object}		nil
// @Router		/api/v1/projects/logs/events [get]
func (m *Controller) GetAllLogEvents(c *gin.Context) {
	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}

	project, err := m.db.GetAllProjects(uid)
	if err != nil {
		c.AbortWithStatus(404)
	}
	c.JSON(200, project)
}
