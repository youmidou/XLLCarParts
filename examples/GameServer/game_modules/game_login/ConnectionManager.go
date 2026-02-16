package game_login

import (
	"context"
	"fmt"
	"ricebean/examples/GameServer/game_models"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/agent"
	"ricebean/pkg/constants"
	pcontext "ricebean/pkg/context"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/logger"
	"ricebean/pkg/modules"
	"ricebean/pkg/protos"
	"ricebean/pkg/serialize"
	"ricebean/pkg/session"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"

	"github.com/pkg/errors"
)

/*
	链接管理器(游戏网关)
	author:yh 2025.12.4

规则:
1:当前服务器所有用户都在这里;
*/
type ConnectionManager interface {
	interfaces.Module
	FirstLoginValidator(data *protos.Base_Client_HandshakeData) error
}

func NewConnectionManager(app pitaya.Pitaya, builder *pitaya.Builder) ConnectionManager {
	t := &ConnectionManagerImpl{app: app, builder: builder}
	return t
}

/*
	网关路由验证

author:yh 2025.07.10
设计目的:

	1:验证网关接收每一条路由消息的认证
	2:允许路由消息直接访问任何子服务器 在次拦截验证判断依据是 userId是否有效；
	3:实现网关接收消息直接rpc转发指定子节点
*/
type ConnectionManagerImpl struct {
	modules.ModuleBase
	builder     *pitaya.Builder
	app         pitaya.Pitaya
	UserManager game_models.GameUserManager
}

// 首次登录验证器
func (t *ConnectionManagerImpl) Init() error {
	t.UserManager = t.app.GetModule(_def.GameUserManager).(game_models.GameUserManager)

	// 拦截验证每一条客户端消息 ValidateClientMessages
	t.builder.SetValidateClientMessages(t.OnValidateClientMessages)
	//进入
	//t.builder.SessionPool.AddHandshakeValidator("loginValidator", t.FirstLoginValidator)
	//有Session关闭
	t.builder.SessionPool.OnSessionClose(t.OnSessionClose)

	//拦截验证每一条消息
	t.builder.HandlerHooks.BeforeHandler.PushBack(t.LocalMessageValidatorBefore)
	t.builder.HandlerHooks.AfterHandler.PushBack(t.LocalMessageValidatorAfter)
	t.builder.RemoteHooks.BeforeHandler.PushBack(t.RemoteMessageValidatorBefore)
	t.builder.RemoteHooks.AfterHandler.PushBack(t.RemoteMessageValidatorAfter)

	return nil
}

// 拦截验证每一条消息,验证失败就断开
func (t *ConnectionManagerImpl) OnValidateClientMessages(a agent.Agent, msg *protos.Base_InternalMessage, serializer serialize.Serializer) error {

	switch msg.MsgId {
	case int32(pb.Cmd_Login_Login), int32(pb.Cmd_Login_Reconnect), int32(pb.Cmd_Login_KeepAlive):
	default:
		uid := a.GetSession().UID()
		user := t.UserManager.GetGameUserById(uid)
		if user == nil {
			return errors.New(fmt.Sprintf("Invalid user uid: s%", uid))
		}
	}

	return nil
}
func (t *ConnectionManagerImpl) OnSessionClose(s session.Session) {
	user := t.UserManager.GetGameUserById(s.UID())
	if user == nil {
		return
	}
	//用户离线
	logger.Log.Debugf("=====sessionId:s% userId:s%", s.ID(), s.UID())
}

// //首次握手验证 不过断开 发送其它消息 验证 uuid
func (t *ConnectionManagerImpl) FirstLoginValidator(data *protos.Base_Client_HandshakeData) error {
	/*
		if data.User == nil {
			return errors.New("无效用户")
		}
	*/
	userId := "sss"
	s := t.builder.SessionPool.GetSessionByUID(userId)
	if s == nil {

	}
	//UserManager := t.app.GetModule(_def.GameUserManager).(game_user.GameUserManager)
	//gameuser := UserManager.GetGameUser(userId)
	//if gameuser != nil {
	//}
	return nil
}

// 本地消息验证器之前 这里需要修改添加路由地址
func (t *ConnectionManagerImpl) LocalMessageValidatorBefore(ctx context.Context, in interface{}) (c context.Context, out interface{}, err error) {
	/*
		routeId := pcontext.GetFromPropagateCtx(ctx, constants.RouteKey)
		RequestId := pcontext.GetFromPropagateCtx(ctx, constants.RequestIDKey)
		if RequestId == 0 {

		}
		switch routeId {
		case message.GetRouteByMsgId(int32(pb.Cmd_Login_Login)):
		case message.GetRouteByMsgId(int32(pb.Cmd_Login_Logout)):
		case message.GetRouteByMsgId(int32(pb.Cmd_Login_KeepAlive)):
		case message.GetRouteByMsgId(int32(pb.Cmd_Login_Reconnect)):
		default:
			s := t.app.GetSessionFromCtx(ctx)
			uId := s.UID()
			if uId == "" { //无效用户
				defer s.Close()
				logger.Log.Errorf("无效用户发送消息 踢掉")
				return ctx, nil, errors.New(fmt.Sprintf("无效用户,拦截消息,LocalMessage routeId:s%", routeId))
			}
		}
		return ctx, in, nil
	*/
	return ctx, in, nil
}

// 本地--返回消息验证
func (t *ConnectionManagerImpl) LocalMessageValidatorAfter(ctx context.Context, out interface{}, err error) (interface{}, error) {
	route := pcontext.GetFromPropagateCtx(ctx, constants.RouteKey)
	RequestId := pcontext.GetFromPropagateCtx(ctx, constants.RequestIDKey)
	if route == nil && RequestId == nil {

	}
	return out, err
}

// 远程--消息验证
func (t *ConnectionManagerImpl) RemoteMessageValidatorBefore(ctx context.Context, in interface{}) (c context.Context, out interface{}, err error) {

	return ctx, in, nil
}

// 远程--返回消息验证
func (t *ConnectionManagerImpl) RemoteMessageValidatorAfter(ctx context.Context, out interface{}, err error) (interface{}, error) {

	return out, err
}
