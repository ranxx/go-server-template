package functional

import "github.com/ranxx/go-server-template/internal/router"

// InitRouter init router
type InitRouter interface {
	InitRouter(router.Register)
}

// InitStart start
type InitStart interface {
	InitStart()
}

// Function func
type Function struct {
	router router.Router
	starts []InitStart
}

// NewFunction new function
func NewFunction(router router.Router) *Function {
	return &Function{
		router: router,
		starts: make([]InitStart, 0, 5),
	}
}

func (f *Function) provider() []func(interface{}) {
	return []func(interface{}){
		f.initRouter,
		f.initStart,
	}
}

// Init init
func (f *Function) Init(modules ...interface{}) {
	funcs := f.provider()

	// 先查看是否有 Router
	for _, module := range modules {
		for _, fc := range funcs {
			fc(module)
		}
	}
}

// Start start
func (f *Function) Start() {
	for _, fc := range f.starts {
		go fc.InitStart()
	}
}

func (f *Function) initRouter(module interface{}) {
	router, ok := module.(InitRouter)
	if !ok {
		return
	}
	router.InitRouter(f.router)
}

func (f *Function) initStart(module interface{}) {
	s, ok := module.(InitStart)
	if !ok {
		return
	}
	f.starts = append(f.starts, s)
}
