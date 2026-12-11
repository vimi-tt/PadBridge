package gamepad

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

// Info represents a detected gamepad device
type Info struct {
	Path      string
	Name      string
	VendorID  uint16
	ProductID uint16
	Version   uint16
	BusType   uint16
	SDLGUID   string
	IsXInput  bool
	Axes      int
	Buttons   int
}

// Event represents a single gamepad event from /dev/input/jsX
type Event struct {
	Path   string
	Type   uint8  // 0x01 = button, 0x02 = axis, 0x80 = init
	Number uint8
	Value  int16
	Time   uint32
}

// jsEvent matches the Linux joystick API struct (8 bytes)
type jsEvent struct {
	Time   uint32
	Value  int16
	Type   uint8
	Number uint8
}

const (
	JS_EVENT_BUTTON = 0x01
	JS_EVENT_AXIS   = 0x02
	JS_EVENT_INIT   = 0x80
)

// ReaderManager manages multiple gamepad readers
type ReaderManager struct {
	mu      sync.Mutex
	readers map[string]*gamepadReader
}

type gamepadReader struct {
	ctx    context.Context
	cancel context.CancelFunc
	path   string
	fd     *os.File
	done   chan struct{}
}

func NewReaderManager() *ReaderManager {
	return &ReaderManager{
		readers: make(map[string]*gamepadReader),
	}
}

// Start begins reading events from a gamepad device
func (m *ReaderManager) Start(ctx context.Context, path string, handler func(Event)) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.readers[path]; exists {
		return nil // already running
	}

	fd, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}

	readerCtx, cancel := context.WithCancel(ctx)
	reader := &gamepadReader{
		ctx:    readerCtx,
		cancel: cancel,
		path:   path,
		fd:     fd,
		done:   make(chan struct{}),
	}

	m.readers[path] = reader

	go reader.run(handler)
	return nil
}

// Stop stops reading from a gamepad device
func (m *ReaderManager) Stop(path string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	reader, exists := m.readers[path]
	if !exists {
		return nil
	}

	reader.cancel()
	<-reader.done
	reader.fd.Close()
	delete(m.readers, path)
	return nil
}

func (r *gamepadReader) run(handler func(Event)) {
	defer close(r.done)

	buf := make([]byte, 8)
	for {
		select {
		case <-r.ctx.Done():
			return
		default:
			n, err := r.fd.Read(buf)
			if err != nil {
				// Non-blocking read may return EAGAIN
				if err == syscall.EAGAIN || err == syscall.EWOULDBLOCK {
					continue
				}
				// Device disconnected or other error
				return
			}
			if n < 8 {
				continue
			}

			var ev jsEvent
			// Little-endian: time(4), value(2), type(1), number(1)
			ev.Time = binary.LittleEndian.Uint32(buf[0:4])
			ev.Value = int16(binary.LittleEndian.Uint16(buf[4:6]))
			ev.Type = buf[6]
			ev.Number = buf[7]

			// Filter out init events
			if ev.Type&JS_EVENT_INIT != 0 {
				continue
			}

			eventType := ev.Type &^ JS_EVENT_INIT
			handler(Event{
				Path:   r.path,
				Type:   eventType,
				Number: ev.Number,
				Value:  ev.Value,
				Time:   ev.Time,
			})
		}
	}
}

// ListGamepads scans /dev/input/js* and returns all detected gamepads
func ListGamepads() ([]Info, error) {
	matches, err := filepath.Glob("/dev/input/js*")
	if err != nil {
		return nil, err
	}

	var pads []Info
	for _, path := range matches {
		info, err := probeGamepad(path)
		if err != nil {
			// Skip devices we can't read (permission denied, etc.)
			continue
		}
		pads = append(pads, info)
	}
	return pads, nil
}

func probeGamepad(path string) (Info, error) {
	base := filepath.Base(path)

	// Read device name
	namePath := filepath.Join("/sys/class/input", base, "device", "name")
	nameBytes, err := os.ReadFile(namePath)
	name := strings.TrimSpace(string(nameBytes))
	if err != nil {
		name = "Unknown"
	}

	// Read ID attributes from sysfs
	idPath := filepath.Join("/sys/class/input", base, "device", "id")
	vendorID, productID, version, busType := readID(idPath)

	// Read capabilities (axes/buttons)
	axes, buttons := readCaps(path)

	// Compute SDL2 GUID
	sdlGuid := computeSDLGUID(busType, vendorID, productID, version)

	// Check if known XInput device
	isXInput := isKnownXInput(vendorID, productID, name)

	return Info{
		Path:      path,
		Name:      name,
		VendorID:  vendorID,
		ProductID: productID,
		Version:   version,
		BusType:   busType,
		SDLGUID:   sdlGuid,
		IsXInput:  isXInput,
		Axes:      axes,
		Buttons:   buttons,
	}, nil
}

