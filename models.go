package namecheap

import "encoding/xml"

type APIResponse struct {
	XMLName xml.Name `xml:"ApiResponse"`
	Status  string   `xml:"Status,attr"`

	Errors []APIError `xml:"Errors>Error"`
}

type APIError struct {
	Number  string `xml:"Number,attr"`
	Message string `xml:",chardata"`
}

type DomainCheckResponse struct {
	APIResponse
	CommandResponse DomainCheckCommandResp `xml:"CommandResponse"`
}

type DomainCheckCommandResp struct {
	Results []DomainCheckResult `xml:"DomainCheckResult"`
}

type DomainCheckResult struct {
	Domain    string `xml:"Domain,attr"`
	Available bool   `xml:"Available,attr"`
}

// DomainGetList models
type DomainGetListResponse struct {
	APIResponse
	CommandResponse DomainGetListCommandResp `xml:"CommandResponse"`
}

type DomainGetListCommandResp struct {
	DomainGetListResult DomainGetListResult `xml:"DomainGetListResult"`
}

type DomainGetListResult struct {
	Domains []DomainInfo `xml:"Domain"`
}

type DomainInfo struct {
	ID         string `xml:"ID,attr"`
	Name       string `xml:"Name,attr"`
	User       string `xml:"User,attr"`
	Created    string `xml:"Created,attr"`
	Expires    string `xml:"Expires,attr"`
	IsExpired  bool   `xml:"IsExpired,attr"`
	IsLocked   bool   `xml:"IsLocked,attr"`
	AutoRenew  bool   `xml:"AutoRenew,attr"`
	WhoisGuard string `xml:"WhoisGuard,attr"`
	IsPremium  bool   `xml:"IsPremium,attr"`
	IsOurDNS   bool   `xml:"IsOurDNS,attr"`
}

// DomainGetContacts models
type DomainGetContactsResponse struct {
	APIResponse
	CommandResponse DomainGetContactsCommandResp `xml:"CommandResponse"`
}

type DomainGetContactsCommandResp struct {
	DomainContactsResult DomainContactsResult `xml:"DomainContactsResult"`
}

type DomainContactsResult struct {
	Domain     string      `xml:"Domain,attr"`
	Registrant ContactInfo `xml:"Registrant"`
	Tech       ContactInfo `xml:"Tech"`
	Admin      ContactInfo `xml:"Admin"`
	AuxBilling ContactInfo `xml:"AuxBilling"`
}

type ContactInfo struct {
	ReadOnly         bool   `xml:"ReadOnly,attr"`
	OrganizationName string `xml:"OrganizationName"`
	JobTitle         string `xml:"JobTitle"`
	FirstName        string `xml:"FirstName"`
	LastName         string `xml:"LastName"`
	Address1         string `xml:"Address1"`
	Address2         string `xml:"Address2"`
	City             string `xml:"City"`
	StateProvince    string `xml:"StateProvince"`
	PostalCode       string `xml:"PostalCode"`
	Country          string `xml:"Country"`
	Phone            string `xml:"Phone"`
	PhoneExt         string `xml:"PhoneExt"`
	Fax              string `xml:"Fax"`
	EmailAddress     string `xml:"EmailAddress"`
}

// DomainCreate models
type DomainCreateResponse struct {
	APIResponse
	CommandResponse DomainCreateCommandResp `xml:"CommandResponse"`
}

type DomainCreateCommandResp struct {
	DomainCreateResult DomainCreateResult `xml:"DomainCreateResult"`
}

type DomainCreateResult struct {
	Domain            string  `xml:"Domain,attr"`
	Registered        bool    `xml:"Registered,attr"`
	ChargedAmount     float64 `xml:"ChargedAmount,attr"`
	DomainID          int     `xml:"DomainID,attr"`
	OrderID           int     `xml:"OrderID,attr"`
	TransactionID     int     `xml:"TransactionID,attr"`
	WhoisguardEnable  bool    `xml:"WhoisguardEnable,attr"`
	NonRealTimeDomain bool    `xml:"NonRealTimeDomain,attr"`
}

type DomainCreateRequest struct {
	DomainName string `url:"DomainName"`
	Years      int    `url:"Years"`

	RegistrantFirstName        string `url:"RegistrantFirstName"`
	RegistrantLastName         string `url:"RegistrantLastName"`
	RegistrantAddress1         string `url:"RegistrantAddress1"`
	RegistrantStateProvince    string `url:"RegistrantStateProvince"`
	RegistrantPostalCode       string `url:"RegistrantPostalCode"`
	RegistrantCountry          string `url:"RegistrantCountry"`
	RegistrantPhone            string `url:"RegistrantPhone"`
	RegistrantEmailAddress     string `url:"RegistrantEmailAddress"`
	RegistrantOrganizationName string `url:"RegistrantOrganizationName"`
	RegistrantCity             string `url:"RegistrantCity"`

	TechFirstName        string `url:"TechFirstName"`
	TechLastName         string `url:"TechLastName"`
	TechAddress1         string `url:"TechAddress1"`
	TechStateProvince    string `url:"TechStateProvince"`
	TechPostalCode       string `url:"TechPostalCode"`
	TechCountry          string `url:"TechCountry"`
	TechPhone            string `url:"TechPhone"`
	TechEmailAddress     string `url:"TechEmailAddress"`
	TechOrganizationName string `url:"TechOrganizationName"`
	TechCity             string `url:"TechCity"`

	AdminFirstName        string `url:"AdminFirstName"`
	AdminLastName         string `url:"AdminLastName"`
	AdminAddress1         string `url:"AdminAddress1"`
	AdminStateProvince    string `url:"AdminStateProvince"`
	AdminPostalCode       string `url:"AdminPostalCode"`
	AdminCountry          string `url:"AdminCountry"`
	AdminPhone            string `url:"AdminPhone"`
	AdminEmailAddress     string `url:"AdminEmailAddress"`
	AdminOrganizationName string `url:"AdminOrganizationName"`
	AdminCity             string `url:"AdminCity"`

	AuxBillingFirstName        string `url:"AuxBillingFirstName"`
	AuxBillingLastName         string `url:"AuxBillingLastName"`
	AuxBillingAddress1         string `url:"AuxBillingAddress1"`
	AuxBillingStateProvince    string `url:"AuxBillingStateProvince"`
	AuxBillingPostalCode       string `url:"AuxBillingPostalCode"`
	AuxBillingCountry          string `url:"AuxBillingCountry"`
	AuxBillingPhone            string `url:"AuxBillingPhone"`
	AuxBillingEmailAddress     string `url:"AuxBillingEmailAddress"`
	AuxBillingOrganizationName string `url:"AuxBillingOrganizationName"`
	AuxBillingCity             string `url:"AuxBillingCity"`

	AddFreeWhoisguard       string `url:"AddFreeWhoisguard,omitempty"`
	WGEnabled               string `url:"WGEnabled,omitempty"`
	GenerateAdminOrderRefId string `url:"GenerateAdminOrderRefId,omitempty"`
	IsPremiumDomain         string `url:"IsPremiumDomain,omitempty"`
	PremiumPrice            string `url:"PremiumPrice,omitempty"`
	EapFee                  string `url:"EapFee,omitempty"`
}

// DomainGetTldList models
type DomainGetTldListResponse struct {
	APIResponse
	CommandResponse DomainGetTldListCommandResp `xml:"CommandResponse"`
}

type DomainGetTldListCommandResp struct {
	Tlds []TldInfo `xml:"Tlds>Tld"`
}

