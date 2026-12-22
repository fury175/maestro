package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/fury175/maestro/backend/internal/apperrors"
	"github.com/fury175/maestro/backend/internal/auth"
	"github.com/fury175/maestro/backend/internal/credentials"
	"github.com/fury175/maestro/backend/internal/jobs"
	"github.com/fury175/maestro/backend/internal/logger"
	"github.com/fury175/maestro/backend/internal/workflows"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// statusCreated makes create endpoints answer 201 instead of huma's default 200.
func statusCreated(o *huma.Operation) { o.DefaultStatus = http.StatusCreated }

func (app *application) mount() http.Handler {
	// chi router
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(120 * time.Second))

	// huma
	humaConfig := huma.DefaultConfig("Backend Server", version)
	humaConfig.CreateHooks = nil
	humaConfig.DocsRenderer = huma.DocsRendererScalar
	humaConfig.Tags = []*huma.Tag{
		{Name: "ops"},
		{Name: "workflows"},
		{Name: "jobs"},
		{Name: "credentials"},
	}

	api := humachi.New(r, humaConfig)
	api.UseMiddleware(apperrors.Middleware)
	prefix := huma.NewGroup(api, "/api/v1")

	// every route below requires a verified JWT from the auth service
	protected := huma.NewGroup(prefix)
	protected.UseMiddleware(auth.AuthMiddleware(api))
	huma.Get(protected, "/health", app.healthCheckHandler, huma.OperationTags("ops"))

	// credentials
	credSvc := credentials.NewService(app.db.Queries(), app.db, app.cipher)
	credHandler := credentials.NewHandler(credSvc)
	huma.Post(protected, "/credentials", credHandler.CreateCredential, huma.OperationTags("credentials"), statusCreated)
	huma.Get(protected, "/credentials", credHandler.GetCredentials, huma.OperationTags("credentials"))
	huma.Get(protected, "/credentials/{id}", credHandler.GetCredential, huma.OperationTags("credentials"))
	huma.Put(protected, "/credentials/{id}", credHandler.UpdateCredential, huma.OperationTags("credentials"))
	huma.Delete(protected, "/credentials/{id}", credHandler.DeleteCredential, huma.OperationTags("credentials"))
	huma.Post(protected, "/credentials/{id}/restore", credHandler.RestoreCredential, huma.OperationTags("credentials"))

	// workflows
	wfHandler := workflows.NewHandler(workflows.NewService(app.db.Queries(), app.db))
	huma.Post(protected, "/workflows", wfHandler.CreateWorkflow, huma.OperationTags("workflows"), statusCreated)
	huma.Get(protected, "/workflows", wfHandler.GetWorkflows, huma.OperationTags("workflows"))
	huma.Get(protected, "/workflows/{id}", wfHandler.GetWorkflow, huma.OperationTags("workflows"))
	huma.Put(protected, "/workflows/{id}", wfHandler.UpdateWorkflow, huma.OperationTags("workflows"))
	huma.Post(protected, "/workflows/{id}/restore", wfHandler.RestoreWorkflow, huma.OperationTags("workflows"))
	huma.Delete(protected, "/workflows/{id}", wfHandler.DeleteWorkflow, huma.OperationTags("workflows"))

	// jobs
	jobHandler := jobs.NewHandler(jobs.NewService(app.db.Queries(), app.db, credSvc))
	huma.Get(protected, "/workflows/{id}/jobs", jobHandler.GetJobs, huma.OperationTags("jobs"))
	huma.Post(protected, "/jobs", jobHandler.CreateJob, huma.OperationTags("jobs"), statusCreated)
	huma.Get(protected, "/jobs/{id}", jobHandler.GetJob, huma.OperationTags("jobs"))
	huma.Patch(protected, "/jobs/{id}", jobHandler.UpdateJob, huma.OperationTags("jobs"))
	huma.Post(protected, "/jobs/{id}/restore", jobHandler.RestoreJob, huma.OperationTags("jobs"))
	huma.Patch(protected, "/jobs/{id}/status", jobHandler.UpdateJobStatus, huma.OperationTags("jobs"))
	huma.Delete(protected, "/jobs/{id}", jobHandler.DeleteJob, huma.OperationTags("jobs"))

	return r
}

func (app *application) run(ctx context.Context, h http.Handler) error {
	svr := &http.Server{
		Addr:              app.config.addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
	}

	errc := make(chan error, 1)
	go func() { errc <- svr.ListenAndServe() }()
	logger.Log.Infow("server is running ", "addr", app.config.addr, "env", app.config.env)

	select {
	case err := <-errc:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		logger.Log.Info("server shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := svr.Shutdown(shutdownCtx); err != nil {
			return err
		}
		if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
