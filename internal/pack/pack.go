package pack

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// Packer 打包
type Packer interface {
	GetHeadLength() uint32

	UnpackHead([]byte) (uint32, error)

	Pack([]byte) ([]byte, error)
}

type packer struct {
	littleEndian bool
}

func Default() Packer {
	return &packer{}
}

func NewPacker(littleEndian bool) Packer {
	return &packer{
		littleEndian: littleEndian,
	}
}

func (p *packer) GetHeadLength() uint32 {
	return 4
}

func (p *packer) UnpackHead(body []byte) (uint32, error) {
	if uint32(len(body)) < p.GetHeadLength() {
		return 0, fmt.Errorf("head length err")
	}

	length := (uint32)(0)
	if p.littleEndian {
		length = binary.LittleEndian.Uint32(body)
	} else {
		length = binary.BigEndian.Uint32(body)
	}
	return length, nil
}

func (p *packer) Pack(data []byte) ([]byte, error) {
	l := uint32(len(data))

	writer := bytes.NewBuffer(make([]byte, 0, p.GetHeadLength()+uint32(len(data))))
	if p.littleEndian {
		binary.Write(writer, binary.LittleEndian, &l)
	} else {
		binary.Write(writer, binary.BigEndian, &l)
	}
	writer.Write(data)
	return writer.Bytes(), nil
}
