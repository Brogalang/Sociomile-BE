package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"sociomile/internal/service"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService}
}

func (h *UserHandler) GetAgents(c *gin.Context) {
	users, err := h.userService.GetAgents()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch agents",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": users,
	})
}