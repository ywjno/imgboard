package handlers

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// ImageHandler handles image file serving
type ImageHandler struct {
	rootPath string
}

// NewImageHandler creates a new ImageHandler
func NewImageHandler(rootPath string) *ImageHandler {
	return &ImageHandler{
		rootPath: rootPath,
	}
}

// ServeImage serves an image file
func (h *ImageHandler) ServeImage(c *gin.Context) {
	// Get the image path from URL parameter
	imagePath := c.Param("filepath")

	// Construct full path
	fullPath := filepath.Join(h.rootPath, imagePath)

	// Clean the path to prevent directory traversal attacks
	fullPath = filepath.Clean(fullPath)

	// Verify the path is still within rootPath
	if !filepath.HasPrefix(fullPath, h.rootPath) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Access denied",
		})
		return
	}

	// Check if file exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Image not found",
		})
		return
	}

	// Serve the file
	c.File(fullPath)
}
