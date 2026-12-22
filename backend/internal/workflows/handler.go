package workflows

import (
	"context"
	"errors"

	"github.com/fury175/maestro/backend/internal/apperrors"
	"github.com/fury175/maestro/backend/internal/auth"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateWorkflow(ctx context.Context, args *CreateWorkflowPayload) (*CreateWorkflowResponse, error) {
	userID := auth.UserID(ctx)
	res, err := h.service.CreateWorkflow(ctx, userID, *args)
	if err != nil {
		return nil, apperrors.InternalServerError(ctx, err)
	}

	return &CreateWorkflowResponse{res}, nil
}

func (h *Handler) GetWorkflow(ctx context.Context, args *GetWorkflowParam) (*GetWorkflowResponse, error) {
	userID := auth.UserID(ctx)
	res, err := h.service.GetWorkflow(ctx, userID, *args)
	if err != nil {
		switch {
		case errors.Is(err, ErrWorkflowNotFound):
			return nil, apperrors.NotFoundError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &GetWorkflowResponse{res}, nil
}

func (h *Handler) GetWorkflows(ctx context.Context, args *GetWorkflowsParams) (*ListWorkflowsResponse, error) {
	userID := auth.UserID(ctx)
	// links in the response are built from the current request URL
	baseUrl := apperrors.GetHumaCtx(ctx).URL()

	page, err := h.service.GetWorkflows(ctx, userID, *args, &baseUrl)
	if err != nil {
		return nil, apperrors.InternalServerError(ctx, err)
	}

	return &ListWorkflowsResponse{page}, nil
}

func (h *Handler) DeleteWorkflow(ctx context.Context, args *DeleteWorkflowParam) (*DeleteWorkflowResponse, error) {
	userID := auth.UserID(ctx)
	if err := h.service.DeleteWorkflow(ctx, userID, *args); err != nil {
		switch {
		case errors.Is(err, ErrWorkflowNotFound):
			return nil, apperrors.NotFoundError(ctx, err)
		case errors.Is(err, ErrWorkflowInUse):
			return nil, apperrors.ConflictError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &DeleteWorkflowResponse{}, nil
}

func (h *Handler) UpdateWorkflow(ctx context.Context, args *UpdateWorkflowPayload) (*UpdateWorkflowResponse, error) {
	userID := auth.UserID(ctx)
	res, err := h.service.UpdateWorkflow(ctx, userID, *args)
	if err != nil {
		switch {
		case errors.Is(err, ErrWorkflowNotFound):
			return nil, apperrors.NotFoundError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &UpdateWorkflowResponse{res}, nil
}

func (h *Handler) RestoreWorkflow(ctx context.Context, args *RestoreWorkflowParam) (*RestoreWorkflowResponse, error) {
	userID := auth.UserID(ctx)
	if err := h.service.RestoreWorkflow(ctx, userID, *args); err != nil {
		switch {
		case errors.Is(err, ErrWorkflowNotFound):
			return nil, apperrors.NotFoundError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &RestoreWorkflowResponse{}, nil
}
