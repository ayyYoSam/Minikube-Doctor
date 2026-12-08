package collector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

var ErrProfilesDirectoryNotFound = errors.New("minikube profiles directory not found")

const profilesRelativePath = "profiles"

// Profile contains metadata collected from a Minikube profile.
type Profile struct {
	Name            string
	Path            string
	ConfigPath      string
	ModifiedAt      time.Time
	ConfigSize      int64
	ConfigAvailable bool
	ConfigValid     bool
	ConfigError     string
}

// ProfileCollector discovers Minikube profiles from the filesystem.
type ProfileCollector struct {
	minikubeHome string
}

// NewProfileCollector creates a profile collector.
//
// An empty home directory uses the default Minikube home directory.
func NewProfileCollector(minikubeHome string) *ProfileCollector {
	return &ProfileCollector{
		minikubeHome: minikubeHome,
	}
}

// Collect discovers profiles and inspects their configuration files.
func (c *ProfileCollector) Collect(ctx context.Context) ([]Profile, error) {
	if c == nil {
		return nil, errors.New("profile collector cannot be nil")
	}

	if ctx == nil {
		return nil, errors.New("context cannot be nil")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	home := c.minikubeHome

	if home == "" {
		userHome, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("resolve user home directory: %w", err)
		}

		home = filepath.Join(userHome, ".minikube")
	}

	profilesDir := filepath.Join(home, profilesRelativePath)

	entries, err := os.ReadDir(profilesDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrProfilesDirectoryNotFound,
				profilesDir,
			)
		}

		return nil, fmt.Errorf("read profiles directory: %w", err)
	}

	profiles := make([]Profile, 0, len(entries))

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if !entry.IsDir() {
			continue
		}

		profilePath := filepath.Join(profilesDir, entry.Name())
		configPath := filepath.Join(profilePath, "config.json")

		profile := Profile{
			Name:       entry.Name(),
			Path:       profilePath,
			ConfigPath: configPath,
		}

		info, err := os.Stat(configPath)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				profile.ConfigError = fmt.Sprintf(
					"inspect profile configuration: %v",
					err,
				)
			}

			profiles = append(profiles, profile)
			continue
		}

		if !info.Mode().IsRegular() {
			profile.ConfigError = "profile configuration is not a regular file"
			profiles = append(profiles, profile)
			continue
		}

		profile.ConfigAvailable = true
		profile.ConfigSize = info.Size()
		profile.ModifiedAt = info.ModTime()

		content, err := os.ReadFile(configPath)
		if err != nil {
			profile.ConfigError = fmt.Sprintf(
				"read profile configuration: %v",
				err,
			)

			profiles = append(profiles, profile)
			continue
		}

		profile.ConfigValid = json.Valid(content)

		if !profile.ConfigValid {
			profile.ConfigError = "profile configuration contains invalid JSON"
		}

		profiles = append(profiles, profile)
	}

	sort.Slice(profiles, func(i, j int) bool {
		return profiles[i].Name < profiles[j].Name
	})

	return profiles, nil
}
