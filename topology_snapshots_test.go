package l2lib

import (
	"testing"
	"time"
)

func TestTopologySnapshotsPickUpLateNeighborWithoutMutatingSolverInput(t *testing.T) {
	t.Setenv("SKIP_INTERFACES", "")
	reports := map[string]string{
		"worker":  `{"0000":{"ens1f0":{"Local":{"IfName":"ens1f0","IfMac":{"Data":"001122330102"}}}}}`,
		"worker2": `{"0000":{"ens3f0":{"Local":{"IfName":"ens3f0","IfMac":{"Data":"001122330201"}}}}}`,
	}
	first, err := topologyFromReports(reports, false)
	if err != nil {
		t.Fatal(err)
	}

	reports["worker2"] = `{"88b5":{"ens3f0":{"Local":{"IfName":"ens3f0","IfMac":{"Data":"001122330201"}},"Remote":{"001122330102":true}}}}`
	second, err := topologyFromReports(reports, false)
	if err != nil {
		t.Fatal(err)
	}
	if lans := *second.GetLANs(); len(lans) != 1 || len(lans[0]) != 2 {
		t.Fatalf("late report should connect both interfaces, got %v", lans)
	}

	second.GetPtpIfList()[0].IfPci.Description = "modified by solver"
	if len(*first.GetLANs()) != 2 || first.GetPtpIfList()[0].IfPci.Description != "" {
		t.Fatal("building or modifying the second topology changed the first snapshot")
	}
}

func TestTopologyRetryTimeout(t *testing.T) {
	t.Setenv("L2_DISCOVERY_TOPOLOGY_TIMEOUT", "90s")
	if got, err := topologyRetryTimeout(); err != nil || got != 90*time.Second {
		t.Fatalf("timeout = %v, error = %v", got, err)
	}
	for _, value := range []string{"0s", "-1s", "50"} {
		t.Setenv("L2_DISCOVERY_TOPOLOGY_TIMEOUT", value)
		if _, err := topologyRetryTimeout(); err == nil {
			t.Fatalf("expected an error for %q", value)
		}
	}
}
