package work

import (
	"sync"

	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

var __systemWork__ *systemWork = nil

type SystemFc func(closeSelf chan struct{}, closeAll <-chan struct{})

type SystemWorker interface {
	Go(id int64, fc SystemFc)

	Go2(id int64, self chan struct{}, fc SystemFc)

	Close()

	Wait()
}

type systemWork struct {
	close chan struct{}
	wait  sync.WaitGroup
}

// InitSystemWorker init
func InitSystemWorker(close chan struct{}) SystemWorker {
	if __systemWork__ != nil {
		return __systemWork__
	}
	__systemWork__ = &systemWork{
		close: close,
		wait:  sync.WaitGroup{},
	}
	if __systemWork__.close == nil {
		__systemWork__.close = make(chan struct{})
	}
	return __systemWork__
}

// GetSystemWorker get system worker
func GetSystemWorker() SystemWorker {
	return __systemWork__
}

// NewSystemWorker new system worker
func NewSystemWorker(close chan struct{}) SystemWorker {
	work := &systemWork{
		close: close,
		wait:  sync.WaitGroup{},
	}
	if work.close == nil {
		work.close = make(chan struct{})
	}
	return work
}

func (s *systemWork) gooDefer(index int, fc SystemFc, self chan struct{}) int {
	defer func() {
		if err := recover(); err != nil {
			log.Logrus().Errorf("System worker %d panic err:%s stack:%s", index, err, utils.CurrentGStack())
		}
	}()
	return s.goo(index, fc, self)
}

func (s *systemWork) goo(index int, fc SystemFc, self chan struct{}) int {
	for {
		select {
		case <-s.close:
			return exit
		case <-self:
			return exit
		default:
			fc(self, s.close)
		}
	}
}

func (s *systemWork) Go(id int64, fc SystemFc) {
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

func (s *systemWork) Go2(id int64, self chan struct{}, fc SystemFc) {
	go func(index int) {
		defer func() {
			s.wait.Done()
		}()
		for {
			if s.gooDefer(index, fc, self) == exit {
				return
			}
		}
	}(int(id))
	s.wait.Add(1)
}

func (s *systemWork) Close() {
	close(s.close)
}

func (s *systemWork) Wait() {
	s.wait.Wait()
}
