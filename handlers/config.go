package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ywjno/imgboard/config"
)

// ConfigHandler handles configuration-related requests
type ConfigHandler struct {
	config *config.Config
}

// NewConfigHandler creates a new ConfigHandler
func NewConfigHandler(cfg *config.Config) *ConfigHandler {
	return &ConfigHandler{
		config: cfg,
	}
}

// GetConfig returns frontend configuration
func (h *ConfigHandler) GetConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"showImageName": h.config.ShowImageName,
	})
}
