package handlers

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/ywjno/imgboard/scanner"
)

// AlbumHandler handles album-related requests
type AlbumHandler struct {
	scanner *scanner.Scanner
}

// NewAlbumHandler creates a new AlbumHandler
func NewAlbumHandler(s *scanner.Scanner) *AlbumHandler {
	return &AlbumHandler{
		scanner: s,
	}
}

// GetAlbums returns all albums
func (h *AlbumHandler) GetAlbums(c *gin.Context) {
	albums, err := h.scanner.ScanAlbums()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to scan albums",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"albums": albums,
		"total":  len(albums),
	})
}

// GetAlbumImages returns images for a specific album
func (h *AlbumHandler) GetAlbumImages(c *gin.Context) {
	albumPath := c.Param("path")

	// URL decode the path
	decodedPath, err := url.QueryUnescape(albumPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid album path",
		})
		return
	}

	// Find album by path
	fullPath, err := h.scanner.FindAlbumByPath(decodedPath)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Album not found",
		})
		return
	}

	// Get images in album
	images, err := h.scanner.GetAlbumImages(fullPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get album images",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"path":   decodedPath,
		"images": images,
		"total":  len(images),
	})
}
