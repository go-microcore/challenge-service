// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"
)

type (
	// Challenge is a challenge entity with verification and notification metadata.
	Challenge struct {
		ID             string
		Code           uint32
		Action         string
		Resource       string
		Payload        []byte
		Notification   ChallengeNotification
		TTL            ChallengeTTL
		VerifyAttempts ChallengeVerifyAttempts
		ResendAttempts ChallengeResendAttempts
		Status         ChallengeStatus
		Idempotency    bool
	}

	// ChallengeNotification contains the template and delivery targets for a challenge.
	ChallengeNotification struct {
		TemplateID   string
		Variables    map[string]any
		Destinations ChallengeNotificationDestinations
	}

	// ChallengeNotificationDestinations stores delivery channels for challenge messages.
	ChallengeNotificationDestinations struct {
		Email    *ChallengeNotificationDestinationsEmail
		Telegram *ChallengeNotificationDestinationsTelegram
	}

	// ChallengeNotificationDestinationsEmail holds the email destination for a challenge.
	ChallengeNotificationDestinationsEmail struct {
		ToEmail string
	}

	// ChallengeNotificationDestinationsTelegram holds the Telegram destination for a challenge.
	ChallengeNotificationDestinationsTelegram struct {
		ChatID int64
	}

	// ChallengeTTL stores the challenge validity windows for creation and confirmation.
	ChallengeTTL struct {
		Challenge time.Duration
		Confirmed time.Duration
	}

	// ChallengeVerifyAttempts tracks verification attempts and the limit.
	ChallengeVerifyAttempts struct {
		Max     uint32
		Current uint32
	}

	// ChallengeResendAttempts tracks resend attempts and the limit.
	ChallengeResendAttempts struct {
		Max     uint32
		Current uint32
	}

	// ChallengeStatus defines the lifecycle state of a challenge.
	ChallengeStatus string
)

const (
	// ChallengeStatusPending marks a challenge waiting for verification.
	ChallengeStatusPending ChallengeStatus = "CHALLENGE_STATUS_PENDING"
	// ChallengeStatusConfirmed marks a challenge that has been verified.
	ChallengeStatusConfirmed ChallengeStatus = "CHALLENGE_STATUS_CONFIRMED"
)
