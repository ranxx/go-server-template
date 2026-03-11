package delay

import (
	"context"
	"fmt"
	"time"

	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/json"
	"github.com/ranxx/go-server-template/internal/key"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"

	"github.com/go-redis/redis/v8"
)

// var ...
var (
	ErrUnknownTask  error = fmt.Errorf("unknown task type") // 未知的任务类型
	ErrRepeat       error = fmt.Errorf("repeat task type")  // 重复的任务类型
	ErrEmptyHandler error = fmt.Errorf("empty handler")     // 空的handler
	exit                  = -1
)

// Options options
type Options struct {
	repo    Repoer
	rd      redis.Cmdable
	handler Handler
	tasks   []Task
	encode  func(interface{}) ([]byte, error)
	decode  func([]byte, interface{}) error
	close   chan struct{}
}

func defaultOptions() *Options {
	return &Options{
		rd:     db.Redis(),
		close:  make(chan struct{}),
		tasks:  make([]Task, 0, 10),
		encode: json.Marshal,
		decode: json.Unmarshal,
	}
}

// WithRepo with repo
func WithRepo(repo Repoer) Option {
	return func(o *Options) {
		o.repo = repo
	}
}

// WithRedis with redis
func WithRedis(rd redis.Cmdable) Option {
	return func(o *Options) {
		o.rd = rd
	}
}

// WithTasks with tasks
func WithTasks(tasks ...Task) Option {
	return func(o *Options) {
		o.tasks = append(o.tasks, tasks...)
	}
}

// WithEncode with encode
func WithEncode(encode func(interface{}) ([]byte, error)) Option {
	return func(o *Options) {
		o.encode = encode
	}
}

// WithDecode with decode
func WithDecode(decode func([]byte, interface{}) error) Option {
	return func(o *Options) {
		o.decode = decode
	}
}

// WithClose with close
func WithClose(close chan struct{}) Option {
	return func(o *Options) {
		o.close = close
	}
}

// WithHandler with handler
func WithHandler(h Handler) Option {
	return func(o *Options) {
		o.handler = h
	}
}

// Option option
type Option func(*Options)

// Handler handler
type Handler interface {
	DelayHandler(Type string, id int64, event string) error
}

// HandleWarp handler warp
type HandleWarp func(Type string, id int64, event string) error

// DelayHandler delay handler
func (h HandleWarp) DelayHandler(Type string, id int64, event string) error {
	return h(Type, id, event)
}

// event evnet
type event struct {
	ID    int64       `json:"id"`    // 用户 id
	Extra interface{} `json:"extra"` // 扩展字段
}

// Task task
type Task struct {
	Type    string
	Handler Handler // 如果为空，可以使用 opt.Handler 但如果都为空，则会报错
}

// NewTask new task
func NewTask(Type string, h Handler) Task {
	return Task{Type: Type, Handler: h}
}

type Register interface {
	Register(task Task)

	Registers(tasks ...Task)
}

// Delayer delayer
type Delayer interface {
	Register(task Task)

	Registers(tasks ...Task)

	Start()

	Add(ctx context.Context, Type string, id int64, score float64, event string) error

	Close()
}

type delay struct {
	key      key.Keyer
	handlers map[string]Handler
	opt      *Options
}

var _delay *delay = nil

func Init(key key.Keyer, opts ...Option) *delay {
	if _delay != nil {
		return _delay
	}
	opt := defaultOptions()
	for _, v := range opts {
		v(opt)
	}

	if opt.repo == nil {
		opt.repo = NewRepoer(opt.rd)
	}

	_delay = &delay{
		key:      key,
		handlers: make(map[string]Handler),
		opt:      opt,
	}
	return _delay
}

func Get() *delay {
	return _delay
}

// Register ...
func (d *delay) Register(t Task) {
	d.Registers(t)
}

// Registers 初始化 tasks
func (d *delay) Registers(tasks ...Task) {
	for _, v := range tasks {
		_, ok := d.handlers[v.Type]
		if ok {
			panic(fmt.Sprintf("Delay %s registered", v.Type))
		}
		if v.Handler == nil && d.opt.handler == nil {
			panic(fmt.Sprintf("Delay %s or opt.handler no handler", v.Type))
		}
		if v.Handler == nil {
			v.Handler = d.opt.handler
		}
		d.handlers[v.Type] = v.Handler
		go func(task Task) {
			for {
				if d.goExec(task.Type, task.Handler) == exit {
					return
				}
			}
		}(v)
	}
}

func (d *delay) goExec(Type string, handler Handler) (e int) {
	defer func() {
		if err := recover(); err != nil {
			log.Logrus().Errorf("delay type:%s panic err:%s stack:%s", Type, err, utils.CurrentGStack())
		}
	}()
	rk := d.key.Key(Type)
	ctx := context.Background()
	log.Logrus().Debugf("delay type:%s starting", Type)
	for {
		select {
		case <-d.opt.close:
			log.Logrus().Debugf("delay type:%s stop", Type)
			return exit
		default:
			time.Sleep(time.Millisecond * 100)
		}
		items, err := d.opt.repo.Pop(ctx, rk, 0, float64(time.Now().Unix()), 5)
		if err != nil {
			continue
		}
		for _, v := range items {
			ev := &event{}
			if err := d.opt.decode([]byte(v), ev); err != nil {
				log.Logrus().Errorf("delay type:%s decode:%s err:%s", Type, v, err)
				continue
			}
			d.handler(ctx, Type, handler, ev)
		}
	}
}

func (d *delay) handler(ctx context.Context, Type string, handler Handler, event *event) (e error) {
	defer d.deferHandler(ctx, Type, handler, event, &e)
	return handler.DelayHandler(Type, event.ID, event.Extra.(string))
}

func (d *delay) deferHandler(ctx context.Context, Type string, handler Handler, event *event, e *error) {
}

// Start ...
func (d *delay) Start() {
	d.Registers(d.opt.tasks...)
}

// Add ...
func (d *delay) Add(ctx context.Context, Type string, id int64, score float64, _event string) error {
	data, err := d.opt.encode(&event{ID: id, Extra: _event})
	if err != nil {
		return err
	}
	return d.opt.repo.Add(ctx, d.key.Key(Type), score, string(data))
}

// Close ...
func (d *delay) Close() {
	close(d.opt.close)
}
