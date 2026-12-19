package migrations

import (
	_ "embed"

	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

//go:embed agent_away_round.sql
var agentAwayRoundSQL string

func V2_9_2(db *sqlx.DB, _ stuffbin.FileSystem, _ *koanf.Koanf) error {
	_, err := db.Exec(agentAwayRoundSQL)
	return err
}
