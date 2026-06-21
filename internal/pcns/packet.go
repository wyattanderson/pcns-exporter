// Package pcns stores raw APC PowerChute Network Shutdown UDP packet fields.
package pcns

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

const (
	// PacketTypeStatus is the PCNS status packet discriminator.
	PacketTypeStatus = "MASTATUS"
	// PacketTypeConfig is the PCNS configuration packet discriminator.
	PacketTypeConfig = "MACONFIG"
)

// Packet is a parsed PCNS UDP packet.
type Packet struct {
	Type   string
	Fields map[string][]string
}

// ParsePacket extracts raw name/value fields from a PCNS UDP packet.
func ParsePacket(data []byte) (Packet, error) {
	if i := bytes.IndexByte(data, 0); i >= 0 {
		data = data[:i]
	}

	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")
	if len(lines) == 0 {
		return Packet{}, errors.New("empty packet")
	}

	packetType := strings.TrimSpace(lines[0])
	switch packetType {
	case PacketTypeStatus, PacketTypeConfig:
	default:
		return Packet{}, fmt.Errorf("unknown packet type %q", packetType)
	}

	fields := make(map[string][]string)
	inBody := false
	for _, line := range lines[1:] {
		line = strings.TrimSuffix(line, "\n")
		switch strings.TrimSpace(line) {
		case "<BODY>":
			inBody = true
			continue
		case "</BODY>":
			inBody = false
			continue
		case "":
			continue
		}
		if !inBody {
			continue
		}

		name, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		fields[name] = append(fields[name], value)
	}

	return Packet{
		Type:   packetType,
		Fields: fields,
	}, nil
}
