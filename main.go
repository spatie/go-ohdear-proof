package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	health "github.com/spatie/laravel-health-go"
	schedulemonitor "github.com/spatie/laravel-schedule-monitor-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/routing"
	"go.laravel.com/schedule"
	"go.laravel.com/web"
)

func main() {
	laravel.Run(options())
}

func options() laravel.Options {
	return laravel.Options{
		Drivers: []db.Driver{postgres.Driver},
		Packages: []laravel.Package{
			schedulemonitor.New(func(c *schedulemonitor.Config) { c.Grace = time.Minute }),
			health.New(func(c *health.Config) {
				c.OhDearPath = "/oh-dear-health-check-results"
				c.NotificationsEnabled = false
				c.Checks = []health.Registration{
					health.Register("Database", health.DatabaseCheck{}),
					health.Register("Cache", health.CacheCheck{}),
					health.Register("Environment", health.EnvironmentCheck{Expected: "production"}),
					health.Register("ControlledProbe", health.CheckFunc(controlledHealth)),
				}
			}),
		},
		Migrations: []db.Migration{{Name: "2026_12_03_000001_create_proof_controls", Run: func(ctx context.Context) error {
			_, err := db.From(ctx).Exec(ctx, "CREATE TABLE proof_controls (name VARCHAR(40) PRIMARY KEY, mode VARCHAR(20) NOT NULL)")
			return err
		}}},
		Commands: []laravel.Command{&controlCommand{}},
		Schedule: defineSchedule,
		Routes: laravel.Routes{Health: "/up", Bare: func(r *routing.Router, _ *config.Config) {
			r.Get("/", func(*web.Request) *web.Response {
				return web.JSON(map[string]string{"app": "Spatie Go Oh Dear proof", "health": "v0.1.0", "schedule_monitor": "v0.1.0"})
			})
		}},
	}
}

func mode(ctx context.Context, name string) (string, error) {
	rows, err := db.From(ctx).Select[struct {
		Mode string `json:"mode"`
	}](ctx, "SELECT mode FROM proof_controls WHERE name = ?", name)
	if err != nil || len(rows) == 0 {
		return "ok", err
	}
	return rows[0].Mode, nil
}

func defineSchedule(_ context.Context, s *schedule.Schedule) {
	s.Call("go-proof-success", func(ctx context.Context) error {
		slog.InfoContext(ctx, "Go proof successful scheduled task completed")
		return nil
	}).EveryMinute()
	s.Call("go-proof-controlled", func(ctx context.Context) error {
		value, err := mode(ctx, "schedule")
		if err != nil {
			return err
		}
		if value == "failed" {
			return errors.New("Intentional Go proof scheduled task failure")
		}
		slog.InfoContext(ctx, "Go proof controlled scheduled task completed")
		return nil
	}).EveryMinute().Skip(func(ctx context.Context) (bool, error) {
		value, err := mode(ctx, "schedule")
		return value == "late", err
	})
}

func controlledHealth(ctx context.Context) (health.Result, error) {
	value, err := mode(ctx, "health")
	if err != nil {
		return health.Result{}, err
	}
	result := health.Result{Status: health.OK, ShortSummary: "Go proof probe is healthy", Meta: map[string]any{"proof": "laravel-health-go v0.1.0", "mode": value}}
	if value == "failed" {
		result.Status = health.Failed
		result.ShortSummary = "Intentional Go proof health failure"
		result.NotificationMessage = "Controlled failure to verify Oh Dear receives Laravel Go health results"
	}
	return result, nil
}

type controlCommand struct{}

func (*controlCommand) Name() string { return "proof:control" }
func (*controlCommand) Description() string {
	return "Set a proof control: schedule or health, then ok, failed or late"
}
func (*controlCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "CONTROL", Required: true},
		{Name: "MODE", Required: true},
	}
}
func (*controlCommand) Run(ctx context.Context, c *console.Console) error {
	if len(c.Args) != 2 || (c.Args[0] != "schedule" && c.Args[0] != "health") || (c.Args[1] != "ok" && c.Args[1] != "failed" && c.Args[1] != "late") {
		return fmt.Errorf("usage: proof:control schedule|health ok|failed|late")
	}
	_, err := db.From(ctx).Exec(ctx, "INSERT INTO proof_controls (name, mode) VALUES (?, ?) ON CONFLICT (name) DO UPDATE SET mode = EXCLUDED.mode", c.Args[0], c.Args[1])
	if err == nil {
		c.Successf("%s control set to %s", c.Args[0], c.Args[1])
	}
	return err
}
