package jobs

import (
	"context"
	"errors"

	"github.com/fury175/maestro/backend/internal/apperrors"
	"github.com/fury175/maestro/backend/internal/auth"
	"github.com/fury175/maestro/backend/internal/credentials"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateJob(ctx context.Context, args *CreateJobPayload) (*CreateJobResponse, error) {
	userID := auth.UserID(ctx)
	res, err := h.service.CreateJob(ctx, userID, *args)
	if err != nil {
		switch {
		case errors.Is(err, credentials.ErrCredentialNotFound), errors.Is(err, ErrWorkflowNotFound):
			return nil, apperrors.UnprocessableEntityError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &CreateJobResponse{res}, nil
}

func (h *Handler) GetJob(ctx context.Context, args *GetJobParam) (*GetJobResponse, error) {
	userID := auth.UserID(ctx)
	res, err := h.service.GetJob(ctx, userID, *args)
	if err != nil {
		switch {
		case errors.Is(err, ErrJobNotFound):
			return nil, apperrors.NotFoundError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &GetJobResponse{res}, nil
}

func (h *Handler) GetJobs(ctx context.Context, args *GetJobsParams) (*ListJobsResponse, error) {
	userID := auth.UserID(ctx)
	// links in the response are built from the current request URL
	baseUrl := apperrors.GetHumaCtx(ctx).URL()
	page, err := h.service.GetJobs(ctx, userID, *args, &baseUrl)
	if err != nil {
		return nil, apperrors.InternalServerError(ctx, err)
	}

	return &ListJobsResponse{page}, nil
}

func (h *Handler) DeleteJob(ctx context.Context, args *DeleteJobParam) (*DeleteJobResponse, error) {
	userID := auth.UserID(ctx)
	if err := h.service.DeleteJob(ctx, userID, *args); err != nil {
		switch {
		case errors.Is(err, ErrJobNotFound):
			return nil, apperrors.NotFoundError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &DeleteJobResponse{}, nil
}

func (h *Handler) UpdateJob(ctx context.Context, args *UpdateJobPayload) (*UpdateJobResponse, error) {
	userID := auth.UserID(ctx)
	res, err := h.service.UpdateJob(ctx, userID, *args)
	if err != nil {
		switch {
		case errors.Is(err, ErrJobNotFound):
			return nil, apperrors.NotFoundError(ctx, err)
		case errors.Is(err, credentials.ErrCredentialNotFound), errors.Is(err, ErrNoUpdateFields):
			return nil, apperrors.UnprocessableEntityError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &UpdateJobResponse{res}, nil
}

func (h *Handler) RestoreJob(ctx context.Context, args *RestoreJobParam) (*RestoreJobResponse, error) {
	userID := auth.UserID(ctx)
	if err := h.service.RestoreJob(ctx, userID, *args); err != nil {
		switch {
		case errors.Is(err, ErrJobNotFound):
			return nil, apperrors.NotFoundError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &RestoreJobResponse{}, nil
}

func (h *Handler) UpdateJobStatus(ctx context.Context, args *UpdateJobStatusPayload) (*UpdateJobStatusResponse, error) {
	userID := auth.UserID(ctx)
	res, err := h.service.UpdateJobStatus(ctx, userID, *args)
	if err != nil {
		switch {
		case errors.Is(err, ErrJobNotFound):
			return nil, apperrors.NotFoundError(ctx, err)
		case errors.Is(err, ErrInvalidTransition):
			return nil, apperrors.ConflictError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &UpdateJobStatusResponse{res}, nil
}
