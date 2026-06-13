package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"go.bug.st/serial"
)

// App struct
type App struct {
	ctx           context.Context
	connected     bool
	connectedPort string
	connectedBaud int
	port          serial.Port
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

// Login validates user credentials.
func (a *App) Login(username, password string) bool {
	// Default credentials are admin / admin
	return username == "admin" && password == "admin"
}

// GetPorts returns a list of real serial ports.
func (a *App) GetPorts() []string {
	ports, err := serial.GetPortsList()
	if err != nil {
		return []string{}
	}
	return ports
}

// ConnectPort connects to a real serial port. Returns error string if it fails.
func (a *App) ConnectPort(portName string, baudRate int) string {
	mode := &serial.Mode{
		BaudRate: baudRate,
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
	}
	p, err := serial.Open(portName, mode)
	if err != nil {
		return fmt.Sprintf("Failed to connect to %s: %v", portName, err)
	}
	a.connected = true
	a.connectedPort = portName
	a.connectedBaud = baudRate
	a.port = p
	return ""
}

// DisconnectPort disconnects from the serial port.
func (a *App) DisconnectPort() bool {
	if a.port != nil {
		a.port.Close()
		a.port = nil
	}
	a.connected = false
	a.connectedPort = ""
	a.connectedBaud = 0
	return true
}

// GetFirmwareVersion returns the current firmware version of the connected device.
func (a *App) GetFirmwareVersion() string {
	if !a.connected || a.port == nil {
		return "Device not connected"
	}
	time.Sleep(200 * time.Millisecond)
	for i := 0; i < 3; i++ {
		a.port.ResetInputBuffer()
		_, err := a.port.Write([]byte("AT+VER\r"))
		if err != nil {
			time.Sleep(100 * time.Millisecond)
			continue
		}

		var resp string
		deadline := time.Now().Add(1 * time.Second)
		for time.Now().Before(deadline) {
			b, err := a.readByteWithTimeout(100 * time.Millisecond)
			if err == nil {
				resp += string(b)
				// fmt.Println(resp)
				if strings.Contains(resp, "\r") || strings.Contains(resp, "\n") {
					if strings.Contains(resp, "+VER: ") {
						break
					}
				}
			}
		}

		idx := strings.Index(resp, "+VER: ")
		if idx != -1 {
			sub := strings.TrimSpace(resp[idx+6:])
			var major, minor int
			n, _ := fmt.Sscanf(sub, "%d,%d", &major, &minor)
			if n == 2 {
				return fmt.Sprintf("v%d.%d", major, minor)
			}
		}

		time.Sleep(100 * time.Millisecond)
	}

	return "Unknown Version"
}

// SelectFirmwareFile opens a native system file selector and returns the selected file path.
func (a *App) SelectFirmwareFile() string {
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Firmware File",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Firmware Binaries (*.bin; *.hex)",
				Pattern:     "*.bin;*.hex",
			},
			{
				DisplayName: "All Files (*.*)",
				Pattern:     "*.*",
			},
		},
	})
	if err != nil {
		return ""
	}
	return filePath
}

// readByteWithTimeout reads a single byte from the UART with a timeout.
func (a *App) readByteWithTimeout(timeout time.Duration) (byte, error) {
	if a.port == nil {
		return 0, fmt.Errorf("port not open")
	}
	a.port.SetReadTimeout(timeout)
	buf := make([]byte, 1)
	n, err := a.port.Read(buf)
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, io.EOF
	}
	return buf[0], nil
}

// verifyACK waits for and checks if an ACK (0x61) or NACK (0x15) is received.
func (a *App) verifyACK(timeout time.Duration) bool {
	const (
		ACK  = 0x61
		NACK = 0x15
	)
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		remaining := time.Until(deadline)
		b, err := a.readByteWithTimeout(remaining)
		if err != nil {
			continue
		}
		fmt.Println(b)
		switch b {
		case ACK:
			return true
		case NACK:
			return false
		}
	}
	return false
}

