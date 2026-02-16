package game_svc

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
)

type ActivityHandle struct {
	component.Base
	app pitaya.Pitaya
}

func NewActivityHandle(app pitaya.Pitaya) *ActivityHandle {
	t := &ActivityHandle{app: app}
	return t

}

/*
// 支付 充值
func (t *ActivityHandle) Pay(ctx context.Context, req *pb.Net_Login_Auth_LoginReq) (*pb.Net_Login_Auth_LoginRet, error) {

	return &pb.Net_Login_Auth_LoginRet{}, nil
}

// 获取商店信息
func (t *ActivityHandle) GetShopInfo(ctx context.Context, req *pb.Net_Login_Auth_LoginReq) (*pb.Net_Login_Auth_LoginRet, error) {

	return &pb.Net_Login_Auth_LoginRet{}, nil
}

// 购买物品
func (t *ActivityHandle) BuyItem(ctx context.Context, req *pb.Net_Login_Auth_LoginReq) (*pb.Net_Login_Auth_LoginRet, error) {

	return &pb.Net_Login_Auth_LoginRet{}, nil
}
*/
