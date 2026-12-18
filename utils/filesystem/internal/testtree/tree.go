// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// Package testtree shares tree creation between the legacy filesystem API and
// filesystemtest without importing either package or any testing libraries.
package testtree

import (
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/ARM-software/golang-utils/utils/collection"
)

type Range struct{ Min, Max int }

func (r Range) sample() int {
	return r.Min + rand.IntN(r.Max-r.Min+1) //nolint:gosec // Random fixture sizes do not require cryptographic randomness.
}

type Bounds struct {
	Directories, Files Range
}

func DefaultBounds() Bounds {
	return Bounds{Directories: Range{1, 10}, Files: Range{1, 10}}
}

type filesystem interface {
	MkDir(string) error
	WriteFile(string, []byte, os.FileMode) error
	Symlink(string, string) error
	ListDirTree(string, *[]string) error
	Chtimes(string, time.Time, time.Time) error
}

func Generate[F filesystem](fs F, join func(F, ...string) string, dir, base string, links bool, modified, accessed time.Time, bounds Bounds) ([]string, error) {
	if err := fs.MkDir(dir); err != nil {
		return nil, err
	}
	var targets []string
	for i := range bounds.Directories.sample() {
		parent := join(fs, dir, fmt.Sprint("test", i+1))
		if err := fs.MkDir(parent); err != nil {
			return nil, err
		}
		for j := range bounds.Directories.sample() {
			leaf := join(fs, parent, fmt.Sprint("test", j+1))
			if err := fs.MkDir(leaf); err != nil {
				return nil, err
			}
			if len(targets) > 0 {
				if err := fs.Symlink(targets[0], join(fs, leaf, fmt.Sprint("link", j+1))); err != nil {
					return nil, err
				}
				targets = targets[1:]
			}
			for k := range bounds.Files.sample() {
				name := fmt.Sprint("test", k+1, ".txt")
				if links && (Range{1, 10}).sample() == 4 {
					targets = append(targets, join(fs, base, leaf, name))
				}
				data := []byte(fmt.Sprint("file ", i+1, j+1, k+1))
				if err := fs.WriteFile(join(fs, leaf, name), data, 0755); err != nil {
					return nil, err
				}
			}
		}
	}
	var tree []string
	if err := fs.ListDirTree(dir, &tree); err != nil {
		return nil, err
	}
	err := collection.ForAll(tree, func(path string) error {
		return fs.Chtimes(path, accessed, modified)
	})
	return tree, err
}