// UpdateFirmware executes the complete firmware flashing process.
func (a *App) UpdateFirmware(filePath string) bool {
	if !a.connected || a.port == nil {
		return false
	}

	go func() {
		// Overall timeout for the entire firmware upgrade process
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		// Read firmware binary file
		data, err := os.ReadFile(filePath)
		if err != nil {
			runtime.EventsEmit(a.ctx, "fw_update_failed", fmt.Sprintf("Error reading file: %v", err))
			return
		}
		data = data[10:]
		fileSize := len(data)

		// Check for overall timeout
		if ctx.Err() != nil {
			runtime.EventsEmit(a.ctx, "fw_update_failed", "Firmware update timed out")
			return
		}

		// --- Phase A: Enter Bootloader Mode ---
		runtime.EventsEmit(a.ctx, "fw_update_start", "Entering bootloader mode...")

		// Send reset command
		_, err = a.port.Write([]byte("AT+RST\r"))
		if err != nil {
			runtime.EventsEmit(a.ctx, "fw_update_failed", fmt.Sprintf("Error sending reset command: %v", err))
			return
		}

		time.Sleep(100 * time.Millisecond)

		if ctx.Err() != nil {
			runtime.EventsEmit(a.ctx, "fw_update_failed", "Firmware update timed out")
			return
		}

		bootloaderActive := false
		startTime := time.Now()
		for time.Since(startTime) < 5*time.Second {
			if ctx.Err() != nil {
				runtime.EventsEmit(a.ctx, "fw_update_failed", "Firmware update timed out")
				return
			}

			a.port.ResetInputBuffer()

			// Send header 0x51 and bitwise not of 0x51 (0xAE)
			_, err = a.port.Write([]byte{0x51, 0xAE})
			if err != nil {
				runtime.EventsEmit(a.ctx, "fw_update_failed", fmt.Sprintf("Error sending header bytes: %v", err))
				return
			}

			// Check for ACK
			if a.verifyACK(50 * time.Millisecond) {
				bootloaderActive = true
				break
			}
			time.Sleep(50 * time.Millisecond)
		}

		if !bootloaderActive {
			runtime.EventsEmit(a.ctx, "fw_update_failed", "Unable to enter bootloader mode")
			return
		}

		fmt.Println("Entered in bootloader Mode...")

		runtime.EventsEmit(a.ctx, "fw_update_progress", 10)
		runtime.EventsEmit(a.ctx, "fw_update_status", "Bootloader active. Erasing flash...")

		// --- Phase B: Page Erase ---
		if ctx.Err() != nil {
			runtime.EventsEmit(a.ctx, "fw_update_failed", "Firmware update timed out")
			return
		}

		time.Sleep(250 * time.Millisecond)
		a.port.ResetInputBuffer()
		_, err = a.port.Write([]byte{0x48, 0xB7}) // Erase command: 0x48 and bitwise not of 0x48 (0xB7)
		if err != nil {
			runtime.EventsEmit(a.ctx, "fw_update_failed", fmt.Sprintf("Error sending erase command: %v", err))
			return
		}

		if !a.verifyACK(500 * time.Millisecond) {
			runtime.EventsEmit(a.ctx, "fw_update_failed", "Erase header verification failed (No ACK)")
			return
		}

		fmt.Println("Erasing pages...")

		// Calculate number of pages (2048 bytes per page)
		numPages := (fileSize + 2047) / 2048

		// Construct address parameters (Start address 0x08006000 LSB first)
		addrBytes := []byte{0x00, 0x80, 0x00, 0x08}
		xorCheck := byte(0xFF)
		for _, b := range addrBytes {
			xorCheck ^= b
		}
		xorCheck ^= byte(numPages)

		eraseParams := []byte{0x00, 0x80, 0x00, 0x08, byte(numPages), xorCheck}
		_, err = a.port.Write(eraseParams)
		if err != nil {
			runtime.EventsEmit(a.ctx, "fw_update_failed", fmt.Sprintf("Error sending erase parameters: %v", err))
			return
		}

		if !a.verifyACK(500 * time.Millisecond) {
			runtime.EventsEmit(a.ctx, "fw_update_failed", "Erase parameter handshake failed (No ACK)")
			return
		}

		// Wait for flash erase completion confirmation ACK
		if !a.verifyACK(5000 * time.Millisecond) {
			runtime.EventsEmit(a.ctx, "fw_update_failed", "Erase operation timed out or failed")
			return
		}

		fmt.Println("Flash erased. Programming binary...")
		// runtime.EventsEmit(a.ctx, "fw_update_failed", "Erase operation timed out or failed")
		// return

		runtime.EventsEmit(a.ctx, "fw_update_progress", 30)
		runtime.EventsEmit(a.ctx, "fw_update_status", "Flash erased. Programming binary...")

		// --- Phase C: Programming ---
		if ctx.Err() != nil {
			runtime.EventsEmit(a.ctx, "fw_update_failed", "Firmware update timed out")
			return
		}
		startAddr := uint32(0x08008000)
		offset := 0

		for offset < fileSize {
			if ctx.Err() != nil {
				runtime.EventsEmit(a.ctx, "fw_update_failed", "Firmware update timed out")
				return
			}

			time.Sleep(15 * time.Millisecond)

			chunkSize := 240
			if offset+chunkSize > fileSize {
				chunkSize = fileSize - offset
			}

			// Send program header: 0x38 and bitwise not of 0x38 (0xC7)
			a.port.ResetInputBuffer()
			_, err = a.port.Write([]byte{0x38, 0xC7})
			if err != nil {
				runtime.EventsEmit(a.ctx, "fw_update_failed", fmt.Sprintf("Error sending programming header: %v", err))
				return
			}
			if !a.verifyACK(500 * time.Millisecond) {
				runtime.EventsEmit(a.ctx, "fw_update_failed", "Programming header handshake failed (No ACK)")
				return
			}

			// Address and length info
			currentAddr := startAddr + uint32(offset)
			addrByte0 := byte(currentAddr & 0xFF)
			addrByte1 := byte((currentAddr >> 8) & 0xFF)
			addrByte2 := byte((currentAddr >> 16) & 0xFF)
			addrByte3 := byte((currentAddr >> 24) & 0xFF)
			lenByte := byte(chunkSize)

			xorProgram := byte(0xFF) ^ addrByte0 ^ addrByte1 ^ addrByte2 ^ addrByte3 ^ lenByte

			headerBytes := []byte{addrByte0, addrByte1, addrByte2, addrByte3, lenByte, xorProgram}
			_, err = a.port.Write(headerBytes)
			if err != nil {
				runtime.EventsEmit(a.ctx, "fw_update_failed", fmt.Sprintf("Error sending programming info: %v", err))
				return
			}
			if !a.verifyACK(500 * time.Millisecond) {
				runtime.EventsEmit(a.ctx, "fw_update_failed", "Programming address verification failed (No ACK)")
				return
			}

			// Prepare block packet: data bytes + checksum byte
			dataPacket := make([]byte, chunkSize+1)
			copy(dataPacket, data[offset:offset+chunkSize])

			checksum := byte(0xFF)
			for i := 0; i < chunkSize; i++ {
				checksum ^= dataPacket[i]
			}
			dataPacket[chunkSize] = checksum

			_, err = a.port.Write(dataPacket)
			if err != nil {
				runtime.EventsEmit(a.ctx, "fw_update_failed", fmt.Sprintf("Error writing data packet: %v", err))
				return
			}
			if !a.verifyACK(500 * time.Millisecond) {
				runtime.EventsEmit(a.ctx, "fw_update_failed", "Data packet verification failed (No ACK)")
				return
			}

			offset += chunkSize
			progress := 30 + int(float64(offset)/float64(fileSize)*70.0)
			runtime.EventsEmit(a.ctx, "fw_update_progress", progress)
		}

		time.Sleep(300 * time.Millisecond)
		jumpApp := []byte{0x97, ^byte(0x97)}
		_, err = a.port.Write(jumpApp)
		if err != nil {
			runtime.EventsEmit(a.ctx, "fw_update_failed", fmt.Sprintf("Error sending jump app command: %v", err))
			return
		}

		runtime.EventsEmit(a.ctx, "fw_update_success", "Firmware updated successfully!")
	}()

	return true
}
