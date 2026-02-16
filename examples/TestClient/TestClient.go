package main

import (
	client "ricebean/pkg/client"
	"time"

	"github.com/sirupsen/logrus"
)

/*
	模拟游戏客户端

	author:yang hui 2025.11.19

说明:
1:StressTestClient:压力测试客户端;
2:;
*/
func main() {
	c := client.New(logrus.InfoLevel, 100*time.Millisecond)
	err := c.ConnectToWS("127.0.0.1:1249", "")
	if err != nil {

	}
	
}
