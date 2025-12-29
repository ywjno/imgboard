# ImgBoard

A lightweight image gallery server written in Go. ImgBoard automatically scans directories and displays images as albums in a beautiful web interface.

## Features

- Auto-scan directories and organize images into albums
- Support for nested subdirectories
- Supported image formats: jpg, jpeg, png, gif, bmp, webp
- Beautiful responsive web interface with Tailwind CSS
- Image preview with keyboard navigation (left/right arrows)
- Single binary deployment with embedded static assets (go:embed)
- Configurable via YAML config file or command-line arguments
- Images sorted by filename

## Installation

### Build from source

```bash
git clone https://github.com/ywjno/imgboard.git
cd imgboard
go build -o imgboard
```

## Usage

### Quick Start

Simply place the `imgboard` binary in a directory containing image folders and run it:

```bash
./imgboard
```

The server will start on `http://localhost:8080` and scan the current directory for image folders.

### Directory Structure Example

```
./
├─ imgboard          # The binary
├─ 20251221/
│  ├─ 001.jpg
│  ├─ 002.png
│  └─ 003.jpeg
├─ 20251222/
│  ├─ 001.jpg
│  └─ 002.png
└─ 20251223/
    ├─ 002.jpg
    └─ 003.png
```

Each directory becomes an album, and all images inside are displayed in the album.

### Command Line Options

```bash
# Show help
./imgboard -h

# Specify port
./imgboard -port 3000
./imgboard -p 3000

# Specify root directory to scan
./imgboard -root /path/to/images
./imgboard -r /path/to/images

# Enable debug mode
./imgboard -debug
./imgboard -d

# Combine options
./imgboard -port 8888 -root /photos -debug
```

### Configuration File

Create a `imgboard.yaml` file in the same directory as the binary:

```yaml
port: "8080"
rootPath: "/path/to/images"
debug: false
showImageName: false # hide info bar in image preview (set to true to show completely)
```

Command-line arguments will override settings in the configuration file.

#### Configuration Options

- `port`: Server port (default: "8080")
- `rootPath`: Directory to scan for images (default: binary directory, use "" for default)
- `debug`: Enable debug logging (default: false)
- `showImageName`: Show image info bar in preview mode (default: false, set to true to show filename and count)

## API Endpoints

- `GET /` - Web interface
- `GET /api/config` - Get frontend configuration (JSON)
- `GET /api/albums` - Get all albums (JSON)
- `GET /api/albums/:path` - Get images in a specific album (JSON)
- `GET /images/:filepath` - Serve image files

## Keyboard Shortcuts

When viewing an image in preview mode:

- `Left Arrow` - Previous image
- `Right Arrow` - Next image
- `Esc` - Close preview

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
