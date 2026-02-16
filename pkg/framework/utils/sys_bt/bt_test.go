package sys_bt

import (
	"fmt"
	"testing"
	"time"
)

func TestBT(t *testing.T) {
	//是一个 流程驱动 / 消息式 / 可跳转的行为编排器
	bt := NewRoot()

	bt.OpenBranch(
		NewBoard("main").OpenBranch(
			Call("t1", func() {

				fmt.Println("t1")
				bt.Step()
			}),
			Call("t2", func() {
				fmt.Println("t2")
				bt.Step()
			}),
			NewSelector(
				"selector_respin_or_freespin",
				func() bool {
					fmt.Println("selector check => true")
					return true
				},
				"do_respin",
				"do_freespin",
			),

			Call("do_respin", func() {
				fmt.Println(">>> do_respin")
				bt.Step()
			}),
			NewWaitForFrames("wait1", 300),

			Call("t3", func() {
				fmt.Println("t3 after wait")
				bt.Step()
			}),
			NewWaitForSeconds("wait1", 3),
			Call("do_freespin", func() {
				fmt.Println(">>> do_freespin")
				bt.Step()
			}),
			Call("t4", func() {
				fmt.Println(">>> do_freespin")

				//bt.Step()
				bt.ResetBoardRunningStack("freespin", "t1")
			}),
		),
		NewBoard("freespin").OpenBranch(
			Call("t1", func() {
				fmt.Println("freespin-->t1")
				bt.Step()
			}),
			Call("t2", func() {
				fmt.Println("freespin-->t2")
				bt.Step()
			}),
		),
	)

	fmt.Println("=== Reset main -> t1 ===")
	bt.ResetBoardRunningStack("main", "t1")

	time.Sleep(time.Second * 10000)
}
