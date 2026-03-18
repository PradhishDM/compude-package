package namecheap

import (
	"context"
	"net/url"
)

type DomainsTransferService struct {
	client *Client
}

func (s *DomainsTransferService) Create(ctx context.Context, req *DomainTransferCreateRequest) (*DomainTransferCreateResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	if params.Get("Years") == "" {
		params.Set("Years", "1")
	}

	var response DomainTransferCreateResponse
	err = s.client.do(ctx, "namecheap.domains.transfer.create", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsTransferService) GetStatus(ctx context.Context, transferID string) (*DomainTransferGetStatusResponse, error) {
	params := url.Values{}
	params.Set("TransferID", transferID)

	var response DomainTransferGetStatusResponse
	err := s.client.do(ctx, "namecheap.domains.transfer.getStatus", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsTransferService) UpdateStatus(ctx context.Context, req *DomainTransferUpdateStatusRequest) (*DomainTransferUpdateStatusResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainTransferUpdateStatusResponse
	err = s.client.do(ctx, "namecheap.domains.transfer.updateStatus", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsTransferService) GetList(ctx context.Context, req *DomainTransferGetListRequest) (*DomainTransferGetListResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainTransferGetListResponse
	err = s.client.do(ctx, "namecheap.domains.transfer.getList", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}
