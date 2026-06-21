package pcns

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsePacketStoresRawFields(t *testing.T) {
	packet, err := ParsePacket([]byte("MASTATUS\n<BODY>\n4C=120.45\n01=SMART-UPS 1500\n</BODY>\n\x00ignored=1"))
	require.NoError(t, err)
	assert.Equal(t, PacketTypeStatus, packet.Type)

	want := map[string][]string{
		"4C": {"120.45"},
		"01": {"SMART-UPS 1500"},
	}
	assert.Equal(t, want, packet.Fields)
}

func TestParsePacketPreservesRepeatedFields(t *testing.T) {
	packet, err := ParsePacket([]byte("MACONFIG\n<BODY>\nCL=0A44C1AF\nCL=00\nCL=01\n</BODY>\n"))
	require.NoError(t, err)

	want := []string{"0A44C1AF", "00", "01"}
	assert.Equal(t, want, packet.Fields["CL"])
}

func TestParsePacketRejectsUnknownType(t *testing.T) {
	_, err := ParsePacket([]byte("UNKNOWN\n<BODY>\n4C=120.45\n</BODY>\n"))
	require.Error(t, err)
}
