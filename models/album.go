package models

import "time"

// Album represents a photo album (a directory containing images)
type Album struct {
	Name     string    `json:"name"`     // Album name (folder name)
	Path     string    `json:"path"`     // Full path to the album directory
	Count    int       `json:"count"`    // Number of images in the album
	Cover    string    `json:"cover"`    // Cover image (first image in the album)
	ModTime  time.Time `json:"modTime"`  // Last modification time
	SubPath  string    `json:"subPath"`  // Relative path from root (for nested folders)
}

// Image represents a single image in an album
type Image struct {
	Name     string    `json:"name"`     // Image filename
	Path     string    `json:"path"`     // Full path to the image
	URL      string    `json:"url"`      // URL to access the image
	Size     int64     `json:"size"`     // File size in bytes
	ModTime  time.Time `json:"modTime"`  // Last modification time
}

// SupportedImageExts defines supported image file extensions
var SupportedImageExts = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".bmp":  true,
	".webp": true,
}
