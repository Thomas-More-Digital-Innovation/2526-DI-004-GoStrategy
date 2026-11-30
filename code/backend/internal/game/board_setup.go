package game

import (
	"errors"
	"fmt"
	"strings"
)

// Board setup constants
const (
	// PlayerSetupCells is the number of cells in a player's setup area
	PlayerSetupCells = 40
	// PlayerSetupRows is the number of rows in a player's setup area
	PlayerSetupRows = 4
	// PlayerSetupCols is the number of columns in a player's setup area
	PlayerSetupCols = 10
)

// ParseBoardSetupSmart accepts a raw setup string from storage. It detects and
// accepts either the current human-friendly layout (JSON array of rows or a
// concatenated 40-char string) and returns
// the human-readable rows. Use this when loading setups from DB/files.
func ParseBoardSetupSmart(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "\n") && !strings.Contains(raw, ",") && len(raw) != PlayerSetupCells {
		return nil, errors.New("unrecognized board setup format")
	}

	sep := '\n'
	if strings.Contains(raw, ",") {
		sep = ','
	}
	parts := splitKeepNonEmpty(raw, sep)

	if len(parts) == PlayerSetupRows {
		for _, r := range parts {
			if len(r) != PlayerSetupCols {
				return nil, fmt.Errorf("expected row length %d", PlayerSetupCols)
			}
		}
		return parts, nil
	}
	if len(parts) == 1 && len(parts[0]) == PlayerSetupCells {
		return SetupDataToRows(parts[0])
	}
	return nil, errors.New("unrecognized board setup format")
}

func splitKeepNonEmpty(raw string, sep rune) []string {
	var parts []string
	for p := range strings.SplitSeq(raw, string(sep)) {
		p = strings.TrimSpace(p)
		if p != "" {
			parts = append(parts, p)
		}
	}
	return parts
}
