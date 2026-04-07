package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"sociomile/internal/service"
)

type ChannelHandler struct {
	channelService service.ChannelService
}

func NewChannelHandler(channelService service.ChannelService) *ChannelHandler {
	return &ChannelHandler{
		channelService: channelService,
	}
}

type WebhookRequest struct {
	TenantID       string `json:"tenant_id" binding:"required"`
	ExternalUserID string `json:"external_user_id" binding:"required"`
	Name           string `json:"name"`
	Message        string `json:"message" binding:"required"`
}

func (h *ChannelHandler) Webhook(c *gin.Context) {

	var req WebhookRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	err := h.channelService.ProcessWebhook(
		req.TenantID,
		req.ExternalUserID,
		req.Name,
		req.Message,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "message received",
	})
}

func (h *ChannelHandler) GetMessagesByExternalUser(c *gin.Context) {

	externalID := c.Query("external_user_id")

	if externalID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "external_user_id required",
		})
		return
	}

	messages, err := h.channelService.GetMessagesByExternalUser(externalID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": messages,
	})
}