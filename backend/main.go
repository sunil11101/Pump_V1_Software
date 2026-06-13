package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"go.bug.st/serial"
)

// App struct
type App struct {
	ctx           context.Context
	cancelUpload  context.CancelFunc
	uploadContext context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// ListSerialPorts lists available serial ports
func (a *App) ListSerialPorts() ([]string, error) {
	ports, err := serial.GetPortsList()
	if err != nil {
		return nil, err
	}
	return ports, nil
}

// UploadFirmware handles the firmware upload process
func (a *App) UploadFirmware(portName string, baudRate int, firmwarePath string) string {
	a.uploadContext, a.cancelUpload = context.WithCancel(context.Background())

	go func() {
		err := a.performUpload(a.uploadContext, portName, baudRate, firmwarePath)
		if err != nil {
			if err == context.Canceled {
				runtime.EventsEmit(a.ctx, "uploadStatus", "Upload canceled")
			} else {
				runtime.EventsEmit(a.ctx, "uploadError", fmt.Sprintf("Upload failed: %v", err))
			}
		}
	}()

	return "Upload started"
}

func (a *App) performUpload(ctx context.Context, portName string, baudRate int, firmwarePath string) error {
	mode := &serial.Mode{
		BaudRate: baudRate,
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
	}

	port, err := serial.Open(portName, mode)
	if err != nil {
		return fmt.Errorf("failed to open port: %w", err)
	}
	defer port.Close()

	// Set a timeout for the port
	port.SetReadTimeout(5 * time.Second)

	firmware, err := os.ReadFile(firmwarePath)
	if err != nil {
		return fmt.Errorf("failed to read firmware file: %w", err)
	}

	totalSize := len(firmware)
	bytesSent := 0

	// Simple handshake example
	// In a real scenario, you would implement your bootloader's protocol
	_, err = port.Write([]byte("START"))
	if err != nil {
		return fmt.Errorf("failed to send START command: %w", err)
	}

	ack := make([]byte, 3)
	_, err = port.Read(ack)
	if err != nil {
		return fmt.Errorf("no response from device: %w", err)
	}
	if string(ack) != "ACK" {
		return fmt.Errorf("invalid response from device: %s", string(ack))
	}

	chunkSize := 64
	for i := 0; i < totalSize; i += chunkSize {
		select {
		case <-ctx.Done():
			// The context was canceled, so abort the upload
			port.Write([]byte("ABORT"))
			return ctx.Err()
		default:
			// Continue with the upload
		}

		end := i + chunkSize
		if end > totalSize {
			end = totalSize
		}
		chunk := firmware[i:end]

		_, err := port.Write(chunk)
		if err != nil {
			return fmt.Errorf("failed to write chunk: %w", err)
		}

		// Wait for acknowledgment
		_, err = port.Read(ack)
		if err != nil {
			return fmt.Errorf("failed to get ACK for chunk: %w", err)
		}
		if string(ack) != "ACK" {
			return fmt.Errorf("invalid ACK for chunk: %s", string(ack))
		}

		bytesSent += len(chunk)
		progress := float64(bytesSent) / float64(totalSize) * 100
		runtime.EventsEmit(a.ctx, "uploadProgress", progress)
	}

	runtime.EventsEmit(a.ctx, "uploadStatus", "Firmware uploaded successfully")
	return nil
}

// CancelUpload cancels an ongoing upload
func (a *App) CancelUpload() {
	if a.cancelUpload != nil {
		a.cancelUpload()
	}
}
