// Copyright (C) 2020-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package fetch

import "context"

//go:generate go tool mockgen -destination=../mocks/mock_$GOPACKAGE.go -package=mocks github.com/ARM-software/golang-utils/utils/$GOPACKAGE IFetcher,IRequest
//go:generate go tool mockgen -destination=./mocks/mock_$GOPACKAGE.go -package=mocks github.com/ARM-software/golang-utils/utils/$GOPACKAGE IFetcher,IRequest

// IRequest identifies a single resource. Validate checks its fields without I/O.
type IRequest interface {
	Kind() RequestKind
	Validate() error
}

// IFetcher retrieves a single file without modifying the request.
// On success the caller owns the result and must close its content.
type IFetcher interface {
	Fetch(context.Context, IRequest, ...FetchOption) (*Result, error)
}
