// internal/metadata/types.go
package metadata

import (
	"io/fs"
	"time"
)

type FileInfo struct {
	Name         string
	Path         string
	Size         int64
	Mode         fs.FileMode
	ModTime      time.Time
	CreationTime time.Time
	IsDir        bool
	Symlink      string
}
