# namecheap-go

Go SDK for Namecheap XML API.

## Features
- Fully typed structs for Namecheap API responses
- Exponential backoff & configurable retry strategies
- Timeout customization
- Supports Domains, DNS, Nameservers, Domain transfers, SSL, Users, and Privacy services.

## Installation
```sh
go get github.com/PradhishDM/namecheap-go
```

## Authentication & Setup

You need your Namecheap API credentials (APIUser, APIKey, UserName) and your machine's whitelisted IP.

```go
import "github.com/PradhishDM/namecheap-go"

cfg := namecheap.Config{
    APIUser:    "your_api_user",
    APIKey:     "your_api_key",
    UserName:   "your_username",
    ClientIP:   "YOUR_PUBLIC_IP",  // Must be whitelisted in Namecheap admin
    Sandbox:    true,              // Set to false for production
    MaxRetries: 3,                 // Optional (default: 3)
}

client, err := namecheap.NewClient(cfg)
if err != nil {
    panic(err)
}
```

## Quick Start Example

```go
// Check domain availability
domains := []string{"example123.com", "mytestdomain.net"}
res, err := client.Domains.Check(context.Background(), domains)
if err != nil {
    log.Fatalf("Error: %v", err)
}

for _, d := range res.CommandResponse.Results {
    fmt.Printf("Domain: %s, Available: %v\n", d.Domain, d.Available)
}
```

## Supported Services

### Domains
- Check
- Create
- GetList
- GetContacts
- SetContacts
- GetTldList
- Reactivate
- Renew
- GetRegistrarLock
- SetRegistrarLock
- GetInfo

### DomainsDNS
- SetDefault
- SetCustom
- GetList
- GetHosts
- SetHosts
- GetEmailForwarding
- SetEmailForwarding

### DomainsNS
- Create
- Delete
- GetInfo
- Update

### DomainsTransfer
- Create
- GetStatus
- UpdateStatus
- GetList

### SSL
- Create
- GetList
- ParseCSR
- GetApproveEmailList
- Activate
- ResendApproverEmail
- GetInfo
- Renew
- Reissue
- ResendFulfillmentEmail
- PurchaseMoreSans
- RevokeCertificate
- EditDCVMethod

### Users
- GetPricing
- GetBalances
- ChangePassword
- Update
- Create
- Login
- ResetPassword

### UsersAddress
- Create
- Delete
- GetInfo
- GetList
- SetDefault
- Update

### DomainPrivacy
- GetList
- Renew
- ChangeEmailAddress
- Enable
- Disable

## Endpoint Reference

### DOMAINS

####  Domains - **GetList**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `ListType` | `String` | ❌ **No** | Possible values are ALL, EXPIRING, or EXPIRED Default Value: ALL |
| `SearchTerm` | `String` | ❌ **No** | Keyword to look for in the domain list |
| `Page` | `Number` | ❌ **No** | Page to return Default Value: 1 |
| `PageSize` | `Number` | ❌ **No** | Number of domains to be listed on a page. Minimum value is 10, and maximum value is 100. Default Value: 20 |
| `SortBy` | `String` | ❌ **No** | Possible values are NAME, NAME_DESC, EXPIREDATE, EXPIREDATE_DESC, CREATEDATE, CREATEDATE_DESC |

---

####  Domains - **GetContacts**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `DomainName` | `String` | ✅ **Yes** | Domain to get contacts |

---

