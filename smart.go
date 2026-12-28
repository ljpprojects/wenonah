package main

// See https://git-scm.com/docs/http-protocol

import (
	"fmt"
	"strings"
	"wenonah/pktline"
)

const WenonahAgentString = "wenonah/0.0.0"
const Sha1ZeroId = "0000000000000000000000000000000000000000"
const Sha256ZeroId = "000000000000000000000000000000000000000000000000000000000000"

type Ref struct {
	ObjId string
	Name  string

	// Peeled.Name should be set to be Ref.Name + ^{} if it is not nil
	Peeled *Ref
}

func (r Ref) ToDataPkt() pktline.DataPkt {
	return pktline.DataPkt{
		Data: []byte(fmt.Sprintf("%s %s\n", r.ObjId, r.Name)),
	}
}

func (r Ref) ToStringPktWithCapabilities(cs string) string {
	return fmt.Sprintf("%s %s\000%s\n", r.ObjId, r.Name, cs)
}

type RefsInfoSmartReply struct {
	Service      string
	Refs         []Ref
	Capabilities []Capability
	IsSha1       bool
}

func (i RefsInfoSmartReply) capabilitiesString() string {
	builder := strings.Builder{}

	for _, capability := range i.Capabilities {
		s := CapabilityString(capability)
		builder.WriteString(s)
		builder.WriteRune(' ')
	}

	return builder.String()
}

func (i RefsInfoSmartReply) HeaderPkt() pktline.DataPkt {
	return pktline.DataPkt{
		Data: []byte(fmt.Sprintf("# service=%s\n", i.Service)),
	}
}

func (i RefsInfoSmartReply) BodyBytes() []byte {
	if len(i.Refs) == 0 && i.IsSha1 {
		rs := fmt.Sprintf("%s capabilties^{}\000%s\n", Sha1ZeroId, i.capabilitiesString())
		dp := pktline.DataPkt{
			Data: []byte(rs),
		}
		return dp.Data
	} else if len(i.Refs) == 0 {
		rs := fmt.Sprintf("%s capabilties^{}\000%s\n", Sha256ZeroId, i.capabilitiesString())
		dp := pktline.DataPkt{
			Data: []byte(rs),
		}
		return dp.Data
	}

	bytes := make([]byte, 0)
	for n, ref := range i.Refs {
		if n == 0 {
			// Include capabilities
			rs := ref.ToStringPktWithCapabilities(i.capabilitiesString())
			dp := pktline.DataPkt{
				Data: []byte(rs),
			}
			bytes = append(bytes, dp.ToBytes()...)
			continue
		}

		dp := ref.ToDataPkt()
		if ref.Peeled != nil {
			ref.Peeled.Name = fmt.Sprintf("%s^{}", ref.Name)
			pdp := ref.Peeled.ToDataPkt()

			bytes = append(bytes, dp.ToBytes()...)
			bytes = append(bytes, pdp.ToBytes()...)
			continue
		}

		bytes = append(bytes, dp.ToBytes()...)
	}

	return bytes
}

func (i RefsInfoSmartReply) ToMessage() pktline.PktLineMessage {
	m := pktline.NewMessage()
	hdp := i.HeaderPkt()
	body := i.BodyBytes()

	m.AddPkt(hdp)
	m.AddFlushPkt()
	m.AddBytes(body)
	m.AddFlushPkt()

	return m
}

/*
015994af0a4681b2fe71e333442d7446f98e906def02 HEADmulti_ack thin-pack side-band side-band-64k ofs-delta shallow deepen-since deepen-not deepen-relative no-progress include-tag multi_ack_detailed allow-tip-sha1-in-want allow-reachable-sha1-in-want no-done symref=HEAD:refs/heads/main filter object-format=sha1 agent=git/github-41e648c30e1d-Linux
003d94af0a4681b2fe71e333442d7446f98e906def02 refs/heads/main
0040d70272c01b61a3435b88c61807e54640307dce53 refs/heads/nightly
004a18d77fdf4d3a788867f25e5195626447255f6321 refs/heads/routing-worker-pr
003e82cf3c234b10d20b78b11b4ed8bf13e7916378a9 refs/pull/1/head
003e1ebe50cf5d2bbd606495c34dc75e76d2d91bee62 refs/pull/2/head
003e151162cf8e4de64b4c44e5b7931bfbce716d6b8a refs/pull/3/head
003e05515e2502b4f3f3e89a9929eb35b6a201d62a67 refs/pull/4/head
003eed2305f3a9fd1ed9c7250542a102498e8cf686b0 refs/pull/5/head
003e5fbb150eb217168ac565ae0cfc39cd53090107d6 refs/pull/6/head
003e02a0d7c4a3eb0347ed7d8294a0203d60c8ab86ab refs/pull/7/head
003eed7a65f5dc371436f44afd48afae050861065188 refs/pull/8/head
00439c333704036ec68cd6de8939ef45b65f0f73b2cc refs/tags/v1.0.0(bun)
003e43934c8fa78ab4b3c110f6e5c33b6085fa1ca8c6 refs/tags/v2.0.0
0000
*/
