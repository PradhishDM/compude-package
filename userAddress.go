package namecheap

import (
	"context"
)

type UsersAddressService struct {
	client *Client
}

func (s *UsersAddressService) Create(ctx context.Context, req *UserAddressCreateRequest) (*UserAddressCreateResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserAddressCreateResponse
	err = s.client.do(ctx, "namecheap.users.address.create", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *UsersAddressService) Delete(ctx context.Context, req *UserAddressDeleteRequest) (*UserAddressDeleteResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserAddressDeleteResponse
	err = s.client.do(ctx, "namecheap.users.address.delete", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *UsersAddressService) GetInfo(ctx context.Context, req *UserAddressGetInfoRequest) (*UserAddressGetInfoResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserAddressGetInfoResponse
	err = s.client.do(ctx, "namecheap.users.address.getinfo", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *UsersAddressService) GetList(ctx context.Context, req *UserAddressGetListRequest) (*UserAddressGetListResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserAddressGetListResponse
	err = s.client.do(ctx, "namecheap.users.address.getList", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *UsersAddressService) SetDefault(ctx context.Context, req *UserAddressSetDefaultRequest) (*UserAddressSetDefaultResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserAddressSetDefaultResponse
	err = s.client.do(ctx, "namecheap.users.address.setDefault", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *UsersAddressService) Update(ctx context.Context, req *UserAddressUpdateRequest) (*UserAddressUpdateResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserAddressUpdateResponse
	err = s.client.do(ctx, "namecheap.users.address.update", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}
