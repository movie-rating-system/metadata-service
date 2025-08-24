package model

import (
	"github.com/kirillApanasiuk/movie-metadata/gen"
	metadata "github.com/kirillApanasiuk/movie-metadata/model"
)

func MetadataToProto(m *metadata.Metadata) *gen.Metadata {
	return &gen.Metadata{
		Id:          m.ID,
		Title:       m.Title,
		Description: m.Description,
		Director:    m.Director,
	}
}

func MetadataFromProto(m *gen.Metadata) *metadata.Metadata {
	return &metadata.Metadata{
		ID:          m.Id,
		Title:       m.Title,
		Description: m.Description,
		Director:    m.Director,
	}
}
