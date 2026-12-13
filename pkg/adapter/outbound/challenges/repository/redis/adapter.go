// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.microcore.dev/challenge-service/pkg/domain"
	"go.microcore.dev/challenge-service/pkg/port/outbound/challenges/repository"
	"go.microcore.dev/runtime/db/redis"
)

type (
	// AdapterConfig contains the Redis challenge repository configuration.
	AdapterConfig struct {
		RedisManager redis.Manager
	}

	adapter struct {
		redisManager redis.Manager
	}
)

// NewAdapter creates a new instance of the adapter.
func NewAdapter(config *AdapterConfig) repository.Repository {
	return &adapter{
		redisManager: config.RedisManager,
	}
}

func (a *adapter) SetChallenge(
	ctx context.Context,
	challenge *domain.Challenge,
) error {
	//nolint:musttag // domain model is serialized without explicit JSON tags
	bytes, err := json.Marshal(challenge)
	if err != nil {
		return fmt.Errorf("json marshal: %w", err)
	}

	if err = a.redisManager.Client().Set(
		ctx,
		a.idKey(challenge.ID),
		bytes,
		challenge.TTL.Challenge,
	).Err(); err != nil {
		return fmt.Errorf("redis set id: %w", err)
	}

	if challenge.Idempotency {
		if err = a.redisManager.Client().Set(
			ctx,
			a.idempotencyKey(challenge.Action, challenge.Resource),
			challenge.ID,
			challenge.TTL.Challenge,
		).Err(); err != nil {
			return fmt.Errorf("redis set idempotency: %w", err)
		}
	}

	return nil
}

func (a *adapter) GetChallenge(
	ctx context.Context,
	id string,
) (*domain.Challenge, error) {
	data, err := a.redisManager.Client().Get(
		ctx,
		a.idKey(id),
	).Result()
	if errors.Is(err, redis.Nil) {
		return nil, repository.ErrChallengeNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("redis get: %w", err)
	}

	var challenge domain.Challenge
	//nolint:musttag // domain model is deserialized without explicit JSON tags
	if err := json.Unmarshal([]byte(data), &challenge); err != nil {
		return nil, fmt.Errorf("json unmarshal: %w", err)
	}

	return &challenge, nil
}

func (a *adapter) DeleteChallenge(
	ctx context.Context,
	id string,
) error {
	challenge, err := a.GetChallenge(ctx, id)
	if err != nil {
		return fmt.Errorf("get challenge: %w", err)
	}

	if err := a.redisManager.Client().Del(
		ctx,
		a.idKey(id),
	).Err(); err != nil {
		return fmt.Errorf("redis id delete: %w", err)
	}

	if challenge.Idempotency {
		if err := a.redisManager.Client().Del(
			ctx,
			a.idempotencyKey(challenge.Action, challenge.Resource),
		).Err(); err != nil {
			return fmt.Errorf("redis idempotency delete: %w", err)
		}
	}

	return nil
}

func (a *adapter) UpdateChallenge(
	ctx context.Context,
	id string,
	update func(*domain.Challenge) error,
) error {
	challenge, err := a.GetChallenge(ctx, id)
	if err != nil {
		return fmt.Errorf("get challenge: %w", err)
	}

	if err := update(challenge); err != nil {
		return fmt.Errorf("update challenge: %w", err)
	}

	return a.SetChallenge(ctx, challenge)
}

func (a *adapter) SetChallengeTTL(
	ctx context.Context,
	id string,
	ttl time.Duration,
) error {
	challenge, err := a.GetChallenge(ctx, id)
	if err != nil {
		return fmt.Errorf("get challenge: %w", err)
	}

	if err := a.redisManager.Client().Expire(
		ctx,
		a.idKey(id),
		ttl,
	).Err(); err != nil {
		return fmt.Errorf("redis id expire: %w", err)
	}

	if challenge.Idempotency {
		if err := a.redisManager.Client().Expire(
			ctx,
			a.idempotencyKey(challenge.Action, challenge.Resource),
			ttl,
		).Err(); err != nil {
			return fmt.Errorf("redis idempotency expire: %w", err)
		}
	}

	return nil
}

func (a *adapter) IdempotencyChallenge(
	ctx context.Context,
	action string,
	resource string,
) (*domain.Challenge, error) {
	id, err := a.redisManager.Client().Get(
		ctx,
		a.idempotencyKey(action, resource),
	).Result()
	if errors.Is(err, redis.Nil) {
		//nolint:nilnil // nil challenge with nil error means challenge does not exist.
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("redis get: %w", err)
	}

	return a.GetChallenge(ctx, id)
}

func (a *adapter) DeleteIdempotencyChallenge(
	ctx context.Context,
	action string,
	resource string,
) error {
	if err := a.redisManager.Client().Del(
		ctx,
		a.idempotencyKey(action, resource),
	).Err(); err != nil {
		return fmt.Errorf("redis del: %w", err)
	}

	return nil
}

func (a *adapter) idKey(id string) string {
	return "challenge:id:" + id
}

func (a *adapter) idempotencyKey(
	action string,
	resource string,
) string {
	return "challenge:idempotency:" + action + ":" + resource
}
