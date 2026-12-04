package linkname

import (
	"os"
	"testing"
	_ "unsafe"
)

//go:linkname tRunner testing.tRunner
func tRunner(t *testing.T, fn func(t *testing.T))

//go:linkname tbHelper testing.tbHelper
func tbHelper(tb testing.TB)

func Test_WithBody(t *testing.T) {
	os.TempDir() // want `os\.TempDir\(\) could be replaced by t\.TempDir\(\) in .+`
}
