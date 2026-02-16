package game_models

import (
	"encoding/json"
	"ricebean/examples/GameServer/game_modules/game_dataaccess/dbtable"
	"ricebean/pkg/logger"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
)

func NewItemModel(user *GameUser, dbRole *dbtable.DBRole) *ItemModel {
	t := &ItemModel{}
	t.user = user
	t.dbRole = dbRole
	t.itemDataList = make(map[int32]*pb.Base_Item_ItemData)
	if dbRole.ItemParameters != "" {
		err := json.Unmarshal([]byte(dbRole.ItemParameters), &t.itemDataList)
		if err != nil {
			logger.Log.Errorf("Unmarshal item parameters failed: %s", err.Error())
		}
	}
	return t
}

type ItemModel struct {
	user         *GameUser
	itemDataList map[int32]*pb.Base_Item_ItemData
	dbRole       *dbtable.DBRole
}

func (t *ItemModel) Init(user *GameUser) {

}
func (t *ItemModel) GetInfo() *pb.Base_Item_ItemInfo {
	bytes, err := json.Marshal(t.itemDataList)
	if err != nil {
	}
	t.dbRole.ItemParameters = string(bytes)
	info := &pb.Base_Item_ItemInfo{}
	info.ItemDataList = t.itemDataList
	return info
}
