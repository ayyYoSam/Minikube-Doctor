//go:build !windows

package launcher

type unsupportedLauncher struct{}

func newPlatformLauncher() Launcher {
	return &unsupportedLauncher{}
}

func (l *unsupportedLauncher) Open(executable string, args ...string) error {
	return ErrUnsupportedPlatform
}
