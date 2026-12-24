package ports

import (
	"bufio"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Socket struct {
	Port        uint16  `json:"port"`
	Protocol    string  `json:"protocol"`
	State       string  `json:"state"`
	Address     string  `json:"address"`
	Family      string  `json:"family"`
	Binding     string  `json:"binding"`
	PID         *int    `json:"pid"`
	ProcessName *string `json:"process_name"`
	inode       string
}

func Collect(ctx context.Context, procRoot string) ([]Socket, error) {
	var sockets []Socket
	available := false
	for _, spec := range []struct{ name, protocol, family string }{{"tcp", "tcp", "ipv4"}, {"tcp6", "tcp", "ipv6"}, {"udp", "udp", "ipv4"}, {"udp6", "udp", "ipv6"}} {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data, err := os.ReadFile(filepath.Join(procRoot, "net", spec.name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		available = true
		parsed, err := parseTable(data, spec.protocol, spec.family)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", spec.name, err)
		}
		sockets = append(sockets, parsed...)
	}
	if !available {
		return nil, errors.New("proc network tables unavailable")
	}
	owners := findOwners(ctx, procRoot, sockets)
	for i := range sockets {
		if owner, ok := owners[sockets[i].inode]; ok {
			sockets[i].PID = &owner.pid
			if owner.name != "" {
				sockets[i].ProcessName = &owner.name
			}
		}
	}
	sort.Slice(sockets, func(i, j int) bool {
		if sockets[i].Port != sockets[j].Port {
			return sockets[i].Port < sockets[j].Port
		}
		if sockets[i].Protocol != sockets[j].Protocol {
			return sockets[i].Protocol < sockets[j].Protocol
		}
		return sockets[i].Address < sockets[j].Address
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return sockets, nil
}

func parseTable(data []byte, protocol, family string) ([]Socket, error) {
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	if !scanner.Scan() {
		return nil, errors.New("empty socket table")
	}
	var sockets []Socket
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 10 {
			return nil, errors.New("malformed socket row")
		}
		parts := strings.Split(fields[1], ":")
		if len(parts) != 2 {
			return nil, errors.New("invalid local address")
		}
		address, err := decodeAddress(parts[0], family)
		if err != nil {
			return nil, err
		}
		port, err := strconv.ParseUint(parts[1], 16, 16)
		if err != nil {
			return nil, err
		}
		binding := "non_loopback"
		if net.ParseIP(address).IsLoopback() {
			binding = "loopback"
		}
		state := map[string]string{"0A": "LISTEN", "07": "UNCONN", "01": "ESTABLISHED", "06": "TIME_WAIT", "08": "CLOSE_WAIT", "04": "FIN_WAIT1", "05": "FIN_WAIT2"}[fields[3]]
		if state == "" {
			state = fields[3]
		}
		sockets = append(sockets, Socket{Port: uint16(port), Protocol: protocol, State: state, Address: address, Family: family, Binding: binding, inode: fields[9]})
	}
	return sockets, scanner.Err()
}

func decodeAddress(value, family string) (string, error) {
	bytes, err := hex.DecodeString(value)
	if err != nil {
		return "", err
	}
	if family == "ipv4" && len(bytes) == 4 {
		return net.IP{bytes[3], bytes[2], bytes[1], bytes[0]}.String(), nil
	}
	if family == "ipv6" && len(bytes) == 16 {
		for i := 0; i < 16; i += 4 {
			bytes[i], bytes[i+3] = bytes[i+3], bytes[i]
			bytes[i+1], bytes[i+2] = bytes[i+2], bytes[i+1]
		}
		return net.IP(bytes).String(), nil
	}
	return "", errors.New("invalid IP address")
}

type owner struct {
	pid  int
	name string
}

func findOwners(ctx context.Context, procRoot string, sockets []Socket) map[string]owner {
	needed := make(map[string]bool, len(sockets))
	for _, socket := range sockets {
		if socket.inode != "0" {
			needed[socket.inode] = true
		}
	}
	owners := make(map[string]owner)
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return owners
	}
	for _, entry := range entries {
		if ctx.Err() != nil || len(owners) == len(needed) {
			break
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid < 1 || !entry.IsDir() {
			continue
		}
		fds, err := os.ReadDir(filepath.Join(procRoot, entry.Name(), "fd"))
		if err != nil {
			continue
		}
		for _, fd := range fds {
			if ctx.Err() != nil {
				break
			}
			link, err := os.Readlink(filepath.Join(procRoot, entry.Name(), "fd", fd.Name()))
			if err != nil || !strings.HasPrefix(link, "socket:[") || !strings.HasSuffix(link, "]") {
				continue
			}
			inode := strings.TrimSuffix(strings.TrimPrefix(link, "socket:["), "]")
			if !needed[inode] {
				continue
			}
			if _, exists := owners[inode]; exists {
				continue
			}
			name, _ := os.ReadFile(filepath.Join(procRoot, entry.Name(), "comm"))
			owners[inode] = owner{pid: pid, name: strings.TrimSpace(string(name))}
		}
	}
	return owners
}
