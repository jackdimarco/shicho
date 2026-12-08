package main

import (
	"fmt"

	"github.com/jackdimarco/shicho/internal/protocol"
)

func main() {
	fmt.Printf("shicho arena ready (protocol v%d, %d built-in presets)\n",
		protocol.ProtocolVersion, len(protocol.DefaultPresets()))
}
