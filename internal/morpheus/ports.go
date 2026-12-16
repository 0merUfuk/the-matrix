package morpheus

import "fmt"

// DefaultStartPort is the base API port used when suggesting a free port.
// API ports are even; worker ports are odd (api + 1).
const DefaultStartPort = 8080

// SuggestNextApiPort finds the next available even port >= DefaultStartPort
// that is not present in any of the optional usedPorts maps.
// API ports are even; worker ports are odd (api + 1).
func SuggestNextApiPort(usedPorts ...map[string]int) int {
	port := DefaultStartPort
	for {
		if !isPortTaken(port, usedPorts...) {
			return port
		}
		port += 2 // API ports are even
	}
}

func isPortTaken(port int, usedPorts ...map[string]int) bool {
	for _, registry := range usedPorts {
		for _, p := range registry {
			if p == port {
				return true
			}
		}
	}
	return false
}

// PortConflict describes a port conflict with an existing service.
type PortConflict struct {
	Conflict        bool
	ExistingService string
}

// IsPortConflict checks if a port is already used by another service in usedPorts.
// Normalizes service names (strips -api/-worker suffix) to allow editing existing service ports.
func IsPortConflict(port int, currentServiceName string, usedPorts map[string]int) PortConflict {
	for name, p := range usedPorts {
		if p == port {
			// Normalize: strip -api/-worker suffix for comparison
			normalizedExisting := stripServiceSuffix(name)
			normalizedCurrent := stripServiceSuffix(currentServiceName)
			if normalizedExisting != normalizedCurrent {
				return PortConflict{Conflict: true, ExistingService: name}
			}
		}
	}
	return PortConflict{Conflict: false}
}

func stripServiceSuffix(name string) string {
	suffixes := []string{"-api", "-worker"}
	for _, s := range suffixes {
		if len(name) > len(s) && name[len(name)-len(s):] == s {
			return name[:len(name)-len(s)]
		}
	}
	return name
}

// ValidatePort checks if a port number is valid and not conflicting with any
// optional usedPorts registries.
func ValidatePort(port int, currentServiceName string, usedPorts ...map[string]int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	for _, registry := range usedPorts {
		conflict := IsPortConflict(port, currentServiceName, registry)
		if conflict.Conflict {
			return fmt.Errorf("port %d is already used by %s", port, conflict.ExistingService)
		}
	}
	return nil
}
