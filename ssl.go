package namecheap

import (
	"context"
)

type SSLService struct {
	client *Client
}

func (s *SSLService) Create(ctx context.Context, req *SSLCreateRequest) (*SSLCreateResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response SSLCreateResponse
	err = s.client.do(ctx, "namecheap.ssl.create", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *SSLService) GetList(ctx context.Context, req *SSLGetListRequest) (*SSLGetListResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response SSLGetListResponse
	err = s.client.do(ctx, "namecheap.ssl.getList", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *SSLService) ParseCSR(ctx context.Context, req *SSLParseCSRRequest) (*SSLParseCSRResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response SSLParseCSRResponse
	err = s.client.do(ctx, "namecheap.ssl.parseCSR", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *SSLService) GetApproverEmailList(ctx context.Context, req *SSLGetApproverEmailListRequest) (*SSLGetApproverEmailListResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response SSLGetApproverEmailListResponse
	err = s.client.do(ctx, "namecheap.ssl.getApproverEmailList", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *SSLService) Activate(ctx context.Context, req *SSLActivateRequest) (*SSLActivateResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response SSLActivateResponse
	err = s.client.do(ctx, "namecheap.ssl.activate", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *SSLService) ResendApproverEmail(ctx context.Context, req *SSLResendApproverEmailRequest) (*SSLResendApproverEmailResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response SSLResendApproverEmailResponse
	err = s.client.do(ctx, "namecheap.ssl.resendApproverEmail", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *SSLService) GetInfo(ctx context.Context, req *SSLGetInfoRequest) (*SSLGetInfoResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response SSLGetInfoResponse
	err = s.client.do(ctx, "namecheap.ssl.getInfo", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *SSLService) Renew(ctx context.Context, req *SSLRenewRequest) (*SSLRenewResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response SSLRenewResponse
	err = s.client.do(ctx, "namecheap.ssl.renew", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *SSLService) Reissue(ctx context.Context, req *SSLReissueRequest) (*SSLReissueResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response SSLReissueResponse
	err = s.client.do(ctx, "namecheap.ssl.reissue", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *SSLService) ResendFulfillmentEmail(ctx context.Context, req *SSLResendFulfillmentEmailRequest) (*SSLResendFulfillmentEmailResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response SSLResendFulfillmentEmailResponse
	err = s.client.do(ctx, "namecheap.ssl.resendFulfillmentEmail", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *SSLService) PurchaseMoreSANS(ctx context.Context, req *SSLPurchaseMoreSANSRequest) (*SSLPurchaseMoreSANSResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response SSLPurchaseMoreSANSResponse
	err = s.client.do(ctx, "namecheap.ssl.purchaseMoreSANS", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *SSLService) RevokeCertificate(ctx context.Context, req *SSLRevokeCertificateRequest) (*SSLRevokeCertificateResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response SSLRevokeCertificateResponse
	err = s.client.do(ctx, "namecheap.ssl.revokecertificate", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func (s *SSLService) EditDCVMethod(ctx context.Context, req *SSLEditDCVMethodRequest) (*SSLEditDCVMethodResponse, error) {
	params, err := structToValues(req)
	if err != nil {
		return nil, err
	}

	var response SSLEditDCVMethodResponse
	err = s.client.do(ctx, "namecheap.ssl.editDCVMethod", params, &response)
	if err != nil {
		return nil, err
	}
	return &response, nil
}
