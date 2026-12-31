package fflogs

import (
	"context"

	"github.com/hasura/go-graphql-client"
)

type MockGraphQLClient struct {
	ExecRawFunc func(ctx context.Context, query string, variables map[string]interface{}, opts ...graphql.Option) ([]byte, error)
}

func (m *MockGraphQLClient) ExecRaw(ctx context.Context, query string, variables map[string]interface{}, opts ...graphql.Option) ([]byte, error) {
	if m.ExecRawFunc != nil {
		return m.ExecRawFunc(ctx, query, variables, opts...)
	}
	return nil, nil
}

var _ GraphQLClientInterface = (*MockGraphQLClient)(nil)
var _ GraphQLClientInterface = (*graphql.Client)(nil)
