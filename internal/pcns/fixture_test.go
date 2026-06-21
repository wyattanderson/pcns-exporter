package pcns

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type packetCapture struct {
	Seq        int      `json:"seq"`
	SourceAddr string   `json:"source_addr"`
	IsPCNS     bool     `json:"is_pcns"`
	PCPrefix   string   `json:"pc_prefix"`
	RawHex     string   `json:"raw_hex"`
	RawText    string   `json:"raw_text"`
	ParsedKeys []string `json:"parsed_keys"`
}

func TestParsePacketFixtures(t *testing.T) {
	fixtures := packetFixtureCaptures(t)

	var packetCount int
	for _, fixture := range fixtures {
		for _, capture := range readPacketCaptures(t, fixture) {
			if !capture.IsPCNS {
				continue
			}
			packetCount++

			packetFromText, err := ParsePacket([]byte(capture.RawText))
			require.NoError(t, err, "%s seq %d: ParsePacket(raw_text)", fixture, capture.Seq)

			rawBytes, err := hex.DecodeString(capture.RawHex)
			require.NoError(t, err, "%s seq %d: DecodeString(raw_hex)", fixture, capture.Seq)
			packetFromHex, err := ParsePacket(rawBytes)
			require.NoError(t, err, "%s seq %d: ParsePacket(raw_hex)", fixture, capture.Seq)

			assert.Equal(t, packetFromText, packetFromHex, "%s seq %d: raw_text parse differs from raw_hex parse", fixture, capture.Seq)

			wantType := PacketTypeStatus
			if bytes.HasPrefix(rawBytes, []byte(PacketTypeConfig+"\n")) {
				wantType = PacketTypeConfig
			}
			assert.Equal(t, wantType, packetFromText.Type, "%s seq %d: packet type", fixture, capture.Seq)

			wantFieldCounts := fieldCounts(capture.ParsedKeys)
			assert.Len(t, packetFromText.Fields, len(wantFieldCounts), "%s seq %d: unique field count", fixture, capture.Seq)
			for field, wantCount := range wantFieldCounts {
				gotValues, ok := packetFromText.Fields[field]
				if assert.True(t, ok, "%s seq %d: missing parsed field %q", fixture, capture.Seq, field) {
					assert.Len(t, gotValues, wantCount, "%s seq %d: field %q value count", fixture, capture.Seq, field)
				}
			}

			gotPC := packetFromText.Fields["PC"]
			assert.Equal(t, []string{capture.PCPrefix}, gotPC, "%s seq %d: PC field", fixture, capture.Seq)
		}
	}

	require.Positive(t, packetCount, "no PCNS packet fixtures were parsed")
}

func TestStoreFixturePacketsBySourceIP(t *testing.T) {
	store := NewStore(time.Minute)

	fixtures := []string{
		"testdata/pcns-packets-2026-06-20-120v.jsonl",
		"testdata/pcns-packets-2026-06-20-240v.jsonl",
	}
	for _, fixture := range fixtures {
		for _, capture := range readPacketCaptures(t, fixture) {
			if !capture.IsPCNS {
				continue
			}

			packet, err := ParsePacket([]byte(capture.RawText))
			require.NoError(t, err, "%s seq %d: ParsePacket", fixture, capture.Seq)

			sourceIP, _, err := net.SplitHostPort(capture.SourceAddr)
			require.NoError(t, err, "%s seq %d: SplitHostPort(%q)", fixture, capture.Seq, capture.SourceAddr)
			store.PutPacket(sourceIP, packet)
		}
	}

	snapshot := store.Snapshot()
	for _, sourceIP := range []string{"10.47.24.2", "10.47.24.3"} {
		fields, ok := snapshot[sourceIP]
		require.True(t, ok, "snapshot missing source IP %s", sourceIP)
		assert.Contains(t, fields, "4C", "snapshot for source IP %s missing field 4C", sourceIP)
	}

	assert.Equal(t, []string{"122.39"}, snapshot["10.47.24.2"]["4C"].Values)
	assert.Equal(t, []string{"246.89"}, snapshot["10.47.24.3"]["4C"].Values)
}

func packetFixtureCaptures(t *testing.T) []string {
	t.Helper()

	fixtures, err := filepath.Glob("testdata/*.jsonl")
	require.NoError(t, err)
	require.NotEmpty(t, fixtures, "no JSONL fixtures found")
	return fixtures
}

func readPacketCaptures(t *testing.T, path string) []packetCapture {
	t.Helper()

	file, err := os.Open(path)
	require.NoError(t, err)
	defer func() {
		_ = file.Close()
	}()

	var captures []packetCapture
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var capture packetCapture
		require.NoError(t, json.Unmarshal([]byte(line), &capture), "%s:%d: Unmarshal", path, lineNumber)
		captures = append(captures, capture)
	}
	require.NoError(t, scanner.Err(), "Scan(%q)", path)

	return captures
}

func fieldCounts(fields []string) map[string]int {
	counts := make(map[string]int, len(fields))
	for _, field := range fields {
		counts[field]++
	}
	return counts
}
