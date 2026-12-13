// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"
	"time"

	"go.microcore.dev/challenge-service/pkg/domain"
)

type (
	// Repository defines the challenge persistence contract.
	Repository interface {
		SetChallenge(
			ctx context.Context,
			challenge *domain.Challenge,
		) error

		GetChallenge(
			ctx context.Context,
			id string,
		) (*domain.Challenge, error)

		DeleteChallenge(
			ctx context.Context,
			id string,
		) error

		UpdateChallenge(
			ctx context.Context,
			id string,
			fn func(*domain.Challenge) error,
		) error

		SetChallengeTTL(
			ctx context.Context,
			id string,
			ttl time.Duration,
		) error

		IdempotencyChallenge(
			ctx context.Context,
			action string,
			resource string,
		) (*domain.Challenge, error)

		DeleteIdempotencyChallenge(
			ctx context.Context,
			action string,
			resource string,
		) error
	}
)