func readID(idPath string) (vendor, product, version, bustype uint16) {
	data, err := os.ReadFile(idPath)
	if err != nil {
		return 0, 0, 0, 0
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		v, _ := strconv.ParseUint(val, 16, 16)
		switch key {
		case "bustype":
			bustype = uint16(v)
		case "vendor":
			vendor = uint16(v)
		case "product":
			product = uint16(v)
		case "version":
			version = uint16(v)
		}
	}
	return
}

func readCaps(jsPath string) (axes, buttons int) {
	// Try to read from sysfs first
	base := filepath.Base(jsPath)
	capsPath := filepath.Join("/sys/class/input", base, "device", "capabilities", "abs")
	if data, err := os.ReadFile(capsPath); err == nil {
		// Count bits in abs bitmask
		val, _ := strconv.ParseUint(strings.TrimSpace(string(data)), 16, 64)
		for i := 0; i < 64; i++ {
			if val&(1<<uint(i)) != 0 {
				axes++
			}
		}
	}

	capsPath = filepath.Join("/sys/class/input", base, "device", "capabilities", "key")
	if data, err := os.ReadFile(capsPath); err == nil {
		val, _ := strconv.ParseUint(strings.TrimSpace(string(data)), 16, 64)
		for i := 0; i < 64; i++ {
			if val&(1<<uint(i)) != 0 {
				buttons++
			}
		}
	}

	// Fallback: use JSIOCGAXES/JSIOCGBUTTONS ioctls
	if axes == 0 || buttons == 0 {
		fd, err := os.Open(jsPath)
		if err == nil {
			defer fd.Close()
			var a, b uint8
			// JSIOCGAXES = 0x80016a11, JSIOCGBUTTONS = 0x80016a12
			_, _, _ = syscall.Syscall(syscall.SYS_IOCTL, fd.Fd(), 0x80016a11, uintptr(unsafe.Pointer(&a)))
			_, _, _ = syscall.Syscall(syscall.SYS_IOCTL, fd.Fd(), 0x80016a12, uintptr(unsafe.Pointer(&b)))
			if axes == 0 {
				axes = int(a)
			}
			if buttons == 0 {
				buttons = int(b)
			}
		}
	}

	return axes, buttons
}

// computeSDLGUID computes the official SDL2 GUID (32 hex chars)
// Format little-endian: bustype(2), 0(2), vendor(2), 0(2), product(2), 0(2), version(2), 0(2)
func computeSDLGUID(bustype, vendor, product, version uint16) string {
	buf := make([]byte, 16)
	// Little-endian 16-bit values
	binary.LittleEndian.PutUint16(buf[0:2], bustype)
	binary.LittleEndian.PutUint16(buf[2:4], 0)
	binary.LittleEndian.PutUint16(buf[4:6], vendor)
	binary.LittleEndian.PutUint16(buf[6:8], 0)
	binary.LittleEndian.PutUint16(buf[8:10], product)
	binary.LittleEndian.PutUint16(buf[10:12], 0)
	binary.LittleEndian.PutUint16(buf[12:14], version)
	binary.LittleEndian.PutUint16(buf[14:16], 0)

	// Convert to 32-char hex string
	return fmt.Sprintf("%02x%02x%02x%02x%02x%02x%02x%02x%02x%02x%02x%02x%02x%02x%02x%02x",
		buf[0], buf[1], buf[2], buf[3], buf[4], buf[5], buf[6], buf[7],
		buf[8], buf[9], buf[10], buf[11], buf[12], buf[13], buf[14], buf[15])
}

func isKnownXInput(vendor, product uint16, name string) bool {
	// Known Xbox/Windows.Gaming.Input VID:PID
	known := map[uint32]bool{
		0x045e028e: true, // Xbox 360 Wired
		0x045e02d1: true, // Xbox 360 Wireless
		0x045e02e0: true, // Xbox 360 Wireless (alt)
		0x045e02fd: true, // Xbox One Bluetooth
		0x045e02ff: true, // Xbox One S Bluetooth
		0x045e0b00: true, // Xbox Elite Series 2
		0x045e0b05: true, // Xbox Adaptive Controller
		0x045e0b12: true, // Xbox Series X/S
	}
	vidpid := (uint32(vendor) << 16) | uint32(product)
	if known[vidpid] {
		return true
	}
	// Check name for Xbox/Windows.Gaming.Input
	lower := strings.ToLower(name)
	return strings.Contains(lower, "xbox") ||
		strings.Contains(lower, "windows.gaming.input") ||
		strings.Contains(lower, "xinput")
}