package driver

import "strings"

func detectVirtualizationFlags(cpuInfo []byte) bool {
	for _, line := range strings.Split(string(cpuInfo), "\n") {
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}

		if strings.TrimSpace(key) != "flags" {
			continue
		}

		for _, flag := range strings.Fields(value) {
			if flag == "vmx" || flag == "svm" {
				return true
			}
		}
	}

	return false
}
