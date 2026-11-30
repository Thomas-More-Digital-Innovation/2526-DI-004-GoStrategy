package game

import (
	"digital-innovation/gostrategy/internal/game/models"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

// why: written out from the rules, weakest first, so the table checks the rank-byte
// comparison in resolveStandardAttack instead of reusing it
var standardStrength = []string{
	models.Spy.GetName(), models.Scout.GetName(), models.Miner.GetName(), models.Sergeant.GetName(),
	models.Lieutenant.GetName(), models.Captain.GetName(), models.Major.GetName(),
	models.Colonel.GetName(), models.General.GetName(), models.Marshal.GetName(),
}

func expectedSurvivors(attacker, defender string) (attackerAlive, defenderAlive bool) {
	switch {
	case defender == models.Flag.GetName():
		return true, false
	case attacker == models.Spy.GetName() && defender == models.Marshal.GetName():
		return true, false
	case defender == models.Bomb.GetName():
		minerWins := attacker == models.Miner.GetName()
		return minerWins, !minerWins
	}
	a, d := slices.Index(standardStrength, attacker), slices.Index(standardStrength, defender)
	return a > d, d > a
}

func TestAttackOutcomeTable(t *testing.T) {
	for _, att := range pieceTypes {
		if !att.IsMovable() {
			continue
		}
		for _, def := range pieceTypes {
			t.Run(att.GetName()+" attacks "+def.GetName(), func(t *testing.T) {
				attackerOwner, defenderOwner := NewPlayer(0, "a", "red"), NewPlayer(1, "d", "blue")
				result := NewPiece(att, &attackerOwner).Attack(NewPiece(def, &defenderOwner))

				wantAttacker, wantDefender := expectedSurvivors(att.GetName(), def.GetName())
				assert.Equal(t, wantAttacker, result[0].IsAlive(), "attacker alive")
				assert.Equal(t, wantDefender, result[1].IsAlive(), "defender alive")
			})
		}
	}
}
