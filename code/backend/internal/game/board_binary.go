package game

import (
	"digital-innovation/gostrategy/internal/game/models"
	"fmt"
)

// Bit-packed setup cell accepted by ParseSetup: bit 7 occupied | bits 6-2 piece type (bits 1-0 are ignored)
const (
	BitOccupied    = 1 << 7
	MaskPieceType  = 0x7C
	ShiftPieceType = 2
)

// Piece IDs for binary encoding
const (
	PieceIDFlag       byte = 1
	PieceIDBomb       byte = 2
	PieceIDSpy        byte = 3
	PieceIDScout      byte = 4
	PieceIDMiner      byte = 5
	PieceIDSergeant   byte = 6
	PieceIDLieutenant byte = 7
	PieceIDCaptain    byte = 8
	PieceIDMajor      byte = 9
	PieceIDColonel    byte = 10
	PieceIDGeneral    byte = 11
	PieceIDMarshal    byte = 12
)

var rankToPieceID = map[byte]byte{
	'0': PieceIDFlag, 'F': PieceIDFlag, 'B': PieceIDBomb, '1': PieceIDSpy, 'S': PieceIDSpy,
	'2': PieceIDScout, '3': PieceIDMiner, '4': PieceIDSergeant, '5': PieceIDLieutenant,
	'6': PieceIDCaptain, '7': PieceIDMajor, '8': PieceIDColonel, '9': PieceIDGeneral,
	'M': PieceIDMarshal,
}

var idToPieceType = map[byte]*models.PieceType{
	PieceIDFlag: &models.Flag, PieceIDBomb: &models.Bomb, PieceIDSpy: &models.Spy,
	PieceIDScout: &models.Scout, PieceIDMiner: &models.Miner, PieceIDSergeant: &models.Sergeant,
	PieceIDLieutenant: &models.Lieutenant, PieceIDCaptain: &models.Captain, PieceIDMajor: &models.Major,
	PieceIDColonel: &models.Colonel, PieceIDGeneral: &models.General, PieceIDMarshal: &models.Marshal,
}

// GetPieceIDFromRank returns the internal piece ID for a rank character (0, B, 1-9, M)
func GetPieceIDFromRank(rank byte) (byte, bool) {
	id, ok := rankToPieceID[rank]
	return id, ok
}

// GetPieceTypeFromID returns the PieceType model for an internal piece ID
func GetPieceTypeFromID(id byte) *models.PieceType {
	return idToPieceType[id]
}

// GetPieceTypeFromCell extracts the PieceType from a binary cell byte
func GetPieceTypeFromCell(cell byte) *models.PieceType {
	pieceID := (cell & MaskPieceType) >> ShiftPieceType
	return idToPieceType[pieceID]
}

// ValidateSetup validates that a setup has the correct piece counts
func ValidateSetup(rows []string) error {
	if len(rows) != 4 {
		return fmt.Errorf("setup must have 4 rows, got %d", len(rows))
	}

	counts := make(map[byte]int)
	for _, row := range rows {
		if len(row) != 10 {
			return fmt.Errorf("each row must be 10 chars")
		}
		for i := range row {
			c := row[i]
			if c != '.' && c != ' ' {
				counts[c]++
			}
		}
	}

	expected := map[byte]int{
		'0': 1, 'B': 6, '1': 1, '2': 8, '3': 5, '4': 4,
		'5': 4, '6': 4, '7': 3, '8': 2, '9': 1, 'M': 1,
	}

	for piece, count := range expected {
		if counts[piece] != count {
			return fmt.Errorf("piece %c: expected %d, got %d", piece, count, counts[piece])
		}
	}

	return nil
}