####  Domains - **Create**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `DomainName` | `String` | ✅ **Yes** | Domain name to register |
| `Years` | `Number` | ✅ **Yes** | Number of years to register Default Value: 2 |
| `PromotionCode` | `String` | ❌ **No** | Promotional (coupon) code for the domain |
| `RegistrantOrganizationName` | `String` | ❌ **No** | Organization of the Registrant user |
| `RegistrantJobTitle` | `String` | ❌ **No** | Job title of the Registrant user |
| `RegistrantFirstName` | `String` | ✅ **Yes** | First name of the Registrant user |
| `RegistrantLastName` | `String` | ✅ **Yes** | Second name of the Registrant user |
| `RegistrantAddress1` | `String` | ✅ **Yes** | Address1 of the Registrant user |
| `RegistrantAddress2` | `String` | ❌ **No** | Address2 of the Registrant user |
| `RegistrantCity` | `String` | ✅ **Yes** | City of the Registrant user |
| `RegistrantStateProvince` | `String` | ✅ **Yes** | State/Province of the Registrant user |
| `RegistrantStateProvinceChoice` | `String` | ❌ **No** | StateProvinceChoice of the Registrant user |
| `RegistrantPostalCode` | `String` | ✅ **Yes** | PostalCode of the Registrant user |
| `RegistrantCountry` | `String` | ✅ **Yes** | Country of the Registrant user |
| `RegistrantPhone` | `String` | ✅ **Yes** | Phone number in the format +NNN.NNNNNNNNNN |
| `RegistrantPhoneExt` | `String` | ❌ **No** | PhoneExt of the Registrant user |
| `RegistrantFax` | `String` | ❌ **No** | Fax number in the format +NNN.NNNNNNNNNN |
| `RegistrantEmailAddress` | `String` | ✅ **Yes** | Email address of the Registrant user |
| `TechOrganizationName` | `String` | ❌ **No** | Organization of the Tech user |
| `TechJobTitle` | `String` | ❌ **No** | Job title of the Tech user |
| `TechFirstName` | `String` | ✅ **Yes** | First name of the Tech user |
| `TechLastName` | `String` | ✅ **Yes** | Second name of the Tech user |
| `TechAddress1` | `String` | ✅ **Yes** | Address1 of the Tech user |
| `TechAddress2` | `String` | ❌ **No** | Address2 of the Tech user |
| `TechCity` | `String` | ✅ **Yes** | City of the Tech user |
| `TechStateProvince` | `String` | ✅ **Yes** | State/Province of the Tech user |
| `TechStateProvinceChoice` | `String` | ❌ **No** | StateProvinceChoice of the Tech user |
| `TechPostalCode` | `String` | ✅ **Yes** | PostalCode of the Tech user |
| `TechCountry` | `String` | ✅ **Yes** | Country of the Tech user |
| `TechPhone` | `String` | ✅ **Yes** | Phone number in the format +NNN.NNNNNNNNNN |
| `TechPhoneExt` | `String` | ❌ **No** | PhoneExt of the Tech user |
| `TechFax` | `String` | ❌ **No** | Fax number in the format +NNN.NNNNNNNNNN |
| `TechEmailAddress` | `String` | ✅ **Yes** | Email address of the Tech user |
| `AdminOrganizationName` | `String` | ❌ **No** | Organization of the Admin user |
| `AdminJobTitle` | `String` | ❌ **No** | Job title of the Admin user |
| `AdminFirstName` | `String` | ✅ **Yes** | First name of the Admin user |
| `AdminLastName` | `String` | ✅ **Yes** | Second name of the Admin user |
| `AdminAddress1` | `String` | ✅ **Yes** | Address1 of the Admin user |
| `AdminAddress2` | `String` | ❌ **No** | Address2 of the Admin user |
| `AdminCity` | `String` | ✅ **Yes** | City of the Admin user |
| `AdminStateProvince` | `String` | ✅ **Yes** | State/Province of the Admin user |
| `AdminStateProvinceChoice` | `String` | ❌ **No** | StateProvinceChoice of the Admin user |
| `AdminPostalCode` | `String` | ✅ **Yes** | PostalCode of the Admin user |
| `AdminCountry` | `String` | ✅ **Yes** | Country of the Admin user |
| `AdminPhone` | `String` | ✅ **Yes** | Phone number in the format +NNN.NNNNNNNNNN |
| `AdminPhoneExt` | `String` | ❌ **No** | PhoneExt of the Admin user |
| `AdminFax` | `String` | ❌ **No** | Fax number in the format +NNN.NNNNNNNNNN |
| `AdminEmailAddress` | `String` | ✅ **Yes** | Email address of the Admin user |
| `AuxBillingOrganizationName` | `String` | ❌ **No** | Organization of the AuxBilling user |
| `AuxBillingJobTitle` | `String` | ❌ **No** | Job title of the AuxBilling user |
| `AuxBillingFirstName` | `String` | ✅ **Yes** | First name of the AuxBilling user |
| `AuxBillingLastName` | `String` | ✅ **Yes** | Second name of the AuxBilling user |
| `AuxBillingAddress1` | `String` | ✅ **Yes** | Address1 of the AuxBilling user |
| `AuxBillingAddress2` | `String` | ❌ **No** | Address2 of the AuxBilling user |
| `AuxBillingCity` | `String` | ✅ **Yes** | City of the AuxBilling user |
| `AuxBillingStateProvince` | `String` | ✅ **Yes** | State/Province of the AuxBilling user |
| `AuxBillingStateProvinceChoice` | `String` | ❌ **No** | StateProvinceChoice of the AuxBilling user |
| `AuxBillingPostalCode` | `String` | ✅ **Yes** | PostalCode of the AuxBilling user |
| `AuxBillingCountry` | `String` | ✅ **Yes** | Country of the AuxBilling user |
| `AuxBillingPhone` | `String` | ✅ **Yes** | Phone number in the format +NNN.NNNNNNNNNN |
| `AuxBillingPhoneExt` | `String` | ❌ **No** | PhoneExt of the AuxBilling user |
| `AuxBillingFax` | `String` | ❌ **No** | Fax number in the format +NNN.NNNNNNNNNN |
| `AuxBillingEmailAddress` | `String` | ✅ **Yes** | Email address of the AuxBilling user |
| `BillingFirstName` | `String` | ❌ **No** | First name of the Billing user |
| `BillingLastName` | `String` | ❌ **No** | Second name of the Billing user |
| `BillingAddress1` | `String` | ❌ **No** | Address1 of the Billing user |
| `BillingAddress2` | `String` | ❌ **No** | Address2 of the Billing user |
| `BillingCity` | `String` | ❌ **No** | City of the Billing user |
| `BillingStateProvince` | `String` | ❌ **No** | State/Province of the Billing user |
| `BillingStateProvinceChoice` | `String` | ❌ **No** | StateProvinceChoice of the Billing user |
| `BillingPostalCode` | `String` | ❌ **No** | PostalCode of the Billing user |
| `BillingCountry` | `String` | ❌ **No** | Country of the Billing user |
| `BillingPhone` | `String` | ❌ **No** | Phone number in the format +NNN.NNNNNNNNNN |
| `BillingPhoneExt` | `String` | ❌ **No** | PhoneExt of the Billing user |
| `BillingFax` | `String` | ❌ **No** | Fax number in the format +NNN.NNNNNNNNNN |
| `BillingEmailAddress` | `String` | ❌ **No** | Email address of the Billing user |
| `BillingTaxNumber` | `String` | ❌ **No** | Tax number of the Billing user |
| `IdnCode` | `String` | ❌ **No** | Code of Internationalized Domain Name (please refer to the note below) |
| `Extended attributes` | `String` | ❌ **No** | Yes Required for .us, .eu, .ca, .co.uk, .org.uk, .me.uk, .nu , .com.au, .net.au, .org.au, .es, .nom.es, .com.es, .org.es, .de, .fr TLDs only |
| `Nameservers` | `String` | ❌ **No** | No Comma-separated list of custom nameservers to be associated with the domain name |
| `AddFreeWhoisguard` | `String` | ❌ **No** | Adds free domain privacy for the domain Default Value: no |
| `WGEnabled` | `String` | ❌ **No** | Enables free domain privacy for the domain Default Value: no |
| `IsPremiumDomain` | `Boolean` | ❌ **No** | Indication if the domain name is premium |
| `PremiumPrice` | `Currency` | ❌ **No** | Registration price for the premium domain |
| `EapFee` | `Currency` | ❌ **No** | Purchase fee for the premium domain during Early Access Program (EAP)* |

---

