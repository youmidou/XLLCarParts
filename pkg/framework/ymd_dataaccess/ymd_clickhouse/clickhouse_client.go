package ymd_clickhouse

type ClickhouseInfo struct {
	Database string `json:"database"`
	Address  string `json:"address"`
	Root     string `json:"root"`
}

func NewClickhouseInfo() *ClickhouseInfo {
	return &ClickhouseInfo{
		Address:  "127.0.0.1:3306",
		Database: "",
	}
}

type ClickhouseClient interface {
	Connect() error
	Close()
}
type ClickhouseClientImpl struct {
	info *ClickhouseInfo
}

func NewClickhouseClient(info *ClickhouseInfo) ClickhouseClient {
	if info == nil {
		info = NewClickhouseInfo()
	}
	t := &ClickhouseClientImpl{
		info: info,
	}
	return t
}
func (t *ClickhouseClientImpl) Connect() error {

	return nil
}
func (t *ClickhouseClientImpl) Close() {
	if t.info != nil {
		t.info = nil
	}
}
