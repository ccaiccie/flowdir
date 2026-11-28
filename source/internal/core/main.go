// flowdir — FlowDirector: a clustered, highly available NetFlow, IPFIX and sFlow collector with an MCP server.  A cluster of
// nodes shares a VIP (the Distributed Gateway Load Balancing Protocol) and anycast addresses, and every node collects
// the flows sent to them and answers MCP on them.
package core

import (
	"fmt"
	"os"
	"strings"
)

func Fatal(err error)           { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
func Fatalf(f string, a ...any) { fmt.Fprintf(os.Stderr, f+"\n", a...); os.Exit(1) }

func SplitList(s string) []string {
	var out []string
	for _, f := range strings.Split(s, ",") {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}
