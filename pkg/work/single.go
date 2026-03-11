package work

import (
	"sync"

	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

type SingleTasker interface {
	Go(id int64, fc func(closeSelf chan struct{}, closeAll <-chan struct{}))

	Close()

	Wait()
}

type singlehWork struct {
	total int64
	close chan struct{}
	wait  sync.WaitGroup
}

// NewSingleWork new single worker
func NewSingleWork(close chan struct{}) SingleTasker {
	work := &singlehWork{
		close: close,
		wait:  sync.WaitGroup{},
	}
	if work.close == nil {
		work.close = make(chan struct{})
	}
	return work
}

func (s *singlehWork) gooDefer(index int, fc func(closeSelf chan struct{}, closeAll <-chan struct{}), closed chan struct{}) int {
	defer func() {
		if err := recover(); err != nil {
			log.Logrus().Errorf("Single worker %d panic err:%s stack:%s", index, err, utils.CurrentGStack())
		}
	}()
	return s.goo(index, fc, closed)
}

func (s *singlehWork) goo(index int, fc func(closeSelf chan struct{}, closeAll <-chan struct{}), closed chan struct{}) int {
	for {
		select {
		case <-s.close:
			close(closed)
			return exit
		case <-closed:
			return exit
		default:
			fc(closed, s.close)
		}
	}
}

func (s *singlehWork) Go(id int64, fc func(closeSelf chan struct{}, closeAll <-chan struct{})) {
	go func(index int) {
		defer func() {
			s.wait.Done()
		}()
		for {
			closed := make(chan struct{})
			if s.gooDefer(index, fc, closed) == exit {
				return
			}
		}
	}(int(id))
	s.wait.Add(1)
}

func (s *singlehWork) Close() {
	close(s.close)
}

func (s *singlehWork) Wait() {
	s.wait.Wait()
}
