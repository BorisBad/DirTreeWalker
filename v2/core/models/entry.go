package models

import (
	"io/fs"
	"time"
)

type (
	Entity struct {
		Name         string
		Path         string
		Size         int64
		Mode         fs.FileMode
		ModTime      time.Time
		CreationTime time.Time
		IsDir        bool
		Children     []*Entity
		Truncated    bool
		Depth        int
		//Symlink      string
	}

	Tree struct {
		Path      string
		Name      string
		IsDir     bool
		Depth     int
		Info      fs.FileInfo
		Children  []*Tree
		Truncated bool
	}
)
