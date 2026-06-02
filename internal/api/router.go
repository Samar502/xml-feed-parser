package api

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func SetupRouter(h *Handler, log zerolog.Logger) *gin.Engine {
	r := gin.New()
	r.Use(RequestLogger(log))
	r.Use(gin.Recovery())

	r.POST("/jobs", h.CreateJob)
	r.GET("/jobs/:id", h.GetJob)
	r.GET("/jobs/:id/tasks", h.GetJobTasks)

	return r
}
