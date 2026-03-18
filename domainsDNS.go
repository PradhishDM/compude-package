package namecheap

import (
	"context"
	"net/url"
	"strconv"
)

type DomainsDNSService struct {
	client *Client
}

func (s *DomainsDNSService) SetDefault(ctx context.Context, req *DomainDNSSetDefaultRequest) (*DomainDNSSetDefaultResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainDNSSetDefaultResponse
	err = s.client.do(ctx, "namecheap.domains.dns.setDefault", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsDNSService) SetCustom(ctx context.Context, req *DomainDNSSetCustomRequest) (*DomainDNSSetCustomResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response DomainDNSSetCustomResponse
	err = s.client.do(ctx, "namecheap.domains.dns.setCustom", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsDNSService) GetList(ctx context.Context, sld, tld string) (*DomainDNSGetListResponse, error) {
	params := url.Values{}
	params.Set("SLD", sld)
	params.Set("TLD", tld)

	var response DomainDNSGetListResponse
	err := s.client.do(ctx, "namecheap.domains.dns.getList", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsDNSService) GetHosts(ctx context.Context, sld, tld string) (*DomainDNSGetHostsResponse, error) {
	params := url.Values{}
	params.Set("SLD", sld)
	params.Set("TLD", tld)

	var response DomainDNSGetHostsResponse
	err := s.client.do(ctx, "namecheap.domains.dns.getHosts", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsDNSService) GetEmailForwarding(ctx context.Context, domainName string) (*DomainDNSGetEmailForwardingResponse, error) {
	params := url.Values{}
	params.Set("DomainName", domainName)

	var response DomainDNSGetEmailForwardingResponse
	err := s.client.do(ctx, "namecheap.domains.dns.getEmailForwarding", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsDNSService) SetEmailForwarding(ctx context.Context, req *DomainDNSSetEmailForwardingRequest) (*DomainDNSSetEmailForwardingResponse, error) {
	params := url.Values{}
	params.Set("DomainName", req.DomainName)

	for i, fwd := range req.Forwards {
		params.Set("mailbox"+strconv.Itoa(i+1), fwd.Mailbox)
		params.Set("ForwardTo"+strconv.Itoa(i+1), fwd.ForwardTo)
	}

	var response DomainDNSSetEmailForwardingResponse
	err := s.client.do(ctx, "namecheap.domains.dns.setEmailForwarding", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *DomainsDNSService) SetHosts(ctx context.Context, req *DomainDNSSetHostsRequest) (*DomainDNSSetHostsResponse, error) {
	params := url.Values{}
	params.Set("SLD", req.SLD)
	params.Set("TLD", req.TLD)

	for i, host := range req.Hosts {
		idx := strconv.Itoa(i + 1)
		params.Set("HostName"+idx, host.HostName)
		params.Set("RecordType"+idx, host.RecordType)
		params.Set("Address"+idx, host.Address)

		if host.MXPref != "" {
			params.Set("MXPref"+idx, host.MXPref)
		}
		if host.TTL != "" {
			params.Set("TTL"+idx, host.TTL)
		}
	}

	var response DomainDNSSetHostsResponse
	err := s.client.do(ctx, "namecheap.domains.dns.setHosts", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}
