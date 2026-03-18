package namecheap

import (
	"context"
	"errors"
	"net/url"
	"strings"
)

type DomainsService struct {
	client *Client
}

func validateDomain(d string) error {
	d = strings.TrimSpace(d)
	if d == "" {
		return errors.New("domain cannot be empty")
	}
	if !strings.Contains(d, ".") {
		return errors.New("invalid domain format")
	}
	return nil
}

func (s *DomainsService) DomainsCheck(ctx context.Context, domains []string) (*DomainCheckResponse, error) {
	if len(domains) == 0 {
		return nil, errors.New("at least one domain must be provided")
	}

	for _, d := range domains {
		if err := validateDomain(d); err != nil {
			return nil, err
		}
	}

	params := url.Values{}
	params.Set("DomainList", strings.Join(domains, ","))

	var response DomainCheckResponse
	err := s.client.do(ctx, "namecheap.domains.check", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsService) GetTldList(ctx context.Context) (*DomainGetTldListResponse, error) {
	params := url.Values{}

	var response DomainGetTldListResponse
	err := s.client.do(ctx, "namecheap.domains.gettldlist", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsService) GetList(ctx context.Context) (*DomainGetListResponse, error) {
	params := url.Values{}

	var response DomainGetListResponse
	err := s.client.do(ctx, "namecheap.domains.getList", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsService) GetContacts(ctx context.Context, domainName string) (*DomainGetContactsResponse, error) {
	params := url.Values{}
	params.Set("DomainName", domainName)

	var response DomainGetContactsResponse
	err := s.client.do(ctx, "namecheap.domains.getContacts", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsService) GetRegistrarLock(ctx context.Context, domainName string) (*DomainGetRegistrarLockResponse, error) {
	params := url.Values{}
	params.Set("DomainName", domainName)

	var response DomainGetRegistrarLockResponse
	err := s.client.do(ctx, "namecheap.domains.getRegistrarLock", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsService) GetInfo(ctx context.Context, domainName string) (*DomainGetInfoResponse, error) {
	params := url.Values{}
	params.Set("DomainName", domainName)

	var response DomainGetInfoResponse
	err := s.client.do(ctx, "namecheap.domains.getinfo", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsService) SetRegistrarLock(ctx context.Context, req *DomainSetRegistrarLockRequest) (*DomainSetRegistrarLockResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainSetRegistrarLockResponse
	err = s.client.do(ctx, "namecheap.domains.setRegistrarLock", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsService) SetContacts(ctx context.Context, req *DomainSetContactsRequest) (*DomainSetContactsResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainSetContactsResponse
	err = s.client.do(ctx, "namecheap.domains.setContacts", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsService) Reactivate(ctx context.Context, req *DomainReactivateRequest) (*DomainReactivateResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainReactivateResponse
	err = s.client.do(ctx, "namecheap.domains.reactivate", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsService) Renew(ctx context.Context, req *DomainRenewRequest) (*DomainRenewResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainRenewResponse
	err = s.client.do(ctx, "namecheap.domains.renew", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsService) Create(ctx context.Context, req *DomainCreateRequest) (*DomainCreateResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainCreateResponse
	err = s.client.do(ctx, "namecheap.domains.create", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}
