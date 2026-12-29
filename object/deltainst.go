package object

import "fmt"

type DeltaInstKind int

const (
	InsertDataInstKind  DeltaInstKind = 0
	BaseObJCopyInstKind DeltaInstKind = 1
)

type DeltaInst interface {
	instMarker()
	InstKind() DeltaInstKind
	ToBytes() []byte
}

func DeltaInstFromBytes(data []byte) (DeltaInst, uint, error) {
	opcode := data[0]
	if (opcode >> 7) == 1 {
		return BaseObjCopyInstFromBytes(data)
	} else if opcode != 0 {
		return InsertDataInstFromBytes(data)
	}

	return nil, 0, fmt.Errorf("this is an instruction reserved for future use")
}

func DeltaInstsFromBytes(data []byte) ([]DeltaInst, uint, error) {
	read := uint(0)

	insts := make([]DeltaInst, 0)
	for read < uint(len(data)) {
		inst, r, err := DeltaInstFromBytes(data[read:])
		read += r
		if err != nil {
			return nil, read, err
		}

		insts = append(insts, inst)
	}

	return insts, read, nil
}

type BaseObjCopyInst struct {
	Offset uint32
	Size   uint32
}

func (BaseObjCopyInst) instMarker()             {}
func (BaseObjCopyInst) InstKind() DeltaInstKind { return BaseObJCopyInstKind }
func (b BaseObjCopyInst) ToBytes() []byte {
	bytes := make([]byte, 1)
	presentFlags := byte(0)

	bytes[0] = byte(BaseObJCopyInstKind) << 7

	// Offset
	for i := 0; i < 4; i++ {
		b := byte(b.Offset & (0xFF << uint(i)) >> uint(i))
		if b == 0 {
			continue
		}

		presentFlags |= 1 << uint(i)
		bytes = append(bytes, b)
	}

	// Size
	for i := 0; i < 3; i++ {
		b := byte(b.Size & (0xFF << uint(i)) >> uint(i))
		if b == 0 {
			continue
		}

		presentFlags |= 1 << uint(i+4)
		bytes = append(bytes, b)
	}

	bytes[0] |= presentFlags

	return bytes
}

func BaseObjCopyInstFromBytes(data []byte) (BaseObjCopyInst, uint, error) {
	read := uint(1)
	opcode := data[0]
	if (opcode >> 7) != 1 {
		return BaseObjCopyInst{}, read, fmt.Errorf("this is an insert data instruction")
	}

	offset, size := uint32(0), uint32(0)

	// Offset
	for i, skipped := 0, 0; i < 4; i++ {
		isPresent := (opcode>>i)&1 != 0
		if !isPresent {
			skipped++
			continue
		}

		b := data[i-skipped]
		offset |= uint32(b) << (i * 8)
		read++
	}

	// Size
	for i, skipped := 0, 0; i < 4; i++ {
		isPresent := (opcode>>(i+4))&1 != 0
		if !isPresent {
			skipped++
			continue
		}

		b := data[i-skipped]
		size |= uint32(b) << (i * 8)
		read++
	}

	// Since MSB of opcode is 0, no masking is needed to get the data size
	return BaseObjCopyInst{
		Offset: offset,
		Size:   size,
	}, read, nil
}

type InsertDataInst struct {
	Size uint8
	Data []byte
}

func (InsertDataInst) instMarker()             {}
func (InsertDataInst) InstKind() DeltaInstKind { return InsertDataInstKind }
func (i InsertDataInst) ToBytes() []byte {
	bytes := make([]byte, i.Size+1)
	bytes[0] = (byte(InsertDataInstKind) << 7) | (i.Size & 0x7F)
	bytes = append(bytes, i.Data...)

	return bytes
}

func InsertDataInstFromBytes(data []byte) (InsertDataInst, uint, error) {
	opcode := data[0]
	if (opcode >> 7) != 0 {
		return InsertDataInst{}, 1, fmt.Errorf("this is a base object copy instruction")
	} else if opcode == 0 {
		return InsertDataInst{}, 1, fmt.Errorf("this is an instruction reserved for future use")
	}

	// Since MSB of opcode is 0, no masking is needed to get the data size
	return InsertDataInst{
		Size: opcode,
		Data: data[1:opcode],
	}, uint(1 + opcode), nil
}
