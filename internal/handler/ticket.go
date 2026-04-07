package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"sociomile/internal/service"
)

type TicketHandler struct {
	service service.TicketService
}

func NewTicketHandler(service service.TicketService) *TicketHandler {
	return &TicketHandler{service}
}

func (h *TicketHandler) Escalate(c *gin.Context) {

	idParam := c.Param("id")

	conversationID, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid conversation id",
		})
		return
	}

	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		AgentID     string `json:"agent_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	agentUUID, err := uuid.Parse(req.AgentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid agent id",
		})
		return
	}

	err = h.service.EscalateConversation(
		conversationID,
		req.Title,
		req.Description,
		agentUUID,
	)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "conversation escalated to ticket",
	})
}

func (h *TicketHandler) UpdateStatus(c *gin.Context) {

	idParam := c.Param("id")

	ticketID, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid ticket id",
		})
		return
	}

	var req struct {
		Status string `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// ambil role dari middleware
	role := c.GetString("role")

	err = h.service.UpdateStatus(ticketID, req.Status, role)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "status updated",
	})
}

func (h *TicketHandler) List(c *gin.Context) {

	tickets, err := h.service.List()

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, tickets)
}