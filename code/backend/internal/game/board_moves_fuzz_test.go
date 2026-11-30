package game

import (
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"
)

// randomBoard scatters random pieces of two players over the non-lake squares at a random density.
func randomBoard(rng *rand.Rand) *Board {
	player1, player2 := NewPlayer(0, "p1", "red"), NewPlayer(1, "p2", "blue")
	owners := [2]*Player{&player1, &player2}
	board := NewBoard()
	density := rng.Float64()

	for y, row := range board.GetField() {
		for x := range row {
			pos := NewPosition(x, y)
			if board.IsLake(pos) || rng.Float64() > density {
				continue
			}
			pieceType := pieceTypes[rng.IntN(len(pieceTypes))]
			board.SetPieceAt(pos, NewPiece(pieceType, owners[rng.IntN(len(owners))]))
		}
	}
	return board
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func requireMovesLegal(t *testing.T, board *Board, piece *Piece, from Position, moves []Move) {
	isScout := piece.GetType().GetName() == "Scout"
	for _, m := range moves {
		to := m.GetTo()
		require.Equal(t, from, m.GetFrom())
		require.True(t, board.IsOnBoard(to), "%v off board", to)
		require.False(t, board.IsLake(to), "%v is a lake", to)
		if target := board.GetPieceAt(to); target != nil {
			require.NotSame(t, piece.GetOwner(), target.GetOwner(), "%v captures own piece", to)
		}

		dx, dy := to.X-from.X, to.Y-from.Y
		require.True(t, (dx == 0) != (dy == 0), "%v -> %v is not a straight line", from, to)
		if !isScout {
			require.Equal(t, 1, abs(dx)+abs(dy), "%s moves more than one square", piece.GetType().GetName())
			continue
		}

		stepX, stepY := dx/max(abs(dx), 1), dy/max(abs(dy), 1)
		for p := NewPosition(from.X+stepX, from.Y+stepY); p != to; p = NewPosition(p.X+stepX, p.Y+stepY) {
			require.Nil(t, board.GetPieceAt(p), "scout jumps over %v", p)
			require.False(t, board.IsLake(p), "scout crosses lake %v", p)
		}
	}
}

func requireNeighboursListed(t *testing.T, board *Board, piece *Piece, from Position, moves []Move) {
	listed := make(map[Position]bool, len(moves))
	for _, m := range moves {
		listed[m.GetTo()] = true
	}
	for _, dir := range StandardDirections {
		n := NewPosition(from.X+dir.X, from.Y+dir.Y)
		if !board.IsOnBoard(n) || board.IsLake(n) {
			continue
		}
		if target := board.GetPieceAt(n); target != nil && target.GetOwner() == piece.GetOwner() {
			continue
		}
		require.True(t, listed[n], "reachable neighbour %v of %v missing", n, from)
	}
}

// FuzzListMoves checks ListMoves, the legality check behind the client's "get_valid_moves", on random boards.
func FuzzListMoves(f *testing.F) {
	for seed := range int64(8) {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, seed int64) {
		//nolint:gosec // deterministic replay matters here, not unpredictability
		board := randomBoard(rand.New(rand.NewPCG(uint64(seed), 0)))

		for y, row := range board.GetField() {
			for x, piece := range row {
				if piece == nil {
					continue
				}
				pos := NewPosition(x, y)
				moves, err := board.ListMoves(pos)
				if !piece.GetType().IsMovable() {
					require.Error(t, err, "%s at %v can move", piece.GetType().GetName(), pos)
					require.Empty(t, moves)
					continue
				}
				require.NoError(t, err)
				requireMovesLegal(t, board, piece, pos, moves)
				requireNeighboursListed(t, board, piece, pos, moves)
			}
		}
	})
}
