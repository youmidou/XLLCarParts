package sys_bt

import (
	"sync"
	"time"
)

/**
  *--行为树
  *--author: yh @ 2023-02-14
说明:是一个 流程驱动 / 消息式 / 可跳转的行为编排器
   使用列子
   bt= BT.Root();
   bt.OpenBranch(
         //每个分支key不能重名
       BT.Board("main").OpenBranch(
           BT.Call("t1",MsgProcessor_t1),
           BT.Call("t2",MsgProcessor_t2),
           BT.Selector("selector_respin_or_freespin",this.MsgSelector_MapPickSelector,yes:"do_respin",no:"do_freespin"),
           BT.Call("do_respin",MsgProcessor_do_respin),
           BT.Waitforframes("dengdai1",1),
           BT.Call("t3",MsgProcessor_t3),
           BT.Call("do_freespin",MsgProcessor_do_freespin),
           BT.Call("t4",MsgProcessor_t4)
       ),
       BT.Board("freespin").OpenBranch(
           BT.Call("t1",Msg_t1),
           BT.Call("t2",Msg_t2),
           BT.Call("t3",Msg_t3),
           BT.Call("t4",Msg_t4)
       ),
       BT.Board("respin").OpenBranch(
           BT.Call("t1",Msg_t1),
           BT.Call("t2",Msg_t2),
           BT.Call("t3",Msg_t3),
           BT.Call("t4",Msg_t4)
       )
   );
   bt.ResetBoardRunningStack("main","t1");
*/
////////////////////////////////////////////////
// BTNode
////////////////////////////////////////////////

type BTNode interface {
	SetRoot(root *Root)
	Step()
	GetName() string
}

type BaseNode struct {
	nodeName string
	root     *Root
}

func (n *BaseNode) SetRoot(root *Root) {
	n.root = root
}

func (n *BaseNode) GetName() string {
	return n.nodeName
}

////////////////////////////////////////////////
// BranchNode（关键接口）
////////////////////////////////////////////////

type BranchNode interface {
	ResetChildren()
}

////////////////////////////////////////////////
// Branch
////////////////////////////////////////////////

type Branch struct {
	BaseNode
	activeChild int
	children    []BTNode
}

func (b *Branch) OpenBranch(nodes ...BTNode) *Branch {
	b.children = append(b.children, nodes...)
	return b
}

func (b *Branch) SetRoot(root *Root) {
	b.BaseNode.SetRoot(root)
	for _, c := range b.children {
		c.SetRoot(root)
	}
}

func (b *Branch) ResetChildren() {
	b.activeChild = 0
	for _, c := range b.children {
		if bn, ok := c.(BranchNode); ok {
			bn.ResetChildren()
		}
	}
}

func (b *Branch) SwitchProcessTo(name string) {
	for i, c := range b.children {
		if c.GetName() == name {
			b.activeChild = i
			return
		}
	}
}

////////////////////////////////////////////////
// Board
////////////////////////////////////////////////

type Board struct {
	Branch
}

func NewBoard(name string) *Board {
	return &Board{
		Branch: Branch{
			BaseNode: BaseNode{nodeName: name},
		},
	}
}
func (b *Board) OpenBranch(nodes ...BTNode) *Board {
	b.Branch.OpenBranch(nodes...)
	return b
}
func (b *Board) Step() {
	if b.activeChild >= len(b.children) {
		return
	}
	node := b.children[b.activeChild]
	b.activeChild++
	node.Step()
}

////////////////////////////////////////////////
// Root
////////////////////////////////////////////////

type Root struct {
	activeChild int
	boards      []*Board
	lock        sync.Mutex
}

func NewRoot() *Root {
	return &Root{}
}

func (r *Root) OpenBranch(boards ...*Board) *Root {
	for _, b := range boards {
		b.SetRoot(r)
		r.boards = append(r.boards, b)
	}
	return r
}

func (r *Root) Step() {
	//r.lock.Lock()
	//defer r.lock.Unlock()
	r.boards[r.activeChild].Step()
}

func (r *Root) SwitchBoard(name string) {
	for i, b := range r.boards {
		if b.GetName() == name {
			r.activeChild = i
			return
		}
	}
	r.boards[r.activeChild].ResetChildren()
}

func (r *Root) SwitchProcessTo(name string) {
	r.boards[r.activeChild].SwitchProcessTo(name)
	r.Step()
}

func (r *Root) ResetBoardRunningStack(board, node string) {
	r.SwitchBoard(board)
	r.boards[r.activeChild].SwitchProcessTo(node)
	r.Step()
}

////////////////////////////////////////////////
// MsgAction
////////////////////////////////////////////////

type MsgAction struct {
	BaseNode
	handler func()
}

func Call(name string, handler func()) *MsgAction {
	return &MsgAction{
		BaseNode: BaseNode{nodeName: name},
		handler:  handler,
	}
}

func (a *MsgAction) Step() {
	if a.handler != nil {
		a.handler()
	}
}

////////////////////////////////////////////////
// Selector
////////////////////////////////////////////////

type Selector struct {
	BaseNode
	selector func() bool
	yes      string
	no       string
}

func NewSelector(name string, selector func() bool, yes, no string) *Selector {
	return &Selector{
		BaseNode: BaseNode{nodeName: name},
		selector: selector,
		yes:      yes,
		no:       no,
	}
}

func (s *Selector) Step() {
	if s.selector() {
		s.root.SwitchProcessTo(s.yes)
	} else {
		s.root.SwitchProcessTo(s.no)
	}
}

////////////////////////////////////////////////
// WaitForFrames（服务器版）
////////////////////////////////////////////////

type WaitForFrames struct {
	BaseNode
	ms int
}

func NewWaitForFrames(name string, ms int) *WaitForFrames {
	return &WaitForFrames{
		BaseNode: BaseNode{nodeName: name},
		ms:       ms,
	}
}

func (w *WaitForFrames) Step() {
	go func() {
		time.Sleep(time.Duration(w.ms) * time.Millisecond)
		w.root.Step()
	}()
}

////////////////////////////////////////////////
// WaitForFrames（服务器版）
////////////////////////////////////////////////

type WaitForSeconds struct {
	BaseNode
	ms int
}

func NewWaitForSeconds(name string, ms int) *WaitForSeconds {
	return &WaitForSeconds{
		BaseNode: BaseNode{nodeName: name},
		ms:       ms,
	}
}

func (w *WaitForSeconds) Step() {
	go func() {
		time.Sleep(time.Duration(w.ms) * time.Second)
		w.root.Step()
	}()
}
