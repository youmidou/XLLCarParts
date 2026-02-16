package main

import (
	"flag"
	"fmt"
	"os"
	"ricebean/examples/GameServer/game_models"
	"ricebean/examples/GameServer/game_modules/game_activity"
	"ricebean/examples/GameServer/game_modules/game_admin"
	"ricebean/examples/GameServer/game_modules/game_config"
	"ricebean/examples/GameServer/game_modules/game_dataaccess"
	"ricebean/examples/GameServer/game_modules/game_login"
	"ricebean/examples/GameServer/game_modules/game_mail"
	"ricebean/examples/GameServer/game_modules/game_rank"
	"ricebean/examples/GameServer/game_modules/game_room"
	"ricebean/examples/GameServer/game_modules/game_shop"
	"ricebean/examples/GameServer/game_svc"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/acceptor"
	"ricebean/pkg/component"
	"ricebean/pkg/config"
	"ricebean/pkg/conn/codec"
	"ricebean/pkg/conn/message"
	"ricebean/pkg/groups"
	"ricebean/pkg/logger"
	"ricebean/pkg/serialize/protobuf"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"

	"go.uber.org/zap/zapcore"
)

// AiRice AirIce
var app pitaya.Pitaya

func main() {
	flag.Parse()
	logger.SetLogger(logger.InitSystemLogger("./logs/game_server.log", zapcore.DebugLevel))
	// 从环境变量获取服务器类型
	serverTypeStr := os.Getenv("SERVER_TYPE")
	// 判断服务器类型
	var serverTypeInt int
	fmt.Printf("环境变量SERVER_TYPE=%s \n", serverTypeStr)
	if serverTypeStr == "1" {
		fmt.Println("启动-测试服务器...")
		serverTypeInt = 1
	} else if serverTypeStr == "2" {
		fmt.Println("启动-正式服务器...")
		serverTypeInt = 2
	} else {
		fmt.Println("启动-编辑器模式...")
		serverTypeInt = 0
	}
	if serverTypeInt == 0 {
	}
	//http_gateway
	//game_gateway
	svType := flag.String("type", _def.GameServer, "the server type")
	serverMetadata := map[string]string{
		"ipaddress": "192.168.1.100:1251", // Replace with actual public IP
	}
	cfg := config.NewDefaultPitayaConfig()
	//默认构建器
	builder := pitaya.NewDefaultBuilder(true, *svType, pitaya.Cluster, serverMetadata, *cfg)
	//--------------GameGateway--游戏网关模块--------------------------------
	builder.Serializer = protobuf.NewSerializer() // 设置 Protobuf 序列化器
	//消息包编解码器
	builder.PacketCodec = codec.NewYmdPacket()
	//消息->编码器
	builder.MessageCodec = message.NewYmdMessageCodec()

	tcp := acceptor.NewTCPAcceptor(fmt.Sprintf(":%d", 1250))
	builder.AddAcceptor(tcp)
	tcp2 := acceptor.NewWSAcceptor(fmt.Sprintf(":%d", 1251))
	builder.AddAcceptor(tcp2)
	//-------------------消息限s速tcp列子----------------------------------------
	/*
			vConfig := viper.New()
			vConfig.Set("pitaya.conn.ratelimiting.limit", 5)
			vConfig.Set("pitaya.conn.ratelimiting.interval", time.Minute)
			pConfig := config.NewConfig(vConfig)
			rateLimitConfig := config.NewPitayaConfig(pConfig).Conn.RateLimiting
			tcp2 := acceptorwrapper.WithWrappers(
				acceptor.NewTCPAcceptor(fmt.Sprintf(":%d", 1249)),
				acceptorwrapper.NewRateLimitingWrapper(builder.MetricsReporters, rateLimitConfig))
			builder.AddAcceptor(tcp2)
		//---------------------------------------------------------
	*/

	builder.Groups = groups.NewMemoryGroupService(builder.Config.Groups.Memory)
	app = builder.Build()
	defer app.Shutdown()

	//--------------初始化游戏配置模块--------------------------------
	err := app.RegisterModule(game_config.NewConfigManager(app), _def.ConfigManager)
	if err != nil {
		return
	}
	//--------------初始化数据访问模块--------------------------------
	err = app.RegisterModule(game_dataaccess.NewDataAccessManager(app), _def.DataAccessManager)
	if err != nil {
		return
	}
	//--------------初始化User模块--------------------------------
	err = app.RegisterModule(game_models.NewGameUserManager(app), _def.GameUserManager)
	if err != nil {
		return
	}
	//app.GetModule(_def.GameUserManager).(sys_modules.DataAccessManager).Open()
	//-----------功能模块--------------------------
	err = app.RegisterModule(game_mail.NewMailManager(app), _def.MailManager)
	if err != nil {
		return
	}
	err = app.RegisterModule(game_rank.NewRankManager(app), _def.RankManager)
	if err != nil {
		return
	}
	err = app.RegisterModule(game_activity.NewActivityManager(app), _def.ActivityManager)
	if err != nil {
		return
	}
	err = app.RegisterModule(game_shop.NewShopManager(app), _def.ShopManager)
	if err != nil {
		return
	}
	err = app.RegisterModule(game_room.NewRoomManager(app), _def.RoomManager)
	if err != nil {
		return
	}

	err = app.RegisterModule(game_admin.NewAdminManager(app), _def.AdminManager)
	if err != nil {
		return
	}

	//----游戏入口管理器---
	err = app.RegisterModule(game_login.NewLoginManager(app), _def.LoginManager)
	if err != nil {
		return
	}
	//---------游戏网关路由拦截验证-------------------------------
	err = app.RegisterModule(game_login.NewConnectionManager(app, builder), _def.ConnectionManager)
	if err != nil {
		return
	}

	//-----------消息-接收服务模块处理------游戏服务-----------------
	app.RegisterSvc(game_svc.NewLoginHandle(app), component.WithName(_def.LoginSvc))
	app.RegisterSvc(game_svc.NewShopHandle(app), component.WithName(_def.ShopSvc))
	app.RegisterSvc(game_svc.NewActivityHandle(app), component.WithName(_def.ActivitySvc))
	app.RegisterSvc(game_svc.NewRankHandle(app), component.WithName(_def.RankSvc))

	//--todo--内部服务器访问服务-------------------
	app.RegisterRemoteSvc(game_svc.NewConnectorRemoteHandle(app), component.WithName("Connector"))
	app.RegisterRemoteSvc(game_svc.NewAdminRemoteHandle(app), component.WithName(_def.AdminSvc))
	//serverType.remoteName.methodName

	//接收路由地址 server.service.handler 路由地址--绑定-->客户端int32协议
	err = app.SetDictionary(map[string]int32{
		"Login.Login":     int32(pb.Cmd_Login_Login),     //游戏授权登录
		"Login.Logout":    int32(pb.Cmd_Login_Logout),    //登出
		"Login.KeepAlive": int32(pb.Cmd_Login_KeepAlive), //心跳包
		"Login.Reconnect": int32(pb.Cmd_Login_Reconnect), //断线重新连接

		"Shop.GetShopInfo": int32(pb.Cmd_Shop_GetShopInfo), //商店信息
		"Shop.BuyItem":     int32(pb.Cmd_Shop_BuyItem),     //购买商品
		"Shop.Pay":         int32(pb.Cmd_Shop_Pay),         //支付
		//other
		//-----房间消息-------
		//"Room.Room.EnterRoom":   uint32(pb.Cmd_Room_EnterRoom),   //进入房间
		//"Room.Room.LeaveRoom":   uint32(pb.Cmd_Room_LeaveRoom),   //离开房间
		//"Room.Room.GetRoomInfo": uint32(pb.Cmd_Room_GetRoomInfo), //获取房间信息
	})

	if err != nil {
		fmt.Printf("error setting route dictionary %s\n", err.Error())
	}

	app.Start()

}
