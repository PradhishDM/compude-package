package namecheap

import (
	"context"
	"net/url"
)

type DomainsNSService struct {
	client *Client
}

func (s *DomainsNSService) Create(ctx context.Context, req *DomainNSCreateRequest) (*DomainNSCreateResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainNSCreateResponse
	err = s.client.do(ctx, "namecheap.domains.ns.create", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsNSService) Delete(ctx context.Context, req *DomainNSDeleteRequest) (*DomainNSDeleteResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainNSDeleteResponse
	err = s.client.do(ctx, "namecheap.domains.ns.delete", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsNSService) GetInfo(ctx context.Context, sld, tld, nameserver string) (*DomainNSGetInfoResponse, error) {
	params := url.Values{}
	params.Set("SLD", sld)
	params.Set("TLD", tld)
	params.Set("Nameserver", nameserver)

	var response DomainNSGetInfoResponse
	err := s.client.do(ctx, "namecheap.domains.ns.getInfo", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsNSService) Update(ctx context.Context, req *DomainNSUpdateRequest) (*DomainNSUpdateResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainNSUpdateResponse
	err = s.client.do(ctx, "namecheap.domains.ns.update", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}
