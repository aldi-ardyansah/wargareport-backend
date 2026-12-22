package controller

import (
	"github.com/aldi-ardyansah/wargareport-backend/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

type Controller struct{ Service *service.Service }

func NewController(svc *service.Service) *Controller { return &Controller{Service: svc} }

func (ctrl *Controller) placeholder(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"success": false, "message": "Endpoint scaffolded; implementation pending"})
}
