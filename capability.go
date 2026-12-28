package main

import (
	"fmt"
	"strings"
)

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

const MultiAckCapKey = "multi_ack"                  // Key only
const MultiAckDetailedCapKey = "multi_ack_detailed" // Key only
const ThinPackCapKey = "thin-pack"                  // Key only
const NoThinCapKey = "no-thin"                      // Key only
const SideBand64CapKey = "side-band-64k"            // Key only
const SideBandCapKey = "side-band"                  // Key only
const NoDoneCapKey = "no-done"                      // Key only
const NoProgressCapKey = "no-progress"              // Key only
const DeleteRefsCapKey = "delete-refs"              // Key only
const ObjectFormatCapKey = "object-format"
const SymRefCapKey = "symref"
const ShallowCapKey = "shallow"                 // Key only
const DeepenSinceCapKey = "deepen-since"        // Key only
const DeepenRelativeCapKey = "deepen-relative"  // Key only
const DeepenNotCapKey = "deepen-not"            // Key only
const ReportStatusCapKey = "report-status"      // Key only
const ReportStatusV2CapKey = "report-status-v2" // Key only
const OfsDeltaCapKey = "ofs-delta"              // Key only
const IncludeTagCapKey = "include-tag"          // Key only
const FilterCapKey = "filter"                   // Key only
const AgentCapKey = "agent"

func capFromKeyOnly(k string) (Capability, error) {
	if k == MultiAckCapKey {
		return MultiAckCap{}, nil
	} else if k == MultiAckDetailedCapKey {
		return MultiAckDetailedCap{}, nil
	} else if k == ThinPackCapKey {
		return ThinPackCap{}, nil
	} else if k == NoThinCapKey {
		return NoThinPackCap{}, nil
	} else if k == SideBand64CapKey {
		return SideBandCap{Is64k: true}, nil
	} else if k == SideBandCapKey {
		return SideBandCap{Is64k: false}, nil
	} else if k == NoDoneCapKey {
		return NoDoneCap{}, nil
	} else if k == NoProgressCapKey {
		return NoProgressCap{}, nil
	} else if k == DeleteRefsCapKey {
		return DeleteRefsCap{}, nil
	} else if k == ShallowCapKey {
		return ShallowCap{}, nil
	} else if k == DeepenSinceCapKey {
		return DeepenSinceCap{}, nil
	} else if k == DeepenRelativeCapKey {
		return DeepenRelativeCap{}, nil
	} else if k == DeepenNotCapKey {
		return DeepenNotCap{}, nil
	} else if k == ReportStatusCapKey {
		return ReportStatusCap{}, nil
	} else if k == ReportStatusV2CapKey {
		return ReportStatusV2Cap{}, nil
	} else if k == OfsDeltaCapKey {
		return OfsDeltaCap{}, nil
	} else if k == IncludeTagCapKey {
		return IncludeTagCap{}, nil
	} else if k == FilterCapKey {
		return FilterCap{}, nil
	}

	return nil, fmt.Errorf("capability key is unknown or requires a value: %s", k)
}

func capFromKeyValuePair(k string, v string) (Capability, error) {
	if k == ObjectFormatCapKey {
		if v != "sha1" && v != "sha256" {
			return nil, fmt.Errorf("invalid value for ObjectFormat: %s", v)
		}
		return ObjectFormatCap{IsSha1: v == "sha1"}, nil
	} else if k == SymRefCapKey {
		return SymrefCap{PointsTo: v}, nil
	} else if k == AgentCapKey {
		return AgentCap{Agent: v}, nil
	}

	return nil, fmt.Errorf("capability key is unknown: %s", k)
}

func CapabilityFromString(s string) (Capability, error) {
	segments := strings.Split(s, "=")
	if len(segments) == 1 {
		return capFromKeyOnly(segments[0])
	}

	key := segments[0]
	value := segments[1]
	if value == "" {
		return capFromKeyOnly(segments[0])
	}

	return capFromKeyValuePair(key, value)
}

func CapabilitiesFromString(s string) ([]Capability, error) {
	caps := make([]Capability, 0)

	segments := strings.Split(s, " ")
	for _, segment := range segments {
		capability, err := capFromKeyOnly(segment)
		if err != nil {
			return nil, err
		}

		caps = append(caps, capability)
	}

	return caps, nil
}

type MultiAckCap struct{}

