package login_web

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"ricebean/examples/LoginGatewayServer/login_include"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/modules"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ulule/limiter/v3"
	_ "github.com/ulule/limiter/v3"
	mgin "github.com/ulule/limiter/v3/drivers/middleware/gin"
	"github.com/ulule/limiter/v3/drivers/store/memory"
)

/*
	代理Web模块管理器

author:yh 2025.07.22
功能：
1:以gin做http服务
2:负载均衡GameServer
3:
4:
*/
type LoginWebManager interface {
	interfaces.Module
}

func NewLoginWebManager(app pitaya.Pitaya) LoginWebManager {
	return &LoginWebManagerImpl{app: app}
}

type LoginWebManagerImpl struct {
	modules.ModuleBase
	app pitaya.Pitaya

	r                *gin.Engine
	LoginAuthManager login_include.LoginAuthManager
}

func (t *LoginWebManagerImpl) Init() error {
	t.LoginAuthManager = t.app.GetModule(_def.LoginAuthManager).(login_include.LoginAuthManager)
	return nil
}

// 初始化后
func (t *LoginWebManagerImpl) AfterInit() {
	ctx := context.Background()
	logger := pitaya.GetDefaultLoggerFromCtx(ctx)

	serverId := t.app.GetServerID()
	servers := t.app.GetServers()

	game, err := t.app.GetServersByType("Game") //t.app.GetServerByID("Game")
	if err != nil {
	}
	if len(servers) == 0 || game != nil {

	}
	logger.Infof("LoginAuth serverId....%s", serverId)

	go t.Start()
}
func (t *LoginWebManagerImpl) Start() {
	t.r = gin.Default()
	// 使用 CORS 中间件
	t.r.Use(t.CORS())

	// 加载模板
	//r.LoadHTMLGlob("templates/*/*.html")
	// 设置静态文件目录
	//r.Static("/static", "./static")

	t.InitializeRouting(t.r)
	// 返回简单的JSON对象

	go func() {
		for {
			if !t.app.IsRunning() {
				time.Sleep(1 * time.Second)
				continue
			}
			log.Printf("127.0.0.1:8888/login")
			err := t.r.Run(":8888")
			if err != nil {

			}

		}

	}()
}

/*
初始化路由
如果被攻击 有做好的的IP限速器
*/
func (t *LoginWebManagerImpl) InitializeRouting(r *gin.Engine) {
	// 1. 配置限流规则：1分钟最多5次请求（格式：次数-时间单位，M=分钟，H=小时，S=秒）
	rate, _ := limiter.NewRateFromFormatted("5-M")
	// 单机版（测试环境）
	store := memory.NewStore()
	// 3. 创建限流中间件（自动基于IP限流）
	limiterMiddleware := mgin.NewMiddleware(limiter.New(store, rate))
	// 4. 给登录接口添加IP限流
	api := r.Group("/api")
	api.Use(limiterMiddleware) // 仅这一行，就实现IP限流
	{
		//登录 /api/login
		api.POST("/login", func(c *gin.Context) {
			// 1. 初始化 Protobuf 请求结构体
			req := &pb.Net_Auth_LoginReq{}
			ret := &pb.Net_Auth_LoginRet{}
			// 2. 解析 JSON 请求体到结构体
			// 注意：客户端必须设置 Header: Content-Type: application/json
			if err := c.ShouldBindJSON(req); err != nil {
				// 解析失败，返回详细错误信息
				ret.Ret = -1
				c.JSON(http.StatusOK, ret)
				return
			}
			log.Printf("进来一次-------")
			ret = t.LoginAuthManager.Login(req)
			// 直接返回JSON
			c.JSON(http.StatusOK, ret)
		})
		/*
			api.GET("/login", func(c *gin.Context) {
				// 1. 初始化 Protobuf 请求结构体
				req := &pb.Net_Auth_LoginReq{}
				ret := &pb.Net_Auth_LoginRet{}
				log.Printf("进来一次-------")
				// 专门读取GET Query参数，一键绑定
				if err := c.ShouldBindQuery(&req); err != nil {
					// 解析失败，返回详细错误信息
					ret.Ret = -1
					c.JSON(http.StatusOK, ret)
					return
				}
				ret, err := t.LoginAuthManager.Login(req)
				if err != nil {
					return
				}
				// 直接返回JSON
				c.JSON(http.StatusOK, ret)
			})
		*/
		//登出
		api.GET("/logout", func(c *gin.Context) {
			req := &pb.Net_Auth_LogoutReq{}
			ret := t.LoginAuthManager.Logout(req)
			// 直接返回JSON
			c.JSON(http.StatusOK, ret)
		})
		// 返回简单的JSON对象
		api.GET("/games", func(c *gin.Context) {

			// 直接返回JSON
			c.JSON(http.StatusOK, gin.H{
				"name":  "张三",
				"age":   25,
				"email": "zhangsan@example.com",
			})
		})
	}

}
func (t *LoginWebManagerImpl) CORS() gin.HandlerFunc {
	return func(context *gin.Context) {
		// 允许 origin 字段中的域发送请求
		context.Writer.Header().Add("Access-Control-Allow-Origin", "*")
		// 设置预验请求有效期为 86400 秒
		context.Writer.Header().Set("Access-Control-Max-Age", "86400")
		// 设置允许请求的方法
		context.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE, PATCH")
		// 设置允许请求的 Header
		context.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Apitoken")
		// 设置拿到除基本字段外的其他字段，如上面的Apitoken
		context.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Headers")
		// 配置是否可以带认证信息
		context.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		// OPTIONS请求返回200
		if context.Request.Method == "OPTIONS" {
			fmt.Println(context.Request.Header)
			context.AbortWithStatus(200)
		} else {
			context.Next()
		}
	}
}

// 获取游戏列表
func (t *LoginWebManagerImpl) xxa() {

}

// 踢人下线
func (t *LoginWebManagerImpl) KickUser() {

}
