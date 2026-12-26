package backend

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func isAllowedBoardTypeValue(value string) bool {
	if value == "unknown" {
		return true
	}
	parts := strings.Split(value, "+")
	if len(parts) == 0 {
		return false
	}
	seen := map[string]bool{}
	for _, part := range parts {
		if part == "" || seen[part] {
			return false
		}
		seen[part] = true
		found := false
		for _, canonical := range boardTypeAliases {
			if canonical == part {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func TestBoardOutputDropsSensitiveAndFreeTextColumns(t *testing.T) {
	boardOutput := `Chassis 0: Present
Slot  Type                        Serial Number            MAC                IP               Status    Role
1     MPU                         SYNTH-SN-BOARD-0001      02:00:00:00:00:01  192.0.2.50       Present   Master
2     LPU                         SYNTH-SN-BOARD-0002      02:00:00:00:00:02  192.0.2.51       Present   -
3     SFU                         SYNTH-SN-BOARD-0003      02:00:00:00:00:03  192.0.2.52       Present   -
4     SYNTH-FREE-TEXT-BOARD-9     SYNTH-SN-BOARD-0004      02:00:00:00:00:04  192.0.2.53       Present   -
5     Main Board                  SYNTH-SN-BOARD-0005      02:00:00:00:00:05  192.0.2.54       Present   Master
6     Line Card                   SYNTH-SN-BOARD-0006      02:00:00:00:00:06  192.0.2.55       Present   -
7     PWR-AC                      SYNTH-SN-BOARD-0007      02:00:00:00:00:07  192.0.2.56       Present   -
`
	input := Input{
		ObservedAt: syntheticObservedAt,
		Source:     "synthetic",
		Observed: map[string]string{
			"display version": huaweiVersionOutput,
			"display device":  boardOutput,
		},
	}
	out := Parse(input)
	if out.Status != StatusAvailable {
		t.Fatalf("status = %q (%+v)", out.Status, out.Capabilities)
	}
	boardCapability := capabilityByName(t, out, FamilyBoard)
	if boardCapability.Status != StatusAvailable {
		t.Fatalf("board capability = %q/%q", boardCapability.Status, boardCapability.Message)
	}
	boards := objectsOfType(out, TypeBoard)
	if len(boards) != 7 {
		t.Fatalf("boards = %d, want 7", len(boards))
	}
	wantTypes := map[int]string{
		1: "mpu", 2: "lpu", 3: "sfu", 4: "unknown",
		5: "main_board", 6: "line_card", 7: "power",
	}
	for _, board := range boards {
		boardType, ok := board.Attributes["board_type"].(string)
		if !ok || boardType == "" {
			t.Fatalf("board %s lacks board_type: %+v", board.ID, board.Attributes)
		}
		if !isAllowedBoardTypeValue(boardType) {
			t.Errorf("board %s board_type %q is outside the closed vocabulary", board.ID, boardType)
		}
		slot := toInt(board.Attributes["slot"])
		if wantTypes[slot] != boardType {
			t.Errorf("board slot %d board_type = %q, want %q", slot, boardType, wantTypes[slot])
		}
		upper := strings.ToUpper(boardType)
		for _, forbidden := range []string{"SYNTH", "FREE", "TEXT", "SN", "MAC", "192.0.2", "02:00", "SERIAL"} {
			if strings.Contains(upper, forbidden) {
				t.Errorf("board_type %q leaks raw token marker %q", boardType, forbidden)
			}
		}
	}

	encoded, err := json.Marshal(out)
	if err != nil {
		t.Fatalf("marshal output: %v", err)
	}
	text := string(encoded)
	canaries := []string{
		"SYNTH-SN-BOARD-0001", "SYNTH-SN-BOARD-0002", "SYNTH-SN-BOARD-0003", "SYNTH-SN-BOARD-0004",
		"SYNTH-SN-BOARD-0005", "SYNTH-SN-BOARD-0006", "SYNTH-SN-BOARD-0007",
		"02:00:00:00:00:01", "02:00:00:00:00:02", "02:00:00:00:00:03", "02:00:00:00:00:04",
		"02:00:00:00:00:05", "02:00:00:00:00:06", "02:00:00:00:00:07",
		"192.0.2.50", "192.0.2.51", "192.0.2.52", "192.0.2.53", "192.0.2.54", "192.0.2.55", "192.0.2.56",
		"SYNTH-FREE-TEXT-BOARD-9", "FREE-TEXT", "Serial Number",
	}
	for _, canary := range canaries {
		if strings.Contains(text, canary) {
			t.Errorf("output JSON leaks board-row sensitive/free text %q", canary)
		}
	}
	assertEnvelopeIsSafe(t, out, "synthetic", syntheticObservedAt)
}

func TestFiveVendorBoardTypesUseClosedVocabulary(t *testing.T) {
	wantTypes := map[string][]string{
		"huawei": {"unknown", "unknown", "unknown"},
		"h3c":    {"unknown", "unknown"},
		"zte":    {"power", "sfm", "unknown"},
		"ruijie": {"line_card", "line_card", "supervisor"},
		"dptech": {"interface_card", "main_board"},
	}
	for _, fixture := range vendorFixtures() {
		fixture := fixture
		t.Run(fixture.name, func(t *testing.T) {
			out := Parse(testInput(fixture))
			if out.Status != StatusAvailable {
				t.Fatalf("status = %q", out.Status)
			}
			got := make([]string, 0, fixture.wantBoards)
			for _, board := range objectsOfType(out, TypeBoard) {
				boardType, _ := board.Attributes["board_type"].(string)
				if !isAllowedBoardTypeValue(boardType) {
					t.Errorf("board %s board_type %q outside closed vocabulary", board.ID, boardType)
				}
				got = append(got, boardType)
			}
			sort.Strings(got)
			want := append([]string(nil), wantTypes[fixture.name]...)
			sort.Strings(want)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("board_types = %v, want %v", got, want)
			}
			assertEnvelopeIsSafe(t, out, "synthetic", syntheticObservedAt)
		})
	}
}
