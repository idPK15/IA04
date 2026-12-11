package world

import "soldier/cmd/agents"

type EndCause int

const (
	Ongoing EndCause = iota
	EliminationVictory
	MutualElimination
	TurnLimit
)

type Result struct {
	Finished    bool
	Winner      *agents.Army
	Cause       EndCause
	Description string
}

func (w *World) CheckResult() Result {
	switch {
	case len(w.Armies) == 0:
		return Result{Finished: true, Cause: MutualElimination, Description: "match nul : toutes les armées sont éliminées"}
	case len(w.Armies) == 1:
		return Result{Finished: true, Cause: EliminationVictory, Winner: w.Armies[0], Description: "victoire par élimination"}
	case w.TurnCount >= w.MaxTurns:
		return Result{Finished: true, Cause: TurnLimit, Description: "match nul : limite de tours atteinte"}
	}
	return Result{}
}

func (w *World) Stop() {
	for _, u := range w.Units {
		close(u.Orders)
	}
}
