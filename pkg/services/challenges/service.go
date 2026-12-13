// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package challenges

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.microcore.dev/challenge-service/pkg/domain"
	"go.microcore.dev/challenge-service/pkg/port/inbound/challenges"
	"go.microcore.dev/challenge-service/pkg/port/outbound/challenges/repository"
	notificationservicev1 "go.microcore.dev/notification-contract/gen/microcore/notification/service/v1"
	"go.microcore.dev/runtime/messaging"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	codeRange = 900000
	codeMin   = 100000

	notificationServiceName = "Notification"
)

type (
	// ServiceConfig contains the challenge service dependencies.
	ServiceConfig struct {
		Repository   repository.Repository
		Messaging    messaging.Manager
		ServiceToken string
	}

	service struct {
		repository   repository.Repository
		messaging    messaging.Manager
		serviceToken string
	}
)

// NewService creates a new instance of the service.
func NewService(config *ServiceConfig) challenges.Challenges {
	return &service{
		repository:   config.Repository,
		messaging:    config.Messaging,
		serviceToken: config.ServiceToken,
	}
}

// CreateChallenge creates and dispatches a new challenge.
func (s *service) CreateChallenge(
	ctx context.Context,
	data challenges.CreateChallengeData,
) (*domain.Challenge, error) {
	// Validation
	if strings.TrimSpace(data.Action) == "" {
		return nil, challenges.ErrInvalidAction
	}

	if strings.TrimSpace(data.Resource) == "" {
		return nil, challenges.ErrInvalidResource
	}

	if data.Idempotency {
		challenge, err := s.repository.IdempotencyChallenge(
			ctx,
			data.Action,
			data.Resource,
		)
		if err != nil {
			return nil, fmt.Errorf("idempotency challenge: %w", err)
		}

		if challenge != nil {
			return challenge, nil
		}
	}

	if strings.TrimSpace(data.Notification.TemplateID) == "" {
		return nil, challenges.ErrInvalidNotificationTemplateID
	}

	if data.TTL.Challenge == 0 {
		return nil, challenges.ErrInvalidTTLChallenge
	}

	if data.TTL.Confirmed == 0 {
		return nil, challenges.ErrInvalidTTLConfirmed
	}

	if data.MaxAttempts.Verify == 0 {
		return nil, challenges.ErrInvalidMaxAttemptsVerify
	}

	if data.MaxAttempts.Resend == 0 {
		return nil, challenges.ErrInvalidMaxAttemptsResend
	}

	// Gen id
	id := uuid.New().String()

	// Gen code
	n, err := rand.Int(rand.Reader, big.NewInt(codeRange))
	if err != nil {
		return nil, fmt.Errorf("rand int: %w", err)
	}

	code := uint32(n.Int64() + codeMin) //nolint:gosec // codeRange guarantees the value fits uint32

	// Set code variable
	data.Notification.Variables["code"] = code

	// Set notification destinations
	dst := domain.ChallengeNotificationDestinations{}

	if data.Notification.Destinations.Email != nil {
		dst.Email = &domain.ChallengeNotificationDestinationsEmail{
			ToEmail: data.Notification.Destinations.Email.ToEmail,
		}
	}

	if data.Notification.Destinations.Telegram != nil {
		dst.Telegram = &domain.ChallengeNotificationDestinationsTelegram{
			ChatID: data.Notification.Destinations.Telegram.ChatID,
		}
	}

	// Create challenge
	challenge := &domain.Challenge{
		ID:       id,
		Code:     code,
		Action:   data.Action,
		Resource: data.Resource,
		Payload:  data.Payload,
		Notification: domain.ChallengeNotification{
			TemplateID:   data.Notification.TemplateID,
			Variables:    data.Notification.Variables,
			Destinations: dst,
		},
		TTL: domain.ChallengeTTL{
			Challenge: data.TTL.Challenge,
			Confirmed: data.TTL.Confirmed,
		},
		VerifyAttempts: domain.ChallengeVerifyAttempts{
			Max:     data.MaxAttempts.Verify,
			Current: 0,
		},
		ResendAttempts: domain.ChallengeResendAttempts{
			Max:     data.MaxAttempts.Resend,
			Current: 0,
		},
		Status:      domain.ChallengeStatusPending,
		Idempotency: data.Idempotency,
	}

	// Set challenge
	if err := s.repository.SetChallenge(
		ctx,
		challenge,
	); err != nil {
		return nil, fmt.Errorf("set challenge: %w", err)
	}

	// Send code
	if err := s.sendCode(ctx, challenge); err != nil {
		return nil, fmt.Errorf("send code: %w", err)
	}

	return challenge, nil
}

