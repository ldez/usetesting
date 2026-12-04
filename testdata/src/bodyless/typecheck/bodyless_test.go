package typecheck

import (
	"os"
	"testing"
	_ "unsafe"
)

func benchBodyless(b *testing.B)

func Test_WithBody(t *testing.T) {
	os.TempDir() // want `os\.TempDir\(\) could be replaced by t\.TempDir\(\) in .+`
}
