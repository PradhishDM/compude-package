package namecheap

import (
	"context"
)

type DomainPrivacyService struct {
	client *Client
}

func (s *DomainPrivacyService) ChangeEmailAddress(ctx context.Context, req *DomainPrivacyChangeEmailAddressRequest) (*DomainPrivacyChangeEmailAddressResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainPrivacyChangeEmailAddressResponse
	err = s.client.do(ctx, "namecheap.whoisguard.changeemailaddress", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainPrivacyService) Enable(ctx context.Context, req *DomainPrivacyEnableRequest) (*DomainPrivacyEnableResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainPrivacyEnableResponse
	err = s.client.do(ctx, "namecheap.whoisguard.enable", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainPrivacyService) Disable(ctx context.Context, req *DomainPrivacyDisableRequest) (*DomainPrivacyDisableResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainPrivacyDisableResponse
	err = s.client.do(ctx, "namecheap.whoisguard.disable", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainPrivacyService) GetList(ctx context.Context, req *DomainPrivacyGetListRequest) (*DomainPrivacyGetListResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainPrivacyGetListResponse
	err = s.client.do(ctx, "namecheap.whoisguard.getList", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainPrivacyService) Renew(ctx context.Context, req *DomainPrivacyRenewRequest) (*DomainPrivacyRenewResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainPrivacyRenewResponse
	err = s.client.do(ctx, "namecheap.whoisguard.renew", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}