type TldInfo struct {
	Name                          string `xml:"Name,attr"`
	NonRealTime                   bool   `xml:"NonRealTime,attr"`
	MinRegisterYears              int    `xml:"MinRegisterYears,attr"`
	MaxRegisterYears              int    `xml:"MaxRegisterYears,attr"`
	MinRenewYears                 int    `xml:"MinRenewYears,attr"`
	MaxRenewYears                 int    `xml:"MaxRenewYears,attr"`
	MinTransferYears              int    `xml:"MinTransferYears,attr"`
	MaxTransferYears              int    `xml:"MaxTransferYears,attr"`
	IsApiRegisterable             bool   `xml:"IsApiRegisterable,attr"`
	IsApiRenewable                bool   `xml:"IsApiRenewable,attr"`
	IsApiTransferable             bool   `xml:"IsApiTransferable,attr"`
	IsEppRequired                 bool   `xml:"IsEppRequired,attr"`
	IsDisableModContact           bool   `xml:"IsDisableModContact,attr"`
	IsDisableWGAllot              bool   `xml:"IsDisableWGAllot,attr"`
	IsIncludeInExtendedSearchOnly bool   `xml:"IsIncludeInExtendedSearchOnly,attr"`
	SequenceNumber                int    `xml:"SequenceNumber,attr"`
	Type                          string `xml:"Type,attr"`
	IsSupportsIDN                 bool   `xml:"IsSupportsIDN,attr"`
	Category                      string `xml:"Category,attr"`
	Description                   string `xml:",chardata"`
}

// DomainSetContacts models
type DomainSetContactsResponse struct {
	APIResponse
	CommandResponse DomainSetContactsCommandResp `xml:"CommandResponse"`
}

type DomainSetContactsCommandResp struct {
	DomainSetContactResult DomainSetContactResult `xml:"DomainSetContactResult"`
}

type DomainSetContactResult struct {
	Domain    string `xml:"Domain,attr"`
	IsSuccess bool   `xml:"IsSuccess,attr"`
}

type DomainSetContactsRequest struct {
	DomainName string `url:"DomainName"`

	RegistrantFirstName        string `url:"RegistrantFirstName"`
	RegistrantLastName         string `url:"RegistrantLastName"`
	RegistrantAddress1         string `url:"RegistrantAddress1"`
	RegistrantStateProvince    string `url:"RegistrantStateProvince"`
	RegistrantPostalCode       string `url:"RegistrantPostalCode"`
	RegistrantCountry          string `url:"RegistrantCountry"`
	RegistrantPhone            string `url:"RegistrantPhone"`
	RegistrantEmailAddress     string `url:"RegistrantEmailAddress"`
	RegistrantOrganizationName string `url:"RegistrantOrganizationName"`
	RegistrantCity             string `url:"RegistrantCity"`

	TechFirstName        string `url:"TechFirstName"`
	TechLastName         string `url:"TechLastName"`
	TechAddress1         string `url:"TechAddress1"`
	TechStateProvince    string `url:"TechStateProvince"`
	TechPostalCode       string `url:"TechPostalCode"`
	TechCountry          string `url:"TechCountry"`
	TechPhone            string `url:"TechPhone"`
	TechEmailAddress     string `url:"TechEmailAddress"`
	TechOrganizationName string `url:"TechOrganizationName"`
	TechCity             string `url:"TechCity"`

	AdminFirstName        string `url:"AdminFirstName"`
	AdminLastName         string `url:"AdminLastName"`
	AdminAddress1         string `url:"AdminAddress1"`
	AdminStateProvince    string `url:"AdminStateProvince"`
	AdminPostalCode       string `url:"AdminPostalCode"`
	AdminCountry          string `url:"AdminCountry"`
	AdminPhone            string `url:"AdminPhone"`
	AdminEmailAddress     string `url:"AdminEmailAddress"`
	AdminOrganizationName string `url:"AdminOrganizationName"`
	AdminCity             string `url:"AdminCity"`

	AuxBillingFirstName        string `url:"AuxBillingFirstName"`
	AuxBillingLastName         string `url:"AuxBillingLastName"`
	AuxBillingAddress1         string `url:"AuxBillingAddress1"`
	AuxBillingStateProvince    string `url:"AuxBillingStateProvince"`
	AuxBillingPostalCode       string `url:"AuxBillingPostalCode"`
	AuxBillingCountry          string `url:"AuxBillingCountry"`
	AuxBillingPhone            string `url:"AuxBillingPhone"`
	AuxBillingEmailAddress     string `url:"AuxBillingEmailAddress"`
	AuxBillingOrganizationName string `url:"AuxBillingOrganizationName"`
	AuxBillingCity             string `url:"AuxBillingCity"`

	RegistrantNexus        string `url:"RegistrantNexus,omitempty"`
	RegistrantNexusCountry string `url:"RegistrantNexusCountry,omitempty"`
	RegistrantPurpose      string `url:"RegistrantPurpose,omitempty"`
}

// DomainReactivate models
type DomainReactivateResponse struct {
	APIResponse
	CommandResponse DomainReactivateCommandResp `xml:"CommandResponse"`
}

type DomainReactivateCommandResp struct {
	DomainReactivateResult DomainReactivateResult `xml:"DomainReactivateResult"`
}

type DomainReactivateResult struct {
	Domain        string  `xml:"Domain,attr"`
	IsSuccess     bool    `xml:"IsSuccess,attr"`
	ChargedAmount float64 `xml:"ChargedAmount,attr"`
	OrderID       int     `xml:"OrderID,attr"`
	TransactionID int     `xml:"TransactionID,attr"`
}

type DomainReactivateRequest struct {
	DomainName      string `url:"DomainName"`
	YearsToAdd      int    `url:"YearsToAdd,omitempty"`
	PromotionCode   string `url:"PromotionCode,omitempty"`
	IsPremiumDomain bool   `url:"IsPremiumDomain,omitempty"`
	PremiumPrice    string `url:"PremiumPrice,omitempty"`
}

// DomainRenew models
type DomainRenewResponse struct {
	APIResponse
	CommandResponse DomainRenewCommandResp `xml:"CommandResponse"`
}

type DomainRenewCommandResp struct {
	DomainRenewResult DomainRenewResult `xml:"DomainRenewResult"`
}

type DomainRenewResult struct {
	DomainName    string        `xml:"DomainName,attr"`
	DomainID      int           `xml:"DomainID,attr"`
	Renew         bool          `xml:"Renew,attr"`
	OrderID       int           `xml:"OrderID,attr"`
	TransactionID int           `xml:"TransactionID,attr"`
	ChargedAmount float64       `xml:"ChargedAmount,attr"`
	DomainDetails DomainDetails `xml:"DomainDetails"`
}

type DomainDetails struct {
	ExpiredDate string `xml:"ExpiredDate"`
	NumYears    int    `xml:"NumYears"`
}

type DomainRenewRequest struct {
	DomainName      string `url:"DomainName"`
	Years           int    `url:"Years"`
	PromotionCode   string `url:"PromotionCode,omitempty"`
	IsPremiumDomain bool   `url:"IsPremiumDomain,omitempty"`
	PremiumPrice    string `url:"PremiumPrice,omitempty"`
}

// DomainGetRegistrarLock models
type DomainGetRegistrarLockResponse struct {
	APIResponse
	CommandResponse DomainGetRegistrarLockCommandResp `xml:"CommandResponse"`
}

type DomainGetRegistrarLockCommandResp struct {
	DomainGetRegistrarLockResult DomainGetRegistrarLockResult `xml:"DomainGetRegistrarLockResult"`
}

type DomainGetRegistrarLockResult struct {
	Domain              string `xml:"Domain,attr"`
	RegistrarLockStatus bool   `xml:"RegistrarLockStatus,attr"`
}

// DomainSetRegistrarLock models
type DomainSetRegistrarLockResponse struct {
	APIResponse
	CommandResponse DomainSetRegistrarLockCommandResp `xml:"CommandResponse"`
}

type DomainSetRegistrarLockCommandResp struct {
	DomainSetRegistrarLockResult DomainSetRegistrarLockResult `xml:"DomainSetRegistrarLockResult"`
}

type DomainSetRegistrarLockResult struct {
	Domain    string `xml:"Domain,attr"`
	IsSuccess bool   `xml:"IsSuccess,attr"`
}

type DomainSetRegistrarLockRequest struct {
	DomainName string `url:"DomainName"`
	LockAction string `url:"LockAction"` // Expects "lock" or "unlock"
}

