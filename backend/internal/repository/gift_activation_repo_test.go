//go:build unit

package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/pkg/qqbot"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestGiftActivationRepo_RedeemBlocksOldAccountBoundQQEvenAfterUnbind(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftActivationRepository(db)
	startAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	cfg := service.CampaignActivationConfig{
		Enabled:               true,
		CampaignStartAt:       &startAt,
		ActivationWindowHours: 72,
	}

	mock.ExpectBegin()
	mock.ExpectQuery("DELETE FROM gift_activation_codes").
		WithArgs("APP1", "CODEHASH", now).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow(int64(20)))
	mock.ExpectQuery("SELECT email, status, created_at FROM users").
		WithArgs(int64(20)).
		WillReturnRows(sqlmock.NewRows([]string{"email", "status", "created_at"}).
			AddRow("new@example.com", service.StatusActive, startAt.Add(2*time.Hour)))
	// Binding history shows this QQ previously bound an old user (< startAt), even if unbound later.
	mock.ExpectQuery("FROM qqbot_binding_history").
		WithArgs("APP1", "QQ_OLD_USER", "UNION_1", startAt).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectRollback()

	_, err = repo.RedeemActivationCode(context.Background(), service.GiftActivationRedeemParams{
		AppID:       "APP1",
		CodeHash:    "CODEHASH",
		Scene:       qqbot.SceneGroup,
		GroupOpenID: "G1",
		QQOpenID:    "QQ_OLD_USER",
		UnionOpenID: "UNION_1",
		Config:      cfg,
		Now:         now,
	})
	require.ErrorIs(t, err, service.ErrGiftActivationOldQQBlocked)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftActivationRepo_RedeemConcurrentUniqueViolationReturnsQQAlreadyUsed(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftActivationRepository(db)
	startAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	cfg := service.CampaignActivationConfig{
		Enabled:               true,
		CampaignStartAt:       &startAt,
		ActivationWindowHours: 72,
		RuleVersion:           "v1",
	}

	mock.ExpectBegin()
	mock.ExpectQuery("DELETE FROM gift_activation_codes").
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow(int64(21)))
	mock.ExpectQuery("SELECT email, status, created_at FROM users").
		WillReturnRows(sqlmock.NewRows([]string{"email", "status", "created_at"}).
			AddRow("race@example.com", service.StatusActive, startAt.Add(time.Hour)))
	mock.ExpectQuery("FROM qqbot_binding_history").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("SELECT openid FROM qqbot_bindings").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("SELECT ua.inviter_id").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("SELECT provider_key, provider_subject").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO gift_newcomer_activations").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT id, status, window_expires_at, inviter_user_id").
		WillReturnRows(sqlmock.NewRows([]string{"id", "status", "window_expires_at", "inviter_user_id"}).
			AddRow(int64(50), service.GiftActivationStatusPendingActivation, now.Add(48*time.Hour), nil))
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM gift_newcomer_activations").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	// Concurrent transaction beat us to commit the same (app_id, qq_openid): PostgreSQL 23505 fires.
	mock.ExpectExec("UPDATE gift_newcomer_activations").
		WillReturnError(&pq.Error{Code: "23505", Constraint: "uq_gift_newcomer_activations_app_qq"})
	mock.ExpectRollback()

	_, err = repo.RedeemActivationCode(context.Background(), service.GiftActivationRedeemParams{
		AppID:       "APP1",
		CodeHash:    "CODEHASH",
		Scene:       qqbot.SceneGroup,
		GroupOpenID: "G1",
		QQOpenID:    "QQ_RACE",
		Config:      cfg,
		Now:         now,
	})
	require.ErrorIs(t, err, service.ErrGiftActivationQQAlreadyUsed)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGiftActivationRepo_ExpireTimedOut72hAndAppealLimit(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := NewGiftActivationRepository(db)
	now := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)

	// 1. 72h timeout sweep marks elapsed pending_activation / pending_captcha as expired and logs event.
	mock.ExpectBegin()
	mock.ExpectQuery("UPDATE gift_newcomer_activations").
		WithArgs(service.GiftActivationStatusExpired, now, service.GiftActivationStatusPendingActivation, service.GiftActivationStatusPendingCaptcha).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id"}).AddRow(int64(7), int64(77)))
	mock.ExpectExec("INSERT INTO gift_activation_events").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	n, err := repo.ExpireTimedOut(context.Background(), now)
	require.NoError(t, err)
	require.Equal(t, int64(1), n)

	// 2. Second appeal attempt must be rejected (max 1 appeal per activation).
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, status, appeal_status").
		WithArgs(int64(77)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "status", "appeal_status"}).
			AddRow(int64(7), service.GiftActivationStatusRejected, service.GiftAppealStatusRejected))
	mock.ExpectRollback()

	_, err = repo.SubmitAppeal(context.Background(), 77, "second try", now)
	require.ErrorIs(t, err, service.ErrGiftActivationAppealLimitReached)

	// 3. Replayed secondary captcha fingerprint triggers ErrGiftActivationCaptchaReplayed.
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, status, window_expires_at, risk_facts").
		WithArgs(int64(88)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "status", "window_expires_at", "risk_facts"}).
			AddRow(int64(8), service.GiftActivationStatusPendingCaptcha, now.Add(time.Hour), []byte(`{}`)))
	mock.ExpectExec("UPDATE gift_newcomer_activations").
		WillReturnError(&pq.Error{Code: "23505", Constraint: "uq_gift_newcomer_activations_captcha_fp"})
	mock.ExpectRollback()

	_, err = repo.CompleteSecondaryCaptcha(context.Background(), 88, "dup-fp", now)
	require.ErrorIs(t, err, service.ErrGiftActivationCaptchaReplayed)

	require.NoError(t, mock.ExpectationsWereMet())
}
