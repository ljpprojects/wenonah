package pktline

type PktLineMessage struct {
	pkts []PktLine
}

func NewMessage() PktLineMessage {
	return PktLineMessage{
		pkts: make([]PktLine, 0),
	}
}

func (m *PktLineMessage) ToBytes() []byte {
	bytes := make([]byte, 0)

	for _, pkt := range m.pkts {
		bytes = append(bytes, pkt.ToBytes()...)
	}

	return bytes
}

func (m *PktLineMessage) AddPkt(pkt PktLine) {
	m.pkts = append(m.pkts, pkt)
}

func (m *PktLineMessage) AddDataPkt(data []byte) {
	m.AddPkt(DataPkt{data})
}

func (m *PktLineMessage) AddErrPkt(message string) {
	m.AddPkt(ErrPkt{message})
}

func (m *PktLineMessage) AddFlushPkt() {
	m.AddPkt(FlushPkt{})
}

func (m *PktLineMessage) AddBytes(bytes []byte) {
	m.AddPkt(rawPkt{
		bytes: bytes,
	})
}
