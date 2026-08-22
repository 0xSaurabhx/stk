# stk

**Ultra-lightweight file converter** — converts video, audio, image, and PDF files from a single Go binary (<3MB).

stk automatically detects file formats using magic bytes and intelligently downloads conversion engines (FFmpeg, ImageMagick) on demand when they're missing from your system.

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/0xsaurabhx/stk)](https://github.com/0xsaurabhx/stk/releases)

## Features

- **Single binary** — no dependencies, no runtime, no Docker
- **Magic byte detection** — detects 30+ formats by file content, not just extensions
- **JIT engine download** — downloads FFmpeg/ImageMagick automatically when needed
- **SHA-256 verification** — every downloaded binary is cryptographically verified
- **Atomic downloads** — crash-safe; partial downloads are never executed
- **Cross-platform** — Linux (amd64), macOS (Intel + Apple Silicon), Windows (amd64)
- **CPU throttling** — limits subprocess threads so your machine stays responsive
- **Graceful shutdown** — Ctrl+C kills all child processes cleanly

## Supported Formats

| Category | Formats |
|----------|---------|
| **Video** | MP4, MKV, AVI, MOV, WebM, FLV, WMV, M4V, 3GP |
| **Audio** | MP3, WAV, FLAC, AAC, OGG, WMA, M4A, Opus |
| **Image** | JPG, PNG, GIF, WebP, BMP, TIFF, SVG, ICO, PSD |
| **Documents** | PDF |

## Installation

### Download a release (recommended)

```bash
# Linux (amd64)
curl -L https://github.com/0xsaurabhx/stk/releases/latest/download/stk-linux-amd64.tar.gz | tar xz
sudo mv stk /usr/local/bin/

# macOS (Apple Silicon)
curl -L https://github.com/0xsaurabhx/stk/releases/latest/download/stk-darwin-arm64.tar.gz | tar xz
sudo mv stk /usr/local/bin/

# macOS (Intel)
curl -L https://github.com/0xsaurabhx/stk/releases/latest/download/stk-darwin-amd64.tar.gz | tar xz
sudo mv stk /usr/local/bin/

# Windows (download the .zip from GitHub Releases)
```

### Build from source

```bash
git clone https://github.com/0xsaurabhx/stk.git
cd stk
go build -ldflags="-s -w" -o stk .
```

## Usage

```bash
# Convert video
stk convert input.mp4 -o output.avi

# Convert image
stk convert photo.png -o output.webp

# Convert PDF to images
stk convert document.pdf -o output.jpg

# Convert audio
stk convert recording.wav -o output.mp3

# Check dependency status
stk doctor

# Show version
stk version
```

## How It Works

stk uses a **Thin Orchestrator with JIT Dependency Resolution** pattern:

1. **Detect** — reads the first 512 bytes of your file and matches magic bytes to determine the format
2. **Resolve** — checks if the required engine (FFmpeg, ImageMagick) is available
3. **Download** — if missing, downloads a static binary for your OS/arch to `~/.stk/engines/`
4. **Verify** — checks the SHA-256 hash before executing anything
5. **Convert** — spawns the engine as a subprocess with CPU throttling

## Project Structure

```
stk/
├── main.go                    # Entry point
├── internal/
│   ├── cli/                   # Cobra CLI (convert, doctor, version)
│   ├── detect/                # Magic byte format detection
│   ├── download/              # JIT downloader with SHA-256 verification
│   ├── engine/                # Subprocess management + graceful shutdown
│   ├── platform/              # OS/arch detection
│   └── progress/              # TUI progress bar (bubbletea)
├── .github/workflows/         # CI/CD (GitHub Actions)
├── Makefile                   # Build targets
└── build/                     # Cross-compilation scripts
```

## Development

```bash
# Build
make build

# Run tests
make test

# Lint
make lint

# Cross-compile for all platforms
make build-all

# Build with UPX compression (<3MB)
make upx
```

## Roadmap

- [ ] Batch conversion (multiple files at once)
- [ ] Progress bar for conversions (not just downloads)
- [ ] Custom engine path configuration
- [ ] FFprobe integration for media info
- [ ] Watch mode (auto-convert on file change)

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License — see the [LICENSE](LICENSE) file for details.

## Image Upscaling

stk includes a high-quality image upscaler powered by Lanczos resampling:

```bash
# 2x upscale (default)
stk upscale photo.jpg

# 4x upscale to PNG
stk upscale photo.jpg -o big.png -s 4

# 3x with faster filter
stk upscale logo.png -s 3 --filter catrom

# Lossless upscale
stk upscale scan.tiff -s 2 --quality 100
```

### Filters

| Filter | Speed | Quality | Best for |
|--------|-------|---------|----------|
| `lanczos` (default) | Medium | ★★★★★ | Photos, sharp edges |
| `catrom` | Fast | ★★★★ | General purpose |
| `mitchell` | Medium | ★★★★ | Smooth gradients |
| `hermite` | Fast | ★★★ | Soft/smooth images |
| `robidoux` | Medium | ★★★★ | Photos, detail |

### Optimizations

- **Lanczos resampling** — 3-lobed sinc window for sharpest upscaling
- **4:4:4 chroma** — preserves full color resolution (no chroma subsampling)
- **Unsharp mask** — subtle post-resize sharpening to recover detail
- **CPU throttling** — respects `MaxThreads()` to avoid freezing your machine
- **Memory limits** — handles large images without OOM
