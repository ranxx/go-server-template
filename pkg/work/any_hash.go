package work

import (
	"fmt"
	"hash/fnv"
	"sync"
	"time"

	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

// AnyHashWorker 支持任意类型 id 的一致性 hash worker，保证同一个 id 在同一个 worker
type AnyHashWorker interface {
	Start()

	Go(id any, fc func())

	// 无序
	GoUnOrder(id any, fc func())

	Call(id any, fc func())

	Close()

	Wait()
}

type anyHashWork struct {
	total    int64
	gChan    []chan func()
	gCall    []chan func()
	gCallRet []chan struct{}
	close    chan struct{}
	wait     sync.WaitGroup
}

// NewAnyHashWork 创建支持任意类型 id 的 hash worker
func NewAnyHashWork(gTotal, gSize int, close chan struct{}) AnyHashWorker {
	work := &anyHashWork{
		total:    int64(gTotal),
		gChan:    make([]chan func(), gTotal),
		gCall:    make([]chan func(), gTotal),
		gCallRet: make([]chan struct{}, gTotal),
		close:    close,
		wait:     sync.WaitGroup{},
	}
	if work.close == nil {
		work.close = make(chan struct{})
	}
	for i := range work.gChan {
		work.gChan[i] = make(chan func(), gSize)
		work.gCall[i] = make(chan func())
		work.gCallRet[i] = make(chan struct{})
	}
	return work
}

// hashAny 将任意类型的 id 转换为 hash 值
func (a *anyHashWork) hashAny(id any) int64 {
	if id == nil {
		return 0
	}

	// 使用 FNV-1a 哈希算法
	h := fnv.New64a()

	// 根据不同类型处理
	switch v := id.(type) {
	case string:
		h.Write([]byte(v))
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		h.Write(fmt.Appendf(nil, "%d", v))
	case float32, float64:
		h.Write(fmt.Appendf(nil, "%f", v))
	case bool:
		if v {
			h.Write([]byte("true"))
		} else {
			h.Write([]byte("false"))
		}
	default:
		h.Write(fmt.Appendf(nil, "%v", v))
	}

	return int64(h.Sum64())
}

// getWorkerIndex 根据 id 获取对应的 worker 索引
func (a *anyHashWork) getWorkerIndex(id any) int64 {
	hash := a.hashAny(id)
	if hash < 0 {
		hash = -hash // 确保为正数
	}
	return hash % a.total
}

// Start 启动所有 worker
func (a *anyHashWork) Start() {
	for i := range a.gChan {
		go func(tmp int) {
			for {
				if a.gooDefer(tmp, a.gChan[tmp], a.gCall[tmp], a.gCallRet[tmp]) == exit {
					// log.Logrus().Errorf("AnyHash exit worker %d remain:%d", tmp, len(a.gChan[tmp]))
					return
				}
			}
		}(i)
	}
}

func (a *anyHashWork) gooDefer(index int, consume, call chan func(), callRet chan struct{}) int {
	defer func() {
		if err := recover(); err != nil {
			log.Logrus().Errorf("AnyHash worker %d remain:%d panic err:%s stack:%s", index, len(consume), err, utils.CurrentGStack())
		}
	}()
	return a.goo(index, consume, call, callRet)
}

func (a *anyHashWork) caller(index int, consume chan func(), callRet chan struct{}, fc func()) {
	defer func() {
		if err := recover(); err != nil {
			log.Logrus().Errorf("AnyHash caller worker %d remain:%d panic err:%s stack:%s", index, len(consume), err, utils.CurrentGStack())
		}
		callRet <- struct{}{}
	}()
	fc()
}

func (a *anyHashWork) goo(index int, consume, call chan func(), callRet chan struct{}) int {
	a.wait.Add(1)
	defer func() {
		a.wait.Done()
	}()
	for {
		select {
		case fc := <-consume:
			if fc == nil {
				return 0
			}
			fc()
		case fc := <-call:
			a.caller(index, consume, callRet, fc)
		case <-a.close:
			select {
			case fc := <-consume:
				if fc == nil {
					return 0
				}
				fc()
			case fc := <-call:
				a.caller(index, consume, callRet, fc)
			default:
				return exit
			}
		}
	}
}

// Go 异步执行任务，保证相同 id 的任务在同一个 worker 中执行
func (a *anyHashWork) Go(id any, fc func()) {
	if id == nil {
		return
	}
	index := a.getWorkerIndex(id)
	a.gChan[index] <- fc
}

// GoUnOrder 无序异步执行任务
func (a *anyHashWork) GoUnOrder(id any, fc func()) {
	if id == nil {
		return
	}
	index := a.getWorkerIndex(id)
	go func() {
		a.gChan[index] <- fc
	}()
	time.Sleep(time.Millisecond * 10)
}

// Call 同步执行任务，等待任务完成
func (a *anyHashWork) Call(id any, fc func()) {
	if id == nil {
		return
	}
	index := a.getWorkerIndex(id)
	a.gCall[index] <- fc
	<-a.gCallRet[index]
}

// Close 关闭 worker 池
func (a *anyHashWork) Close() {
	close(a.close)
}

// Wait 等待所有 worker 完成
func (a *anyHashWork) Wait() {
	a.wait.Wait()
}
