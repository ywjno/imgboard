package scanner

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ywjno/imgboard/models"
)

// Scanner scans directories for image albums
type Scanner struct {
	rootPath string
}

// NewScanner creates a new Scanner instance
func NewScanner(rootPath string) *Scanner {
	return &Scanner{
		rootPath: rootPath,
	}
}

// ScanAlbums scans the root directory and returns all albums
func (s *Scanner) ScanAlbums() ([]*models.Album, error) {
	var albums []*models.Album

	// Walk through all directories
	err := filepath.WalkDir(s.rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip root directory and files
		if path == s.rootPath || !d.IsDir() {
			return nil
		}

		// Get images in this directory
		images, err := s.getImagesInDir(path)
		if err != nil {
			return err
		}

		// Only create album if directory contains images
		if len(images) > 0 {
			relPath, _ := filepath.Rel(s.rootPath, path)
			info, _ := d.Info()

			album := &models.Album{
				Name:    d.Name(),
				Path:    path,
				Count:   len(images),
				Cover:   images[0].URL,
				ModTime: info.ModTime(),
				SubPath: relPath,
			}
			albums = append(albums, album)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Sort albums by name
	sort.Slice(albums, func(i, j int) bool {
		return albums[i].Name < albums[j].Name
	})

	return albums, nil
}

// GetAlbumImages returns all images in a specific album
func (s *Scanner) GetAlbumImages(albumPath string) ([]*models.Image, error) {
	return s.getImagesInDir(albumPath)
}

// getImagesInDir scans a directory and returns all images (non-recursive for this directory)
func (s *Scanner) getImagesInDir(dirPath string) ([]*models.Image, error) {
	var images []*models.Image

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		// Skip directories
		if entry.IsDir() {
			continue
		}

		// Check if file is a supported image
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if !models.SupportedImageExts[ext] {
			continue
		}

		fullPath := filepath.Join(dirPath, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Create relative URL path
		relPath, _ := filepath.Rel(s.rootPath, fullPath)
		url := "/images/" + filepath.ToSlash(relPath)

		image := &models.Image{
			Name:    entry.Name(),
			Path:    fullPath,
			URL:     url,
			Size:    info.Size(),
			ModTime: info.ModTime(),
		}
		images = append(images, image)
	}

	// Sort images by filename
	sort.Slice(images, func(i, j int) bool {
		return images[i].Name < images[j].Name
	})

	return images, nil
}

// FindAlbumByPath finds an album by its relative path
func (s *Scanner) FindAlbumByPath(subPath string) (string, error) {
	fullPath := filepath.Join(s.rootPath, subPath)

	// Check if path exists and is a directory
	info, err := os.Stat(fullPath)
	if err != nil {
		return "", err
	}

	if !info.IsDir() {
		return "", os.ErrNotExist
	}

	return fullPath, nil
}