####  Domains - **SetContacts**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `DomainName` | `String` | ✅ **Yes** | The domain name to register |
| `RegistrantOrganizationName` | `String` | ❌ **No** | Organization of the Registrant user |
| `RegistrantJobTitle` | `String` | ❌ **No** | Job title of the Registrant user |
| `RegistrantFirstName` | `String` | ✅ **Yes** | First name of the Registrant user |
| `RegistrantLastName` | `String` | ✅ **Yes** | Second name of the Registrant user |
| `RegistrantAddress1` | `String` | ✅ **Yes** | Address1 of the Registrant user |
| `RegistrantAddress2` | `String` | ❌ **No** | Address2 of the Registrant user |
| `RegistrantCity` | `String` | ✅ **Yes** | City of the Registrant user |
| `RegistrantStateProvince` | `String` | ✅ **Yes** | State/Province of the Registrant user |
| `RegistrantStateProvinceChoice` | `String` | ❌ **No** | StateProvinceChoice of the Registrant user |
| `RegistrantPostalCode` | `String` | ✅ **Yes** | PostalCode of the Registrant user |
| `RegistrantCountry` | `String` | ✅ **Yes** | Country of the Registrant user |
| `RegistrantPhone` | `String` | ✅ **Yes** | Phone number in the format +NNN.NNNNNNNNNN |
| `RegistrantPhoneExt` | `String` | ❌ **No** | PhoneExt of the Registrant user |
| `RegistrantFax` | `String` | ❌ **No** | Fax number in the format +NNN.NNNNNNNNNN |
| `RegistrantEmailAddress` | `String` | ✅ **Yes** | Email address of the Registrant user |
| `TechOrganizationName` | `String` | ❌ **No** | Organization of the Tech user |
| `TechJobTitle` | `String` | ❌ **No** | Job title of the Tech user |
| `TechFirstName` | `String` | ✅ **Yes** | First name of the Tech user |
| `TechLastName` | `String` | ✅ **Yes** | Second name of the Tech user |
| `TechAddress1` | `String` | ✅ **Yes** | Address1 of the Tech user |
| `TechAddress2` | `String` | ❌ **No** | Address2 of the Tech user |
| `TechCity` | `String` | ✅ **Yes** | City of the Tech user |
| `TechStateProvince` | `String` | ✅ **Yes** | State/Province of the Tech user |
| `TechStateProvinceChoice` | `String` | ❌ **No** | StateProvinceChoice of the Tech user |
| `TechPostalCode` | `String` | ✅ **Yes** | PostalCode of the Tech user |
| `TechCountry` | `String` | ✅ **Yes** | Country of the Tech user |
| `TechPhone` | `String` | ✅ **Yes** | Phone number in the format +NNN.NNNNNNNNNN |
| `TechPhoneExt` | `String` | ❌ **No** | PhoneExt of the Tech user |
| `TechFax` | `String` | ❌ **No** | Fax number in the format +NNN.NNNNNNNNNN |
| `TechEmailAddress` | `String` | ✅ **Yes** | Email address of the Tech user |
| `AdminOrganizationName` | `String` | ❌ **No** | Organization of the Admin user |
| `AdminJobTitle` | `String` | ❌ **No** | Job title of the Admin user |
| `AdminFirstName` | `String` | ✅ **Yes** | First name of the Admin user |
| `AdminLastName` | `String` | ✅ **Yes** | Second name of the Admin user |
| `AdminAddress1` | `String` | ✅ **Yes** | Address1 of the Admin user |
| `AdminAddress2` | `String` | ❌ **No** | Address2 of the Admin user |
| `AdminCity` | `String` | ✅ **Yes** | City of the Admin user |
| `AdminStateProvince` | `String` | ✅ **Yes** | State/Province of the Admin user |
| `AdminStateProvinceChoice` | `String` | ❌ **No** | StateProvinceChoice of the Admin user |
| `AdminPostalCode` | `String` | ✅ **Yes** | PostalCode of the Admin user |
| `AdminCountry` | `String` | ✅ **Yes** | Country of the Admin user |
| `AdminPhone` | `String` | ✅ **Yes** | Phone number in the format +NNN.NNNNNNNNNN |
| `AdminPhoneExt` | `String` | ❌ **No** | PhoneExt of the Admin user |
| `AdminFax` | `String` | ❌ **No** | Fax number in the format +NNN.NNNNNNNNNN |
| `AdminEmailAddress` | `String` | ✅ **Yes** | Email address of the Admin user |
| `AuxBillingOrganizationName` | `String` | ❌ **No** | Organization of the AuxBilling user |
| `AuxBillingJobTitle` | `String` | ❌ **No** | Job title of the AuxBilling user |
| `AuxBillingFirstName` | `String` | ✅ **Yes** | First name of the AuxBilling user |
| `AuxBillingLastName` | `String` | ✅ **Yes** | Second name of the AuxBilling user |
| `AuxBillingAddress1` | `String` | ✅ **Yes** | Address1 of the AuxBilling user |
| `AuxBillingAddress2` | `String` | ❌ **No** | Address2 of the AuxBilling user |
| `AuxBillingCity` | `String` | ✅ **Yes** | City of the AuxBilling user |
| `AuxBillingStateProvince` | `String` | ✅ **Yes** | State/Province of the AuxBilling user |
| `AuxBillingStateProvinceChoice` | `String` | ❌ **No** | StateProvinceChoice of the AuxBilling user |
| `AuxBillingPostalCode` | `String` | ✅ **Yes** | PostalCode of the AuxBilling user |
| `AuxBillingCountry` | `String` | ✅ **Yes** | Country of the AuxBilling user |
| `AuxBillingPhone` | `String` | ✅ **Yes** | Phone number in the format +NNN.NNNNNNNNNN |
| `AuxBillingPhoneExt` | `String` | ❌ **No** | PhoneExt of the AuxBilling user |
| `AuxBillingFax` | `String` | ❌ **No** | Fax number in the format +NNN.NNNNNNNNNN |
| `AuxBillingEmailAddress` | `String` | ✅ **Yes** | Email address of the AuxBilling user |
| `Extended attributes` | `String` | ❌ **No** | Yes Required for .us, .eu, .ca, .co.uk, .org.uk, .me.uk, .nu , .asia, .com.au, .net.au, .org.au, .es, .nom.es, .com.es, .org.es, .de, .fr TLDs only |

---

####  Domains - **Check**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `DomainList` | `String` | ❌ **No** | Yes Comma-separated list of domains to check |

---

####  Domains - **Reactivate**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `DomainName` | `String` | ✅ **Yes** | Domain name to reactivate |
| `PromotionCode` | `String` | ❌ **No** | Promotional (coupon) code for reactivating the domain |
| `YearsToAdd` | `Number` | ❌ **No** | Number of years after expiry |
| `IsPremiumDomain` | `Boolean` | ❌ **No** | Indication if the domain name is premium |
| `PremiumPrice` | `Currency` | ❌ **No** | Reactivation price for the premium domain |

---

####  Domains - **Renew**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `DomainName` | `String` | ✅ **Yes** | Domain name to renew |
| `Years` | `Number` | ✅ **Yes** | Number of years to renew |
| `PromotionCode` | `String` | ❌ **No** | Promotional (coupon) code for renewing the domain |
| `IsPremiumDomain` | `Boolean` | ❌ **No** | Indication if the domain name is premium |
| `PremiumPrice` | `Currency` | ❌ **No** | Renewal price for the premium domain |

