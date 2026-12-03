package main

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
)

func TestHealthAuthenticationAndControlledRecovery(t *testing.T) {
	cfg := options()
	cfg.Drivers = []db.Driver{sqlite.Driver}
	client := laraveltest.New(t, cfg,
		laraveltest.Env(map[string]string{
			"DATABASE_URL":                "sqlite::memory:",
			"APP_ENV":                     "production",
			"APP_URL":                     "http://example.com",
			"OH_DEAR_HEALTH_CHECK_SECRET": "proof-test-secret",
		}),
		laraveltest.RefreshDatabase,
	)
	client.Get("/").AssertOK().AssertJSONPath("schedule_monitor", "v0.1.0")
	client.Get("/oh-dear-health-check-results").AssertStatus(403)
	client.WithHeader("oh-dear-health-check-secret", "wrong").Get("/oh-dear-health-check-results").AssertStatus(403)
	client.WithHeader("oh-dear-health-check-secret", "proof-test-secret").Get("/oh-dear-health-check-results").
		AssertOK().AssertJSONPath("checkResults.0.status", "ok").AssertJSONPath("checkResults.3.status", "ok")
	client.Command("proof:control health failed").AssertSuccessful()
	client.WithHeader("oh-dear-health-check-secret", "proof-test-secret").Get("/oh-dear-health-check-results").
		AssertOK().AssertJSONPath("checkResults.3.status", "failed").AssertJSONPath("checkResults.3.shortSummary", "Intentional Go proof health failure")
	client.Command("proof:control health ok").AssertSuccessful()
	client.WithHeader("oh-dear-health-check-secret", "proof-test-secret").Get("/oh-dear-health-check-results").
		AssertOK().AssertJSONPath("checkResults.3.status", "ok")
	client.Command("proof:control schedule late").AssertSuccessful()
	client.AssertDatabaseHas("proof_controls", db.Values{"name": "schedule", "mode": "late"})
	client.Command("proof:control schedule ok").AssertSuccessful()
	client.AssertDatabaseHas("proof_controls", db.Values{"name": "schedule", "mode": "ok"})
}
