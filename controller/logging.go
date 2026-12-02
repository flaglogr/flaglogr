package controller

import "github.com/gin-gonic/gin"

// Gin handler to get all projects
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
