package dbtable

import "time"

/*
	玩家角色信息表

added by yh @ 2023/11/29 10:47
规则:
1:;
2:;
3:;
*/
type DBRole struct {
	UserId string `gorm:"primaryKey;autoIncrement:true"` //用户Id

	NickName string `gorm:"size:64;null"` //玩家名字
	Avatar   int32  `gorm:"default:0"`    //玩家头像
	SceneId  int32  `gorm:"default:0"`    //场景Id
	Level    int32  `gorm:"default:0"`    //玩家等级
	Exp      int32  `gorm:"default:0"`    //经验
	//Sex      int32  `gorm:"default:0"`    //性别
	VipLevel  int32 `gorm:"default:0"` //vip等级
	VipPoints int32 `gorm:"default:0"` //vip积分

	Gems           int64  `gorm:"default:0"`      //钻石
	Coins          int64  `gorm:"default:0"`      //金币
	ItemParameters string `gorm:"size:1024;null"` //背包道具

	FirstLogin time.Time `gorm:"autoCreateTime"` //# 创建账号首次登录时间
	LastLogin  time.Time `gorm:"autoCreateTime"` //最后一次登录时间
	LastLogout time.Time `gorm:"autoCreateTime"` //最后一次登出时间

	PurchaseCount     int32     `gorm:"default:0"`      //购买次数
	TotalPurchase     int32     `gorm:"default:0"`      //总购买量 钱
	MaxPurchase       int32     `gorm:"default:0"`      //最大购买量
	MaxWeeklyPurchase int32     `gorm:"default:0"`      //每周最大购买量
	FirstPurchase     time.Time `gorm:"autoCreateTime"` //首次购买
	LastPurchase      time.Time `gorm:"autoCreateTime"` //最后一次 购买
	DeviceModel       string    `gorm:"size:64;null"`   //设备型号
	SysVersion        string    `gorm:"size:64;null"`   //设备版本
	//新用户 1 0
	NewUser int32 `gorm:"default:1"`
}