---

####  Domains - **GetRegistrarLock**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `DomainName` | `String` | ✅ **Yes** | Domain name to get status for |

---

####  Domains - **SetRegistrarLock**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `DomainName` | `String` | ✅ **Yes** | Domain name to set status for |
| `LockAction` | `String` | ❌ **No** | Possible values: LOCK, UNLOCK. Default Value: LOCK. |

---

### DOMAINS.DNS

####  Domains DNS - **SetDefault**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `SLD` | `String` | ✅ **Yes** | SLD of the DomainName |
| `TLD` | `String` | ✅ **Yes** | TLD of the DomainName |

---

####  Domains DNS - **SetCustom**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `SLD` | `String` | ✅ **Yes** | SLD of the DomainName |
| `TLD` | `String` | ✅ **Yes** | TLD of the DomainName |
| `Nameservers` | `String` | ✅ **Yes** | A comma-separated list of name servers to be associated with this domain |

---

####  Domains DNS - **GetList**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `SLD` | `String` | ✅ **Yes** | SLD of the DomainName |
| `TLD` | `String` | ✅ **Yes** | TLD of the DomainName |

---
 

####  Domains DNS - **GetHosts**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `SLD` | `String` | ✅ **Yes** | SLD of the domain to getHosts |
| `TLD` | `String` | ✅ **Yes** | TLD of the domain to getHosts |

---




####  Domains DNS - **GetEmailForwarding**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `DomainName` | `String` | ✅ **Yes** | Domain name to get settings |

---

####  Domains DNS - **SetEmailForwarding**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `DomainName` | `String` | ✅ **Yes** | Domain name to set settings |
| `MailBox[1..n]` | `String` | ❌ **No** | Yes MailBox for which you wish to set email forwarding. For example:example@namecheap.com |
| `ForwardTo[1..n]` | `String` | ❌ **No** | Yes Email address to forwardto.For example:example@gmail.com |

---

### DOMAINS.NS

####  Domains NS - **Create**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `SLD` | `String` | ✅ **Yes** | SLD of the DomainName |
| `TLD` | `String` | ✅ **Yes** | TLD of the DomainName |
| `Nameserver` | `String` | ✅ **Yes** | Nameserver to create |
| `IP` | `String` | ✅ **Yes** | Nameserver IP address |

---

####  Domains NS - **Delete**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `SLD` | `String` | ✅ **Yes** | SLD of the DomainName |
| `TLD` | `String` | ✅ **Yes** | TLD of the DomainName |
| `Nameserver` | `String` | ✅ **Yes** | Nameserver to delete |

---

####  Domains NS - **GetInfo**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `SLD` | `String` | ✅ **Yes** | SLD of the DomainName |
| `TLD` | `String` | ✅ **Yes** | TLD of the DomainName |
| `Nameserver` | `String` | ✅ **Yes** | Nameserver |

---

### DOMAINS.TRANSFER

####  Domains Transfer - **Create**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `DomainName` | `String` | ✅ **Yes** | Domain name to transfer |
| `Years` | `String` | ✅ **Yes** | Though it is possible to configure a transfer price up to 10 years, the duration should be set to 1 year only. |
| `EPPCode` | `String` | ✅ **Yes** | The EPPCode is required for transferring .biz, .ca, .cc, .co, .com, .com.pe, .in, .info, .me, .mobi, .net, net.pe, .org, .org.pe, .pe, .tv, .us domains only. |
| `PromotionCode` | `String` | ❌ **No** | Promotional (coupon) code for transfer |
| `AddFreeWhoisguard` | `String` | ❌ **No** | Adds free domain privacy for the domain Default Value: Yes |
| `WGenable` | `String` | ❌ **No** | Enables free domain privacy for the domain Default Value: No |

---

####  Domains Transfer - **GetStatus**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `TransferID` | `Number` | ✅ **Yes** | The unique Transfer ID which you get after placing a transfer request |

---

####  Domains Transfer - **UpdateStatus**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `TransferID` | `Number` | ✅ **Yes** | The unique Transfer ID which you get after placing a transfer request |
| `Resubmit` | `String` | ✅ **Yes** | The value 'true' resubmits the transfer |

---

### SSL

####  Ssl - **Create**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `Years` | `Number` | ✅ **Yes** | Number of years SSL will be issued for Allowed values: 1,2,3,4,5 |
| `Type` | `String` | ✅ **Yes** | SSL product name. See "Possible values for Type parameter" below this table. |
| `SANStoADD` | `Number` | ❌ **No** | Defines number of add-on domains to be purchased in addition to the default number of domains included into a multi-domain certificate. |
| `PromotionCode` | `String` | ❌ **No** | Promotional (coupon) code for the certificate Possible values for Type parameter: PositiveSSL, EssentialSSL, InstantSSL, InstantSSL Pro, PremiumSSL, EV SSL, PositiveSSL Wildcard, EssentialSSL Wildcard, PremiumSSL Wildcard, PositiveSSL Multi Domain, Multi Domain SSL, Unified Communications, EV Multi Domain SSL. SSL certificates classification by domain coverage and validation type: Single-domain: Domain Validation (DV): PositiveSSL, EssentialSSL, Organization Validation (OV): InstantSSL, InstantSSL Pro, PremiumSSL Extended Validation (EV): EV SSL Wildcard: Domain Validation (DV): PositiveSSL Wildcard, EssentialSSL Wildcard Organization Validation (OV):  PremiumSSL Wildcard Multi-domain: Domain Validation (DV): PositiveSSL Multi Domain Organization Validation (OV): Multi Domain SSL, Unified Communications Extended Validation (EV): EV Multi Domain SSL All multi-domain certificates have a default number of domains included in the basic setup (without SANS), a max total number of domains, and a max SANStoAdd value Domains included Max total domains Max SANStoADD value 3 100 97 |

---

