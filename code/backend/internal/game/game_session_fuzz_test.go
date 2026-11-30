package game

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// newFuzzSession returns a session that accepts moves without a runner goroutine.
// why: SubmitMove only queues a pending move, so with no runner the board never
// changes and every fuzz input hits the same state (deterministic, reproducible).
func newFuzzSession(t testing.TB) *Session {
	session, _, _ := setupTestSession("fuzz")
	require.NoError(t, SetupGame(session.game, session.player1Pieces, session.player2Pieces))
	session.isSetupPhase = false
	session.running = true
	return session
}

func onBoard(b *Board, pos Position) bool {
	return pos.X >= 0 && pos.Y >= 0 && pos.Y < len(b.field) && pos.X < len(b.field[0])
}

// FuzzSessionSubmitMove feeds client-controlled coordinates (WS "move") into SubmitMove.
func FuzzSessionSubmitMove(f *testing.F) {
	f.Add(0, 6, 0, 5)
	f.Add(-1, 0, 0, 0)
	f.Add(0, 6, 0, 10)
	f.Add(10, 10, 99, 99)

	session := newFuzzSession(f)
	playerID := session.game.CurrentPlayer.GetID()

	f.Fuzz(func(t *testing.T, fromX, fromY, toX, toY int) {
		from, to := NewPosition(fromX, fromY), NewPosition(toX, toY)

		err := session.SubmitMove(playerID, NewMove(from, to, session.game.CurrentPlayer))

		if !onBoard(session.game.Board, from) || !onBoard(session.game.Board, to) {
			require.Error(t, err)
		}
	})
}

// FuzzSessionGetAvailableMoves feeds client-controlled coordinates (WS "get_valid_moves") into GetAvailableMoves.
func FuzzSessionGetAvailableMoves(f *testing.F) {
	f.Add(0, 6)
	f.Add(-1, 0)
	f.Add(0, 10)

	session := newFuzzSession(f)
	playerID := session.game.CurrentPlayer.GetID()

	f.Fuzz(func(t *testing.T, x, y int) {
		pos := NewPosition(x, y)

		moves, err := session.GetAvailableMoves(playerID, pos)

		if !onBoard(session.game.Board, pos) {
			require.Error(t, err)
			return
		}
		for _, m := range moves {
			require.True(t, onBoard(session.game.Board, m.GetTo()), "move target %v off board", m.GetTo())
		}
	})
}
