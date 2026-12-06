package sdk

import "context"

type providerFetchClientFixture struct{}

func (providerFetchClientFixture) FetchProviderDocument(context.Context, string, map[string]string) ([]byte, error) {
	return nil, nil
}

var _ ProviderFetchClient = providerFetchClientFixture{}