####  Ssl - **GetList**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `ListType` | `String` | ❌ **No** | Possible values are ALL,Processing,EmailSent,TechnicalProblem,InProgress, Completed,Deactivated,Active,Cancelled,NewPurchase, NewRenewal. Default Value: All |
| `SearchTerm` | `String` | ❌ **No** | Keyword to look for on the SSL list |
| `Page` | `Number` | ❌ **No** | Page to return Default Value: 1 |
| `PageSize` | `Number` | ❌ **No** | Total number of SSL certificates to display in a page. Minimum value is 10 and maximum value is 100. Default Value: 20 |
| `SortBy` | `String` | ❌ **No** | Possible values are PURCHASEDATE, PURCHASEDATE_DESC, SSLTYPE, SSLTYPE_DESC, EXPIREDATETIME, EXPIREDATETIME_DESC,Host_Name, Host_Name_DESC. |

---

####  Ssl - **ParseCSR**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `csr` | `String` | ✅ **Yes** | Certificate Signing Request |
| `CertificateType` | `String` | ❌ **No** | Type of SSL Certificate Note: *This parameter is not mandatory, but we recommend specifying it for each call. |

---

####  Ssl - **GetApproveEmailList**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `DomainName` | `String` | ✅ **Yes** | Domain name to get the list |
| `CertificateType` | `String` | ✅ **Yes** | Type of SSL certificate |

---

####  Ssl - **Activate**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `CertificateID` | `number` | ✅ **Yes** | Unique identifier of SSL certificate to be activated |
| `CSR` | `string` | ✅ **Yes** | Certificate Signing Request (CSR) |
| `AdminEmailAddress` | `string` | ✅ **Yes** | Email address to send signed SSL certificate file to |
| `WebServerType` | `string` | ❌ **No** | Server software where SSL will be installed. Defines SSL certificate file format (PEM or PKCS7). Allowed values: apacheopenssl, apachessl, apacheraven, apachessleay, apache2, apacheapachessl, tomcat, cpanel, ipswitch, plesk, weblogic, website, webstar, nginx, iis, iis4, iis5, c2net, ibmhttp, iplanet, domino, dominogo4625, dominogo4626, netscape, zeusv3, cobaltseries, ensim, hsphere, other |
| `UniqueValue` | `string` | ❌ **No** | Unique identifier of SSL issue/reissue request. If not provided, it is created by the Namecheap system. Domain Control Validation (DCV) Any domain in a certificate request must pass Domain Control Validation (DCV). This procedure ensures that a requested domain exists and that the certificate request is coming from an authorized source. |
| `ApproverEmail` | `string` | ❌ **No** | Sets method to pass DCV through. Allowed values: - one of the domain-related email addresses returned by getApproverEmailList API. - HTTPCSRHASH, CNAMECSRHASH (multi-domain certificates only). * Becomes required if none of HTTPDCValidation or DNSDCValidation is supplied |
| `HTTPDCValidation` | `bool` | ❌ **No** | Sets all domains in certificate request to be validated through HTTP DCV. This method is not available for Wildcard certificates. |
| `DNSDCValidation` | `bool` | ❌ **No** | Sets all domains in certificate requested domains to be validated through CNAME DCV Multi-domain specific These parameters are specific to multi-domain certificate types (PositiveSSL Multi-Domain, Multi-Domain SSL, Unified Communications, EV Multi-Domain SSL). |
| `DNSNames` | `string` | ❌ **No** | Specifies domain names to be included into the certificate request in addition to the Common Name in (CSR) Format: a comma-separated list of Fully-Qualified Domain Names. Number of items must be less or equal to the number of purchased additional domains (SANSCount). Use getInfo API to check SANSCount. Use purchaseMoreSans API to increase SANSCount |
| `DNSApproverEmails` | `string` | ❌ **No** | Sets method to pass DCV through for each domain in the certificate request. * Becomes required if at least one domain is passed in DNSNames Format: a comma-separated list of DCV methods that corresponds each domain supplied in DNSNames. One DCV method for each domain. Allowed values: one of the domain-related email addresses returned by getApproverEmailList API, HTTPCSRHASH, CNAMECSRHASH OV & EV These parameters are common to Organization Validation (OV) and Extended Validation (EV) certificate types. (InstantSSL, InstantSSL Pro, PremiumSSL, PremiumSSL Wildcard, Multi Domain SSL, Unified Communications, EV SSL, EV Multi Domain SSL) |
| `AdminOrganizationName` | `string` | ❌ **No** | Organization name to be validated by Comodo validation staff and encoded into the issued certificate. If not supplied, "O" (organization) value from CSR will be used. |
| `OrganizationDepartment` | `string` | ❌ **No** | Organizational Unit Name (e.g. company department) |
| `AdminCountry` | `string` | ❌ **No** | Organization country name to be validated by Comodo validation staff and encoded into the issued certificate. * Not required for OV, required for EV Format: Two-letter ISO 3166-1 alpha-2 country code. Restrictions apply. |
| `AdminStateProvince` | `string` | ❌ **No** | Organization state or province to be validated by Comodo validation staff and encoded into the issued certificate. * Not required for OV, required for EV |
| `AdminCity` | `string` | ❌ **No** | Organization city or locality to be validated by Comodo validation staff and encoded into the issued certificate. * Not required for OV, required for EV |
| `AdminAddress1` | `string` | ❌ **No** | Organization street address to be validated by Comodo validation staff and encoded into the issued certificate. Not required for OV, required for EV. |
| `AdminAddress2` | `string` | ❌ **No** | Additional organization street address to be validated by Comodo validation staff and encoded into the issued certificate. |
| `AdminPostalCode` | `string` | ❌ **No** | Organization postal code to be validated by Comodo validation staff and encoded into the issued certificate. * Not required for OV, required for EV |
| `AdminPhone` | `string` | ❌ **No** | Organization phone number registered in any reputable online database used for certificate request verification callback |
| `OrganizationDUNS` | `string` | ❌ **No** | Organization's number in DUN & Bradstreet company database EV only These parameters are common only to Extended Validation (EV) certificate types (EV SSL, EV Multi-Domain SSL) |
| `CompanyIncorporationCountry` | `string` | ✅ **Yes** | Country where the organization’s legal existence was established (e.g., where it was incorporated) Format: Two-letter ISO 3166-1 alpha-2 country code. |
| `CompanyIncorporationStateProvince` | `string` | ❌ **No** | State or province where the organization’s legal existence was established |
| `CompanyIncorporationLocality` | `string` | ❌ **No** | City or locality where the organization’s legal existence was established |
| `CompanyIncorporationDate` | `string` | ❌ **No** | Date when the organization’s legal existence was established |
| `CompanyDBA` | `string` | ❌ **No** | Organization's "Doing business as" name (assumed name / trade name) |
| `CompanyRegistrationNumber` | `string` | ❌ **No** | Number assigned to an organization by an Incorporating Agency OV only These parameters are common only to Organization Validation (OV) certificate types (InstantSSL, InstantSSL Pro, PremiumSSL, PremiumSSL Wildcard, Multi Domain SSL, Unified Communications) |
| `OrganizationRepFirstName` | `string` | ❌ **No** | Full-time organization representative's first name |
| `OrganizationRepLastName` | `string` | ❌ **No** | Full-time organization representative's last name |
| `OrganizationRepTitle` | `string` | ❌ **No** | Full-time organization representative's job title |
| `OrganizationRepPhone` | `string` | ❌ **No** | Full-time organization representative's phone number |
| `OrganizationRepEmailAddress` | `string` | ❌ **No** | Organization representative's contact email to send OV callback email to |

