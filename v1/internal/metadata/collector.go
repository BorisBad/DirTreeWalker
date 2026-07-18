// internal/metadata/collector.go
package metadata

import (
	"io/fs"
)

type MetadataCollector interface {
	Collect(info fs.FileInfo, path string) (*FileInfo, error)
}

type DefaultCollector struct {
	IncludeCreationTime bool
}

func (c *DefaultCollector) Collect(info fs.FileInfo, path string) (*FileInfo, error) {
	meta := &FileInfo{
		Name:    info.Name(),
		Path:    path,
		Size:    info.Size(),
		Mode:    info.Mode(),
		ModTime: info.ModTime(),
		IsDir:   info.IsDir(),
	}

	if c.IncludeCreationTime {
		meta.CreationTime = info.ModTime()
	}

	return meta, nil
}

type MinimalCollector struct{}

func (c *MinimalCollector) Collect(info fs.FileInfo, path string) (*FileInfo, error) {
	return &FileInfo{
		Name:  info.Name(),
		Path:  path,
		Size:  info.Size(),
		IsDir: info.IsDir(),
	}, nil
}

type Collector struct {
	ShowMeta bool
}

func New(showMeta bool) *Collector {
	return &Collector{ShowMeta: showMeta}
}

func (c *Collector) Collect(info fs.FileInfo, path string) *FileInfo {
	if !c.ShowMeta {
		return &FileInfo{
			Name:  info.Name(),
			Path:  path,
			Size:  0,
			IsDir: info.IsDir(),
		}
	}

	return &FileInfo{
		Name:  info.Name(),
		Path:  path,
		Size:  info.Size(),
		IsDir: info.IsDir(),
	}
}
