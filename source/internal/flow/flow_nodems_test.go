package flow

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"flowdir/internal/core"
)

// each node's time is added up over the rounds (deduplication asks twice), slowest first
func TestFlowNodeTimesAddUpOverRounds(t *testing.T) {
	got := addTimes([]NodeTime{{"b", 5}, {"a", 10}}, []NodeTime{{"a", 1}, {"c", 30}, {"b", 7}})
	want := []NodeTime{{"c", 30}, {"b", 12}, {"a", 11}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := addTimes(); len(got) != 0 {
		t.Fatalf("no rounds: %v", got)
	}
}

// one node: the report names no node times (the GUI shows the count only in a cluster); the fan still times this node
func TestFlowReportNodeTimesOnlyInACluster(t *testing.T) {
	s := newTestFlowSvc()
	now := time.Now().Unix()
	rep := s.BuildReply(context.Background(), FlowQuery{From: now - 900, To: now, By: "host", Limit: 5})
	if rep.Nodes != 1 || rep.NodeMs != nil {
		t.Fatalf("one node: nodes %d, node_ms %v", rep.Nodes, rep.NodeMs)
	}
	b, _ := json.Marshal(rep)
	if strings.Contains(string(b), "node_ms") {
		t.Fatalf("node_ms in a one-node answer: %s", b)
	}
	_, _, n, times := s.fan(context.Background(), flowQueryMsg{Op: "status"})
	if n != 1 || len(times) != 1 || times[0].Node != core.SelfHost() || times[0].Ms < 0 {
		t.Fatalf("fan: %d nodes, times %v", n, times)
	}
}