---

####  Ssl - **ResendApproverEmail**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `CertificateID` | `String` | ✅ **Yes** | The unique certificate ID that you get after calling ssl.create command |

---

####  Ssl - **GetInfo**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `CertificateID` | `Number` | ✅ **Yes** | Unique ID of the SSL certificate Obtaining the certificate: If wish to have a certificate in the appropriate format returned for active certificate, you should use the following parameters: |
| `Returncertificate` | `String` | ❌ **No** | A flag for returning certificate in response |
| `Returntype` | `String` | ❌ **No** | Type of returned certificate. Parameter takes “Individual” (for X.509 format) or “PKCS7” values. Note: *Parameter is required, if Returncert was set to true. |

---

####  Ssl - **Renew**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `CertificateID` | `Number` | ✅ **Yes** | Unique ID of the SSL certificate you wish to renew |
| `Years` | `Number` | ✅ **Yes** | Number of years renewal SSL will be issued for Allowed values: 1,2,3,4,5 |
| `SSLType` | `String` | ✅ **Yes** | SSL product name. See "Possible values for SSLType parameter" below this table. |
| `PromotionCode` | `String` | ❌ **No** | Promotional (coupon) code for the certificate |

---

####  Ssl - **Reissue**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `CertificateID` | `number` | ✅ **Yes** | Unique identifier of SSL certificate to be reissued |
| `CSR` | `string` | ✅ **Yes** | Certificate Signing Request (CSR) |
| `AdminEmailAddress` | `string` | ❌ **No** | Email address to send signed SSL certificate file to. It is not possible to change AdminEmailAddress in reissue due to limitation from Certificate Authority. SSL file will be sent to AdminEmailAddress used in the initial activate call. |
| `WebServerType` | `string` | ❌ **No** | Server software where SSL will be installed. Defines SSL certificate file format (PEM or PKCS7). Allowed values: apacheopenssl, apachessl, apacheraven, apachessleay, apache2, apacheapachessl, tomcat, cpanel, ipswitch, plesk, weblogic, website, webstar, nginx, iis, iis4, iis5, c2net, ibmhttp, iplanet, domino, dominogo4625, dominogo4626, netscape, zeusv3, cobaltseries, ensim, hsphere, other |
| `UniqueValue` | `string` | ❌ **No** | Unique identifier of SSL issue/reissue request. If not provided, it is created by the Namecheap system. Domain Control Validation (DCV) Any domain in a certificate request must pass Domain Control Validation (DCV). This procedure ensures that a requested domain exists and that the certificate request is coming from an authorized source. |
| `ApproverEmail` | `string` | ❌ **No** | Sets method to pass DCV through. Allowed values: - one of the domain-related email addresses returned by getApproverEmailList API. - HTTPCSRHASH, CNAMECSRHASH (multi-domain certificates only). * Becomes required if none of HTTPDCValidation or DNSDCValidation is supplied |
| `HTTPDCValidation` | `bool` | ❌ **No** | Sets all domains in certificate request to be validated through HTTP DCV. This method is not available for Wildcard certificates. |
| `DNSDCValidation` | `bool` | ❌ **No** | Sets all domains in certificate requested domains to be validated through CNAME DCV Multi-domain specific These parameters are specific to multi-domain certificate types (PositiveSSL Multi-Domain, Multi-Domain SSL, Unified Communications, EV Multi-Domain SSL). |
| `DNSNames` | `string` | ❌ **No** | Specifies domain names to be included into the certificate request in addition to the Common Name in (CSR) Format: a comma-separated list of Fully-Qualified Domain Names. Number of items must be less or equal to the number of purchased additional domains (SANSCount). Use getInfo API to check SANSCount. Use purchaseMoreSans API to increase SANSCount |
| `DNSApproverEmails` | `string` | ❌ **No** | Sets method to pass DCV through for each domain in the certificate request. * Becomes required if at least one domain is passed in DNSNames Format: a comma-separated list of DCV methods that corresponds each domain supplied in DNSNames. One DCV method for each domain. Allowed values: one of the domain-related email addresses returned by getApproverEmailList API, HTTPCSRHASH, CNAMECSRHASH OV & EV These parameters are common to Organization Validation (OV) and Extended Validation (EV) certificate types. (InstantSSL, InstantSSL Pro, PremiumSSL, PremiumSSL Wildcard, Multi Domain SSL, Unified Communications, EV SSL, EV Multi Domain SSL) |
| `AdminOrganizationName` | `string` | ❌ **No** | Organization name to be validated by Comodo validation staff and encoded into the issued certificate. If not supplied, "O" (organization) value from CSR will be used. |
| `OrganizationDepartment` | `string` | ❌ **No** | Organizational Unit Name (e.g. company department). |
| `AdminCountry` | `string` | ❌ **No** | Organization country name to be validated by Comodo validation staff and encoded into the issued certificate. * Not required for OV, required for EV Format: Two-letter ISO 3166-1 alpha-2 country code. Restrictions apply. Cannot be changed after 45 days since first certificate issuance - altered values will be ignored and details from the latest issued certificate used. |
| `AdminStateProvince` | `string` | ❌ **No** | Organization state or province to be validated by Comodo validation staff and encoded into the issued certificate. * Not required for OV, required for EV |
| `AdminCity` | `string` | ❌ **No** | Organization city or locality to be validated by Comodo validation staff and encoded into the issued certificate. * Not required for OV, required for EV |
| `AdminAddress1` | `string` | ❌ **No** | Organization street address to be validated by Comodo validation staff and encoded into the issued certificate. Not required for OV, required for EV. |
| `AdminAddress2` | `string` | ❌ **No** | Additional organization street address to be validated by Comodo validation staff and encoded into the issued certificate. |
| `AdminPostalCode` | `string` | ❌ **No** | Organization postal code to be validated by Comodo validation staff and encoded into the issued certificate. * Not required for OV, required for EV |
| `AdminPhone` | `string` | ❌ **No** | Organization phone number registered in any reputable online database used for certificate request verification callback |
| `OrganizationDUNS` | `string` | ❌ **No** | Organization's number in DUN & Bradstreet company database Organization name and some organization details cannot be changed through reissue if reissue is made on/after 45 days since the initial order issuance. Altered values will be ignored and values encoded in the latest issued certificate will be used, reissue call will go through, but a <Warning> will be added into the API response. Parameters affected: AdminOrganizationName, AdminCountry, AdminStateProvince, AdminCity, AdminAddress1, AdminPostalCode EV only These parameters are common only to Extended Validation (EV) certificate types (EV SSL, EV Multi-Domain SSL) |
| `CompanyIncorporationCountry` | `string` | ❌ **No** | Country where the organization’s legal existence was established (e.g., where it was incorporated) Format: Two-letter ISO 3166-1 alpha-2 country code. |
| `CompanyIncorporationStateProvince` | `string` | ❌ **No** | State or province where the organization’s legal existence was established |
| `CompanyIncorporationLocality` | `string` | ❌ **No** | City or locality where the organization’s legal existence was established |
| `CompanyIncorporationDate` | `string` | ❌ **No** | Date when the organization’s legal existence was established |
| `CompanyDBA` | `string` | ❌ **No** | Organization's "Doing business as" name (assumed name / trade name) |
| `CompanyRegistrationNumber` | `string` | ❌ **No** | Number assigned to an organization by an Incorporating Agency Some organization details cannot be changed through reissue if reissue is made on/after 45 days since the initial order issuance. Altered values will be ignored and values encoded in the latest issued certificate will be used, reissue call will go through, but a <Warning> will be added into the API response. Parameters affected: CompanyIncorporationCountry, CompanyIncorporationStateProvince, CompanyIncorporationLocality, CompanyIncorporationDate, CompanyDBA OV only These parameters are common only to Organization Validation (OV) certificate types (InstantSSL, InstantSSL Pro, PremiumSSL, PremiumSSL Wildcard, Multi Domain SSL, Unified Communications) |
| `OrganizationRepFirstName` | `string` | ❌ **No** | Full-time organization representative's first name |
| `OrganizationRepLastName` | `string` | ❌ **No** | Full-time organization representative's last name |
| `OrganizationRepTitle` | `string` | ❌ **No** | Full-time organization representative's job title |
| `OrganizationRepPhone` | `string` | ❌ **No** | Full-time organization representative's phone number |
| `OrganizationRepEmailAddress` | `string` | ❌ **No** | Organization representative's contact email to send OV callback email to |

