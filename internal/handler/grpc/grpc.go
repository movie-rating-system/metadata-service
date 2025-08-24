package grpc

import (
	"context"
	"errors"

	"github.com/kirillApanasiuk/movie-metadata/gen"
	"github.com/kirillApanasiuk/movie-metadata/internal/controller/metadata"
	"github.com/kirillApanasiuk/movie-metadata/pkg/model"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	gen.UnimplementedMetadataServiceServer
	ctrl *metadata.Controller
}

func New(ctrl *metadata.Controller) *Handler {
	return &Handler{ctrl: ctrl}
}

func (h *Handler) GetMetadata(ctx context.Context, req *gen.GetMetadataRequest) (*gen.GetMetadataResponse, error) {
	if req == nil || req.MovieId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "req is empty of movieId is empty")
	}

	m, err := h.ctrl.GetMetadata(ctx, req.MovieId)
	if err != nil {
		if errors.Is(err, metadata.ErrNotFound) {
			return nil, status.Errorf(codes.InvalidArgument, "metadata is not found")
		}

		return nil, status.Errorf(codes.Internal, "failed to retrieve metadata: %v", err.Error())
	}

	return &gen.GetMetadataResponse{Metadata: model.MetadataToProto(m)}, nil
}

func (h *Handler) PutMetadata(ctx context.Context, req *gen.PutMetadataRequest) (*gen.PutMetadataResponse, error) {
	//TODO implement me
	panic("implement me")
}
