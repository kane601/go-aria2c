package aria2c

import (
	"github.com/kane601/go-w32/wutil"
)

func isProcessRuning(p string) (b bool) {
	return wutil.IsProcessRuningAny(p)
}
