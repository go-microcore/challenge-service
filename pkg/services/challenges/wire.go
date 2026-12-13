//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package challenges

import (
	"github.com/google/wire"
	"go.microcore.dev/challenge-service/pkg/port/inbound/challenges"
	"go.microcore.dev/challenge-service/pkg/port/outbound/challenges/repository"
	"go.microcore.dev/runtime/messaging"
)

type (
	Options struct {
		Repository   repository.Repository
		Messaging    messaging.Manager
		ServiceToken string
	}
)

func Init(opts *Options) (challenges.Challenges, error) {
	wire.Build(
		newService,
	)
	return nil, nil
}

func newService(
	opts *Options,
) challenges.Challenges {
	return NewService(
		&ServiceConfig{
			Repository:   opts.Repository,
			Messaging:    opts.Messaging,
			ServiceToken: opts.ServiceToken,
		},
	)
}
