package task

import (
	"fmt"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

// Int int
type Int interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// IntIncr int incr
type IntIncr[I Int] struct {
	i I
}

func NewIntIncr[I Int](i I) *IntIncr[I] {
	return &IntIncr[I]{i: i}
}

// Incr incr
func (i *IntIncr[E]) Next() E {
	i.i++
	return i.i
}

// IntDecr int decr
type IntDecr[I Int] struct {
	i I
}

func NewIntDecr[I Int](i I) *IntDecr[I] {
	return &IntDecr[I]{i: i}
}

// Incr incr
func (i *IntDecr[E]) Next() E {
	i.i--
	return i.i
}

// Job job
type Job interface {
	Run()
}

// JobWrap job wrap
type JobWrap func()

// Run run
func (f JobWrap) Run() { f() }

// ID task id
type ID[E comparable] interface {
	Next() E
}

// Schedule  schedule
type Schedule interface {
	// Next returns the next activation time, later than the given time.
	// Next is invoked initially, and then each time the job is run.
	Next(time.Time) time.Time
}

// DurationSchedule duration schedule
type DurationSchedule struct {
	Interval time.Duration // 执行间隔，例如 200ms、500ms
}

// Next 实现 Schedule 接口的 Next 方法
func (ds DurationSchedule) Next(t time.Time) time.Time {
	return t.Add(ds.Interval)
}

// Every 一个便捷的构造函数，可设置最小间隔限制
func Every(duration time.Duration) DurationSchedule {
	return DurationSchedule{Interval: duration}
}

// Tasker task
type Tasker[E comparable, T ID[E]] struct {
	cron      *cron.Cron
	id        T
	tasks     map[E]cron.EntryID
	tasksRW   sync.RWMutex
	running   sync.Map
	runningRW sync.Mutex
}

// Init init
func Init[E comparable, T ID[E]](id T) *Tasker[E, T] {
	return &Tasker[E, T]{
		id:      id,
		cron:    cron.New(cron.WithSeconds()),
		tasks:   make(map[E]cron.EntryID),
		running: sync.Map{},
	}
}

// Get get
func Get[E comparable, T ID[E]](id T) func() *Tasker[E, T] {
	t := &Tasker[E, T]{
		id:      id,
		cron:    cron.New(cron.WithSeconds()),
		tasks:   make(map[E]cron.EntryID),
		running: sync.Map{},
	}
	return func() *Tasker[E, T] {
		return t
	}
}

func (t *Tasker[E, T]) checkID(id E) error {
	_, ok := t.tasks[id]
	if ok {
		return fmt.Errorf("the task %v has been registered", id)
	}
	return nil
}

func (t *Tasker[E, T]) ScheduleFunc(schedule Schedule, handler func()) (E, error) {
	for {
		id := t.id.Next()
		if err := t.checkID(id); err != nil {
			continue
		}
		return t.ScheduleFunc3(id, schedule, handler)
	}
}

func (t *Tasker[E, T]) ScheduleFunc3(id E, schedule Schedule, handler func()) (E, error) {
	t.tasksRW.Lock()
	defer t.tasksRW.Unlock()

	if err := t.checkID(id); err != nil {
		return id, err
	}
	entryID := t.cron.Schedule(schedule, JobWrap(func() {
		// 上一个在执行，本次就不能被执行
		if t.IsRunning(id) {
			return
		}
		t.running.Store(id, true)
		defer func() {
			t.running.Delete(id)
		}()
		handler()
	}))
	t.tasks[id] = entryID
	return id, nil
}

func (t *Tasker[E, T]) ScheduleJob(schedule Schedule, job Job) (E, error) {
	for {
		id := t.id.Next()
		if err := t.checkID(id); err != nil {
			continue
		}
		return t.ScheduleJob3(id, schedule, job)
	}
}

func (t *Tasker[E, T]) ScheduleJob3(id E, schedule Schedule, job Job) (E, error) {
	t.tasksRW.Lock()
	defer t.tasksRW.Unlock()

	if err := t.checkID(id); err != nil {
		return id, err
	}

	entryID := t.cron.Schedule(schedule, JobWrap(func() {
		// 上一个在执行，本次就不能被执行
		if t.IsRunning(id) {
			return
		}
		t.running.Store(id, true)
		defer func() {
			t.running.Delete(id)
		}()
		job.Run()
	}))
	t.tasks[id] = entryID
	return id, nil
}

// AddJob add job
func (t *Tasker[E, T]) AddJob(spec string, job Job) (E, error) {
	for {
		id := t.id.Next()
		if err := t.checkID(id); err != nil {
			continue
		}
		return t.AddJob3(id, spec, job)
	}
}

// AddJob3 add id job
func (t *Tasker[E, T]) AddJob3(id E, spec string, job Job) (E, error) {
	t.tasksRW.Lock()
	defer t.tasksRW.Unlock()

	if err := t.checkID(id); err != nil {
		return id, err
	}
	entryID, err := t.cron.AddJob(spec, cron.FuncJob(func() {
		if t.IsRunning(id) {
			return
		}
		t.running.Store(id, true)
		defer func() {
			t.running.Delete(id)
		}()
		job.Run()
	}))
	if err != nil {
		return id, err
	}
	t.tasks[id] = entryID
	return id, nil
}

// RestartJob restart job
func (t *Tasker[E, T]) RestartJob(id E, spec string, job Job) (err error) {
	t.Remove(id)
	_, err = t.AddJob3(id, spec, job)
	return
}

// AddFunc add func
func (t *Tasker[E, T]) AddFunc(spec string, handler func()) (E, error) {
	for {
		id := t.id.Next()
		if err := t.checkID(id); err != nil {
			continue
		}
		return t.AddFunc3(id, spec, handler)
	}
}

// AddFunc3 add func
func (t *Tasker[E, T]) AddFunc3(id E, spec string, handler func()) (E, error) {
	t.tasksRW.Lock()
	defer t.tasksRW.Unlock()

	if err := t.checkID(id); err != nil {
		return id, err
	}
	entryID, err := t.cron.AddFunc(spec, func() {
		// 上一个在执行，本次就不能被执行
		if t.IsRunning(id) {
			return
		}
		t.running.Store(id, true)
		defer func() {
			t.running.Delete(id)
		}()
		handler()
	})
	if err != nil {
		return id, err
	}
	t.tasks[id] = entryID
	return id, nil
}

// RestartFunc restart func
func (t *Tasker[E, T]) RestartFunc(id E, spec string, handler func()) (err error) {
	t.Remove(id)
	_, err = t.AddFunc3(id, spec, handler)
	return
}

func (t *Tasker[E, T]) IsExists(id E) (ok bool) {
	t.tasksRW.RLock()
	defer t.tasksRW.RUnlock()

	_, ok = t.tasks[id]
	return
}

// IsRunning is running
func (t *Tasker[E, T]) IsRunning(id E) bool {
	_, ok := t.running.Load(id)
	return ok
}

// Remove remove
func (t *Tasker[E, T]) Remove(id E) {
	t.tasksRW.Lock()
	defer t.tasksRW.Unlock()

	if entryID, ok := t.tasks[id]; ok {
		t.cron.Remove(entryID)
		t.running.Delete(id)
		delete(t.tasks, id)
	}
}

// Start start
func (t *Tasker[E, T]) Start() {
	t.cron.Start()
}

// Stop stop
func (t *Tasker[E, T]) Stop() {
	t.cron.Stop()
}
