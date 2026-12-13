//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package redis

import (
	"github.com/google/wire"
	"go.microcore.dev/challenge-service/pkg/port/outbound/challenges/repository"
	"go.microcore.dev/runtime/db/redis"
)

type (
	Options struct {
		RedisManager redis.Manager
	}
)

func Init(opts *Options) (repository.Repository, error) {
	wire.Build(
		newAdapter,
	)
	return nil, nil
}

func newAdapter(
	opts *Options,
) repository.Repository {
	return NewAdapter(
		&AdapterConfig{
			RedisManager: opts.RedisManager,
		},
	)
}