// DomainGetInfo models
type DomainGetInfoResponse struct {
	APIResponse
	CommandResponse DomainGetInfoCommandResp `xml:"CommandResponse"`
}

type DomainGetInfoCommandResp struct {
	DomainGetInfoResult DomainGetInfoResult `xml:"DomainGetInfoResult"`
}

type DomainGetInfoResult struct {
	Status             string                   `xml:"Status,attr"`
	ID                 int                      `xml:"ID,attr"`
	DomainName         string                   `xml:"DomainName,attr"`
	OwnerName          string                   `xml:"OwnerName,attr"`
	IsOwner            bool                     `xml:"IsOwner,attr"`
	IsPremium          bool                     `xml:"IsPremium,attr"`
	DomainDetails      DomainGetInfoDetails     `xml:"DomainDetails"`
	Whoisguard         DomainWhoisguard         `xml:"Whoisguard"`
	DnsDetails         DomainDnsDetails         `xml:"DnsDetails"`
	Modificationrights DomainModificationrights `xml:"Modificationrights"`
}

type DomainGetInfoDetails struct {
	CreatedDate string `xml:"CreatedDate"`
	ExpiredDate string `xml:"ExpiredDate"`
}

type DomainWhoisguard struct {
	Enabled     string `xml:"Enabled,attr"`
	ID          string `xml:"ID"`
	ExpiredDate string `xml:"ExpiredDate"`
}

type DomainDnsDetails struct {
	ProviderType string `xml:"ProviderType,attr"`
}

type DomainModificationrights struct {
	All bool `xml:"All,attr"`
}

// DomainDNSSetDefault models
type DomainDNSSetDefaultResponse struct {
	APIResponse
	CommandResponse DomainDNSSetDefaultCommandResponse `xml:"CommandResponse"`
}

type DomainDNSSetDefaultCommandResponse struct {
	DomainDNSSetDefaultResult DomainDNSSetDefaultResult `xml:"DomainDNSSetDefaultResult"`
}

type DomainDNSSetDefaultResult struct {
	Domain  string `xml:"Domain,attr"`
	Updated bool   `xml:"Updated,attr"`
}

type DomainDNSSetDefaultRequest struct {
	SLD string `url:"SLD"`
	TLD string `url:"TLD"`
}

// DomainDNSSetCustom models
type DomainDNSSetCustomResponse struct {
	APIResponse
	CommandResponse DomainDNSSetCustomCommandResponse `xml:"CommandResponse"`
}

type DomainDNSSetCustomCommandResponse struct {
	DomainDNSSetCustomResult DomainDNSSetCustomResult `xml:"DomainDNSSetCustomResult"`
}

type DomainDNSSetCustomResult struct {
	Domain  string `xml:"Domain,attr"`
	Updated bool   `xml:"Updated,attr"`
}

type DomainDNSSetCustomRequest struct {
	SLD         string `url:"SLD"`
	TLD         string `url:"TLD"`
	NameServers string `url:"NameServers"`
}

// DomainDNSGetList models
type DomainDNSGetListResponse struct {
	APIResponse
	CommandResponse DomainDNSGetListCommandResponse `xml:"CommandResponse"`
}

type DomainDNSGetListCommandResponse struct {
	DomainDNSGetListResult DomainDNSGetListResult `xml:"DomainDNSGetListResult"`
}

type DomainDNSGetListResult struct {
	Domain        string   `xml:"Domain,attr"`
	IsUsingOurDNS bool     `xml:"IsUsingOurDNS,attr"`
	Nameservers   []string `xml:"Nameserver"`
}

// DomainDNSGetHosts models
type DomainDNSGetHostsResponse struct {
	APIResponse
	CommandResponse DomainDNSGetHostsCommandResponse `xml:"CommandResponse"`
}

type DomainDNSGetHostsCommandResponse struct {
	DomainDNSGetHostsResult DomainDNSGetHostsResult `xml:"DomainDNSGetHostsResult"`
}

type DomainDNSGetHostsResult struct {
	Domain        string          `xml:"Domain,attr"`
	IsUsingOurDNS bool            `xml:"IsUsingOurDNS,attr"`
	Hosts         []DomainDNSHost `xml:"Host"`
}

type DomainDNSHost struct {
	HostId  int    `xml:"HostId,attr"`
	Name    string `xml:"Name,attr"`
	Type    string `xml:"Type,attr"`
	Address string `xml:"Address,attr"`
	MXPref  int    `xml:"MXPref,attr"`
	TTL     int    `xml:"TTL,attr"`
}

// DomainDNSGetEmailForwarding models
type DomainDNSGetEmailForwardingResponse struct {
	APIResponse
	CommandResponse DomainDNSGetEmailForwardingCommandResponse `xml:"CommandResponse"`
}

type DomainDNSGetEmailForwardingCommandResponse struct {
	DomainDNSGetEmailForwardingResult DomainDNSGetEmailForwardingResult `xml:"DomainDNSGetEmailForwardingResult"`
}

type DomainDNSGetEmailForwardingResult struct {
	Domain   string                            `xml:"Domain,attr"`
	Forwards []DomainDNSGetEmailForwardingHost `xml:"Forward"`
}

type DomainDNSGetEmailForwardingHost struct {
	Mailbox string `xml:"mailbox,attr"`
	Value   string `xml:",chardata"`
}

// DomainDNSSetEmailForwarding models
type DomainDNSSetEmailForwardingResponse struct {
	APIResponse
	CommandResponse DomainDNSSetEmailForwardingCommandResponse `xml:"CommandResponse"`
}

type DomainDNSSetEmailForwardingCommandResponse struct {
	DomainDNSSetEmailForwardingResult DomainDNSSetEmailForwardingResult `xml:"DomainDNSSetEmailForwardingResult"`
}

type DomainDNSSetEmailForwardingResult struct {
	Domain    string `xml:"Domain,attr"`
	IsSuccess bool   `xml:"IsSuccess,attr"`
}

type DomainDNSSetEmailForwardingRequest struct {
	DomainName string
	Forwards   []EmailForward
}

type EmailForward struct {
	Mailbox   string
	ForwardTo string
}

// DomainDNSSetHosts models
type DomainDNSSetHostsResponse struct {
	APIResponse
	CommandResponse DomainDNSSetHostsCommandResponse `xml:"CommandResponse"`
}

type DomainDNSSetHostsCommandResponse struct {
	DomainDNSSetHostsResult DomainDNSSetHostsResult `xml:"DomainDNSSetHostsResult"`
}

type DomainDNSSetHostsResult struct {
	Domain    string `xml:"Domain,attr"`
	IsSuccess bool   `xml:"IsSuccess,attr"`
}

type DomainDNSSetHostsRequest struct {
	SLD   string
	TLD   string
	Hosts []DomainDNSSetHostRecord
}

type DomainDNSSetHostRecord struct {
	HostName   string
	RecordType string
	Address    string
	MXPref     string `url:",omitempty"`
	TTL        string `url:",omitempty"` // Note: API accepts strings for TTL like "100" or "User"
}

// DomainNSCreate models
type DomainNSCreateResponse struct {
	APIResponse
	CommandResponse DomainNSCreateCommandResponse `xml:"CommandResponse"`
}

type DomainNSCreateCommandResponse struct {
	DomainNSCreateResult DomainNSCreateResult `xml:"DomainNSCreateResult"`
}

type DomainNSCreateResult struct {
	Domain     string `xml:"Domain,attr"`
	Nameserver string `xml:"Nameserver,attr"`
	IP         string `xml:"IP,attr"`
	IsSuccess  bool   `xml:"IsSuccess,attr"`
}

type DomainNSCreateRequest struct {
	SLD        string `url:"SLD"`
	TLD        string `url:"TLD"`
	Nameserver string `url:"Nameserver"`
	IP         string `url:"IP"`
}

// DomainNSDelete models
type DomainNSDeleteResponse struct {
	APIResponse
	CommandResponse DomainNSDeleteCommandResponse `xml:"CommandResponse"`
}

