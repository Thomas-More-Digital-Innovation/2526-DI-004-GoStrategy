package game

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseBoardSetupSmart(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    int // number of rows
		wantErr bool
	}{
		{"concatenated", "9876543210BBBBBBBBBB1111111111MMMMMMMMMM", 4, false},
		{"newlines", "9876543210\nBBBBBBBBBB\n1111111111\nMMMMMMMMMM", 4, false},
		{"commas", "9876543210,BBBBBBBBBB,1111111111,MMMMMMMMMM", 4, false},
		{"invalid format", "too short", 0, true},
		{"wrong row length", "9876543210\nBBB\n1111111111\nMMMMMMMMMM", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseBoardSetupSmart(tt.raw)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Len(t, got, tt.want)
			}
		})
	}
}
