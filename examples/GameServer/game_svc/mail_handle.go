package game_svc

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
)

type MailHandle struct {
	component.Base
	app pitaya.Pitaya
}

func NewMailHandle(app pitaya.Pitaya) *MailHandle {
	t := &MailHandle{app: app}
	return t

}
