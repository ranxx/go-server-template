package work

import (
	"sync"

	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

var __anySystemWork__ *anySystemWork = nil

type AnySystemWorker interface {
	Go(id any, fc SystemFc)

	Go2(id any, self chan struct{}, fc SystemFc)

	Close()

	Wait()
}

type anySystemWork struct {
	close chan struct{}
	wait  sync.WaitGroup
}

// InitAnySystemWorker init
func InitAnySystemWorker(close chan struct{}) AnySystemWorker {
	if __anySystemWork__ != nil {
		return __anySystemWork__
	}
	__anySystemWork__ = &anySystemWork{
		close: close,
		wait:  sync.WaitGroup{},
	}
	if __anySystemWork__.close == nil {
		__anySystemWork__.close = make(chan struct{})
	}
	return __anySystemWork__
}

// GetAnySystemWorker get any system worker
func GetAnySystemWorker() AnySystemWorker {
	return __anySystemWork__
}

// NewAnySystemWorker new any system worker
func NewAnySystemWorker(close chan struct{}) AnySystemWorker {
	work := &anySystemWork{
		close: close,
		wait:  sync.WaitGroup{},
	}
	if work.close == nil {
		work.close = make(chan struct{})
	}
	return work
}

func (s *anySystemWork) gooDefer(index any, fc SystemFc, self chan struct{}) int {
	defer func() {
		if err := recover(); err != nil {
			log.Logrus().Errorf("System worker %d panic err:%s stack:%s", index, err, utils.CurrentGStack())
		}
	}()
	return s.goo(index, fc, self)
}

func (s *anySystemWork) goo(index any, fc SystemFc, self chan struct{}) int {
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

func (s *anySystemWork) Go(id any, fc SystemFc) {
	go func(index any) {
		defer func() {
			s.wait.Done()
		}()
		for {
			closed := make(chan struct{})
			if s.gooDefer(index, fc, closed) == exit {
				return
			}
		}
	}(id)
	s.wait.Add(1)
}

func (s *anySystemWork) Go2(id any, self chan struct{}, fc SystemFc) {
	go func(index any) {
		defer func() {
			s.wait.Done()
		}()
		for {
			if s.gooDefer(index, fc, self) == exit {
				return
			}
		}
	}(id)
	s.wait.Add(1)
}

func (s *anySystemWork) Close() {
	close(s.close)
}

func (s *anySystemWork) Wait() {
	s.wait.Wait()
}