func (MultiAckCap) capMarker()    {}
func (MultiAckCap) Key() string   { return MultiAckCapKey }
func (MultiAckCap) Value() string { return "" }

type MultiAckDetailedCap struct{}

func (MultiAckDetailedCap) capMarker()    {}
func (MultiAckDetailedCap) Key() string   { return MultiAckDetailedCapKey }
func (MultiAckDetailedCap) Value() string { return "" }

type ThinPackCap struct{}

func (ThinPackCap) capMarker()    {}
func (ThinPackCap) Key() string   { return ThinPackCapKey }
func (ThinPackCap) Value() string { return "" }

type NoThinPackCap struct{}

func (NoThinPackCap) capMarker()    {}
func (NoThinPackCap) Key() string   { return NoThinCapKey }
func (NoThinPackCap) Value() string { return "" }

type SideBandCap struct {
	Is64k bool
}

func (SideBandCap) capMarker()    {}
func (SideBandCap) Value() string { return "" }
func (s SideBandCap) Key() string {
	if s.Is64k {
		return SideBand64CapKey
	}

	return SideBandCapKey
}

type NoDoneCap struct{}

func (NoDoneCap) capMarker()    {}
func (NoDoneCap) Key() string   { return NoDoneCapKey }
func (NoDoneCap) Value() string { return "" }

type NoProgressCap struct{}

func (NoProgressCap) capMarker()    {}
func (NoProgressCap) Key() string   { return NoProgressCapKey }
func (NoProgressCap) Value() string { return "" }

type DeleteRefsCap struct{}

func (DeleteRefsCap) capMarker()    {}
func (DeleteRefsCap) Key() string   { return DeleteRefsCapKey }
func (DeleteRefsCap) Value() string { return "" }

type ObjectFormatCap struct {
	IsSha1 bool
}

func (ObjectFormatCap) capMarker()  {}
func (ObjectFormatCap) Key() string { return ObjectFormatCapKey }
func (o ObjectFormatCap) Value() string {
	if o.IsSha1 {
		return "sha1"
	}

	return "sha256"
}

type SymrefCap struct {
	PointsTo string
}

func (SymrefCap) capMarker()      {}
func (SymrefCap) Key() string     { return SymRefCapKey }
func (o SymrefCap) Value() string { return o.PointsTo }

type ShallowCap struct{}

func (ShallowCap) capMarker()    {}
func (ShallowCap) Key() string   { return ShallowCapKey }
func (ShallowCap) Value() string { return "" }

type DeepenSinceCap struct{}

func (DeepenSinceCap) capMarker()    {}
func (DeepenSinceCap) Key() string   { return DeepenSinceCapKey }
func (DeepenSinceCap) Value() string { return "" }

type DeepenRelativeCap struct{}

func (DeepenRelativeCap) capMarker()    {}
func (DeepenRelativeCap) Key() string   { return DeepenRelativeCapKey }
func (DeepenRelativeCap) Value() string { return "" }

type DeepenNotCap struct{}

func (DeepenNotCap) capMarker()    {}
func (DeepenNotCap) Key() string   { return DeepenNotCapKey }
func (DeepenNotCap) Value() string { return "" }

type ReportStatusCap struct{}

func (ReportStatusCap) capMarker()    {}
func (ReportStatusCap) Key() string   { return ReportStatusCapKey }
func (ReportStatusCap) Value() string { return "" }

type ReportStatusV2Cap struct{}

func (ReportStatusV2Cap) capMarker()    {}
func (ReportStatusV2Cap) Key() string   { return ReportStatusV2CapKey }
func (ReportStatusV2Cap) Value() string { return "" }

type OfsDeltaCap struct{}

func (OfsDeltaCap) capMarker()    {}
func (OfsDeltaCap) Key() string   { return OfsDeltaCapKey }
func (OfsDeltaCap) Value() string { return "" }

type IncludeTagCap struct{}

func (IncludeTagCap) capMarker()    {}
func (IncludeTagCap) Key() string   { return IncludeTagCapKey }
func (IncludeTagCap) Value() string { return "" }

type FilterCap struct{}

func (FilterCap) capMarker()    {}
func (FilterCap) Key() string   { return FilterCapKey }
func (FilterCap) Value() string { return "" }

type AgentCap struct {
	Agent string
}

func (AgentCap) capMarker()      {}
func (AgentCap) Key() string     { return AgentCapKey }
func (a AgentCap) Value() string { return a.Agent }
