package controller

import (
	"github.com/TwiN/logr"
	"github.com/flaglogr/flaglogr/docs"
	"github.com/gin-gonic/gin"
	"github.com/janishutz/oidclogin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (c *Controller) AddRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	projects := api.Group("/projects", oidclogin.EnsureLogin(false))
	projects.GET("/all", c.GetProjects)
	projects.GET("/get/:id", c.GetSpecificProject)
	projects.PUT("/create", c.CreateProject)
	projects.PATCH("/update/:id", c.UpdateProject)
	projects.DELETE("/delete/:id", c.DeleteProject)
	projects.GET("/logs/:id/events", c.GetAllLogEvents)
	projects.GET("/logs/:projectId/event/:eventId", c.DeleteProject)

	// FIX: completely rework this API layout
	abtesting := api.Group("/abtesting", oidclogin.EnsureLogin(false))
	abtesting.GET("/all", c.GetAllABTests)
	abtesting.GET("/all/:id", c.GetABTestEvaluations)

	client := api.Group("/client")
	client.GET("/log/create", c.LogData)

	r.GET("/user/profile", oidclogin.EnsureLogin(false), c.GetUserProfile)

	// ── Healthcheck ──────────────────────────────────────────────────
	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": true}) })

	// ── Swagger ──────────────────────────────────────────────────────
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
	docs.SwaggerInfo.BasePath = "/"

	admin := r.Group("/admin", oidclogin.EnsureLogin(true))
	admin.Static("", "./web")

	logr.Info("\n\n\n==> API documentation available at http://localhost:8080/swagger/index.html <==\n\n\n")
}
