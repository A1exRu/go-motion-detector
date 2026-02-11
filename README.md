# Demo Motion Detection App

A Go application that uses your laptop camera to detect motion, draws bounding boxes around moving objects and provides a live preview window.

## Features
- **Live Camera Feed**: Captures video from the default webcam.
- **Motion Detection**: Identifies movement using frame differencing and contours.
- **Visual Feedback**: Draws green bounding boxes around detected motion in a preview window.

## Prerequisites

### macOS
You need to install `OpenCV` and `pkg-config` to build the GoCV dependencies.

```bash
brew install opencv pkg-config
```

## Setup

1. **Clone the repository** (or navigate to the project folder).
2. **Install Go dependencies**:
   ```bash
   go mod tidy
   ```

## Running the App

To start the application, run:

```bash
go run main.go
```

### Controls
- **Preview Window**: A window titled "Motion Detection Preview" will appear.
- **Stop**: Press any key while the preview window is focused, or use `Ctrl+C` in your terminal to stop the app.
