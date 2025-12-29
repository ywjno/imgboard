package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config holds the application configuration
type Config struct {
	Port          string `yaml:"port"`
	RootPath      string `yaml:"rootPath"`
	Debug         bool   `yaml:"debug"`
	ShowImageName bool   `yaml:"showImageName"`
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	exePath, _ := os.Executable()
	rootPath := filepath.Dir(exePath)

	return &Config{
		Port:          "8080",
		RootPath:      rootPath,
		Debug:         false,
		ShowImageName: false,
	}
}

// Load loads configuration from file and command line arguments
func Load() (*Config, error) {
	cfg := DefaultConfig()
	defaultRootPath := cfg.RootPath

	// Try to load config file if it exists
	configPath := "imgboard.yaml"
	if _, err := os.Stat(configPath); err == nil {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}

		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("failed to parse config file: %w", err)
		}

		// If rootPath is empty in config file, use default
		if cfg.RootPath == "" {
			cfg.RootPath = defaultRootPath
		}
	}

	// Parse command line flags (override config file)
	var (
		port     string
		rootPath string
		debug    bool
		help     bool
	)

	flag.StringVar(&port, "port", cfg.Port, "Server port")
	flag.StringVar(&port, "p", cfg.Port, "Server port (shorthand)")
	flag.StringVar(&rootPath, "root", cfg.RootPath, "Root directory to scan for images")
	flag.StringVar(&rootPath, "r", cfg.RootPath, "Root directory to scan (shorthand)")
	flag.BoolVar(&debug, "debug", cfg.Debug, "Enable debug mode")
	flag.BoolVar(&debug, "d", cfg.Debug, "Enable debug mode (shorthand)")
	flag.BoolVar(&help, "help", false, "Show help message")
	flag.BoolVar(&help, "h", false, "Show help message (shorthand)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "ImgBoard - Image Gallery Server\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  imgboard [options]\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nConfiguration File:\n")
		fmt.Fprintf(os.Stderr, "  You can also create a 'imgboard.yaml' file in the same directory:\n\n")
		fmt.Fprintf(os.Stderr, "  port: \"8080\"\n")
		fmt.Fprintf(os.Stderr, "  rootPath: \"/path/to/images\"\n")
		fmt.Fprintf(os.Stderr, "  debug: false\n\n")
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  imgboard\n")
		fmt.Fprintf(os.Stderr, "  imgboard -port 3000\n")
		fmt.Fprintf(os.Stderr, "  imgboard -root /path/to/images -port 8080\n")
		fmt.Fprintf(os.Stderr, "  imgboard -d  # Enable debug mode\n")
	}

	flag.Parse()

	if help {
		flag.Usage()
		os.Exit(0)
	}

	// Apply command line overrides
	cfg.Port = port
	// Only override rootPath if it's not empty
	if rootPath != "" {
		cfg.RootPath = rootPath
	}
	cfg.Debug = debug

	// If rootPath is still empty, use default
	if cfg.RootPath == "" {
		cfg.RootPath = defaultRootPath
	}

	// Ensure port has colon prefix
	if cfg.Port[0] != ':' {
		cfg.Port = ":" + cfg.Port
	}

	return cfg, nil
}

// Save saves the current configuration to a YAML file
func (c *Config) Save(path string) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
