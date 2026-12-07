package host

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type darwinMemoryProvider struct{}

func memoryProvider() (MemoryProvider, error) {
	return darwinMemoryProvider{}, nil
}

func (darwinMemoryProvider) Memory(ctx context.Context) (MemoryInfo, error) {
	if err := ctx.Err(); err != nil {
		return MemoryInfo{}, err
	}

	totalOutput, err := exec.CommandContext(
		ctx,
		"sysctl",
		"-n",
		"hw.memsize",
	).Output()
	if err != nil {
		return MemoryInfo{}, fmt.Errorf("querying macOS physical memory: %w", err)
	}

	total, err := strconv.ParseUint(strings.TrimSpace(string(totalOutput)), 10, 64)
	if err != nil {
		return MemoryInfo{}, fmt.Errorf("parsing macOS physical memory: %w", err)
	}

	cmd := exec.CommandContext(ctx, "vm_stat")
	cmd.Env = append(os.Environ(), "LC_ALL=C")

	output, err := cmd.Output()
	if err != nil {
		return MemoryInfo{}, fmt.Errorf("executing vm_stat: %w", err)
	}

	pageSize, pages, err := parseVMStat(string(output))
	if err != nil {
		return MemoryInfo{}, err
	}

	availablePages := pages["Pages free"] +
		pages["Pages inactive"] +
		pages["Pages speculative"]

	if pageSize == 0 || availablePages > ^uint64(0)/pageSize {
		return MemoryInfo{}, fmt.Errorf("%w: invalid macOS page statistics", ErrMemoryUnavailable)
	}

	if err := ctx.Err(); err != nil {
		return MemoryInfo{}, err
	}

	return validateMemoryInfo(MemoryInfo{
		TotalBytes:     total,
		AvailableBytes: availablePages * pageSize,
	})
}

func parseVMStat(output string) (uint64, map[string]uint64, error) {
	var pageSize uint64
	pages := make(map[string]uint64)

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)

		if strings.Contains(line, "page size of ") {
			const marker = "page size of "
			start := strings.Index(line, marker) + len(marker)
			remaining := line[start:]
			end := strings.Index(remaining, " bytes")

			if end < 0 {
				return 0, nil, fmt.Errorf(
					"%w: cannot parse vm_stat page size",
					ErrMemoryUnavailable,
				)
			}

			value, err := strconv.ParseUint(remaining[:end], 10, 64)
			if err != nil {
				return 0, nil, fmt.Errorf("parsing vm_stat page size: %w", err)
			}

			pageSize = value
			continue
		}

		name, valueText, found := strings.Cut(line, ":")
		if !found {
			continue
		}

		valueText = strings.TrimSpace(strings.TrimSuffix(valueText, "."))
		value, err := strconv.ParseUint(valueText, 10, 64)
		if err != nil {
			continue
		}

		pages[strings.TrimSpace(name)] = value
	}

	if pageSize == 0 {
		return 0, nil, fmt.Errorf(
			"%w: page size missing from vm_stat",
			ErrMemoryUnavailable,
		)
	}

	for _, key := range []string{
		"Pages free",
		"Pages inactive",
		"Pages speculative",
	} {
		if _, ok := pages[key]; !ok {
			return 0, nil, fmt.Errorf(
				"%w: %s missing from vm_stat",
				ErrMemoryUnavailable,
				key,
			)
		}
	}

	return pageSize, pages, nil
}