---

####  Ssl - **ResendFulfillmentEmail**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `CertificateID` | `String` | ✅ **Yes** | The unique certificate ID that you get after calling ssl.create command |

---

####  Ssl - **PurchaseMoreSans**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `CertificateID` | `Number` | ✅ **Yes** | ID of the certificate for which you wish to purchase more add-on domains |
| `NumberOfSANSToAdd` | `Number` | ✅ **Yes** | Number of add-on domains to be ordered |

---

####  Ssl - **RevokeCertificate**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `CertificateID` | `Number` | ✅ **Yes** | ID of the certificate for you wish to revoke Default Value: 1 |
| `CertificateType` | `String` | ✅ **Yes** | Type of SSL Certificate |

---

### USERS

####  Users - **GetPricing**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `ProductType` | `String` | ✅ **Yes** | Product Type to get pricing information |
| `ProductCategory` | `String` | ❌ **No** | Specific category within a product type |
| `PromotionCode` | `String` | ❌ **No** | Promotional (coupon) code for the user |
| `ActionName` | `String` | ❌ **No** | Specific action within a product type |
| `ProductName` | `String` | ❌ **No** | The name of the product within a product type Possible values for ProductType, ProductCategory, ActionName and ProductName parameters: |
| `ProductType` | `Product Category` | ProductName | - |
| `DOMAIN` | `DOMAINS` | COM | - |
| `SSLCERTIFICATE` | `COMODO` | INSTANTSSL | - |

---

####  Users - **ChangePassword**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `OldPassword` | `String` | ✅ **Yes** | Old password of the user |
| `NewPassword` | `String` | ✅ **Yes** | New password of the user |

---

####  Users - **Update**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `FirstName` | `String` | ✅ **Yes** | First name of the user |
| `LastName` | `String` | ✅ **Yes** | Last name of the user |
| `JobTitle` | `String` | ❌ **No** | Job designation of the user |
| `Organization` | `String` | ❌ **No** | Organization of the user |
| `Address1` | `String` | ✅ **Yes** | StreetAddress1 of the user |
| `Address2` | `String` | ❌ **No** | StreetAddress2 of the user |
| `City` | `String` | ✅ **Yes** | City of the user |
| `StateProvince` | `String` | ✅ **Yes** | State/Province of the user |
| `Zip` | `String` | ✅ **Yes** | Zip/Postal code of the user |
| `Country` | `String` | ✅ **Yes** | Two letter country code of the user |
| `EmailAddress` | `String` | ✅ **Yes** | Email address of the user |
| `Phone` | `String` | ✅ **Yes** | Phone number in the format +NNN.NNNNNNNNNN |
| `PhoneExt` | `String` | ❌ **No** | PhoneExt of the user |
| `Fax` | `String` | ❌ **No** | Fax number in the format +NNN.NNNNNNNNNN |

---

####  Users - **CreateAddFundsRequest**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `Username` | `String` | ✅ **Yes** | Username to add funds to |
| `PaymentType` | `String` | ✅ **Yes** | Allowed payment value: Creditcard |
| `Amount` | `Number` | ✅ **Yes** | Amount to add |
| `ReturnUrl` | `String` | ✅ **Yes** | A valid URL to which the user should be redirected once payment is complete |

---

####  Users - **GetAddFundsStatus**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `TokenId` | `String` | ✅ **Yes** | The Unique ID that you received after calling namecheap.users.createaddfundsrequest method |

---

