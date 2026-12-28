package main

import "fmt"

type Capability interface {
	capMarker()
	Key() string
	Value() string
}

func CapabilityString(c Capability) string {
	if c.Value() == "" {
		return c.Key()
	}

	return fmt.Sprintf("%s=%s", c.Key(), c.Value())
}

type MultiAckCap struct{}

const MultiAckCapKey = "multi_ack"

func (MultiAckCap) capMarker()    {}
func (MultiAckCap) Key() string   { return MultiAckCapKey }
func (MultiAckCap) Value() string { return "" }

type MultiAckDetailedCap struct{}

const MultiAckDetailedCapKey = "multi_ack_detailed"

func (MultiAckDetailedCap) capMarker()    {}
func (MultiAckDetailedCap) Key() string   { return MultiAckDetailedCapKey }
func (MultiAckDetailedCap) Value() string { return "" }

type ThinPackCap struct{}

const ThinPackCapKey = "thin-pack"

func (ThinPackCap) capMarker()    {}
func (ThinPackCap) Key() string   { return ThinPackCapKey }
func (ThinPackCap) Value() string { return "" }

type NoThinPackCap struct{}

func (NoThinPackCap) capMarker()    {}
func (NoThinPackCap) Key() string   { return "no-thin" }
func (NoThinPackCap) Value() string { return "" }

type SideBandCap struct {
	is64k bool
}

func (SideBandCap) capMarker()    {}
func (SideBandCap) Value() string { return "" }
func (s SideBandCap) Key() string {
	if s.is64k {
		return "side-band-64k"
	}

	return "side-band"
}

type NoDoneCap struct{}

func (NoDoneCap) capMarker()    {}
func (NoDoneCap) Key() string   { return "no-done" }
func (NoDoneCap) Value() string { return "" }

type NoProgressCap struct{}

func (NoProgressCap) capMarker()    {}
func (NoProgressCap) Key() string   { return "no-progress" }
func (NoProgressCap) Value() string { return "" }

type DeleteRefsCap struct{}

func (DeleteRefsCap) capMarker()    {}
func (DeleteRefsCap) Key() string   { return "delete-refs" }
func (DeleteRefsCap) Value() string { return "" }

type ObjectFormatCap struct {
	isSha1 bool
}

func (ObjectFormatCap) capMarker()  {}
func (ObjectFormatCap) Key() string { return "object-format" }
func (o ObjectFormatCap) Value() string {
	if o.isSha1 {
		return "sha1"
	}

	return "sha256"
}

type SymrefCap struct {
	pointsTo string
}

func (SymrefCap) capMarker()      {}
func (SymrefCap) Key() string     { return "symref" }
func (o SymrefCap) Value() string { return o.pointsTo }

type ShallowCap struct{}

func (ShallowCap) capMarker()    {}
func (ShallowCap) Key() string   { return "shallow" }
func (ShallowCap) Value() string { return "" }

type DeepenSinceCap struct{}

func (DeepenSinceCap) capMarker()    {}
func (DeepenSinceCap) Key() string   { return "deepen-since" }
func (DeepenSinceCap) Value() string { return "" }

type DeepenRelativeCap struct{}

func (DeepenRelativeCap) capMarker()    {}
func (DeepenRelativeCap) Key() string   { return "deepen-relative" }
func (DeepenRelativeCap) Value() string { return "" }

type DeepenNotCap struct{}

func (DeepenNotCap) capMarker()    {}
func (DeepenNotCap) Key() string   { return "deepen-not" }
func (DeepenNotCap) Value() string { return "" }

type ReportStatusCap struct{}

func (ReportStatusCap) capMarker()    {}
func (ReportStatusCap) Key() string   { return "report-status" }
func (ReportStatusCap) Value() string { return "" }

type ReportStatusV2Cap struct{}

func (ReportStatusV2Cap) capMarker()    {}
func (ReportStatusV2Cap) Key() string   { return "report-status-v2" }
func (ReportStatusV2Cap) Value() string { return "" }

type OfsDeltaCap struct{}

func (OfsDeltaCap) capMarker()    {}
func (OfsDeltaCap) Key() string   { return "ofs-delta" }
func (OfsDeltaCap) Value() string { return "" }

type IncludeTagCap struct{}

func (IncludeTagCap) capMarker()    {}
func (IncludeTagCap) Key() string   { return "include-tag" }
func (IncludeTagCap) Value() string { return "" }

type FilterCap struct{}

func (FilterCap) capMarker()    {}
func (FilterCap) Key() string   { return "filter" }
func (FilterCap) Value() string { return "" }

type AgentCap struct {
	Agent string
}

func (AgentCap) capMarker()      {}
func (AgentCap) Key() string     { return "agent" }
func (a AgentCap) Value() string { return a.Agent }
