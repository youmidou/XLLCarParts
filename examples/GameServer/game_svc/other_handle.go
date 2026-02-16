package game_svc

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
)

type OtherHandle struct {
	component.Base
	app pitaya.Pitaya
}

func NewOtherHandle(app pitaya.Pitaya) *OtherHandle {
	t := &OtherHandle{app: app}
	return t

}
