//go:build ios

package meter

/*
#cgo CFLAGS: -fblocks
#cgo LDFLAGS: -framework Foundation
#include <stdlib.h>
char *hmc_discover(double seconds);
*/
import "C"

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"
	"unsafe"
)

// iOS uses Apple's Bonjour API instead of raw multicast sockets. This requires
// local-network permission and NSBonjourServices, but no raw-multicast access.
func Discover(ctx context.Context) ([]Device, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	seconds := 3.5
	if deadline, ok := ctx.Deadline(); ok {
		seconds = min(seconds, max(0.1, time.Until(deadline).Seconds()-0.15))
	}
	raw := C.hmc_discover(C.double(seconds))
	if raw == nil {
		return nil, fmt.Errorf("Bonjour-Suche nicht verfügbar")
	}
	defer C.free(unsafe.Pointer(raw))
	var devices []Device
	if err := json.Unmarshal([]byte(C.GoString(raw)), &devices); err != nil {
		return nil, err
	}
	if len(devices) == 0 {
		return nil, fmt.Errorf("Kein HMC8012 gefunden. Lokalen Netzwerkzugriff prüfen oder Adresse eingeben.")
	}
	sort.Slice(devices, func(i, j int) bool { return devices[i].Name < devices[j].Name })
	return devices, nil
}
