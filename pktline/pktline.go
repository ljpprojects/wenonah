package pktline

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"slices"
)

// Module for creating git packets

type PktLine interface {
	pktMarker()
	ToBytes() []byte
}

type FlushPkt struct{}

func (FlushPkt) pktMarker() {}
func (FlushPkt) ToBytes() []byte {
	return []byte("0000")
}

func IsFlushPkt(data []byte) bool {
	lengthHex := make([]byte, 2)
	if _, err := hex.Decode(lengthHex, data[0:4]); err != nil {
		return false
	}

	discriminant := int(binary.BigEndian.Uint16(lengthHex))

	return discriminant == 0
}

type DataPkt struct {
	Data []byte
}

func (DataPkt) pktMarker() {}
func (d DataPkt) ToBytes() []byte {
	lengthBytes := []byte(fmt.Sprintf("%04x", len(d.Data)+4))

	return slices.Concat(lengthBytes, d.Data)
}

func DataPktFromBytes(data []byte) (DataPkt, error) {
	if len(data) < 4 {
		return DataPkt{}, fmt.Errorf("data is too short")
	}

	lengthHex := make([]byte, 2)
	if _, err := hex.Decode(lengthHex, data[0:4]); err != nil {
		return DataPkt{}, err
	}

	dataLength := int(binary.BigEndian.Uint16(lengthHex))
	if dataLength == 0 {
		return DataPkt{}, fmt.Errorf("this is a flush packet")
	}

	// dataLength includes the 4 bytes used to transmit it in the message
	if len(data) < dataLength {
		return DataPkt{}, fmt.Errorf("this packet is not of the correct length")
	}

	return DataPkt{data[4:dataLength]}, nil
}

type ErrPkt struct {
	Message string
}

func (ErrPkt) pktMarker() {}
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

func (rawPkt) pktMarker()        {}
func (r rawPkt) ToBytes() []byte { return r.bytes }
