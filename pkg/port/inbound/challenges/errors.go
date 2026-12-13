// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package challenges

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrInvalidAction signals that the challenge action is empty or invalid.
	ErrInvalidAction = errors.New(
		errors.ErrValidation,
		"invalid action",
		"INVALID_ACTION",
	)

	// ErrInvalidResource signals that the challenge resource is empty or invalid.
	ErrInvalidResource = errors.New(
		errors.ErrValidation,
		"invalid resource",
		"INVALID_RESOURCE",
	)

	// ErrInvalidNotificationTemplateID signals a missing or invalid template ID.
	ErrInvalidNotificationTemplateID = errors.New(
		errors.ErrValidation,
		"invalid notification template id",
		"INVALID_NOTIFICATION_TEMPLATE_ID",
	)

	// ErrInvalidTTLChallenge signals an invalid challenge lifetime.
	ErrInvalidTTLChallenge = errors.New(
		errors.ErrValidation,
		"invalid ttl challenge",
		"INVALID_TTL_CHALLENGE",
	)

	// ErrInvalidTTLConfirmed signals an invalid confirmation lifetime.
	ErrInvalidTTLConfirmed = errors.New(
		errors.ErrValidation,
		"invalid ttl confirmed",
		"INVALID_TTL_CONFIRMED",
	)

	// ErrInvalidMaxAttemptsVerify signals an invalid verification attempt limit.
	ErrInvalidMaxAttemptsVerify = errors.New(
		errors.ErrValidation,
		"invalid max attempts verify",
		"INVALID_MAX_ATTEMPTS_VERIFY",
	)

	// ErrInvalidMaxAttemptsResend signals an invalid resend attempt limit.
	ErrInvalidMaxAttemptsResend = errors.New(
		errors.ErrValidation,
		"invalid max attempts resend",
		"INVALID_MAX_ATTEMPTS_RESEND",
	)

	// ErrResendAttemptsExceeded signals that the resend limit has been reached.
	ErrResendAttemptsExceeded = errors.New(
		errors.ErrFailedPrecondition,
		"resend attempts exceeded",
		"RESEND_ATTEMPTS_EXCEEDED",
	)

	// ErrVerifyAttemptsExceeded signals that the verification limit has been reached.
	ErrVerifyAttemptsExceeded = errors.New(
		errors.ErrFailedPrecondition,
		"verify attempts exceeded",
		"VERIFY_ATTEMPTS_EXCEEDED",
	)

	// ErrInvalidStatus signals that the challenge is in an invalid state.
	ErrInvalidStatus = errors.New(
		errors.ErrFailedPrecondition,
		"invalid status",
		"INVALID_STATUS",
	)

	// ErrAlreadyExists signals that the challenge is already exists.
	ErrAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"already exists",
		"ALREADY_EXISTS",
	)

	// ErrInvalidCode signals that the provided verification code is invalid.
	ErrInvalidCode = errors.New(
		errors.ErrValidation,
		"invalid code",
		"INVALID_CODE",
	)
)
