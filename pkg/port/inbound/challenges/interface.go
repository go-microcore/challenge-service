// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package challenges

import (
	"context"

	"go.microcore.dev/challenge-service/pkg/domain"
)

type (
	// Challenges defines the challenges service contract.
	Challenges interface {
		CreateChallenge(
			ctx context.Context,
			data CreateChallengeData,
		) (*domain.Challenge, error)

		ResendChallenge(
			ctx context.Context,
			id string,
		) error

		VerifyChallenge(
			ctx context.Context,
			id string,
			code uint32,
		) error

		ConsumeChallenge(
			ctx context.Context,
			id string,
		) (*domain.Challenge, error)
	}
)
