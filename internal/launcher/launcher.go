package launcher

import "errors"

var (
	ErrEmptyExecutable     = errors.New("executable path cannot be empty")
	ErrUnsupportedPlatform = errors.New("opening a new terminal is not supported on this platform")
)

type Launcher interface {
	Open(executable string, args ...string) error
}

func New() Launcher {
	return newPlatformLauncher()
}
