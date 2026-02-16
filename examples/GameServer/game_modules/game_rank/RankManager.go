package game_rank

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/modules"
)

func NewRankManager(app pitaya.Pitaya) *RankManager {
	return &RankManager{app: app}
}

type RankManager struct {
	modules.ModuleBase
	app pitaya.Pitaya
}
