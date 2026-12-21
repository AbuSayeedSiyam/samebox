package snapshot

import "os"

// osFile aliases *os.File so tests can construct open-failure fakes
// without exporting the type.
type osFile = os.File

// osOpen is a seam for tests: tests can swap it to simulate unreadable files.
var osOpen = func(name string) (*osFile, error) { return os.Open(name) }

// WithOpenFunc replaces the file opener used by ParseFile. It returns a
// restore function. Used by tests only; not part of the stable API.
func WithOpenFunc(f func(string) (*os.File, error)) (restore func()) {
	old := osOpen
	osOpen = f
	return func() { osOpen = old }
}
