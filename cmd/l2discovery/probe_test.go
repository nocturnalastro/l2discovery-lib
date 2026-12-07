package main

import (
	"bytes"
	"net"
	"testing"
)

func TestLateProbeGetsUnicastReply(t *testing.T) {
	early := net.HardwareAddr{2, 0, 0, 0, 0, 1}
	late := net.HardwareAddr{2, 0, 0, 0, 0, 2}

	request := probeFrame(late, broadcastMAC, probeRequest)
	// NICs may pad short frames to the Ethernet minimum.
	request = append(request, make([]byte, 60-len(request))...)
	reply := replyToProbe(request, early)

	if want := probeFrame(early, late, probeReply); !bytes.Equal(reply, want) {
		t.Fatalf("reply = %x, want %x", reply, want)
	}
	if replyToProbe(reply, late) != nil {
		t.Fatal("a reply must not trigger another reply")
	}
	if replyToProbe(probeFrame(late, broadcastMAC, ""), early) != nil {
		t.Fatal("a legacy discovery probe must not trigger a reply")
	}
	if replyToProbe(probeFrame(late, early, probeRequest), early) != nil {
		t.Fatal("only broadcast requests should trigger replies")
	}
}
