// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package filesystem

import (
	"fmt"
	"regexp"
	"slices"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

func ExcludeFiles(files []string, regexes []*regexp.Regexp) ([]string, error) {
	cleansed := collection.Filter(files, func(file string) bool {
		return !IsPathExcluded(file, regexes...)
	})
	if cleansed == nil {
		return []string{}, nil
	}
	return cleansed, nil
}

func NewExclusionRegexList(pathSeparator rune, exclusionPatterns ...string) ([]*regexp.Regexp, error) {
	var regexes []*regexp.Regexp
	var patternsExtendedList []string
	for i := range exclusionPatterns {
		pattern := exclusionPatterns[i]

		if !reflection.IsEmpty(pattern) {
			patternsExtendedList = append(patternsExtendedList, pattern, fmt.Sprintf(".*/%v/.*", pattern), fmt.Sprintf(".*%v%v%v.*", pathSeparator, pattern, pathSeparator))
		}
	}
	for i := range patternsExtendedList {
		r, err := regexp.Compile(patternsExtendedList[i])
		if err != nil {
			return nil, commonerrors.WrapErrorf(commonerrors.ErrInvalid, err, "could not compile pattern [%v]", patternsExtendedList[i])
		}
		regexes = append(regexes, r)
	}
	return regexes, nil
}

func IsPathExcludedFromPatterns(path string, pathSeparator rune, exclusionPatterns ...string) bool {
	regexes, err := NewExclusionRegexList(pathSeparator, exclusionPatterns...)
	if err != nil {
		return false
	}
	return IsPathExcluded(path, regexes...)
}

func IsPathExcluded(path string, exclusionPatterns ...*regexp.Regexp) bool {
	return slices.ContainsFunc(exclusionPatterns, func(pattern *regexp.Regexp) bool {
		return pattern.MatchString(path)
	})
}

// ExcludeAll excludes files
func ExcludeAll(files []string, exclusionPatterns ...string) ([]string, error) {
	return globalFileSystem.ExcludeAll(files, exclusionPatterns...)
}

func (fs *VFS) ExcludeAll(files []string, exclusionPatterns ...string) ([]string, error) {
	regexes, err := NewExclusionRegexList(fs.PathSeparator(), exclusionPatterns...)
	if err != nil {
		return nil, err
	}
	return ExcludeFiles(files, regexes)
}
