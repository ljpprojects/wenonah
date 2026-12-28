package pktline

import (
	"fmt"
	"slices"
)

// Module for creating git packets

type PktLine interface {
	marker()
	ToBytes() []byte
}

type FlushPkt struct{}

func (FlushPkt) marker() {}
func (FlushPkt) ToBytes() []byte {
	return []byte("0000")
}

type DataPkt struct {
	Data []byte
}

func (DataPkt) marker() {}
func (d DataPkt) ToBytes() []byte {
	lengthBytes := []byte(fmt.Sprintf("%04x", len(d.Data)+4))

	return slices.Concat(lengthBytes, d.Data)
}

type ErrPkt struct {
	Message string
}

func (ErrPkt) marker() {}
func (e ErrPkt) ToBytes() []byte {
	data := fmt.Sprintf("ERR %s", e.Message)
	dp := DataPkt{
		Data: []byte(data),
	}

	return dp.ToBytes()
}

type rawPkt struct {
	bytes []byte
}

func (rawPkt) marker()           {}
func (r rawPkt) ToBytes() []byte { return r.bytes }
