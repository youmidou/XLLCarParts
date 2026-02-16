package main

import (
	"flag"
	"ricebean/examples/LoginGatewayServer/login_modules/login_auth"
	"ricebean/examples/LoginGatewayServer/login_modules/login_dataaccess"
	"ricebean/examples/LoginGatewayServer/login_modules/login_game"
	"ricebean/examples/LoginGatewayServer/login_modules/login_user"
	"ricebean/examples/LoginGatewayServer/login_modules/login_web"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/config"
	"ricebean/pkg/conn/codec"
	"ricebean/pkg/conn/message"
	"ricebean/pkg/logger"
	"ricebean/pkg/serialize/protobuf"

	"go.uber.org/zap/zapcore"
)

var app pitaya.Pitaya

func main() {
	logger.SetLogger(logger.InitSystemLogger("./logs/login_server.log", zapcore.DebugLevel))

	//腾讯 / 网易 / 三七 / Funplus 通常命名为 LoginGateway :登录+分发功能网关 http请求
	//负载均衡代理服务器
	svType := flag.String("type", _def.LoginGatewayServer, "the server type")
	serverMetadata := map[string]string{
		"ipaddress": "192.168.1.100:1250", // Replace with actual public IP
	}
	cfg := config.NewDefaultPitayaConfig()
	builder := pitaya.NewDefaultBuilder(false, *svType, pitaya.Cluster, serverMetadata, *cfg)
	//数据包编解码器
	builder.PacketCodec = codec.NewYmdPacket()
	//消息->编码器
	builder.MessageCodec = message.NewYmdMessageCodec()
	builder.Serializer = protobuf.NewSerializer() // 设置 Protobuf 序列化器

	app = builder.Build()
	defer app.Shutdown()
	//--------------初始化数据访问模块--------------------------------
	err := app.RegisterModule(login_dataaccess.NewDataAccessManager(app), _def.LoginDataAccessManager)
	if err != nil {
		return
	}
	err = app.RegisterModule(login_user.NewLoginUserManager(app), _def.LoginUserManager)
	if err != nil {
		return
	}
	//----游戏服务器负载均衡模块--------------------------------------
	err = app.RegisterModule(login_game.NewGameLoadBalancingManager(app), _def.LoginGameLoadBalancingManager)
	if err != nil {
		return
	}
	//----登录入口模块----------------------------------------------
	err = app.RegisterModule(login_auth.NewLoginAuthManager(app), _def.LoginAuthManager)
	if err != nil {
		return
	}

	//--------web服务处理器------------------------------------------
	err = app.RegisterModule(login_web.NewLoginWebManager(app), _def.LoginWebManager)
	if err != nil {
		return
	}

	//----消息处理服务------------------------------
	//app.RegisterSvc(login_svc.NewLoginHandle(app), component.WithName(_def.LoginHandle))

	app.Start()

	//--------启动web服务处理器-----------------------------------------------------

}
