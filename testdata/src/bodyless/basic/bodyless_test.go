package basic

import (
	"os"
	"testing"
	_ "unsafe"
)

// Function declarations without a body (e.g. go:linkname or assembly-backed)
// must not make the analyzer panic.

//go:linkname tRunner testing.tRunner
func tRunner(t *testing.T, fn func(t *testing.T))

//go:linkname tbHelper testing.tbHelper
func tbHelper(tb testing.TB)

func benchBodyless(b *testing.B)

func Test_WithBody(t *testing.T) {
	os.TempDir() // want `os\.TempDir\(\) could be replaced by t\.TempDir\(\) in .+`
}
