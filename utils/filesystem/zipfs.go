// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package filesystem

import (
	"archive/zip"

	"github.com/spf13/afero"
	"github.com/spf13/afero/zipfs"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
)

func newZipFSAdapterFromReader(reader *zip.Reader) (afero.Fs, error) {
	if reader == nil {
		return nil, commonerrors.New(commonerrors.ErrUndefined, "missing reader")
	}
	return afero.NewReadOnlyFs(zipfs.New(reader)), nil
}

func newZipFSAdapterFromFilePath(fs FS, zipFilePath string, limits ILimits) (zipFs afero.Fs, zipFile File, err error) {
	if fs == nil {
		err = commonerrors.New(commonerrors.ErrUndefined, "missing filesystem to use for finding the zip file")
		return
	}
	zipReader, zipFile, err := newZipReader(fs, zipFilePath, limits, 0)
	if err != nil && zipFile != nil {
		err = ConvertFileSystemError(err)
		subErr := zipFile.Close()
		if subErr == nil {
			zipFile = nil
		}
		return
	}
	zipFs, err = newZipFSAdapterFromReader(zipReader)
	return
}
