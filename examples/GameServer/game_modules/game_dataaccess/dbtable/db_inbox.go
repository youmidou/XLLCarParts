package dbtable

/*
	用户收件箱表
# gift_id
# 0: 好友Coin
# 1: Cashback
# 2: Mega77
# 3: Repeat Win
# 4: Repeat Win Plus
# 5: 好友Mystery
# 6: 每日送奖
# 7：系统自定义送奖
# 8: Boosted Win
# 9: Super7
# 10: Quest coin
# 11: Dashboard Wheel
# 12: Dashboard Pick
# 13: Booster Bundle
# 14: VIP Points
*/

type DBInbox struct {
	UserId   string `gorm:"primaryKey;autoIncrement:true"` //用户Id
	ItemList string `gorm:"default:''"`

	/*
		Type int32  `gorm:"default:0"`
		//收件人 userId
		ReceiverId string `gorm:"size:128"`
		//发件人
		SenderId string `gorm:"size:64"`
		//发件人名字
		SenderName string `gorm:"size:64"`
		//邮件标题
		Title string `gorm:"size:255"`
		//邮件内容
		Content string `gorm:"size:1024"`
		//物品Id
		ItemId1 int32 `gorm:"default:0"`
		//物品数量
		ItemNum1 int32 `gorm:"default:0"`
		//物品Id
		ItemId2 int32 `gorm:"default:0"`
		//物品数量
		ItemNum2 int32 `gorm:"default:0"`
		//物品Id
		ItemId3 int32 `gorm:"default:0"`
		//物品数量
		ItemNum3 int32 `gorm:"default:0"`

		Ts time.Time `gorm:"autoCreateTime"`
	*/
}

//礼品信息
//GiftInfo string `gorm:"size:1024;null"`
