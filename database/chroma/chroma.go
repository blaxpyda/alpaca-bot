package chroma

import (
	"context"

	"github.com/tmc/langchaingo/schema"
	"github.com/tmc/langchaingo/vectorstores"
	"thugcorp.io/alpaca/logger"
)

type chromaDatabase struct {
	store  vectorstores.VectorStore
	logger *logger.Logger
}

type ChromaDatabase interface {
	AddDocuments(cxt context.Context, docs []schema.Document, options ...vectorstores.Option) ([]string, error)
	SimilaritySearch(ctx context.Context, query string, numDocuments int, options ...vectorstores.Option) ([]schema.Document, error)
}

func NewChromaDatabase(store vectorstores.VectorStore, logger *logger.Logger) *chromaDatabase {
	return &chromaDatabase{
		store:  store,
		logger: logger,
	}
}

func (cd *chromaDatabase) AddDocuments(ctx context.Context, docs []schema.Document, options ...vectorstores.Option) ([]string, error) {
	ids, err := cd.store.AddDocuments(ctx, docs, options...)
	if err != nil {
		cd.logger.Error("Failed to add documents to Chroma database", err)
		return nil, err
	}
	cd.logger.Info("Successfully added documents to Chroma database")
	return ids, nil
}


func (cd *chromaDatabase) SimilaritySearch(ctx context.Context, query string, numDocuments int, options ...vectorstores.Option) ([]schema.Document, error) {
	docs, err := cd.store.SimilaritySearch(ctx, query, numDocuments, options...)
	if err != nil {
		cd.logger.Error("Failed to perform similarity search in Chroma database", err)
		return nil, err
	}
	cd.logger.Info("Successfully performed similarity search in Chroma database")
	return docs, nil
}