type DomainNSDeleteCommandResponse struct {
	DomainNSDeleteResult DomainNSDeleteResult `xml:"DomainNSDeleteResult"`
}

type DomainNSDeleteResult struct {
	Domain     string `xml:"Domain,attr"`
	Nameserver string `xml:"Nameserver,attr"`
	IsSuccess  bool   `xml:"IsSuccess,attr"`
}

type DomainNSDeleteRequest struct {
	SLD        string `url:"SLD"`
	TLD        string `url:"TLD"`
	Nameserver string `url:"Nameserver"`
}

// DomainNSGetInfo models
type DomainNSGetInfoResponse struct {
	APIResponse
	CommandResponse DomainNSGetInfoCommandResponse `xml:"CommandResponse"`
}

type DomainNSGetInfoCommandResponse struct {
	DomainNSInfoResult DomainNSInfoResult `xml:"DomainNSInfoResult"`
}

type DomainNSInfoResult struct {
	Domain             string   `xml:"Domain,attr"`
	Nameserver         string   `xml:"Nameserver,attr"`
	IP                 string   `xml:"IP,attr"`
	NameserverStatuses []string `xml:"NameserverStatuses>Status"`
}

type DomainNSGetInfoRequest struct {
	SLD        string `url:"SLD"`
	TLD        string `url:"TLD"`
	Nameserver string `url:"Nameserver"`
}

// DomainNSUpdate models
type DomainNSUpdateResponse struct {
	APIResponse
	CommandResponse DomainNSUpdateCommandResponse `xml:"CommandResponse"`
}

type DomainNSUpdateCommandResponse struct {
	DomainNSUpdateResult DomainNSUpdateResult `xml:"DomainNSUpdateResult"`
}

type DomainNSUpdateResult struct {
	Domain     string `xml:"Domain,attr"`
	Nameserver string `xml:"Nameserver,attr"`
	IsSuccess  bool   `xml:"IsSuccess,attr"`
}

type DomainNSUpdateRequest struct {
	SLD        string `url:"SLD"`
	TLD        string `url:"TLD"`
	Nameserver string `url:"Nameserver"`
	OldIP      string `url:"OldIP"`
	IP         string `url:"IP"`
}

// DomainTransferCreate models
type DomainTransferCreateResponse struct {
	APIResponse
	CommandResponse DomainTransferCreateCommandResponse `xml:"CommandResponse"`
}

type DomainTransferCreateCommandResponse struct {
	DomainTransferCreateResult DomainTransferCreateResult `xml:"DomainTransferCreateResult"`
}

type DomainTransferCreateResult struct {
	Domainname    string `xml:"Domainname,attr"`
	Transfer      bool   `xml:"Transfer,attr"`
	TransferID    int    `xml:"TransferID,attr"`
	StatusID      int    `xml:"StatusID,attr"`
	OrderID       int    `xml:"OrderID,attr"`
	TransactionID int    `xml:"TransactionID,attr"`
	ChargedAmount string `xml:"ChargedAmount,attr"`
	StatusCode    int    `xml:"StatusCode,attr"`
}

type DomainTransferCreateRequest struct {
	DomainName string `url:"DomainName"`
	Years      string `url:"Years,omitempty"`
	EPPCode    string `url:"EPPCode"`
}

// DomainTransferGetStatus models
type DomainTransferGetStatusResponse struct {
	APIResponse
	CommandResponse DomainTransferGetStatusCommandResponse `xml:"CommandResponse"`
}

type DomainTransferGetStatusCommandResponse struct {
	DomainTransferGetStatusResult DomainTransferGetStatusResult `xml:"DomainTransferGetStatusResult"`
}

type DomainTransferGetStatusResult struct {
	TransferID int    `xml:"TransferID,attr"`
	Status     string `xml:"Status,attr"`
	StatusID   int    `xml:"StatusID,attr"`
}

// DomainTransferUpdateStatus models
type DomainTransferUpdateStatusResponse struct {
	APIResponse
	CommandResponse DomainTransferUpdateStatusCommandResponse `xml:"CommandResponse"`
}

type DomainTransferUpdateStatusCommandResponse struct {
	DomainTransferUpdateStatusResult DomainTransferUpdateStatusResult `xml:"DomainTransferUpdateStatusResult"`
}

type DomainTransferUpdateStatusResult struct {
	TransferID int  `xml:"TransferID,attr"`
	Resubmit   bool `xml:"Resubmit,attr"`
}

type DomainTransferUpdateStatusRequest struct {
	TransferID string `url:"TransferID"`
	Resubmit   string `url:"Resubmit"`
}

// DomainTransferGetList models
type Paging struct {
	TotalItems  int `xml:"TotalItems"`
	CurrentPage int `xml:"CurrentPage"`
	PageSize    int `xml:"PageSize"`
}

type DomainTransferGetListResponse struct {
	APIResponse
	CommandResponse DomainTransferGetListCommandResponse `xml:"CommandResponse"`
}

type DomainTransferGetListCommandResponse struct {
	TransferGetListResult DomainTransferGetListResult `xml:"TransferGetListResult"`
	Paging                Paging                      `xml:"Paging"`
}

type DomainTransferGetListResult struct {
	Transfers []DomainTransfer `xml:"Transfer"`
}

type DomainTransfer struct {
	ID                int    `xml:"ID,attr"`
	Domainname        string `xml:"Domainname,attr"`
	User              string `xml:"User,attr"`
	TransferDate      string `xml:"TransferDate,attr"`
	OrderID           int    `xml:"OrderID,attr"`
	StatusID          int    `xml:"StatusID,attr"`
	Status            string `xml:"Status,attr"`
	StatusDate        string `xml:"StatusDate,attr"`
	StatusDescription string `xml:"StatusDescription,attr"`
}

type DomainTransferGetListRequest struct {
	ListType   string `url:"ListType,omitempty"`
	SearchTerm string `url:"SearchTerm,omitempty"`
	Page       int    `url:"Page,omitempty"`
	PageSize   int    `url:"PageSize,omitempty"`
	SortBy     string `url:"SortBy,omitempty"`
}

// SSLCreate models
type SSLCreateResponse struct {
	APIResponse
	CommandResponse SSLCreateCommandResponse `xml:"CommandResponse"`
}

type SSLCreateCommandResponse struct {
	SSLCreateResult SSLCreateResult `xml:"SSLCreateResult"`
}

type SSLCreateResult struct {
	IsSuccess      bool           `xml:"IsSuccess,attr"`
	OrderId        int            `xml:"OrderId,attr"`
	TransactionId  int            `xml:"TransactionId,attr"`
	ChargedAmount  string         `xml:"ChargedAmount,attr"`
	SSLCertificate SSLCertificate `xml:"SSLCertificate"`
}

type SSLCertificate struct {
	CertificateID int    `xml:"CertificateID,attr"`
	Created       string `xml:"Created,attr"`
	SSLType       string `xml:"SSLType,attr"`
	Years         int    `xml:"Years,attr"`
	Status        string `xml:"Status,attr"`
}

type SSLCreateRequest struct {
	Years     string `url:"Years"`
	Type      string `url:"Type"`
	SANStoAdd string `url:"SANStoAdd,omitempty"`
}

// SSLGetList models
type SSLGetListResponse struct {
	APIResponse
	CommandResponse SSLGetListCommandResponse `xml:"CommandResponse"`
}

type SSLGetListCommandResponse struct {
	SSLListResult SSLListResult `xml:"SSLListResult"`
	Paging        Paging        `xml:"Paging"`
}

type SSLListResult struct {
	SSL []SSLCertificateItem `xml:"SSL"`
}

type SSLCertificateItem struct {
	CertificateID        int    `xml:"CertificateID,attr"`
	HostName             string `xml:"HostName,attr"`
	SSLType              string `xml:"SSLType,attr"`
	PurchaseDate         string `xml:"PurchaseDate,attr"`
	ExpireDate           string `xml:"ExpireDate,attr"`
	ActivationExpireDate string `xml:"ActivationExpireDate,attr"`
	IsExpiredYN          bool   `xml:"IsExpiredYN,attr"`
	Status               string `xml:"Status,attr"`
}

