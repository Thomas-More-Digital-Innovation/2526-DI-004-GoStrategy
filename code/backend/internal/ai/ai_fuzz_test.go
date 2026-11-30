package ai_test

import (
	"digital-innovation/gostrategy/internal/ai"
	AIhandler "digital-innovation/gostrategy/internal/ai/handler"
	"digital-innovation/gostrategy/internal/game"
	"digital-innovation/gostrategy/internal/game/models"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"
)

// why: past ~300 plies most random games are decided, so longer prefixes only add skips
const maxFuzzPlies = 300

// memoryController lets the game feed a BaseAI's memory exactly as in production while the test picks the moves.
type memoryController struct{ *ai.BaseAI }

func (memoryController) MakeMove(*game.Board) game.Move { panic("moves are chosen by the test") }

func legalMoves(g *game.Game) []game.Move {
	return g.FilterTwoSquareMoves(g.CurrentPlayer.GetID(), ai.GetMoves(g.Board, g.CurrentPlayer))
}

// playRandomGame plays an even number of seeded random plies so player 0 (owned by ourController) is to move.
// It skips the test when the game ends first.
func playRandomGame(t *testing.T, seed int64, plies int, ourController func(*game.Player) game.PlayerController) *game.Game {
	//nolint:gosec // deterministic replay matters here, not unpredictability
	rng := rand.New(rand.NewPCG(uint64(seed), 0))
	us, them := game.NewPlayer(0, "us", "red"), game.NewPlayer(1, "them", "blue")
	g := game.NewGame(ourController(&us), game.NewHumanPlayerController(&them))

	shuffled := func(pieces []*game.Piece) []*game.Piece {
		rng.Shuffle(len(pieces), func(i, j int) { pieces[i], pieces[j] = pieces[j], pieces[i] })
		return pieces
	}
	require.NoError(t, game.SetupGame(g, shuffled(game.GetPieceList(&us)), shuffled(game.GetPieceList(&them))))

	for range plies - plies%2 {
		moves := legalMoves(g)
		if g.IsGameOver() || len(moves) == 0 {
			t.Skip("game ended before the requested ply")
		}
		move := moves[rng.IntN(len(moves))]
		g.MakeMove(&move, g.Board.GetPieceAt(move.GetFrom()))
	}
	if g.IsGameOver() {
		t.Skip("game ended before the requested ply")
	}
	return g
}

func opponentTypeCounts(field [10][10]*game.Piece, us *game.Player) map[string]int {
	counts := make(map[string]int)
	for _, row := range field {
		for _, piece := range row {
			if piece != nil && piece.GetOwner() != us {
				counts[piece.GetType().GetName()]++
			}
		}
	}
	return counts
}

// FuzzDeterminizeBoard checks the AI's guess of hidden opponent pieces against a real mid-game state.
func FuzzDeterminizeBoard(f *testing.F) {
	for seed := range int64(4) {
		f.Add(seed, uint16(seed*60))
	}

	f.Fuzz(func(t *testing.T, seed int64, plies uint16) {
		var ctrl memoryController
		g := playRandomGame(t, seed, int(plies)%maxFuzzPlies, func(p *game.Player) game.PlayerController {
			ctrl = memoryController{ai.NewBaseAI(p, true)}
			return ctrl
		})
		us := g.Players[0]
		before := g.Board.GetField()

		det := ai.DeterminizeBoard(g.Board, us, ctrl.GetMemory()).GetField()

		require.Equal(t, before, g.Board.GetField(), "determinizing mutated the real board")
		require.Equal(t, opponentTypeCounts(before, us), opponentTypeCounts(det, us), "opponent piece types changed")
		for y, row := range before {
			for x, piece := range row {
				pos := game.NewPosition(x, y)
				switch {
				case piece == nil:
					require.Nil(t, det[y][x], "piece invented on empty %v", pos)
				case piece.GetOwner() == us || piece.IsRevealed():
					require.Same(t, piece, det[y][x], "known piece at %v changed", pos)
				default:
					require.NotNil(t, det[y][x], "opponent piece at %v vanished", pos)
					require.NotSame(t, us, det[y][x].GetOwner(), "opponent square %v given to us", pos)
					if ctrl.GetMemory().HasMoved(pos) {
						require.True(t, det[y][x].GetType().IsMovable(), "moved piece at %v guessed as %s", pos, det[y][x].GetType().GetName())
					}
				}
			}
		}
	})
}

// FuzzAIMoveIsLegal asks every AI type for a move in a real mid-game state; the runner forfeits illegal moves.
func FuzzAIMoveIsLegal(f *testing.F) {
	for seed := range int64(4) {
		f.Add(seed, uint16(seed*60))
	}

	f.Fuzz(func(t *testing.T, seed int64, plies uint16) {
		for _, aiType := range []string{models.Fafo, models.Fato, models.Heuristic, models.Minimax, models.Mcts} {
			t.Run(aiType, func(t *testing.T) {
				var controller ai.AI
				g := playRandomGame(t, seed, int(plies)%maxFuzzPlies, func(p *game.Player) game.PlayerController {
					var err error
					controller, err = AIhandler.CreateAI(aiType, p)
					require.NoError(t, err)
					return controller
				})

				move := controller.MakeMove(g.Board.Clone())

				legal := legalMoves(g)
				require.Condition(t, func() bool {
					for _, m := range legal {
						if m.GetFrom() == move.GetFrom() && m.GetTo() == move.GetTo() {
							return true
						}
					}
					return false
				}, "%s chose illegal move %v -> %v", aiType, move.GetFrom(), move.GetTo())
			})
		}
	})
}
