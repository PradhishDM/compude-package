package namecheap

import (
	"context"
)

type UsersService struct {
	client *Client
}

func (s *UsersService) GetPricing(ctx context.Context, req *UserGetPricingRequest) (*UserGetPricingResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserGetPricingResponse
	err = s.client.do(ctx, "namecheap.users.getPricing", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *UsersService) GetBalances(ctx context.Context, req *UserGetBalancesRequest) (*UserGetBalancesResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserGetBalancesResponse
	err = s.client.do(ctx, "namecheap.users.getBalances", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *UsersService) ChangePassword(ctx context.Context, req *UserChangePasswordRequest) (*UserChangePasswordResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserChangePasswordResponse
	err = s.client.do(ctx, "namecheap.users.changePassword", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *UsersService) Update(ctx context.Context, req *UserUpdateRequest) (*UserUpdateResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserUpdateResponse
	err = s.client.do(ctx, "namecheap.users.update", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *UsersService) CreateAddfundsRequest(ctx context.Context, req *UserCreateAddfundsRequestRequest) (*UserCreateAddfundsRequestResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserCreateAddfundsRequestResponse
	err = s.client.do(ctx, "namecheap.users.createaddfundsrequest", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *UsersService) GetAddFundsStatus(ctx context.Context, req *UserGetAddFundsStatusRequest) (*UserGetAddFundsStatusResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserGetAddFundsStatusResponse
	err = s.client.do(ctx, "namecheap.users.getaddfundsstatus", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *UsersService) Create(ctx context.Context, req *UserCreateRequest) (*UserCreateResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserCreateResponse
	err = s.client.do(ctx, "namecheap.users.create", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *UsersService) Login(ctx context.Context, req *UserLoginRequest) (*UserLoginResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserLoginResponse
	err = s.client.do(ctx, "namecheap.users.login", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *UsersService) ResetPassword(ctx context.Context, req *UserResetPasswordRequest) (*UserResetPasswordResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response UserResetPasswordResponse
	err = s.client.do(ctx, "namecheap.users.resetpassword", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}
