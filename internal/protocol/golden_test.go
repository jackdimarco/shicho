package protocol_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/jackdimarco/shicho/internal/protocol"
)

type goldenConfigFixture struct {
	ProtocolVersion int                     `json:"protocolVersion"`
	Presets         []protocol.FormatPreset `json:"presets"`
	InvalidConfigs  []struct {
		Name   string              `json:"name"`
		Config protocol.GameConfig `json:"config"`
	} `json:"invalidConfigs"`
}

func TestGoldenConfigContract(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(filepath.Join("..", "..", "protocol", "golden", "config_presets.json"))
	if err != nil {
		t.Fatalf("read golden fixture: %v", err)
	}

	var fixture goldenConfigFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatalf("unmarshal golden fixture: %v", err)
	}

	if fixture.ProtocolVersion != protocol.ProtocolVersion {
		t.Fatalf("protocol version mismatch: golden=%d code=%d", fixture.ProtocolVersion, protocol.ProtocolVersion)
	}

	gotPresets := protocol.DefaultPresets()
	if !reflect.DeepEqual(gotPresets, fixture.Presets) {
		t.Fatalf("DefaultPresets() drifted from golden fixture.\ngot:  %+v\nwant: %+v", gotPresets, fixture.Presets)
	}

	for _, preset := range fixture.Presets {
		if err := protocol.ValidateGameConfig(preset.Config); err != nil {
			t.Errorf("preset %q failed validation: %v", preset.ID, err)
		}
	}

	for _, tc := range fixture.InvalidConfigs {
		if err := protocol.ValidateGameConfig(tc.Config); err == nil {
			t.Errorf("invalid config %q unexpectedly passed validation", tc.Name)
		}
	}
}
