package host

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type linuxMemoryProvider struct{}

func memoryProvider() (MemoryProvider, error) {
	return linuxMemoryProvider{}, nil
}

func (linuxMemoryProvider) Memory(ctx context.Context) (MemoryInfo, error) {
	if err := ctx.Err(); err != nil {
		return MemoryInfo{}, err
	}

	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return MemoryInfo{}, fmt.Errorf("opening /proc/meminfo: %w", err)
	}
	defer file.Close()

	var info MemoryInfo
	var foundTotal, foundAvailable bool

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return MemoryInfo{}, err
		}

		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}

		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return MemoryInfo{}, fmt.Errorf(
				"parsing %s from /proc/meminfo: %w",
				fields[0],
				err,
			)
		}

		switch strings.TrimSuffix(fields[0], ":") {
		case "MemTotal":
			info.TotalBytes = value * 1024
			foundTotal = true

		case "MemAvailable":
			info.AvailableBytes = value * 1024
			foundAvailable = true
		}

		if foundTotal && foundAvailable {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return MemoryInfo{}, fmt.Errorf("reading /proc/meminfo: %w", err)
	}

	if !foundTotal || !foundAvailable {
		return MemoryInfo{}, fmt.Errorf(
			"%w: MemTotal or MemAvailable missing from /proc/meminfo",
			ErrMemoryUnavailable,
		)
	}

	if err := ctx.Err(); err != nil {
		return MemoryInfo{}, err
	}

	return validateMemoryInfo(info)
}
