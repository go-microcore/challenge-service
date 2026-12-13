// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package challenges

import (
	"time"
)

type (
	// CreateChallengeData contains the input needed to create a challenge.
	CreateChallengeData struct {
		Action       string
		Resource     string
		Payload      []byte
		Notification ChallengeNotification
		TTL          ChallengeTTL
		MaxAttempts  ChallengeMaxAttempts
		Idempotency  bool
	}

	// ChallengeNotification contains notification settings for a challenge.
	ChallengeNotification struct {
		TemplateID   string
		Variables    map[string]any
		Destinations ChallengeNotificationDestinations
	}

	// ChallengeNotificationDestinations stores delivery channels for a challenge message.
	ChallengeNotificationDestinations struct {
		Email    *ChallengeNotificationDestinationsEmail
		Telegram *ChallengeNotificationDestinationsTelegram
	}

	// ChallengeNotificationDestinationsEmail holds the email destination.
	ChallengeNotificationDestinationsEmail struct {
		ToEmail string
	}

	// ChallengeNotificationDestinationsTelegram holds the Telegram destination.
	ChallengeNotificationDestinationsTelegram struct {
		ChatID int64
	}

	// ChallengeTTL stores the challenge validity windows.
	ChallengeTTL struct {
		Challenge time.Duration
		Confirmed time.Duration
	}

	// ChallengeMaxAttempts stores the allowed verification and resend attempts.
	ChallengeMaxAttempts struct {
		Verify uint32
		Resend uint32
	}
)
