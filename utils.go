package main

import (
	"log"
	"os/exec"
	"strings"
)

func CopytoClipboardMac(data string) {
	buf := strings.NewReader(data)
	pbcopy := exec.Command("pbcopy")
	pbcopy.Stdin = buf
	if err := pbcopy.Run(); err != nil {
		log.Fatal("Could not copy totp!")
	}
}
