package login_web

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/ulule/limiter/v3"
	mgin "github.com/ulule/limiter/v3/drivers/middleware/gin"
	"github.com/ulule/limiter/v3/drivers/store/memory"
	//"github.com/ulule/limiter/v3/drivers/store/redis" // 单机替换为：github.com/ulule/limiter/v3/drivers/store/memory
)

func TextLimiter(t *testing.T) {
	r := gin.Default()

	// 1. 配置限流规则：1分钟最多5次请求（格式：次数-时间单位，M=分钟，H=小时，S=秒）
	rate, _ := limiter.NewRateFromFormatted("5-M")

	// 2. 初始化存储（分布式用Redis，单机用memory）
	// 分布式版（推荐生产环境）
	//redisClient := redis.NewClient(&redis.Options{Addr: "127.0.0.1:6379"})
	//store, _ := redis.NewStore(redisClient)
	// 单机版（测试环境）
	store := memory.NewStore()
	// 3. 创建限流中间件（自动基于IP限流）
	limiterMiddleware := mgin.NewMiddleware(limiter.New(store, rate))

	// 4. 给登录接口添加IP限流
	loginGroup := r.Group("/api/login")
	loginGroup.Use(limiterMiddleware) // 仅这一行，就实现IP限流
	{
		loginGroup.POST("", func(c *gin.Context) {
			c.JSON(200, gin.H{"msg": "登录接口"})
		})
	}

	r.Run(":8080")
}
