package message

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"
)

// V v
type V interface {
	GetV() interface{}

	GetT() reflect.Type

	GetName() string
}

// Msger 消息
type Msger interface {
	// 注册消息
	Register(msg interface{}) uint16

	// 通过分组注册消息
	NewGroup(name string, begin uint16) Msger

	// 注册消息
	RegisterByGroup(group string, msg interface{}) uint16

	// 解码消息
	Unmarshal(data []byte) (interface{}, error)

	// 编码消息
	Marshal(msg interface{}) ([]byte, error)

	// 遍历
	Range(f func(id uint16, v V))

	// 通过协议号 获取 msg
	GetMessageByID(id uint16) interface{}

	// 通过msg 获取 协议号
	GetIDByMessage(v interface{}) int
}

type msgInfo struct {
	t reflect.Type
	v interface{}
	n string
}

func (m *msgInfo) GetV() interface{} {
	return m.v
}

func (m *msgInfo) GetT() reflect.Type {
	return m.t
}

func (m *msgInfo) GetName() string {
	return m.n
}

type protobuf struct {
	littleEndian bool
	msgInfo      map[uint16]*msgInfo // 改为 map
	msgIds       map[reflect.Type]uint16
	groups       map[string]*groupInfo // 分组信息
}

type groupInfo struct {
	name    string
	begin   uint16
	current uint16 // 当前分组内的下一个可用ID
}

// DefaultGroupName 默认分组名称
const DefaultGroupName = "default"

var _default = NewProtobuf(false)
var _defaultJSON = NewJSON(false)

// Default ...
func Default() Msger {
	return _default
}

// DefaultJSON returns default JSON message handler
func DefaultJSON() Msger {
	return _defaultJSON
}

// NewProtobuf ...
func NewProtobuf(littleEndian bool) Msger {
	p := &protobuf{
		littleEndian: littleEndian,
		msgInfo:      make(map[uint16]*msgInfo),
		msgIds:       map[reflect.Type]uint16{},
		groups:       make(map[string]*groupInfo),
	}

	// 创建默认分组
	p.groups[DefaultGroupName] = &groupInfo{
		name:    DefaultGroupName,
		begin:   0,
		current: 0,
	}

	return p
}

func (p *protobuf) SetLittleEndian(ok bool) {
	p.littleEndian = ok
}

// Register 注册消息（使用默认分组）
func (p *protobuf) Register(msg interface{}) uint16 {
	return p.RegisterByGroup(DefaultGroupName, msg)
}

// 解码消息
func (p *protobuf) Unmarshal(data []byte) (interface{}, error) {
	if len(data) < 2 {
		return nil, errors.New("protobuf data too short")
	}

	// id
	var id uint16
	if p.littleEndian {
		id = binary.LittleEndian.Uint16(data)
	} else {
		id = binary.BigEndian.Uint16(data)
	}

	info, exists := p.msgInfo[id]
	if !exists {
		return nil, fmt.Errorf("message id %v not registered", id)
	}

	// msg
	msg := reflect.New(info.t.Elem()).Interface()
	return msg, proto.Unmarshal(data[2:], msg.(proto.Message))
}

// 编码消息
func (p *protobuf) Marshal(msg interface{}) ([]byte, error) {
	t := reflect.TypeOf(msg)

	// id
	_id, ok := p.msgIds[t]
	if !ok {
		return nil, fmt.Errorf("message %s not registered", t)
	}

	// data
	data, err := proto.Marshal(msg.(proto.Message))

	id := make([]byte, 2, 2+len(data))
	if p.littleEndian {
		binary.LittleEndian.PutUint16(id, _id)
	} else {
		binary.BigEndian.PutUint16(id, _id)

	}
	id = append(id, data...)
	return id, err
}

// 遍历
func (p *protobuf) Range(f func(id uint16, v V)) {
	// 收集所有ID并排序
	var ids []uint16
	for id := range p.msgInfo {
		ids = append(ids, id)
	}

	// 使用标准库排序（性能更好）
	sort.Slice(ids, func(i, j int) bool {
		return ids[i] < ids[j]
	})

	// 按顺序调用回调函数
	for _, id := range ids {
		if info, exists := p.msgInfo[id]; exists {
			f(id, info)
		}
	}
}

func (p *protobuf) GetMessageByID(id uint16) interface{} {
	info, exists := p.msgInfo[id]
	if !exists {
		return nil
	}
	return info.v
}

func (p *protobuf) GetMessageV(id uint16) interface{} {
	info, exists := p.msgInfo[id]
	if !exists {
		return nil
	}
	return info.v
}

func (p *protobuf) GetIDByMessage(v interface{}) int {
	t := reflect.TypeOf(v)
	_id, ok := p.msgIds[t]
	if !ok {
		return -1
	}

	return int(_id)
}

// NewGroup 创建新的消息分组
func (p *protobuf) NewGroup(name string, begin uint16) Msger {
	if _, exists := p.groups[name]; exists {
		panic(fmt.Sprintf("group %s already exists", name))
	}

	p.groups[name] = &groupInfo{
		name:    name,
		begin:   begin,
		current: begin,
	}

	return p
}

// RegisterByGroup 在指定分组中注册消息
func (p *protobuf) RegisterByGroup(group string, msg interface{}) uint16 {
	groupInfo, exists := p.groups[group]
	if !exists {
		panic(fmt.Sprintf("group %s not found", group))
	}

	t := reflect.TypeOf(msg)
	if t == nil || t.Kind() != reflect.Ptr {
		panic("msg must be a pointer")
	}
	_, ok := msg.(proto.Message)
	if !ok {
		panic("msg must be protobuf")
	}

	if _, ok := p.msgIds[t]; ok {
		panic(fmt.Sprintf("msg %s is already registered", t))
	}

	if groupInfo.current == math.MaxUint16 {
		panic(fmt.Sprintf("group %s has too many messages (max = %v)", group, math.MaxUint16))
	}

	names := strings.Split(t.String(), ".")

	info := msgInfo{
		t: t,
		v: msg,
		n: names[len(names)-1],
	}

	// 在指定位置设置消息信息
	p.msgInfo[groupInfo.current] = &info
	p.msgIds[t] = groupInfo.current

	// 返回当前ID并递增
	id := groupInfo.current
	groupInfo.current++

	return id
}
