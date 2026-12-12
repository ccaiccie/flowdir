package core

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// MaxFlowServices bounds settings.flow.services.
const MaxFlowServices = 500

// FlowProtoNames are the IP protocols reports call by name.
var FlowProtoNames = map[uint8]string{1: "icmp", 2: "igmp", 4: "ipip", 6: "tcp", 17: "udp", 41: "ipv6", 47: "gre", 50: "esp", 51: "ah", 58: "icmpv6", 88: "eigrp", 89: "ospf", 103: "pim", 112: "vrrp", 132: "sctp"}

// FlowServiceCfg is one of the owner's own service names (settings.flow.services, shared): "tcp/8443" is called "myapp".
type FlowServiceCfg struct {
	Service string `json:"service"`
	Name    string `json:"name"`
}

// a name must be usable as port=NAME in a filter: no spaces, commas or brackets
var reFlowServiceName = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N}._+-]{0,31}$`)

// ParseFlowService reads "protocol/port" (the protocol a name or a number) and gives it back as the reports write it.
func ParseFlowService(text string) (proto uint8, port uint16, canon string, err error) {
	bad := fmt.Errorf("flow: service %q: protocol/port, such as tcp/8443", text)
	p, n, ok := strings.Cut(strings.ToLower(strings.TrimSpace(text)), "/")
	if !ok {
		return 0, 0, "", bad
	}
	v, perr := strconv.ParseUint(p, 10, 8)
	found := perr == nil
	proto = uint8(v)
	for num, name := range FlowProtoNames {
		if name == p {
			proto, found = num, true
		}
	}
	pn, nerr := strconv.ParseUint(n, 10, 16)
	if !found || nerr != nil {
		return 0, 0, "", bad
	}
	ps := FlowProtoNames[proto]
	if ps == "" {
		ps = strconv.Itoa(int(proto))
	}
	return proto, uint16(pn), ps + "/" + strconv.FormatUint(pn, 10), nil
}

func checkFlowServiceName(name string) error {
	if !reFlowServiceName.MatchString(name) || strings.Trim(name, "0123456789") == "" {
		return fmt.Errorf("flow: name %q: up to 32 letters, digits, . _ + -, not only digits", name)
	}
	return nil
}

// validateFlowServices checks the list and writes each service the way the reports do.
func validateFlowServices(list []FlowServiceCfg) error {
	if len(list) > MaxFlowServices {
		return fmt.Errorf("flow: at most %d service names", MaxFlowServices)
	}
	seen := map[string]bool{}
	for i := range list {
		_, _, canon, err := ParseFlowService(list[i].Service)
		if err != nil {
			return err
		}
		if err := checkFlowServiceName(list[i].Name); err != nil {
			return err
		}
		if seen[canon] {
			return fmt.Errorf("flow: %s is named twice", canon)
		}
		seen[canon] = true
		list[i].Service = canon
	}
	return nil
}

// ChangeFlowService names a service, or with an empty name takes its name away.  It answers with the new list and a note for the
// configuration history ("" when nothing changes).
func ChangeFlowService(list []FlowServiceCfg, service, name string) ([]FlowServiceCfg, string, error) {
	_, _, canon, err := ParseFlowService(service)
	if err != nil {
		return nil, "", err
	}
	name = strings.TrimSpace(name)
	if name != "" {
		if err := checkFlowServiceName(name); err != nil {
			return nil, "", err
		}
	}
	out := append([]FlowServiceCfg(nil), list...)
	for i, x := range out {
		if x.Service != canon {
			continue
		}
		switch name {
		case x.Name:
			return out, "", nil
		case "":
			return append(out[:i], out[i+1:]...), "flow: name of " + canon + " removed", nil
		}
		out[i].Name = name
		return out, "flow: " + canon + " named " + name, nil
	}
	if name == "" {
		return out, "", nil
	}
	if len(out) >= MaxFlowServices {
		return nil, "", fmt.Errorf("flow: at most %d service names", MaxFlowServices)
	}
	return append(out, FlowServiceCfg{Service: canon, Name: name}), "flow: " + canon + " named " + name, nil
}
