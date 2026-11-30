package game

import (
	"digital-innovation/gostrategy/internal/game/models"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"
)

// why: most random games end by flag capture within ~1300 moves; the cap stops the few that wander
const invariantFuzzMaxMoves = 2000

// newSeededGame builds a game whose setups come from rng only, so a failing seed replays exactly.
func newSeededGame(t *testing.T, rng *rand.Rand) *Game {
	player1, player2 := NewPlayer(0, "p1", "red"), NewPlayer(1, "p2", "blue")
	g := NewGame(NewHumanPlayerController(&player1), NewHumanPlayerController(&player2))

	shuffled := func(pieces []*Piece) []*Piece {
		rng.Shuffle(len(pieces), func(i, j int) { pieces[i], pieces[j] = pieces[j], pieces[i] })
		return pieces
	}
	require.NoError(t, SetupGame(g, shuffled(GetPieceList(g.Players[0])), shuffled(GetPieceList(g.Players[1]))))
	return g
}

func legalMoves(g *Game) []Move {
	var moves []Move
	player := g.CurrentPlayer
	for _, piece := range player.GetAlivePieces() {
		pos, _ := player.GetPiecePosition(piece)
		pieceMoves, err := g.Board.ListMoves(pos)
		if err != nil {
			continue
		}
		// why: ListMoves leaves the player nil; callers (every AI) rebuild the move with its owner
		for _, m := range g.FilterTwoSquareMoves(player.GetID(), pieceMoves) {
			moves = append(moves, NewMove(m.GetFrom(), m.GetTo(), player))
		}
	}
	return moves
}

func aliveCounts(g *Game) [2]int {
	return [2]int{len(g.Players[0].GetAlivePieces()), len(g.Players[1].GetAlivePieces())}
}

func requireBoardConsistent(t *testing.T, g *Game) {
	tracked := 0
	for _, player := range g.Players {
		for _, piece := range player.GetAlivePieces() {
			tracked++
			pos, ok := player.GetPiecePosition(piece)
			require.True(t, ok, "alive piece has no tracked position")
			require.True(t, piece.IsAlive(), "dead piece still tracked at %v", pos)
			require.Same(t, piece, g.Board.GetPieceAt(pos), "tracked position %v does not hold the piece", pos)
		}
	}

	onBoard := 0
	for y, row := range g.Board.GetField() {
		for x, piece := range row {
			pos := NewPosition(x, y)
			if piece == nil {
				continue
			}
			onBoard++
			require.False(t, g.Board.IsLake(pos), "piece on lake %v", pos)
			require.True(t, piece.IsAlive(), "dead piece left on board at %v", pos)
		}
	}
	require.Equal(t, tracked, onBoard, "board and player tracking disagree on piece count")
}

func requireWinnerTookFlag(t *testing.T, g *Game) {
	winner := g.GetWinner()
	require.NotNil(t, winner)
	require.Equal(t, WinCauseFlagCaptured, g.GetWinCause())
	for _, player := range g.Players {
		if player == winner {
			continue
		}
		for _, piece := range player.GetAlivePieces() {
			require.NotEqual(t, models.Flag.GetRank(), piece.GetRank(), "loser still has a live flag")
		}
	}
}

// FuzzGameInvariants plays seeded random legal games and checks the engine's invariants after every move.
func FuzzGameInvariants(f *testing.F) {
	for seed := range int64(8) {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, seed int64) {
		//nolint:gosec // deterministic replay matters here, not unpredictability
		rng := rand.New(rand.NewPCG(uint64(seed), 0))
		g := newSeededGame(t, rng)
		requireBoardConsistent(t, g)

		for range invariantFuzzMaxMoves {
			if g.IsGameOver() {
				requireWinnerTookFlag(t, g)
				return
			}
			moves := legalMoves(g)
			if len(moves) == 0 {
				return
			}
			move := moves[rng.IntN(len(moves))]
			before := aliveCounts(g)

			g.MakeMove(&move, g.Board.GetPieceAt(move.GetFrom()))

			after := aliveCounts(g)
			for i := range after {
				require.LessOrEqual(t, after[i], before[i], "player %d gained pieces on %v", i, move)
			}
			require.LessOrEqual(t, before[0]+before[1]-after[0]-after[1], 2, "one move removed more than two pieces")
			requireBoardConsistent(t, g)
		}
	})
}
