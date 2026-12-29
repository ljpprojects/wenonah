package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"wenonah/object"
	"wenonah/pktline"
)

// TODO: Make this interface with some form of DB

// RefInfoRecvPackHandler is the handler for /info/refs?service=git-receive-pack
type RefInfoRecvPackHandler struct{}

func (RefInfoRecvPackHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	r := RefsInfoSmartReply{
		Service: "git-receive-pack",
		Refs:    []Ref{},
		Capabilities: []Capability{
			AgentCap{Agent: WenonahAgentString},
			ObjectFormatCap{IsSha1: true},
		},
		IsSha1: true,
	}

	m := r.ToMessage()

	w.Header().Set("Content-Type", "application/x-git-receive-pack-advertisement")
	w.WriteHeader(http.StatusOK)
	w.Write(m.ToBytes())
}

type PushCommand struct {
	OldId string
	NewId string
	Name  string
}

func (c PushCommand) isCreateCommand() bool {
	return c.OldId == Sha1ZeroId || c.OldId == Sha256ZeroId
}

func (c PushCommand) isDeleteCommand() bool {
	return c.NewId == Sha1ZeroId || c.NewId == Sha256ZeroId
}

func (c PushCommand) isUpdateCommand() bool {
	return c.NewId != Sha1ZeroId && c.NewId != Sha256ZeroId
}

func pushCommandFromStrSha1(s string) (PushCommand, error) {
	if len(s) < 84 {
		return PushCommand{}, fmt.Errorf("this string is too short")
	}

	oldId := s[0:40]
	newId := s[41:81]
	name := s[82:]

	return PushCommand{
		OldId: oldId,
		NewId: newId,
		Name:  name,
	}, nil
}

func pushCommandFromStrSha256(s string) PushCommand {
	oldId := s[0:64]
	newId := s[65:129]
	name := s[130:]

	return PushCommand{
		OldId: oldId,
		NewId: newId,
		Name:  name,
	}
}

func PushCommandFromString(s string, isSha1 bool) (PushCommand, error) {
	if isSha1 {
		return pushCommandFromStrSha1(s)
	}

	return pushCommandFromStrSha256(s), nil
}

func PushCommandFromPkt(pkt pktline.DataPkt, isSha1 bool) (PushCommand, error) {
	s := string(pkt.Data)
	return PushCommandFromString(s[:len(s)-1], isSha1)
}

type UpdateRequest struct {
	Capabilities []Capability
	Commands     []PushCommand
	PackData     []byte
}

func UpdateRequestFromBytes(data []byte, isSha1 bool) (UpdateRequest, error) {
	req := UpdateRequest{
		Commands: make([]PushCommand, 0),
	}

	var i int
	for i = 0; i < len(data); {
		if i == 0 && false {
			// We know this must be a command and that it will have extra data
			// (capabilities)
			pkt, err := pktline.DataPktFromBytes(data)
			if err != nil {
				return UpdateRequest{}, err
			}

			dataStr := string(pkt.Data)

			segs := strings.Split(dataStr, "\000")

			// It contains a command (as normal) up to a NUL
			cs := segs[0]
			cmd, err := PushCommandFromString(cs, isSha1)
			if err != nil {
				return UpdateRequest{}, err
			}

			fmt.Println(dataStr)

			// After the NUL is the capabilities and then a line feed
			cs = segs[1]
			caps, err := CapabilitiesFromString(cs[:len(cs)-1])
			if err != nil {
				return UpdateRequest{}, err
			}

			req.Capabilities = caps
			req.Commands = append(req.Commands, cmd)

			i += len(pkt.ToBytes())
			continue
		}

		if pktline.IsFlushPkt(data[i:]) {
			i += 4
			break
		}

		pkt, err := pktline.DataPktFromBytes(data[i:])
		if err != nil {
			fmt.Println("DBG", i)
			return UpdateRequest{}, err
		}

		cmd, err := PushCommandFromPkt(pkt, isSha1)
		if err != nil {
			return UpdateRequest{}, err
		}

		req.Commands = append(req.Commands, cmd)
		i += len(pkt.ToBytes())
	}

	// 'i' should be at the start of the pack data now
	req.PackData = data[i:]

	return req, nil
}

// RecvPackHandler is the handler for /git-receive-pack
type RecvPackHandler struct{}

func (RecvPackHandler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/x-git-receive-pack-result")

	body, err := io.ReadAll(req.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}

	ureq, err := UpdateRequestFromBytes(body, true)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		return
	}

	pf, err := object.PackFileFromBytes(ureq.PackData, true)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println("ERROR PARSING PACKFILE:", err)
		w.Write([]byte(err.Error()))
		return
	}

	for _, cmd := range ureq.Commands {
		fmt.Println("Command: [OLD]", cmd.OldId, "[NEW]", cmd.NewId, "[NAME]", cmd.Name)
	}

	for _, capability := range ureq.Capabilities {
		fmt.Println("Capability: ", CapabilityString(capability))
	}

	fmt.Println("Object count: ", pf.Header.ObjCount)

	for _, entry := range pf.Entries {
		fmt.Println("Entry kind: ", entry.Object.ObjectKind())
		fmt.Println("Entry length: ", entry.Length)

		if blob, ok := entry.Object.(object.BlobObject); ok {
			fmt.Println("--- Blob data ---")
			fmt.Println(string(blob.BlobData))
			fmt.Printf("Blob ID: %s\n", object.ComputeObjId(blob, true).HexString())
		} else if refDelta, ok := entry.Object.(object.RefDeltaObject); ok {
			fmt.Println("Base object ID", refDelta.BaseObjId.HexString())
		} else if tree, ok := entry.Object.(object.TreeObject); ok {
			fmt.Println("--- Tree entries ---")
			for _, entry := range tree.Entries {
				fmt.Printf("\t%06o %s [%s]\n", entry.Mode, entry.Name, entry.ObjId.HexString())
			}

			fmt.Printf("Tree ID: %s\n", object.ComputeObjId(tree, true).HexString())
		} else if commit, ok := entry.Object.(object.CommitObject); ok {
			fmt.Println("Commit author: ", commit.Author.ToString())
			fmt.Println("Commit tree: ", commit.Tree.HexString())
			fmt.Println("--- Commit compressible body ---")
			fmt.Println(string(commit.CompressibleBody()))

			fmt.Printf("Commit ID: %s\n", object.ComputeObjId(commit, true).HexString())
		}

		fmt.Println()
	}

	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte("Not implemented"))
}
