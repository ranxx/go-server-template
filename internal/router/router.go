package router

import (
	"fmt"
	"reflect"
)

// TODO: 支持中间件

// Register 注册
type Register interface {
	// Register
	//
	// 支持两种 func
	//
	// Register(*pb.XxxxRequest, func(*User, *pb.XxxxRequest))
	//
	// Register(*pb.XxxxRequest, func(*User, interface{}))
	Register(v interface{}, callBackFunc interface{})
}

/*
Router 路由
*/
type Router interface {
	// Register
	//
	// 支持两种 func
	//
	// Register(*pb.XxxxRequest, func(*User, *pb.XxxxRequest))
	//
	// Register(*pb.XxxxRequest, func(*User, interface{}))
	Register(v interface{}, callBackFunc interface{})

	// Router
	// 最后一个参数是 注册路由的 v
	Router(args ...interface{}) []interface{}
}

type callback struct {
	v reflect.Value
}

type router struct {
	inType []reflect.Type
	cb     map[reflect.Type]*callback
}

var _rotuer Router

func Init(callbackPreArgs ...interface{}) Router {
	if _rotuer != nil {
		return _rotuer
	}
	_rotuer = NewRouter(callbackPreArgs...)
	return _rotuer
}

// NewRouter router
func NewRouter(callbackPreArgs ...interface{}) *router {
	ins := make([]reflect.Type, 0, len(callbackPreArgs))
	for _, v := range callbackPreArgs {
		ins = append(ins, reflect.TypeOf(v))
	}
	return &router{
		inType: ins,
		cb:     make(map[reflect.Type]*callback),
	}
}

func (r *router) Register(v interface{}, callBackFunc interface{}) {
	t := reflect.TypeOf(v)

	if t.Kind() != reflect.Ptr {
		panic(fmt.Sprintf("Router %s must be pointer", t.String()))
	}

	cback, ok := r.cb[t]
	if ok {
		panic(fmt.Sprintf("Router %s registered %s", t.String(), cback.v.Type().String()))
	}

	val := reflect.ValueOf(callBackFunc)

	if val.Type().Kind() != reflect.Func {
		panic(fmt.Sprintf("Router %s must be func", t.String()))
	}

	r.cb[t] = &callback{v: val}

	// 检查参数
	for i := 0; i < val.Type().NumIn(); i++ {
		if i != val.Type().NumIn()-1 {
			continue
		}
		// 最后一个参数 是 v就行
		if t != val.Type().In(i) && val.Type().In(i).Kind() != reflect.Interface {
			fmt.Println(val.Type().In(i).Kind().String())
			panic(fmt.Sprintf("Router %s the %d parameter should be %s", t.String(), i+1, t.String()))
		}
	}
}

// 会根据最后一个参数进行路由
func (r *router) Router(args ...interface{}) (rets []interface{}) {
	if len(args) < 1 {
		return nil
	}
	v := args[len(args)-1]
	cb, ok := r.cb[reflect.TypeOf(v)]
	if !ok {
		return nil
	}
	ins := make([]reflect.Value, 0, cb.v.Type().NumIn())
	for _, v := range args {
		ins = append(ins, reflect.ValueOf(v))
	}
	callRets := cb.v.Call(ins)
	if len(callRets) <= 0 {
		return nil
	}
	rets = make([]interface{}, len(callRets))
	for i, v := range callRets {
		rets[i] = v.Interface()
	}
	return
}