type SSLGetListRequest struct {
	ListType   string `url:"ListType,omitempty"`
	SearchTerm string `url:"SearchTerm,omitempty"`
	Page       int    `url:"Page,omitempty"`
	PageSize   int    `url:"PageSize,omitempty"`
	SortBy     string `url:"SortBy,omitempty"`
}

// SSLParseCSR models
type SSLParseCSRResponse struct {
	APIResponse
	CommandResponse SSLParseCSRCommandResponse `xml:"CommandResponse"`
}

type SSLParseCSRCommandResponse struct {
	SSLParseCSRResult SSLParseCSRResult `xml:"SSLParseCSRResult"`
}

type SSLParseCSRResult struct {
	CSRDetails CSRDetails `xml:"CSRDetails"`
}

type CSRDetails struct {
	CommonName       string `xml:"CommonName"`
	DomainName       string `xml:"DomainName"`
	Country          string `xml:"Country"`
	OrganisationUnit string `xml:"OrganisationUnit"`
	Organisation     string `xml:"Organisation"`
	ValidTrueDomain  bool   `xml:"ValidTrueDomain"`
	State            string `xml:"State"`
	Locality         string `xml:"Locality"`
	Email            string `xml:"Email"`
	DNSNames         string `xml:"DNSNames"`
}

type SSLParseCSRRequest struct {
	CSR string `url:"csr"`
}

// SSLGetApproverEmailList models
type SSLGetApproverEmailListResponse struct {
	APIResponse
	CommandResponse SSLGetApproverEmailListCommandResponse `xml:"CommandResponse"`
}

type SSLGetApproverEmailListCommandResponse struct {
	GetApproverEmailListResult GetApproverEmailListResult `xml:"GetApproverEmailListResult"`
}

type GetApproverEmailListResult struct {
	Domain        string        `xml:"Domain,attr"`
	Domainemails  Domainemails  `xml:"Domainemails"`
	Genericemails Genericemails `xml:"Genericemails"`
}

type Domainemails struct {
	Emails []string `xml:"email"`
}

type Genericemails struct {
	Emails []string `xml:"email"`
}

type SSLGetApproverEmailListRequest struct {
	DomainName      string `url:"domainname"`
	CertificateType string `url:"CertificateType"`
}

// SSLActivate models
type SSLActivateResponse struct {
	APIResponse
	CommandResponse SSLActivateCommandResponse `xml:"CommandResponse"`
}

type SSLActivateCommandResponse struct {
	SSLActivateResult SSLActivateResult `xml:"SSLActivateResult"`
}

type SSLActivateResult struct {
	ID               int              `xml:"ID,attr"`
	IsSuccess        bool             `xml:"IsSuccess,attr"`
	HttpDCValidation HttpDCValidation `xml:"HttpDCValidation"`
	DNSDCValidation  DNSDCValidation  `xml:"DNSDCValidation"`
}

type HttpDCValidation struct {
	ValueAvailable bool      `xml:"ValueAvailable,attr"`
	FileName       string    `xml:"FileName"`
	FileContent    string    `xml:"FileContent"`
	DNS            []HttpDNS `xml:"DNS"`
}

type HttpDNS struct {
	Domain      string `xml:"domain,attr"`
	FileName    string `xml:"FileName"`
	FileContent string `xml:"FileContent"`
}

type DNSDCValidation struct {
	ValueAvailable bool     `xml:"ValueAvailable,attr"`
	HostName       string   `xml:"HostName"`
	Target         string   `xml:"Target"`
	DNS            []DnsDNS `xml:"DNS"`
}

type DnsDNS struct {
	Domain   string `xml:"domain,attr"`
	HostName string `xml:"HostName"`
	Target   string `xml:"Target"`
}

type SSLActivateRequest struct {
	CertificateID     string `url:"CertificateID"`
	CSR               string `url:"csr"`
	AdminEmailAddress string `url:"AdminEmailAddress"`
	WebServerType     string `url:"WebServerType"`
	ApproverEmail     string `url:"ApproverEmail,omitempty"`
	HTTPDCValidation  bool   `url:"HTTPDCValidation,omitempty"`
	DNSDCValidation   bool   `url:"DNSDCValidation,omitempty"`
	DNSNames          string `url:"DNSNames,omitempty"`
	DNSApproverEmails string `url:"DNSApproverEmails,omitempty"`
}

// SSLResendApproverEmail models
type SSLResendApproverEmailResponse struct {
	APIResponse
	CommandResponse SSLResendApproverEmailCommandResponse `xml:"CommandResponse"`
}

type SSLResendApproverEmailCommandResponse struct {
	SSLResendApproverEmailResult SSLResendApproverEmailResult `xml:"SSLResendApproverEmailResult"`
}

type SSLResendApproverEmailResult struct {
	ID        int  `xml:"ID,attr"`
	IsSuccess bool `xml:"IsSuccess,attr"`
}

type SSLResendApproverEmailRequest struct {
	CertificateID string `url:"CertificateID"`
}

// SSLGetInfo models
type SSLGetInfoResponse struct {
	APIResponse
	CommandResponse SSLGetInfoCommandResponse `xml:"CommandResponse"`
}

type SSLGetInfoCommandResponse struct {
	SSLGetInfoResult SSLGetInfoResult `xml:"SSLGetInfoResult"`
}

type SSLGetInfoResult struct {
	Status               string             `xml:"Status,attr"`
	StatusDescription    string             `xml:"StatusDescription,attr"`
	Type                 string             `xml:"Type,attr"`
	IssuedOn             string             `xml:"IssuedOn,attr"`
	Expires              string             `xml:"Expires,attr"`
	ActivationExpireDate string             `xml:"ActivationExpireDate,attr"`
	OrderId              string             `xml:"OrderId,attr"`
	ReplacedBy           string             `xml:"ReplacedBy,attr"`
	SANSCount            string             `xml:"SANSCount,attr"`
	CertificateDetails   CertificateDetails `xml:"CertificateDetails"`
	Provider             SSLProvider        `xml:"Provider"`
}

type CertificateDetails struct {
	CSR                string              `xml:"CSR"`
	ApproverEmail      string              `xml:"ApproverEmail"`
	CommonName         string              `xml:"CommonName"`
	AdministratorName  string              `xml:"AdministratorName"`
	AdministratorEmail string              `xml:"AdministratorEmail"`
	Certificates       GetInfoCertificates `xml:"Certificates"`
}

type GetInfoCertificates struct {
	CertificateReturned string             `xml:"CertificateReturned,attr"`
	ReturnType          string             `xml:"ReturnType,attr"`
	Certificate         string             `xml:"Certificate"`
	CaCertificates      CaCertificatesList `xml:"CaCertificates"`
}

type CaCertificatesList struct {
	Certificates []CaCertificate `xml:"Certificate"`
}

type CaCertificate struct {
	Type        string `xml:"Type,attr"`
	Certificate string `xml:"Certificate"`
}

type SSLProvider struct {
	OrderID string `xml:"OrderID"`
	Name    string `xml:"Name"`
}

type SSLGetInfoRequest struct {
	CertificateID     string `url:"certificateID"`
	ReturnCertificate string `url:"returncertificate,omitempty"`
	ReturnType        string `url:"returntype,omitempty"`
}

// SSLRenew models
type SSLRenewResponse struct {
	APIResponse
	CommandResponse SSLRenewCommandResponse `xml:"CommandResponse"`
}

type SSLRenewCommandResponse struct {
	SSLRenewResult SSLRenewResult `xml:"SSLRenewResult"`
}

type SSLRenewResult struct {
	CertificateID int    `xml:"CertificateID,attr"`
	SSLType       string `xml:"SSLType,attr"`
	Years         int    `xml:"Years,attr"`
	OrderId       int    `xml:"OrderId,attr"`
	TransactionId int    `xml:"TransactionId,attr"`
	ChargedAmount string `xml:"ChargedAmount,attr"`
}

