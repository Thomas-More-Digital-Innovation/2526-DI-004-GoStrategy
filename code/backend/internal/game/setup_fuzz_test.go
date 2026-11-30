package game

import (
	"digital-innovation/gostrategy/internal/contracts"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FuzzParseSetup feeds client-controlled setup data (WS "load_setup") into ParseSetup.
func FuzzParseSetup(f *testing.F) {
	var c struct {
		PieceCounts map[string]int `json:"pieceCounts"`
		Cases       []struct {
			SetupData string `json:"setupData"`
		} `json:"cases"`
	}
	contracts.Read(f, "setup.json", &c)

	for _, tc := range c.Cases {
		f.Add([]byte(tc.SetupData))
	}
	bitpacked := make([]byte, 0, PlayerSetupCells)
	for i := range c.Cases[0].SetupData {
		id, _ := GetPieceIDFromRank(c.Cases[0].SetupData[i])
		bitpacked = append(bitpacked, BitOccupied|id<<ShiftPieceType)
	}
	f.Add(bitpacked)
	f.Add([]byte{})
	f.Add(make([]byte, PlayerSetupCells))

	player := NewPlayer(0, "fuzz", "red")

	f.Fuzz(func(t *testing.T, data []byte) {
		pieces, err := ParseSetup(&player, data)
		if err != nil {
			return
		}

		require.Len(t, pieces, PlayerSetupCells)
		counts := make(map[string]int)
		for _, p := range pieces {
			require.Same(t, &player, p.GetOwner())
			counts[string(p.GetType().GetRank())]++
		}
		assert.Equal(t, c.PieceCounts, counts)
	})
}

func FuzzFlipSetupRows(f *testing.F) {
	f.Add("0BB1222222", "22BBB33333", "B444455556", "666777889M")
	f.Add("", ".", "é漢", "ab")

	f.Fuzz(func(t *testing.T, a, b, c, d string) {
		rows := []string{a, b, c, d}
		for _, r := range rows {
			if !utf8.ValidString(r) {
				t.Skip("rune reversal is only an involution on valid utf-8")
			}
		}

		assert.Equal(t, rows, FlipSetupRows(FlipSetupRows(rows)))
	})
}