// ResendChallenge sends a new verification code for the given challenge.
func (s *service) ResendChallenge(
	ctx context.Context,
	id string,
) error {
	// Get challenge
	challenge, err := s.repository.GetChallenge(ctx, id)
	if err != nil {
		return fmt.Errorf("get challenge: %w", err)
	}

	// Check status
	if challenge.Status == domain.ChallengeStatusConfirmed {
		return challenges.ErrAlreadyExists
	}

	// Check resend attempts
	if challenge.ResendAttempts.Current >= challenge.ResendAttempts.Max {
		return challenges.ErrResendAttemptsExceeded
	}

	// Update resend attempts
	if err := s.repository.UpdateChallenge(
		ctx,
		id,
		func(c *domain.Challenge) error {
			c.ResendAttempts.Current++
			return nil
		},
	); err != nil {
		return fmt.Errorf("update resend attempts: %w", err)
	}

	// Send code
	if err := s.sendCode(ctx, challenge); err != nil {
		return fmt.Errorf("send code: %w", err)
	}

	return nil
}

// VerifyChallenge validates the supplied code against a stored challenge.
func (s *service) VerifyChallenge(
	ctx context.Context,
	id string,
	code uint32,
) error {
	// Get challenge
	challenge, err := s.repository.GetChallenge(ctx, id)
	if err != nil {
		return fmt.Errorf("get challenge: %w", err)
	}

	// Check status
	if challenge.Status == domain.ChallengeStatusConfirmed {
		return challenges.ErrAlreadyExists
	}

	// Check verify attempts
	if challenge.VerifyAttempts.Current >= challenge.VerifyAttempts.Max {
		return challenges.ErrVerifyAttemptsExceeded
	}

	// Update verify attempts
	if err := s.repository.UpdateChallenge(
		ctx,
		id,
		func(c *domain.Challenge) error {
			c.VerifyAttempts.Current++
			return nil
		},
	); err != nil {
		return fmt.Errorf("update verify attempts: %w", err)
	}

	// Check code
	if code != challenge.Code {
		return challenges.ErrInvalidCode
	}

	// Update status
	if err := s.repository.UpdateChallenge(
		ctx,
		id,
		func(c *domain.Challenge) error {
			c.Status = domain.ChallengeStatusConfirmed
			return nil
		},
	); err != nil {
		return fmt.Errorf("update status: %w", err)
	}

	// Set TTL
	if err := s.repository.SetChallengeTTL(
		ctx,
		id,
		challenge.TTL.Confirmed,
	); err != nil {
		return fmt.Errorf("set ttl: %w", err)
	}

	// Delete idempotency key
	if err := s.repository.DeleteIdempotencyChallenge(
		ctx,
		challenge.Action,
		challenge.Resource,
	); err != nil {
		return fmt.Errorf("delete idempotency key: %w", err)
	}

	return nil
}

// ConsumeChallenge returns the confirmed challenge payload for downstream use.
func (s *service) ConsumeChallenge(
	ctx context.Context,
	id string,
) (*domain.Challenge, error) {
	// Get challenge
	challenge, err := s.repository.GetChallenge(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get challenge: %w", err)
	}

	// Check status
	if challenge.Status != domain.ChallengeStatusConfirmed {
		return nil, challenges.ErrInvalidStatus
	}

	return challenge, nil
}

func (s *service) sendCode(
	ctx context.Context,
	challenge *domain.Challenge,
) error {
	variables, err := structpb.NewStruct(challenge.Notification.Variables)
	if err != nil {
		return fmt.Errorf("map variables: %w", err)
	}

	scheduled := timestamppb.New(time.Now())

	headers := messaging.Headers{
		"authorization": "Bearer " + s.serviceToken,
	}

	if challenge.Notification.Destinations.Email != nil {
		if err := s.messaging.Publish(
			ctx,
			notificationServiceName,
			messaging.Message{
				Descriptor: messaging.Descriptor{
					Namespace: "Delivery",
					Resource:  "Email",
					Action:    "Send",
				},
				Headers: headers,
				Body: &notificationservicev1.SendEmailRequest{
					Id:         uuid.New().String(),
					TemplateId: challenge.Notification.TemplateID,
					ToEmail:    challenge.Notification.Destinations.Email.ToEmail,
					Variables:  variables,
					Metadata:   nil,
					Scheduled:  scheduled,
				},
			},
		); err != nil {
			return fmt.Errorf("send email: %w", err)
		}
	}

	if challenge.Notification.Destinations.Telegram != nil {
		if err := s.messaging.Publish(
			ctx,
			notificationServiceName,
			messaging.Message{
				Descriptor: messaging.Descriptor{
					Namespace: "Delivery",
					Resource:  "Telegram",
					Action:    "Send",
				},
				Headers: headers,
				Body: &notificationservicev1.SendTelegramRequest{
					Id:         uuid.New().String(),
					TemplateId: challenge.Notification.TemplateID,
					ChatId:     challenge.Notification.Destinations.Telegram.ChatID,
					Variables:  variables,
					Metadata:   nil,
					Scheduled:  scheduled,
				},
			},
		); err != nil {
			return fmt.Errorf("send telegram: %w", err)
		}
	}

	return nil
}
