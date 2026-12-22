package credentials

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

func (h *Handler) GetCredentials(ctx context.Context, args *GetCredentialsParams) (*ListCredentialsResponse, error) {
	userID := auth.UserID(ctx)
	// links in the response are built from the current request URL
	baseUrl := apperrors.GetHumaCtx(ctx).URL()

	page, err := h.service.GetCredentials(ctx, userID, *args, &baseUrl)
	if err != nil {
		return nil, apperrors.InternalServerError(ctx, err)
	}

	return &ListCredentialsResponse{page}, nil
}

func (h *Handler) CreateCredential(ctx context.Context, args *CreateCredentialPayload) (*CreateCredentialResponse, error) {
	userID := auth.UserID(ctx)
	creds, err := h.service.CreateCredential(ctx, userID, *args)
	if err != nil {
		switch {
		case errors.Is(err, ErrCredentialExists):
			return nil, apperrors.ConflictError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &CreateCredentialResponse{creds}, nil
}

func (h *Handler) GetCredential(ctx context.Context, args *GetCredentialParam) (*GetCredentialResponse, error) {
	userID := auth.UserID(ctx)
	cred, err := h.service.GetCredential(ctx, userID, *args)
	if err != nil {
		switch {
		case errors.Is(err, ErrCredentialNotFound):
			return nil, apperrors.NotFoundError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &GetCredentialResponse{cred}, nil
}

func (h *Handler) UpdateCredential(ctx context.Context, args *UpdateCredentialPayload) (*UpdateCredentialResponse, error) {
	userID := auth.UserID(ctx)
	row, err := h.service.UpdateCredential(ctx, userID, *args)
	if err != nil {
		switch {
		case errors.Is(err, ErrCredentialNotFound):
			return nil, apperrors.NotFoundError(ctx, err)
		case errors.Is(err, ErrCredentialExists):
			return nil, apperrors.ConflictError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &UpdateCredentialResponse{row}, nil
}

func (h *Handler) DeleteCredential(ctx context.Context, args *DeleteCredentialParam) (*DeleteCredentialResponse, error) {
	userID := auth.UserID(ctx)
	if err := h.service.DeleteCredential(ctx, userID, *args); err != nil {
		switch {
		case errors.Is(err, ErrCredentialNotFound):
			return nil, apperrors.NotFoundError(ctx, err)
		case errors.Is(err, ErrCredentialInUse):
			return nil, apperrors.ConflictError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &DeleteCredentialResponse{}, nil
}

func (h *Handler) RestoreCredential(ctx context.Context, args *RestoreCredentialParam) (*RestoreCredentialResponse, error) {
	userID := auth.UserID(ctx)
	if err := h.service.RestoreCredential(ctx, userID, *args); err != nil {
		switch {
		case errors.Is(err, ErrCredentialNotFound):
			return nil, apperrors.NotFoundError(ctx, err)
		case errors.Is(err, ErrCredentialExists):
			return nil, apperrors.ConflictError(ctx, err)
		default:
			return nil, apperrors.InternalServerError(ctx, err)
		}
	}

	return &RestoreCredentialResponse{}, nil
}
