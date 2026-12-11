// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package filesystem

import (
	"os"
	"reflect"

	"github.com/spf13/afero"
	"github.com/spf13/afero/mem"

	"github.com/ARM-software/golang-utils/utils/reflection"
)

// SameFile reports whether two os.FileInfo values or open Files identify the
// same file. Arguments can be mixed. It compares native file identities or
// in-memory file records. It returns false if either identity is unavailable.
func SameFile(first, second any) bool {
	firstInfo := identityFileInfo(first)
	secondInfo := identityFileInfo(second)
	if reflection.IsNilInterface(firstInfo) || reflection.IsNilInterface(secondInfo) {
		return false
	}
	if firstMemory, ok := firstInfo.(*mem.FileInfo); ok {
		secondMemory, ok := secondInfo.(*mem.FileInfo)
		return ok && firstMemory.FileData != nil && firstMemory.FileData == secondMemory.FileData
	}
	return os.SameFile(firstInfo, secondInfo)
}

func identityFileInfo(value any) os.FileInfo {
	if reflection.IsNilInterface(value) {
		return nil
	}
	switch value := value.(type) {
	case os.FileInfo:
		return value
	case File:
		info, err := value.Stat()
		if err == nil {
			return info
		}
	}
	return nil
}

// Equal reports whether both filesystems refer to the same namespace.
func (fs *VFS) Equal(other FS) bool {
	if fs != nil && fs == other {
		return true
	}
	right, ok := other.(*VFS)
	if !ok || fs == nil || right == nil || fs.fsType != right.fsType || fs.PathSeparator() != right.PathSeparator() {
		return false
	}
	leftBackend := identityBackend(fs.vfs)
	rightBackend := identityBackend(right.vfs)
	leftValue, rightValue := reflect.ValueOf(leftBackend), reflect.ValueOf(rightBackend)
	if leftValue.Kind() == reflect.Pointer && leftValue.Equal(rightValue) {
		return true
	}
	switch fs.fsType {
	case StandardFS:
		return isNativeFilesystem(leftBackend) && isNativeFilesystem(rightBackend)
	case OsBasePathFS:
		leftRoot, leftErr := fs.Stat(".")
		rightRoot, rightErr := right.Stat(".")
		return leftErr == nil && rightErr == nil && SameFile(leftRoot, rightRoot)
	default:
		return false
	}
}

func identityBackend(backend afero.Fs) afero.Fs {
	for {
		named, ok := backend.(*namedAferoFs)
		if !ok {
			return backend
		}
		backend = named.Fs
	}
}

func isNativeFilesystem(backend afero.Fs) bool {
	switch backend.(type) {
	case *ExtendedOsFs, *afero.OsFs:
		return true
	default:
		return false
	}
}
