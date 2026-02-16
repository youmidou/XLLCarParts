package dbtable

import "time"

/*
	用户数据

added by yh @ 2023/11/29 10:47
注意:
*/
type DBUser struct {
	//用户Id
	UserId     string `gorm:"primaryKey;autoIncrement:true"` //用户Id 唯一标识符
	DeviceId   string `gorm:"size:128;null"`                 //登陆设备Id
	FacebookId string `gorm:"size:64;null"`                  //绑定fb
	AppleSubId string `gorm:"size:64;null"`                  //绑定apple

	Platform string `gorm:"size:128;null"` //平台
	UserName string `gorm:"size:64;null"`  //用户名字

	GameId string `gorm:"size:128;null"` //所在戏服务器Id

	FirstLogin    time.Time `gorm:"autoCreateTime"` //# 创建账号首次登录时间
	LastLogin     time.Time `gorm:"autoCreateTime"` //最后一次登录时间
	LastLogout    time.Time `gorm:"autoCreateTime"` //最后一次登出时间
	Coins         int32     `gorm:"default:0"`      //硬币
	PurchaseCount int32     `gorm:"default:0"`      //购买次数
	//总购买量 钱
	TotalPurchase int32 `gorm:"default:0"`
	//最大购买量
	MaxPurchase int32 `gorm:"default:0"`
	//每周最大购买量
	MaxWeeklyPurchase int32 `gorm:"default:0"`
	//首次购买
	FirstPurchase time.Time `gorm:"autoCreateTime"`
	//最后一次 购买
	LastPurchase time.Time `gorm:"autoCreateTime"`
	//设备型号
	DeviceModel string `gorm:"size:64;null"`
	//设备版本
	SysVersion string `gorm:"size:64;null"`
}
