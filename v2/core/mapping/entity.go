package mapping

import "v2/core/models"

func MapEntity(root *models.Tree) *models.Entity {
	return &models.Entity{
		Name:         root.Info.Name(),
		Path:         root.Path,
		Size:         root.Info.Size(),
		Mode:         root.Info.Mode(),
		ModTime:      root.Info.ModTime(),
		CreationTime: root.Info.ModTime(),
		IsDir:        root.IsDir,
		Truncated:    root.Truncated,
		Depth:        root.Depth,
	}
}
