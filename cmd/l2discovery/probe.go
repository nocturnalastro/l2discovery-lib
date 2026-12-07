package main

import (
	"bytes"
	"encoding/binary"
	"net"
)

const (
	probeEtherType = 0x88b5
	probeRequest   = "L2DISCOVERY/1?"
	probeReply     = "L2DISCOVERY/1!"
)

var broadcastMAC = net.HardwareAddr{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}

func probeFrame(source, destination net.HardwareAddr, marker string) []byte {
	frame := make([]byte, 14+len(marker))
	copy(frame[:6], destination)
	copy(frame[6:12], source)
	binary.BigEndian.PutUint16(frame[12:14], probeEtherType)
	copy(frame[14:], marker)
	return frame
}

func replyToProbe(frame []byte, local net.HardwareAddr) []byte {
	if len(frame) < 14 || binary.BigEndian.Uint16(frame[12:14]) != probeEtherType ||
		!bytes.Equal(frame[:6], broadcastMAC) || !bytes.HasPrefix(frame[14:], []byte(probeRequest)) {
		return nil
	}
	return probeFrame(local, net.HardwareAddr(frame[6:12]), probeReply)
}