type SSLRenewRequest struct {
	CertificateID string `url:"certificateid"`
	SSLType       string `url:"ssltype"`
	Years         int    `url:"years"`
	PromotionCode string `url:"PromotionCode,omitempty"`
}

// SSLReissue models (Reuses SSLActivateResult as specified by Namecheap API XML response structure)
type SSLReissueResponse struct {
	APIResponse
	CommandResponse SSLReissueCommandResponse `xml:"CommandResponse"`
}

type SSLReissueCommandResponse struct {
	SSLActivateResult SSLActivateResult `xml:"SSLActivateResult"`
}

type SSLReissueRequest struct {
	CertificateID     string `url:"CertificateID"`
	CSR               string `url:"csr"`
	AdminEmailAddress string `url:"AdminEmailAddress"`
	WebServerType     string `url:"WebServerType"`
	ApproverEmail     string `url:"ApproverEmail,omitempty"`
	HTTPDCValidation  bool   `url:"HTTPDCValidation,omitempty"`
	DNSDCValidation   bool   `url:"DNSDCValidation,omitempty"`
	DNSNames          string `url:"DNSNames,omitempty"`
	DNSApproverEmails string `url:"DNSApproverEmails,omitempty"`
}

// SSLResendFulfillmentEmail models
type SSLResendFulfillmentEmailResponse struct {
	APIResponse
	CommandResponse SSLResendFulfillmentEmailCommandResponse `xml:"CommandResponse"`
}

type SSLResendFulfillmentEmailCommandResponse struct {
	SSLResendFulfillmentEmailResult SSLResendFulfillmentEmailResult `xml:"SSLResendFulfillmentEmailResult"`
}

type SSLResendFulfillmentEmailResult struct {
	ID        int  `xml:"ID,attr"`
	IsSuccess bool `xml:"IsSuccess,attr"`
}

type SSLResendFulfillmentEmailRequest struct {
	CertificateID string `url:"CertificateID"`
}

// SSLPurchaseMoreSANS models
type SSLPurchaseMoreSANSResponse struct {
	APIResponse
	CommandResponse SSLPurchaseMoreSANSCommandResponse `xml:"CommandResponse"`
}

type SSLPurchaseMoreSANSCommandResponse struct {
	SSLPurchaseMoreSANSResult SSLPurchaseMoreSANSResult `xml:"SSLPurchaseMoreSANSResult"`
}

type SSLPurchaseMoreSANSResult struct {
	IsSuccess      bool                        `xml:"IsSuccess,attr"`
	OrderId        int                         `xml:"OrderId,attr"`
	TransactionId  int                         `xml:"TransactionId,attr"`
	ChargedAmount  string                      `xml:"ChargedAmount,attr"`
	SSLCertificate PurchaseMoreSANSCertificate `xml:"SSLCertificate"`
}

type PurchaseMoreSANSCertificate struct {
	CertificateID int    `xml:"CertificateID,attr"`
	SSLType       string `xml:"SSLType,attr"`
	Years         int    `xml:"Years,attr"`
	Status        string `xml:"Status,attr"`
	SANSCount     int    `xml:"SANSCount,attr"`
}

type SSLPurchaseMoreSANSRequest struct {
	CertificateID     string `url:"CertificateID"`
	NumberofSANStoADD int    `url:"NumberofSANStoADD"`
}

// SSLRevokeCertificate models
type SSLRevokeCertificateResponse struct {
	APIResponse
	CommandResponse SSLRevokeCertificateCommandResponse `xml:"CommandResponse"`
}

type SSLRevokeCertificateCommandResponse struct {
	RevokeCertificateResult RevokeCertificateResult `xml:"RevokeCertificateResult"`
}

type RevokeCertificateResult struct {
	ID        int  `xml:"ID,attr"`
	IsSuccess bool `xml:"IsSuccess,attr"`
}

type SSLRevokeCertificateRequest struct {
	CertificateID   string `url:"CertificateID"`
	CertificateType string `url:"certificatetype"`
}

// SSLEditDCVMethod models
type SSLEditDCVMethodResponse struct {
	APIResponse
	CommandResponse SSLEditDCVMethodCommandResponse `xml:"CommandResponse"`
}

type SSLEditDCVMethodCommandResponse struct {
	SSLEditDCVMethodResult SSLEditDCVMethodResult `xml:"SSLEditDCVMethodResult"`
}

type SSLEditDCVMethodResult struct {
	ID               int              `xml:"ID,attr"`
	IsSuccess        bool             `xml:"IsSuccess,attr"`
	HttpDCValidation HttpDCValidation `xml:"HttpDCValidation"`
	DNSDCValidation  DNSDCValidation  `xml:"DNSDCValidation"`
	Domains          DCVDomainsList   `xml:"Domains"`
}

type DCVDomainsList struct {
	Domains []DCVDomain `xml:"Domains"`
}

type DCVDomain struct {
	Name         string `xml:"Name,attr"`
	IsSuccess    bool   `xml:"IsSuccess,attr"`
	DCVMethodSet string `xml:"DCVMethodSet,attr"`
}

type SSLEditDCVMethodRequest struct {
	CertificateID string `url:"certificateID"`
	DCVMethod     string `url:"DCVMethod,omitempty"`
	DNSNames      string `url:"DNSNames,omitempty"`
	DCVMethods    string `url:"DCVMethods,omitempty"`
}

// UserGetPricing models
type UserGetPricingResponse struct {
	APIResponse
	CommandResponse UserGetPricingCommandResponse `xml:"CommandResponse"`
}

type UserGetPricingCommandResponse struct {
	UserGetPricingResult UserGetPricingResult `xml:"UserGetPricingResult"`
}

type UserGetPricingResult struct {
	ProductType ProductType `xml:"ProductType"`
}

type ProductType struct {
	Name            string            `xml:"Name,attr"`
	ProductCategory []ProductCategory `xml:"ProductCategory"`
}

type ProductCategory struct {
	Name    string    `xml:"Name,attr"`
	Product []Product `xml:"Product"`
}

type Product struct {
	Name  string  `xml:"Name,attr"`
	Price []Price `xml:"Price"`
}

type Price struct {
	Duration     int    `xml:"Duration,attr"`
	DurationType string `xml:"DurationType,attr"`
	Price        string `xml:"Price,attr"`
	RegularPrice string `xml:"RegularPrice,attr"`
	YourPrice    string `xml:"YourPrice,attr"`
	CouponPrice  string `xml:"CouponPrice,attr"`
	Currency     string `xml:"Currency,attr"`
}

type UserGetPricingRequest struct {
	ProductType     string `url:"ProductType"`
	ProductCategory string `url:"ProductCategory,omitempty"`
	PromotionCode   string `url:"PromotionCode,omitempty"`
	ActionName      string `url:"ActionName,omitempty"`
	ProductName     string `url:"ProductName,omitempty"`
}

// UserGetBalances models
type UserGetBalancesResponse struct {
	APIResponse
	CommandResponse UserGetBalancesCommandResponse `xml:"CommandResponse"`
}

type UserGetBalancesCommandResponse struct {
	UserGetBalancesResult UserGetBalancesResult `xml:"UserGetBalancesResult"`
}

type UserGetBalancesResult struct {
	Currency                  string `xml:"Currency,attr"`
	AvailableBalance          string `xml:"AvailableBalance,attr"`
	AccountBalance            string `xml:"AccountBalance,attr"`
	EarnedAmount              string `xml:"EarnedAmount,attr"`
	WithdrawableAmount        string `xml:"WithdrawableAmount,attr"`
	FundsRequiredForAutoRenew string `xml:"FundsRequiredForAutoRenew,attr"`
}

type UserGetBalancesRequest struct {
}

// UserChangePassword models
type UserChangePasswordResponse struct {
	APIResponse
	CommandResponse UserChangePasswordCommandResponse `xml:"CommandResponse"`
}

type UserChangePasswordCommandResponse struct {
	UserChangePasswordResult UserChangePasswordResult `xml:"UserChangePasswordResult"`
}