####  Users - **Create**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `NewUserName` | `String` | ✅ **Yes** | Username for the new user account |
| `NewUserPassword` | `String` | ✅ **Yes** | Password for the new user account |
| `EmailAddress` | `String` | ✅ **Yes** | Email address of the user |
| `IgnoreDuplicateEmailAddress` | `String` | ❌ **No** | By default, it ignores to check if the email address is already in use. Default Value: Yes |
| `FirstName` | `String` | ✅ **Yes** | First name of the user |
| `LastName` | `String` | ✅ **Yes** | Last name of the user |
| `AcceptTerms` | `Number` | ✅ **Yes** | Terms of agreement. The Value should be 1 for user account creation. Default Value: 1 |
| `AcceptNews` | `Number` | ❌ **No** | Possible values are 0 and 1. Value should be 1 if the user wants to recieve newsletters else it should be 0. |
| `JobTitle` | `String` | ❌ **No** | Job designation of the user |
| `Organization` | `String` | ❌ **No** | Organization of the user |
| `Address1` | `String` | ✅ **Yes** | StreetAddress1 of the user |
| `Address2` | `String` | ❌ **No** | StreetAddress2 of the user |
| `City` | `String` | ✅ **Yes** | City of the user |
| `StateProvince` | `String` | ✅ **Yes** | State/Province of the user |
| `Zip` | `String` | ✅ **Yes** | Zip/Postal code of the user |
| `Country` | `String` | ✅ **Yes** | Two letter country code of the user |
| `Phone` | `String` | ✅ **Yes** | Phone number in the format +NNN.NNNNNNNNNN |
| `PhoneExt` | `String` | ❌ **No** | PhoneExt of the user |
| `Fax` | `String` | ❌ **No** | Fax number in the format +NNN.NNNNNNNNNN |

---

####  Users - **Login**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `Password` | `String` | ✅ **Yes** | Password of the user account |

---

### USER.ADDRESS

####  User Address - **Create**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `AddressName` | `String` | ✅ **Yes** | Address name to create |
| `DefaultYN` | `Number` | ❌ **No** | Possible values are 0 and 1.If the value of this parameter is set to 1, the address is set as default address for the user. |
| `EmailAddress` | `String` | ✅ **Yes** | Email address of the user |
| `FirstName` | `String` | ✅ **Yes** | First name of the user |
| `LastName` | `String` | ✅ **Yes** | Last name of the user |
| `JobTitle` | `String` | ❌ **No** | Job designation of the user |
| `Organization` | `String` | ❌ **No** | Organization of the user |
| `Address1` | `String` | ✅ **Yes** | StreetAddress1 of the user |
| `Address2` | `String` | ❌ **No** | StreetAddress2 of the user |
| `City` | `String` | ✅ **Yes** | City of the user |
| `StateProvince` | `String` | ✅ **Yes** | State/Province of the user |
| `StateProvinceChoice` | `String` | ✅ **Yes** | State/Province choice of the user |
| `Zip` | `String` | ✅ **Yes** | Zip/Postal code of the user |
| `Country` | `String` | ✅ **Yes** | Two letter country code of the user |
| `Phone` | `String` | ✅ **Yes** | Phone number in the format +NNN.NNNNNNNNNN |
| `PhoneExt` | `String` | ❌ **No** | PhoneExt of the user |
| `Fax` | `String` | ❌ **No** | Fax number in the format +NNN.NNNNNNNNNN |

---

####  User Address - **Delete**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `AddressId` | `Number` | ✅ **Yes** | The unique AddressID to delete |

---

####  User Address - **GetInfo**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `AddressId` | `Number` | ✅ **Yes** | The unique AddressID |

---

####  User Address - **SetDefault**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `AddressId` | `Number` | ✅ **Yes** | The unique addressID to set default |

---

### DOMAINPRIVACY

####  Domain Privacy - **ChangeEmailAddress**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `WhoisguardID` | `Number` | ✅ **Yes** | The unique domain privacy ID that you wish to change |

---

####  Domain Privacy - **Enable**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `WhoisguardID` | `Number` | ✅ **Yes** | The unique domain privacy ID which you get |
| `ForwardedToEmail` | `String` | ✅ **Yes** | The email address to which domain privacy emails are to be forwarded |

---

####  Domain Privacy - **Disable**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `WhoisguardID` | `Number` | ✅ **Yes** | The unique domain privacy ID which has to be disabled. |

---

####  Domain Privacy - **GetList**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `ListType` | `String` | ❌ **No** | Possible values are ALL, ALLOTED, FREE, DISCARD. Default Value: ALL |
| `Page` | `Number` | ❌ **No** | Page to return Default Value: 1 PageSize |
| `Number` | `20` | Number of domain privacy subscriptions to be listed on a page. Minimum value: 2; Maximum value: 100 | - |

---

####  Domain Privacy - **Renew**

##### Parameters

| Name | Type | Required? | Description |
|---|---|---|---|
| `WhoisguardID` | `String` | ✅ **Yes** | Domain privacy ID to renew |
| `Years` | `Number` | ✅ **Yes** | Number of years to renew Default Value: 1 PromotionCode |
| `Number` | `20` | Promotional (coupon) code for renewing the domain privacy | - |

---


## Error Handling

This SDK abstracts Namecheap's XML errors into a native Go error type.

```go
if err != nil {
    var apiErr *namecheap.APIErrorResponse
    if errors.As(err, &apiErr) {
        log.Printf("Namecheap API Errors: %v", apiErr.Errors)
    } else {
        log.Printf("Network/HTTP Error: %v", err)
    }
}
```

## Custom HTTP Client & Timeouts

The SDK provides default HTTP limits but allows configuration inside `Config`. You can also configure max retries for exponential backoff.

```go
cfg := namecheap.Config{
    // ... basic auth ...
    MaxRetries: 5,                  // Retries a 429/timeout up to 5 times
    Timeout:    10 * time.Second,   // Global http client timeout
}
```

## Sandbox vs Production

Namecheap requires requests to explicitly target either the Sandbox or Production environment:

- **Sandbox:** `https://api.sandbox.namecheap.com/xml.response`
- **Production:** `https://api.namecheap.com/xml.response`

**Always test your code against Sandbox first!** The SDK defaults to Production unless `Sandbox: true` is passed into `Config{}`.

## Versioning

We maintain proper SemVer. Pin to branches/tags using Go modules.

---

*(Documentation generated from Namecheap API Reference. Visit [Namecheap API Docs](https://www.namecheap.com/support/api/methods/) for updates on request param limits.)*
