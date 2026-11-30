package game

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	testSetupRow     = "BBBBBB2222"
	validSetupPrefix = "0BBBBBB122"
	rowStr           = "row"
)

func TestValidateSetup(t *testing.T) {
	// Valid: 1 Flag, 6 Bombs, 1 Spy, 8 Scouts, 5 Miners, 4 Sergeants, 4 Lieutenants, 4 Captains, 3 Majors, 2 Colonels, 1 General, 1 Marshal
	valid := []string{
		validSetupPrefix,
		"2222223333",
		"3444455556",
		"666777889M",
	}
	assert.NoError(t, ValidateSetup(valid))

	// Invalid: 2 Flags instead of 1
	invalid := []string{testSetupRow, "2222224444", "5555666677", "00899M3333"}
	assert.Error(t, ValidateSetup(invalid))

	// Wrong row count
	assert.Error(t, ValidateSetup([]string{rowStr}))

	// Wrong row length
	assert.Error(t, ValidateSetup([]string{rowStr, rowStr, rowStr, rowStr}))
}

func TestBinaryHelpers(t *testing.T) {
	id, ok := GetPieceIDFromRank('M')
	assert.True(t, ok)
	assert.Equal(t, uint8(PieceIDMarshal), id)

	_, ok = GetPieceIDFromRank('X')
	assert.False(t, ok)

	pt := GetPieceTypeFromID(PieceIDMarshal)
	assert.Equal(t, "Marshal", pt.GetName())

	cell := BitOccupied | (PieceIDMarshal << ShiftPieceType)
	pt2 := GetPieceTypeFromCell(cell)
	assert.Equal(t, "Marshal", pt2.GetName())
}
