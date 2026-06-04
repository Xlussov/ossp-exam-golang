package microphone

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"unsafe"

	"github.com/Xlussov/ossp-exam-golang/internal/models"
	"golang.org/x/sys/windows"
)

const (
	WAVE_MAPPER     = 0xFFFFFFFF
	WAVE_FORMAT_PCM = 1

	CALLBACK_EVENT = 0x00050000

	WAIT_OBJECT_0 = 0
	WAIT_TIMEOUT  = 258
)

type WAVEFORMATEX struct {
	wFormatTag      uint16
	nChannels       uint16
	nSamplesPerSec  uint32
	nAvgBytesPerSec uint32
	nBlockAlign     uint16
	wBitsPerSample  uint16
	cbSize          uint16
}

type WAVEHDR struct {
	lpData          *byte
	dwBufferLength  uint32
	dwBytesRecorded uint32
	dwUser          uintptr
	dwFlags         uint32
	dwLoops         uint32
	lpNext          *WAVEHDR
	reserved        uintptr
}

type Microphone struct {
	SampleRate    uint32
	BufferSamples uint32
}

func New() *Microphone {
	return &Microphone{
		SampleRate:    44100,
		BufferSamples: 2048,
	}
}

func (m *Microphone) Run(ctx context.Context, metrics chan<- models.Metrics) error {
	format := WAVEFORMATEX{
		wFormatTag:      WAVE_FORMAT_PCM,
		nChannels:       1,
		nSamplesPerSec:  m.SampleRate,
		wBitsPerSample:  16,
		nBlockAlign:     2,
		nAvgBytesPerSec: m.SampleRate * 2,
	}

	event, err := createEvent()
	if err != nil {
		return err
	}
	defer windows.CloseHandle(event)

	var waveIn uintptr
	openResult, _, _ := procWaveInOpen.Call(
		uintptr(unsafe.Pointer(&waveIn)),
		WAVE_MAPPER,
		uintptr(unsafe.Pointer(&format)),
		uintptr(event),
		0,
		CALLBACK_EVENT,
	)
	if err := mmResult(openResult, "waveInOpen"); err != nil {
		return err
	}
	defer procWaveInClose.Call(waveIn)

	buffer := make([]byte, m.BufferSamples*2)
	if len(buffer) == 0 {
		return fmt.Errorf("buffer size is zero")
	}
	header := WAVEHDR{
		lpData:         &buffer[0],
		dwBufferLength: uint32(len(buffer)),
	}

	prepareResult, _, _ := procWaveInPrepareHeader.Call(waveIn, uintptr(unsafe.Pointer(&header)), unsafe.Sizeof(header))
	if err := mmResult(prepareResult, "waveInPrepareHeader"); err != nil {
		return err
	}
	defer procWaveInUnprepareHeader.Call(waveIn, uintptr(unsafe.Pointer(&header)), unsafe.Sizeof(header))

	addResult, _, _ := procWaveInAddBuffer.Call(waveIn, uintptr(unsafe.Pointer(&header)), unsafe.Sizeof(header))
	if err := mmResult(addResult, "waveInAddBuffer"); err != nil {
		return err
	}
	startResult, _, _ := procWaveInStart.Call(waveIn)
	if err := mmResult(startResult, "waveInStart"); err != nil {
		return err
	}
	defer procWaveInStop.Call(waveIn)
	defer procWaveInReset.Call(waveIn)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		waitResult, _, waitErr := procWaitForSingleObject.Call(uintptr(event), 200)
		switch waitResult {
		case WAIT_OBJECT_0:
			if header.dwBytesRecorded > 0 {
				level := computeLevel(buffer[:header.dwBytesRecorded])
				select {
				case metrics <- models.Metrics{HasMic: true, MicLevel: level}:
				default:
				}
			}
			procWaveInUnprepareHeader.Call(waveIn, uintptr(unsafe.Pointer(&header)), unsafe.Sizeof(header))
			header.dwFlags = 0
			header.dwBytesRecorded = 0
			prepareResult, _, _ := procWaveInPrepareHeader.Call(waveIn, uintptr(unsafe.Pointer(&header)), unsafe.Sizeof(header))
			if err := mmResult(prepareResult, "waveInPrepareHeader (loop)"); err != nil {
				return err
			}
			addResult, _, _ := procWaveInAddBuffer.Call(waveIn, uintptr(unsafe.Pointer(&header)), unsafe.Sizeof(header))
			if err := mmResult(addResult, "waveInAddBuffer"); err != nil {
				return err
			}
		case WAIT_TIMEOUT:
			continue
		default:
			return fmt.Errorf("WaitForSingleObject: %w", waitErr)
		}
	}
}

func computeLevel(data []byte) int {
	const maxInt16 = 32767.0
	if len(data) < 2 {
		return 0
	}
	count := len(data) / 2
	var sum float64
	for i := 0; i < count; i++ {
		sample := int16(binary.LittleEndian.Uint16(data[i*2:]))
		sum += float64(sample) * float64(sample)
	}
	rms := math.Sqrt(sum / float64(count))
	level := int((rms / maxInt16) * 100)
	if level < 0 {
		return 0
	}
	if level > 100 {
		return 100
	}
	return level
}

func createEvent() (windows.Handle, error) {
	handle, _, err := procCreateEvent.Call(0, 0, 0, 0)
	if handle == 0 {
		return 0, fmt.Errorf("CreateEventW: %w", err)
	}
	return windows.Handle(handle), nil
}

func mmResult(result uintptr, name string) error {
	if result != 0 {
		return fmt.Errorf("%s failed: %d", name, result)
	}
	return nil
}

var (
	winmm = windows.NewLazySystemDLL("winmm.dll")

	procWaveInOpen            = winmm.NewProc("waveInOpen")
	procWaveInPrepareHeader   = winmm.NewProc("waveInPrepareHeader")
	procWaveInAddBuffer       = winmm.NewProc("waveInAddBuffer")
	procWaveInStart           = winmm.NewProc("waveInStart")
	procWaveInStop            = winmm.NewProc("waveInStop")
	procWaveInReset           = winmm.NewProc("waveInReset")
	procWaveInClose           = winmm.NewProc("waveInClose")
	procWaveInUnprepareHeader = winmm.NewProc("waveInUnprepareHeader")
)

var (
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	procCreateEvent         = kernel32.NewProc("CreateEventW")
	procWaitForSingleObject = kernel32.NewProc("WaitForSingleObject")
)
