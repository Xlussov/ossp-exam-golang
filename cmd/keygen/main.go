package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"

	"github.com/Xlussov/ossp-exam-golang/internal/slices/license"
)

func main() {
	mac, err := license.PrimaryMAC()
	if err != nil {
		fmt.Printf("Error getting MAC: %v\n", err)
		os.Exit(1)
	}

	sum := sha256.Sum256([]byte(mac))
	hash := hex.EncodeToString(sum[:])

	err = os.WriteFile("LICENCE.txt", []byte(hash), 0644)
	if err != nil {
		fmt.Printf("Error writing LICENCE.txt: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully generated LICENCE.txt with HWID: %s\n", hash)
}
