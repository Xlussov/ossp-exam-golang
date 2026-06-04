package license

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

type License struct {
	LicenseFilePath string
}

func New(filePath string) *License {
	return &License{LicenseFilePath: filePath}
}

func (l *License) Check(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	b, err := os.ReadFile(l.LicenseFilePath)
	if err != nil {
		return fmt.Errorf("could not read license file %s: %w", l.LicenseFilePath, err)
	}
	allowedHash := strings.TrimSpace(string(b))
	if allowedHash == "" {
		return fmt.Errorf("license file is empty")
	}

	mac, err := PrimaryMAC()
	if err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(mac))
	actual := hex.EncodeToString(sum[:])
	
	if !strings.EqualFold(actual, allowedHash) {
		return fmt.Errorf("hardware not authorized")
	}
	return nil
}

func PrimaryMAC() (string, error) {
	var size uint32
	err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, windows.GAA_FLAG_INCLUDE_PREFIX, 0, nil, &size)
	if err != windows.ERROR_BUFFER_OVERFLOW {
		return "", fmt.Errorf("GetAdaptersAddresses size: %w", err)
	}

	buffer := make([]byte, size)
	addr := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buffer[0]))
	if err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, windows.GAA_FLAG_INCLUDE_PREFIX, 0, addr, &size); err != nil {
		return "", fmt.Errorf("GetAdaptersAddresses: %w", err)
	}

	for adapter := addr; adapter != nil; adapter = adapter.Next {
		if adapter.PhysicalAddressLength == 0 {
			continue
		}
		if adapter.IfType == windows.IF_TYPE_SOFTWARE_LOOPBACK {
			continue
		}
		mac := adapter.PhysicalAddress[:adapter.PhysicalAddressLength]
		if allZero(mac) {
			continue
		}
		return net.HardwareAddr(mac).String(), nil
	}

	return "", fmt.Errorf("no suitable adapter found")
}

func allZero(data []byte) bool {
	for _, b := range data {
		if b != 0 {
			return false
		}
	}
	return true
}