type UserChangePasswordResult struct {
	UserId  int  `xml:"UserId,attr"`
	Success bool `xml:"Success,attr"`
}

type UserChangePasswordRequest struct {
	OldPassword string `url:"OldPassword,omitempty"`
	NewPassword string `url:"NewPassword"`
	ResetCode   string `url:"ResetCode,omitempty"`
}

// UserUpdate models
type UserUpdateResponse struct {
	APIResponse
	CommandResponse UserUpdateCommandResponse `xml:"CommandResponse"`
}

type UserUpdateCommandResponse struct {
	UserUpdateResult UserUpdateResult `xml:"UserUpdateResult"`
}

type UserUpdateResult struct {
	UserId  int  `xml:"UserId,attr"`
	Success bool `xml:"Success,attr"`
}

type UserUpdateRequest struct {
	FirstName     string `url:"FirstName"`
	LastName      string `url:"LastName"`
	Address1      string `url:"Address1"`
	City          string `url:"City"`
	StateProvince string `url:"StateProvince"`
	Zip           string `url:"Zip"`
	Country       string `url:"Country"`
	EmailAddress  string `url:"EmailAddress"`
	Phone         string `url:"Phone"`
	Organization  string `url:"Organization,omitempty"`
	JobTitle      string `url:"JobTitle,omitempty"`
	Fax           string `url:"Fax,omitempty"`
	Address2      string `url:"Address2,omitempty"`
}

// UserCreateAddfundsRequest models
type UserCreateAddfundsRequestResponse struct {
	APIResponse
	CommandResponse UserCreateAddfundsRequestCommandResponse `xml:"CommandResponse"`
}

type UserCreateAddfundsRequestCommandResponse struct {
	Createaddfundsrequestresult Createaddfundsrequestresult `xml:"Createaddfundsrequestresult"`
}

type Createaddfundsrequestresult struct {
	TokenID     string `xml:"TokenID,attr"`
	ReturnURL   string `xml:"ReturnURL,attr"`
	RedirectURL string `xml:"RedirectURL,attr"`
}

type UserCreateAddfundsRequestRequest struct {
	UserName    string `url:"username,omitempty"`
	PaymentType string `url:"paymenttype"`
	Amount      string `url:"amount"`
	ReturnURL   string `url:"returnurl"`
}

// UserGetAddFundsStatus models
type UserGetAddFundsStatusResponse struct {
	APIResponse
	CommandResponse UserGetAddFundsStatusCommandResponse `xml:"CommandResponse"`
}

type UserGetAddFundsStatusCommandResponse struct {
	GetAddFundsStatusResult GetAddFundsStatusResult `xml:"GetAddFundsStatusResult"`
}

type GetAddFundsStatusResult struct {
	TransactionID string `xml:"TransactionID,attr"`
	Amount        string `xml:"Amount,attr"`
	Status        string `xml:"Status,attr"`
}

type UserGetAddFundsStatusRequest struct {
	TokenID string `url:"tokenid"`
}

// UserCreate models
type UserCreateResponse struct {
	APIResponse
	CommandResponse UserCreateCommandResponse `xml:"CommandResponse"`
}

type UserCreateCommandResponse struct {
	UserCreateResult UserCreateResult `xml:"UserCreateResult"`
}

type UserCreateResult struct {
	UserId  int  `xml:"UserId,attr"`
	Success bool `xml:"Success,attr"`
}

type UserCreateRequest struct {
	NewUserName     string `url:"newusername"`
	NewUserPassword string `url:"newuserpassword"`
	EmailAddress    string `url:"EmailAddress"`
	FirstName       string `url:"FirstName"`
	LastName        string `url:"LastName"`
	AcceptTerms     int    `url:"AcceptTerms"`
	AcceptNews      int    `url:"AcceptNews"`
	JobTitle        string `url:"JobTitle"`
	Organization    string `url:"Organization"`
	Address1        string `url:"Address1"`
	City            string `url:"City"`
	StateProvince   string `url:"StateProvince"`
	Zip             string `url:"Zip"`
	Country         string `url:"Country"`
	Phone           string `url:"Phone"`
	Fax             string `url:"Fax,omitempty"`
	Address2        string `url:"Address2,omitempty"`
	IgnoreFix       string `url:"IgnoreFix,omitempty"`
}

// UserLogin models
type UserLoginResponse struct {
	APIResponse
	CommandResponse UserLoginCommandResponse `xml:"CommandResponse"`
}

type UserLoginCommandResponse struct {
	UserLoginResult UserLoginResult `xml:"UserLoginResult"`
}

type UserLoginResult struct {
	UserName     string `xml:"UserName,attr"`
	LoginSuccess bool   `xml:"LoginSuccess,attr"`
}

type UserLoginRequest struct {
	UserName string `url:"UserName,omitempty"`
	Password string `url:"Password"`
}

// UserResetPassword models
type UserResetPasswordResponse struct {
	APIResponse
	CommandResponse UserResetPasswordCommandResponse `xml:"CommandResponse"`
}

type UserResetPasswordCommandResponse struct {
	UserResetPasswordResult UserResetPasswordResult `xml:"UserResetPasswordResult"`
}

type UserResetPasswordResult struct {
	Success string `xml:"Success,attr"`
	Email   string `xml:"Email"`
}

type UserResetPasswordRequest struct {
	FindBy        string `url:"findby"`
	FindByValue   string `url:"findbyvalue"`
	URLPattern    string `url:"URLPattern,omitempty"`
	EmailFromName string `url:"EmailFromName,omitempty"`
	EmailFrom     string `url:"EmailFrom,omitempty"`
}

// UserAddressCreate models
type UserAddressCreateResponse struct {
	APIResponse
	CommandResponse UserAddressCreateCommandResponse `xml:"CommandResponse"`
}

type UserAddressCreateCommandResponse struct {
	AddressCreateResult AddressCreateResult `xml:"AddressCreateResult"`
}

type AddressCreateResult struct {
	Success     bool   `xml:"Success,attr"`
	AddressId   int    `xml:"AddressId,attr"`
	AddressName string `xml:"AddressName,attr"`
}

type UserAddressCreateRequest struct {
	AddressName         string `url:"AddressName"`
	DefaultYN           int    `url:"DefaultYN,omitempty"`
	EmailAddress        string `url:"EmailAddress"`
	FirstName           string `url:"FirstName"`
	LastName            string `url:"LastName"`
	JobTitle            string `url:"JobTitle,omitempty"`
	Organization        string `url:"Organization,omitempty"`
	Address1            string `url:"Address1"`
	Address2            string `url:"Address2,omitempty"`
	City                string `url:"City"`
	StateProvince       string `url:"StateProvince"`
	StateProvinceChoice string `url:"StateProvinceChoice"`
	Zip                 string `url:"Zip"`
	Country             string `url:"Country"`
	Phone               string `url:"Phone"`
	PhoneExt            string `url:"PhoneExt,omitempty"`
	Fax                 string `url:"Fax,omitempty"`
}

// UserAddressDelete models
type UserAddressDeleteResponse struct {
	APIResponse
	CommandResponse UserAddressDeleteCommandResponse `xml:"CommandResponse"`
}

type UserAddressDeleteCommandResponse struct {
	AddressDeleteResult AddressDeleteResult `xml:"AddressDeleteResult"`
}

type AddressDeleteResult struct {
	Success   bool   `xml:"Success,attr"`
	ProfileId int    `xml:"ProfileId,attr"`
	UserName  string `xml:"UserName,attr"`
}

type UserAddressDeleteRequest struct {
	AddressId int `url:"AddressId"`
}

// UserAddressGetInfo models
type UserAddressGetInfoResponse struct {
	APIResponse
	CommandResponse UserAddressGetInfoCommandResponse `xml:"CommandResponse"`
}

type UserAddressGetInfoCommandResponse struct {
	GetAddressInfoResult GetAddressInfoResult `xml:"GetAddressInfoResult"`
}

