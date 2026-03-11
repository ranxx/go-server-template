package work

import (
	"sync"
	"time"

	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

const Exit = -1

var exit = -1

// ConsistentHashWorker 一致性 hash worker，保证 同一个 id在同一个 worker
type ConsistentHashWorker interface {
	Start()

	Go(id int64, fc func())

	// 无序
	GoUnOrder(id int64, fc func())

	Call(id int64, fc func())

	Close()

	Wait()
}

type consistentHashWork struct {
	total    int64
	gChan    []chan func()
	gCall    []chan func()
	gCallRet []chan struct{}
	close    chan struct{}
	wait     sync.WaitGroup
}

// NewConsistentHashWork new hash worker
func NewConsistentHashWork(gTotal, gSize int, close chan struct{}) ConsistentHashWorker {
	work := &consistentHashWork{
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

// Start 启动
func (c *consistentHashWork) Start() {
	for i := range c.gChan {
		go func(tmp int) {
			for {
				if c.gooDefer(tmp, c.gChan[tmp], c.gCall[tmp], c.gCallRet[tmp]) == exit {
					// log.Logrus().Errorf("Consistent exit worker %d remain:%d", tmp, len(c.gChan[tmp]))
					return
				}
			}
		}(i)
	}
}

func (c *consistentHashWork) gooDefer(index int, consume, call chan func(), callRet chan struct{}) int {
	defer func() {
		if err := recover(); err != nil {
			log.Logrus().Errorf("Consistent worker %d remain:%d panic err:%s stack:%s", index, len(consume), err, utils.CurrentGStack())
		}
	}()
	return c.goo(index, consume, call, callRet)
}

func (c *consistentHashWork) caller(index int, consume chan func(), callRet chan struct{}, fc func()) {
	defer func() {
		if err := recover(); err != nil {
			log.Logrus().Errorf("Consistent caller worker %d remain:%d panic err:%s stack:%s", index, len(consume), err, utils.CurrentGStack())
		}
		callRet <- struct{}{}
	}()
	fc()
}

func (c *consistentHashWork) goo(index int, consume, call chan func(), callRet chan struct{}) int {
	c.wait.Add(1)
	defer func() {
		c.wait.Done()
	}()
	for {
		select {
		case fc := <-consume:
			if fc == nil {
				return 0
			}
			fc()
		case fc := <-call:
			c.caller(index, consume, callRet, fc)
		case <-c.close:
			select {
			case fc := <-consume:
				if fc == nil {
					return 0
				}
				fc()
			case fc := <-call:
				c.caller(index, consume, callRet, fc)
			default:
				return exit
			}
		}
	}
}

func (c *consistentHashWork) Go(id int64, fc func()) {
	if id < 0 {
		return
	}
	index := id % c.total
	c.gChan[index] <- fc
}

func (c *consistentHashWork) GoUnOrder(id int64, fc func()) {
	if id < 0 {
		return
	}
	index := id % c.total
	go func() {
		c.gChan[index] <- fc
	}()
	time.Sleep(time.Millisecond * 10)
}

func (c *consistentHashWork) Call(id int64, fc func()) {
	if id < 0 {
		return
	}
	index := id % c.total
	c.gCall[index] <- fc
	<-c.gCallRet[index]
}

func (c *consistentHashWork) Close() {
	close(c.close)
}

func (c *consistentHashWork) Wait() {
	c.wait.Wait()
}
