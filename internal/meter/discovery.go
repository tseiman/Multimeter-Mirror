//go:build !ios

package meter

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/grandcat/zeroconf"
	"github.com/tseiman/Multimeter-Mirror/internal/i18n"
)

func Discover(ctx context.Context) ([]Device, error) {
	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		return nil, err
	}
	entries := make(chan *zeroconf.ServiceEntry, 32)
	if err = resolver.Browse(ctx, "_lxi._tcp", "local.", entries); err != nil {
		return nil, err
	}
	found := map[string]Device{}
	for {
		select {
		case entry, ok := <-entries:
			if !ok {
				return sortedDevices(found), nil
			}
			if !strings.Contains(strings.ToUpper(entry.Instance), "HMC8012") {
				continue
			}
			address := ""
			if len(entry.AddrIPv4) > 0 {
				address = entry.AddrIPv4[0].String()
			} else if len(entry.AddrIPv6) > 0 {
				address = entry.AddrIPv6[0].String()
			}
			if address == "" {
				continue
			}
			// Do not use entry.Port: LXI commonly advertises its web port.
			found[entry.Instance] = Device{entry.Instance, strings.TrimSuffix(entry.HostName, "."), address}
		case <-ctx.Done():
			if len(found) == 0 {
				return nil, errors.New(i18n.T("No HMC8012 found. You can also enter its address directly."))
			}
			return sortedDevices(found), nil
		}
	}
}
func sortedDevices(found map[string]Device) []Device {
	out := make([]Device, 0, len(found))
	for _, d := range found {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
