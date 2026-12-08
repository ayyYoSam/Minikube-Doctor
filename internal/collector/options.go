package collector

import (
	"fmt"
	"sort"
	"strings"
)

// Options defines which diagnostic components should be executed.
type Options struct {
	Components []string
}

func normalizeOptions(options Options) (Options, error) {
	normalized := make([]string, 0, len(options.Components))
	seen := make(map[string]struct{}, len(options.Components))

	for _, component := range options.Components {
		component = strings.TrimSpace(component)

		if component == "" {
			return Options{}, fmt.Errorf("component cannot be empty")
		}

		if _, exists := seen[component]; exists {
			continue
		}

		seen[component] = struct{}{}
		normalized = append(normalized, component)
	}

	sort.Strings(normalized)

	return Options{
		Components: normalized,
	}, nil
}
