package handler

import (
	"fmt"
	// "net/http"

	"github.com/gin-gonic/gin"
	"sociomile/internal/service"
)

type ConversationHandler struct {
	service service.ConversationService
}
type SendMessageRequest struct {
	Message string `json:"message" binding:"required"`
}

func NewConversationHandler(service service.ConversationService) *ConversationHandler {
	return &ConversationHandler{
		service: service,
	}
}

func (h *ConversationHandler) GetConversations(c *gin.Context) {

	page := 1
	limit := 10

	if p := c.Query("page"); p != "" {
		fmt.Sscanf(p, "%d", &page)
	}

	if l := c.Query("limit"); l != "" {
		fmt.Sscanf(l, "%d", &limit)
	}

	conversations, total, err := h.service.GetConversations(page, limit)

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	if conversations == nil {
		conversations = []service.ConversationListItem{}
	}

	c.JSON(200, gin.H{
		"data":  conversations,
		"page":  page,
		"limit": limit,
		"total": total,
	})
}

func (h *ConversationHandler) SendMessage(c *gin.Context) {

	id := c.Param("id")

	var req SendMessageRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	agentIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, gin.H{
			"error": "unauthorized",
		})
		return
	}

	agentID, ok := agentIDInterface.(string)
	if !ok {
		c.JSON(500, gin.H{
			"error": "invalid agent id",
		})
		return
	}
	err := h.service.SendMessage(id, agentID, req.Message)

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"status": "message sent",
	})
}

func (h *ConversationHandler) GetMessages(c *gin.Context) {

	id := c.Param("id")

	messages, err := h.service.GetMessages(id)

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, messages)
}

func (h *ConversationHandler) MarkAsRead(c *gin.Context) {

	id := c.Param("id")

	err := h.service.MarkAsRead(id)

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"status": "conversation marked as read",
	})
}

func (h *ConversationHandler) UpdateStatus(c *gin.Context) {

	id := c.Param("id")

	var req struct {
		Status string `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	err := h.service.UpdateStatus(id, req.Status)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"status": "conversation updated",
	})
}