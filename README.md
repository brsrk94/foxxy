# Foxxy Terminal

A lightweight, premium terminal emulator built with Go and Fyne.

## Features
- **Multi-tab support**: Open and close multiple terminal sessions.
- **Custom Theme**: Sleek fox-inspired dark theme.
- **Lightweight**: Minimal resource usage.
- **Cross-platform**: Supports Linux, Windows, and macOS.

## Prerequisites

### Linux (Debian/Ubuntu)
Install the following development libraries:
```bash
sudo apt-get update
sudo apt-get install -y libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libgl1-mesa-dev libxxf86vm-dev libasound2-dev
```

### Windows
Install Go and a C compiler (like MinGW-w64).

## Building

### Local Build
```bash
go build -o foxxy .
```

### Build .deb Package (Linux)
You need the `fyne` tool installed:
```bash
go install fyne.io/fyne/v2/cmd/fyne@latest
fyne package -os linux -name Foxxy -icon icon.png
```

### Build for Windows
```bash
fyne package -os windows -name Foxxy -icon icon.png
```

## License
MIT
