package app

import (
	"context"
)

// shutdown drains active HTTP connections and closes infrastructure within the
// configured deadline. It intentionally does NOT return errors for individual
// close steps so that all cleanup always runs.
func (a *App) shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), a.cfg.Shutdown.Timeout)
	defer cancel()

	a.logger.Info("shutting down HTTP server",
		"timeout", a.cfg.Shutdown.Timeout.String(),
	)

	if err := a.server.Shutdown(ctx); err != nil {
		a.logger.Error("HTTP server shutdown error", "error", err)
	}

	a.logger.Info("closing infrastructure dependencies")
	closeDependencies(a.deps, a.logger)

	a.logger.Info("shutdown complete")
	return nil
}

// readinessProbe returns true if the server should start accepting traffic.
func (a *App) readinessProbe(ctx context.Context) bool {
	if err := a.deps.db.Ping(ctx); err != nil {
		a.logger.Warn("readiness: postgres unavailable", "error", err)
		return false
	}
	if err := a.deps.redis.Ping(ctx).Err(); err != nil {
		a.logger.Warn("readiness: redis unavailable", "error", err)
		return false
	}
	return true
}