type GetAddressInfoResult struct {
	AddressId           int    `xml:"AddressId"`
	UserName            string `xml:"UserName"`
	AddressName         string `xml:"AddressName"`
	DefaultYN           bool   `xml:"Default_YN"`
	FirstName           string `xml:"FirstName"`
	LastName            string `xml:"LastName"`
	JobTitle            string `xml:"JobTitle"`
	Organization        string `xml:"Organization"`
	Address1            string `xml:"Address1"`
	Address2            string `xml:"Address2"`
	City                string `xml:"City"`
	StateProvince       string `xml:"StateProvince"`
	StateProvinceChoice string `xml:"StateProvinceChoice"`
	Zip                 string `xml:"Zip"`
	Country             string `xml:"Country"`
	Phone               string `xml:"Phone"`
	Fax                 string `xml:"Fax"`
	PhoneExt            string `xml:"PhoneExt"`
	EmailAddress        string `xml:"EmailAddress"`
}

type UserAddressGetInfoRequest struct {
	AddressId int `url:"AddressId"`
}

// UserAddressGetList models
type UserAddressGetListResponse struct {
	APIResponse
	CommandResponse UserAddressGetListCommandResponse `xml:"CommandResponse"`
}

type UserAddressGetListCommandResponse struct {
	AddressGetListResult AddressGetListResult `xml:"AddressGetListResult"`
}

type AddressGetListResult struct {
	List []AddressList `xml:"List"`
}

type AddressList struct {
	AddressId   int    `xml:"AddressId,attr"`
	AddressName string `xml:"AddressName,attr"`
}

type UserAddressGetListRequest struct {
}

// UserAddressSetDefault models
type UserAddressSetDefaultResponse struct {
	APIResponse
	CommandResponse UserAddressSetDefaultCommandResponse `xml:"CommandResponse"`
}

type UserAddressSetDefaultCommandResponse struct {
	AddressSetDefaultResult AddressSetDefaultResult `xml:"AddressSetDefaultResult"`
}

type AddressSetDefaultResult struct {
	Success   bool `xml:"Success,attr"`
	AddressId int  `xml:"AddressId,attr"`
}

type UserAddressSetDefaultRequest struct {
	AddressId int `url:"AddressId"`
}

// UserAddressUpdate models
type UserAddressUpdateResponse struct {
	APIResponse
	CommandResponse UserAddressUpdateCommandResponse `xml:"CommandResponse"`
}

type UserAddressUpdateCommandResponse struct {
	AddressUpdateResult AddressUpdateResult `xml:"AddressUpdateResult"`
}

type AddressUpdateResult struct {
	Success     bool   `xml:"Success,attr"`
	AddressId   int    `xml:"AddressId,attr"`
	AddressName string `xml:"AddressName,attr"`
}

type UserAddressUpdateRequest struct {
	AddressId           int    `url:"AddressId"`
	AddressName         string `url:"AddressName"`
	DefaultYN           int    `url:"DefaultYN,omitempty"`
	EmailAddress        string `url:"EmailAddress"`
	FirstName           string `url:"FirstName"`
	LastName            string `url:"LastName"`
	JobTitle            string `url:"JobTitle,omitempty"`
	Organization        string `url:"Organization,omitempty"`
	Address1            string `url:"Address1"`
	Address2            string `url:"Address2,omitempty"`
	City                string `url:"City"`
	StateProvince       string `url:"StateProvince"`
	StateProvinceChoice string `url:"StateProvinceChoice"`
	Zip                 string `url:"Zip"`
	Country             string `url:"Country"`
	Phone               string `url:"Phone"`
	PhoneExt            string `url:"PhoneExt,omitempty"`
	Fax                 string `url:"Fax,omitempty"`
}

// DomainPrivacyChangeEmailAddress models
type DomainPrivacyChangeEmailAddressResponse struct {
	APIResponse
	CommandResponse DomainPrivacyChangeEmailAddressCommandResponse `xml:"CommandResponse"`
}

type DomainPrivacyChangeEmailAddressCommandResponse struct {
	WhoisguardChangeEmailAddressResult WhoisguardChangeEmailAddressResult `xml:"WhoisguardChangeEmailAddressResult"`
}

type WhoisguardChangeEmailAddressResult struct {
	ID         string `xml:"ID,attr"`
	IsSuccess  bool   `xml:"IsSuccess,attr"`
	WGEmail    string `xml:"WGEmail,attr"`
	WGOldEmail string `xml:"WGOldEmail,attr"`
}

type DomainPrivacyChangeEmailAddressRequest struct {
	WhoisguardID string `url:"whoisguardid"`
}

// DomainPrivacyEnable models
type DomainPrivacyEnableResponse struct {
	APIResponse
	CommandResponse DomainPrivacyEnableCommandResponse `xml:"CommandResponse"`
}

type DomainPrivacyEnableCommandResponse struct {
	WhoisguardEnableResult WhoisguardEnableResult `xml:"WhoisguardEnableResult"`
}

type WhoisguardEnableResult struct {
	DomainName string `xml:"DomainName,attr"`
	IsSuccess  bool   `xml:"IsSuccess,attr"`
}

type DomainPrivacyEnableRequest struct {
	WhoisguardID     string `url:"whoisguardid"`
	ForwardedToEmail string `url:"forwardedtoemail"`
}

// DomainPrivacyDisable models
type DomainPrivacyDisableResponse struct {
	APIResponse
	CommandResponse DomainPrivacyDisableCommandResponse `xml:"CommandResponse"`
}

type DomainPrivacyDisableCommandResponse struct {
	WhoisguardDisableResult WhoisguardDisableResult `xml:"WhoisguardDisableResult"`
}

type WhoisguardDisableResult struct {
	DomainName string `xml:"DomainName,attr"`
	IsSuccess  bool   `xml:"IsSuccess,attr"`
}

type DomainPrivacyDisableRequest struct {
	WhoisguardID string `url:"whoisguardid"`
}

// DomainPrivacyGetList models
type DomainPrivacyGetListResponse struct {
	APIResponse
	CommandResponse DomainPrivacyGetListCommandResponse `xml:"CommandResponse"`
}

type DomainPrivacyGetListCommandResponse struct {
	WhoisguardGetListResult WhoisguardGetListResult `xml:"WhoisguardGetListResult"`
	Paging                  Paging                  `xml:"Paging"`
}

type WhoisguardGetListResult struct {
	List []Whoisguard `xml:"Whoisguard"`
}

type Whoisguard struct {
	ID         string `xml:"ID,attr"`
	DomainName string `xml:"DomainName,attr"`
	Created    string `xml:"Created,attr"`
	Expires    string `xml:"Expires,attr"`
	Status     string `xml:"Status,attr"`
}

type DomainPrivacyGetListRequest struct {
	ListType string `url:"ListType,omitempty"`
	Page     int    `url:"Page,omitempty"`
	PageSize int    `url:"PageSize,omitempty"`
}

// DomainPrivacyRenew models
type DomainPrivacyRenewResponse struct {
	APIResponse
	CommandResponse DomainPrivacyRenewCommandResponse `xml:"CommandResponse"`
}

type DomainPrivacyRenewCommandResponse struct {
	WhoisguardRenewResult WhoisguardRenewResult `xml:"WhoisguardRenewResult"`
}

type WhoisguardRenewResult struct {
	WhoisguardId  string  `xml:"WhoisguardId,attr"`
	Years         int     `xml:"Years,attr"`
	Renew         bool    `xml:"Renew,attr"`
	OrderId       int     `xml:"OrderId,attr"`
	TransactionId int     `xml:"TransactionId,attr"`
	ChargedAmount float64 `xml:"ChargedAmount,attr"`
}

type DomainPrivacyRenewRequest struct {
	WhoisguardID  string `url:"Whoisguardid"`
	Years         int    `url:"Years"`
	PromotionCode string `url:"PromotionCode,omitempty"`
}

type ErrorContainer interface {
	GetErrors() []APIError
}

func (r *APIResponse) GetErrors() []APIError {
	return r.Errors
}