// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

// ErrChallengeNotFound is returned when the requested challenge does not exist.
var ErrChallengeNotFound = errors.New(
	errors.ErrNotFound,
	"challenge not found",
	"CHALLENGE_NOT_FOUND",
)
