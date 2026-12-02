package controller

import (
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// Gin handler to get all abtesting
//
// @Summary		get all abtesting
// @Description	Retrieve a list of all abtesting of all groups of the current user
// @Tags		abtesting
// @Produce		json
// @Success		200	{object}		[]model.Project
// @Failure		401	{object}		nil
// @Failure		403	{object}		nil
// @Failure		500	{object}		nil
// @Router		/api/v1/abtesting/all [get]
func (m *Controller) GetAllABTests(c *gin.Context) {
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

// Gin handler to get all abtesting
//
// @Summary		get all abtesting
// @Description	Retrieve a list of all abtesting of all groups of the current user
// @Tags		abtesting
// @Produce		json
// @Success		200	{object}		[]model.Project
// @Failure		401	{object}		nil
// @Failure		403	{object}		nil
// @Failure		500	{object}		nil
// @Router		/api/v1/abtesting/get/{id} [get]
func (m *Controller) GetABTestEvaluations(c *gin.Context) {
	c.JSON(200, nil)
}

// Gin handler to get all abtesting
//
// @Summary		get all abtesting
// @Description	Retrieve a list of all abtesting of all groups of the current user
// @Tags		abtesting
// @Produce		json
// @Success		200	{object}		[]model.Project
// @Failure		401	{object}		nil
// @Failure		403	{object}		nil
// @Failure		500	{object}		nil
// @Router		/api/v1/abtesting/create [put]
func (m *Controller) CreateABTest(c *gin.Context) {
	c.JSON(200, nil)
}
