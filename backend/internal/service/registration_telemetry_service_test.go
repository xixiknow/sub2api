package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type stubRegTelemetryRepo struct {
	events []*RegistrationTelemetryEvent
}

func (r *stubRegTelemetryRepo) Insert(_ context.Context, ev *RegistrationTelemetryEvent) error {
	r.events = append(r.events, ev)
	return nil
}

func (r *stubRegTelemetryRepo) List(_ context.Context, _ RegistrationTelemetryFilter, _ pagination.PaginationParams) ([]RegistrationTelemetryEvent, *pagination.PaginationResult, error) {
	out := make([]RegistrationTelemetryEvent, 0, len(r.events))
	for _, ev := range r.events {
		out = append(out, *ev)
	}
	return out, &pagination.PaginationResult{Total: int64(len(out)), Page: 1, PageSize: 20}, nil
}

func TestRegistrationTelemetryService_ClientAndServerEvents(t *testing.T) {
	repo := &stubRegTelemetryRepo{}
	svc := NewRegistrationTelemetryService(repo)
	ctx := context.Background()

	// Rejects unknown client event names
	require.False(t, svc.RecordClientEvent(ctx, RegistrationTelemetryClientInput{
		FlowID:    "flow-1",
		EventName: "arbitrary_event",
	}))
	require.Empty(t, repo.events)

	// Accepts allowed funnel client events
	require.True(t, svc.RecordClientEvent(ctx, RegistrationTelemetryClientInput{
		FlowID:        "flow-1",
		EventName:     RegTelemetryEventPageReady,
		EntryType:     "email",
		InviteCode:    "INV123",
		BrowserFPHash: "fp-hash-abc",
		ClientIP:      "203.0.113.10",
	}))
	require.Len(t, repo.events, 1)
	require.Equal(t, RegTelemetrySourceClient, repo.events[0].Source)

	// Server event hashes email instead of storing plaintext
	uid := int64(42)
	okFlag := true
	svc.RecordServerEvent(ctx, RegistrationTelemetryServerInput{
		FlowID:          "flow-1",
		EventName:       RegTelemetryEventRegisterSuccess,
		EntryType:       "email",
		UserID:          &uid,
		Email:           "Test@Example.com",
		CaptchaVerified: &okFlag,
		EmailVerified:   &okFlag,
		Outcome:         "ok",
	})
	require.Len(t, repo.events, 2)
	require.NotNil(t, repo.events[1].EmailHash)
	require.NotContains(t, *repo.events[1].EmailHash, "Example.com")
	require.Equal(t, HashRegistrationEmail("test@example.com"), *repo.events[1].EmailHash)
}
