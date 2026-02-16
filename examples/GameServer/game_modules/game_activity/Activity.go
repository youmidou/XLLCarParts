package game_activity

import (
	"ricebean/examples/GameServer/game_models"
)

func NewActivity() *Activity {
	t := &Activity{}
	return t
}

type Activity struct {
}

func (t *Activity) Init() {

}

func (t *Activity) OnUserLogin(user *game_models.GameUser) {

}
