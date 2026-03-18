package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/PradhishDM/namecheap-go"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {
	// Attempt to load .env from current dir or parent dir (if running inside example/)
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	apiUser := os.Getenv("NAMECHEAP_API_USER")
	apiKey := os.Getenv("NAMECHEAP_API_KEY")
	username := os.Getenv("NAMECHEAP_USERNAME")
	clientIP := os.Getenv("NAMECHEAP_CLIENT_IP")

	if apiUser == "" || apiKey == "" || username == "" || clientIP == "" {
		log.Fatal("Missing required environment variables. Please check your .env file.")
	}

	client, err := namecheap.NewClient(namecheap.Config{
		APIUser:  apiUser,
		APIKey:   apiKey,
		UserName: username,
		ClientIP: clientIP,
		Sandbox:  true,
	})
	if err != nil {
		log.Fatal(err)
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api", func(r chi.Router) {
		// GetTldList
		r.Get("/tlds", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			tldResp, err := client.Domains.GetTldList(req.Context())
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(tldResp)
		})

		// GetList
		r.Get("/domains", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			listResp, err := client.Domains.GetList(req.Context())
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(listResp)
		})

		// GetContacts (requires domain query param e.g. /api/contacts?domain=example.com)
		r.Get("/contacts", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			domainName := req.URL.Query().Get("domain")
			if domainName == "" {
				http.Error(w, `{"error": "domain query parameter is required"}`, http.StatusBadRequest)
				return
			}

			contactsResp, err := client.Domains.GetContacts(req.Context(), domainName)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(contactsResp)
		})

		// GetInfo (requires domain query param e.g. /api/info?domain=example.com)
		r.Get("/info", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			domainName := req.URL.Query().Get("domain")
			if domainName == "" {
				http.Error(w, `{"error": "domain query parameter is required"}`, http.StatusBadRequest)
				return
			}

			infoResp, err := client.Domains.GetInfo(req.Context(), domainName)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(infoResp)
		})

		// GetRegistrarLock (requires domain query param e.g. /api/registrarlock?domain=example.com)
		r.Get("/registrarlock", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			domainName := req.URL.Query().Get("domain")
			if domainName == "" {
				http.Error(w, `{"error": "domain query parameter is required"}`, http.StatusBadRequest)
				return
			}

			lockResp, err := client.Domains.GetRegistrarLock(req.Context(), domainName)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(lockResp)
		})

		// SetRegistrarLock (expects POST with JSON body matching namecheap.DomainSetRegistrarLockRequest)
		r.Post("/registrarlock/set", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var lockReq namecheap.DomainSetRegistrarLockRequest
			if err := json.NewDecoder(req.Body).Decode(&lockReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			setLockResp, err := client.Domains.SetRegistrarLock(req.Context(), &lockReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(setLockResp)
		})

		// DomainsDNS.SetDefault (expects POST with JSON body matching namecheap.DomainDNSSetDefaultRequest)
		r.Post("/dns/setdefault", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var dnsReq namecheap.DomainDNSSetDefaultRequest
			if err := json.NewDecoder(req.Body).Decode(&dnsReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			dnsResp, err := client.DomainsDNS.SetDefault(req.Context(), &dnsReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(dnsResp)
		})

		// DomainsDNS.SetCustom (expects POST with JSON body matching namecheap.DomainDNSSetCustomRequest)
		r.Post("/dns/setcustom", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var dnsReq namecheap.DomainDNSSetCustomRequest
			if err := json.NewDecoder(req.Body).Decode(&dnsReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			dnsResp, err := client.DomainsDNS.SetCustom(req.Context(), &dnsReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(dnsResp)
		})

		// DomainsDNS.GetList (requires SLD and TLD query params e.g. /api/dns/list?sld=domain&tld=com)
		r.Get("/dns/list", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			sld := req.URL.Query().Get("sld")
			tld := req.URL.Query().Get("tld")
			if sld == "" || tld == "" {
				http.Error(w, `{"error": "sld and tld query parameters are required"}`, http.StatusBadRequest)
				return
			}

			listResp, err := client.DomainsDNS.GetList(req.Context(), sld, tld)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(listResp)
		})

		// DomainsDNS.GetHosts (requires SLD and TLD query params e.g. /api/dns/hosts?sld=domain&tld=com)
		r.Get("/dns/hosts", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			sld := req.URL.Query().Get("sld")
			tld := req.URL.Query().Get("tld")
			if sld == "" || tld == "" {
				http.Error(w, `{"error": "sld and tld query parameters are required"}`, http.StatusBadRequest)
				return
			}

			hostsResp, err := client.DomainsDNS.GetHosts(req.Context(), sld, tld)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(hostsResp)
		})

		// DomainsDNS.GetEmailForwarding (requires domain query param e.g. /api/dns/emailforwarding?domain=example.com)
		r.Get("/dns/emailforwarding", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			domainName := req.URL.Query().Get("domain")
			if domainName == "" {
				http.Error(w, `{"error": "domain query parameter is required"}`, http.StatusBadRequest)
				return
			}

			emailFwdResp, err := client.DomainsDNS.GetEmailForwarding(req.Context(), domainName)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(emailFwdResp)
		})

		// DomainsDNS.SetEmailForwarding (expects POST with JSON body matching namecheap.DomainDNSSetEmailForwardingRequest)
		r.Post("/dns/emailforwarding/set", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var fwdReq namecheap.DomainDNSSetEmailForwardingRequest
			if err := json.NewDecoder(req.Body).Decode(&fwdReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			fwdResp, err := client.DomainsDNS.SetEmailForwarding(req.Context(), &fwdReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(fwdResp)
		})

		// DomainsDNS.SetHosts (expects POST with JSON body matching namecheap.DomainDNSSetHostsRequest)
		r.Post("/dns/hosts/set", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var hostsReq namecheap.DomainDNSSetHostsRequest
			if err := json.NewDecoder(req.Body).Decode(&hostsReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			hostsResp, err := client.DomainsDNS.SetHosts(req.Context(), &hostsReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(hostsResp)
		})

		// DomainsNS.Create (expects POST with JSON body matching namecheap.DomainNSCreateRequest)
		r.Post("/ns/create", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var nsReq namecheap.DomainNSCreateRequest
			if err := json.NewDecoder(req.Body).Decode(&nsReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			nsResp, err := client.DomainsNS.Create(req.Context(), &nsReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(nsResp)
		})

		// DomainsNS.Delete (expects POST with JSON body matching namecheap.DomainNSDeleteRequest)
		r.Post("/ns/delete", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var nsReq namecheap.DomainNSDeleteRequest
			if err := json.NewDecoder(req.Body).Decode(&nsReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			nsResp, err := client.DomainsNS.Delete(req.Context(), &nsReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(nsResp)
		})

		// DomainsNS.GetInfo (requires SLD, TLD, Nameserver query params e.g. /api/ns/info?sld=domain&tld=com&nameserver=ns1.domain.com)
		r.Get("/ns/info", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			sld := req.URL.Query().Get("sld")
			tld := req.URL.Query().Get("tld")
			nameserver := req.URL.Query().Get("nameserver")
			if sld == "" || tld == "" || nameserver == "" {
				http.Error(w, `{"error": "sld, tld, and nameserver query parameters are required"}`, http.StatusBadRequest)
				return
			}

			infoResp, err := client.DomainsNS.GetInfo(req.Context(), sld, tld, nameserver)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(infoResp)
		})

		// DomainsNS.Update (expects POST with JSON body matching namecheap.DomainNSUpdateRequest)
		r.Post("/ns/update", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var nsReq namecheap.DomainNSUpdateRequest
			if err := json.NewDecoder(req.Body).Decode(&nsReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			nsResp, err := client.DomainsNS.Update(req.Context(), &nsReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(nsResp)
		})

		// DomainsTransfer.Create (expects POST with JSON body matching namecheap.DomainTransferCreateRequest)
		r.Post("/transfer/create", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var transferReq namecheap.DomainTransferCreateRequest
			if err := json.NewDecoder(req.Body).Decode(&transferReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			transferResp, err := client.DomainsTransfer.Create(req.Context(), &transferReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(transferResp)
		})

		// DomainsTransfer.GetStatus (requires transferid query param e.g. /api/transfer/status?transferid=15)
		r.Get("/transfer/status", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			transferID := req.URL.Query().Get("transferid")
			if transferID == "" {
				http.Error(w, `{"error": "transferid query parameter is required"}`, http.StatusBadRequest)
				return
			}

			statusResp, err := client.DomainsTransfer.GetStatus(req.Context(), transferID)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(statusResp)
		})

		// DomainsTransfer.UpdateStatus (expects POST with JSON body matching namecheap.DomainTransferUpdateStatusRequest)
		r.Post("/transfer/updatestatus", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var updateStatusReq namecheap.DomainTransferUpdateStatusRequest
			if err := json.NewDecoder(req.Body).Decode(&updateStatusReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			updateStatusResp, err := client.DomainsTransfer.UpdateStatus(req.Context(), &updateStatusReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(updateStatusResp)
		})

		// DomainsTransfer.GetList (expects POST with JSON body matching namecheap.DomainTransferGetListRequest or empty body for defaults)
		r.Post("/transfer/list", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var listReq namecheap.DomainTransferGetListRequest
			// Ignore decode error if body is empty, since all fields are optional
			if req.Body != nil {
				json.NewDecoder(req.Body).Decode(&listReq)
			}

			listResp, err := client.DomainsTransfer.GetList(req.Context(), &listReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(listResp)
		})

		// SetContacts (expects POST with JSON body matching namecheap.DomainSetContactsRequest)
		r.Post("/contacts/set", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var setReq namecheap.DomainSetContactsRequest
			if err := json.NewDecoder(req.Body).Decode(&setReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			setResp, err := client.Domains.SetContacts(req.Context(), &setReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(setResp)
		})

		// Reactivate (expects POST with JSON body matching namecheap.DomainReactivateRequest)
		r.Post("/reactivate", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var reactReq namecheap.DomainReactivateRequest
			if err := json.NewDecoder(req.Body).Decode(&reactReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			reactResp, err := client.Domains.Reactivate(req.Context(), &reactReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(reactResp)
		})

		// Renew (expects POST with JSON body matching namecheap.DomainRenewRequest)
		r.Post("/renew", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var renewReq namecheap.DomainRenewRequest
			if err := json.NewDecoder(req.Body).Decode(&renewReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			renewResp, err := client.Domains.Renew(req.Context(), &renewReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(renewResp)
		})

		// CreateDomain (expects POST with JSON body matching namecheap.DomainCreateRequest)
		r.Post("/create", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var createReq namecheap.DomainCreateRequest
			if err := json.NewDecoder(req.Body).Decode(&createReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			createResp, err := client.Domains.Create(req.Context(), &createReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(createResp)
		})

		// SSL.Create (expects POST with JSON body matching namecheap.SSLCreateRequest)
		r.Post("/ssl/create", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var sslReq namecheap.SSLCreateRequest
			if err := json.NewDecoder(req.Body).Decode(&sslReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			sslResp, err := client.SSL.Create(req.Context(), &sslReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(sslResp)
		})

		// SSL.GetList (expects POST with JSON body matching namecheap.SSLGetListRequest or empty body)
		r.Post("/ssl/list", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var listReq namecheap.SSLGetListRequest
			// Ignore decode error if body is empty, since all fields are optional
			if req.Body != nil {
				json.NewDecoder(req.Body).Decode(&listReq)
			}

			listResp, err := client.SSL.GetList(req.Context(), &listReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(listResp)
		})

		// SSL.ParseCSR (expects POST with JSON body matching namecheap.SSLParseCSRRequest)
		r.Post("/ssl/parsecsr", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var parseCSRReq namecheap.SSLParseCSRRequest
			if err := json.NewDecoder(req.Body).Decode(&parseCSRReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			parseCSRResp, err := client.SSL.ParseCSR(req.Context(), &parseCSRReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(parseCSRResp)
		})

		// SSL.GetApproverEmailList (expects POST with JSON body matching namecheap.SSLGetApproverEmailListRequest)
		r.Post("/ssl/approveremaillist", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var emailReq namecheap.SSLGetApproverEmailListRequest
			if err := json.NewDecoder(req.Body).Decode(&emailReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			emailResp, err := client.SSL.GetApproverEmailList(req.Context(), &emailReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(emailResp)
		})

		// SSL.Activate (expects POST with JSON body matching namecheap.SSLActivateRequest)
		r.Post("/ssl/activate", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var activateReq namecheap.SSLActivateRequest
			if err := json.NewDecoder(req.Body).Decode(&activateReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			activateResp, err := client.SSL.Activate(req.Context(), &activateReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(activateResp)
		})

		// SSL.ResendApproverEmail (expects POST with JSON body matching namecheap.SSLResendApproverEmailRequest)
		r.Post("/ssl/resendapproveremail", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var resendReq namecheap.SSLResendApproverEmailRequest
			if err := json.NewDecoder(req.Body).Decode(&resendReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			resendResp, err := client.SSL.ResendApproverEmail(req.Context(), &resendReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(resendResp)
		})

		// SSL.GetInfo (expects POST with JSON body matching namecheap.SSLGetInfoRequest)
		r.Post("/ssl/getinfo", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var getInfoReq namecheap.SSLGetInfoRequest
			if err := json.NewDecoder(req.Body).Decode(&getInfoReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			infoResp, err := client.SSL.GetInfo(req.Context(), &getInfoReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(infoResp)
		})

		// SSL.Renew (expects POST with JSON body matching namecheap.SSLRenewRequest)
		r.Post("/ssl/renew", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var renewReq namecheap.SSLRenewRequest
			if err := json.NewDecoder(req.Body).Decode(&renewReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			renewResp, err := client.SSL.Renew(req.Context(), &renewReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(renewResp)
		})

		// SSL.Reissue (expects POST with JSON body matching namecheap.SSLReissueRequest)
		r.Post("/ssl/reissue", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var reissueReq namecheap.SSLReissueRequest
			if err := json.NewDecoder(req.Body).Decode(&reissueReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			reissueResp, err := client.SSL.Reissue(req.Context(), &reissueReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(reissueResp)
		})

		// SSL.ResendFulfillmentEmail (expects POST with JSON body matching namecheap.SSLResendFulfillmentEmailRequest)
		r.Post("/ssl/resendfulfillmentemail", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var emailReq namecheap.SSLResendFulfillmentEmailRequest
			if err := json.NewDecoder(req.Body).Decode(&emailReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			emailResp, err := client.SSL.ResendFulfillmentEmail(req.Context(), &emailReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(emailResp)
		})

		// SSL.PurchaseMoreSANS (expects POST with JSON body matching namecheap.SSLPurchaseMoreSANSRequest)
		r.Post("/ssl/purchasemoresans", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var sansReq namecheap.SSLPurchaseMoreSANSRequest
			if err := json.NewDecoder(req.Body).Decode(&sansReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			sansResp, err := client.SSL.PurchaseMoreSANS(req.Context(), &sansReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(sansResp)
		})

		// SSL.RevokeCertificate (expects POST with JSON body matching namecheap.SSLRevokeCertificateRequest)
		r.Post("/ssl/revokecertificate", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var revokeReq namecheap.SSLRevokeCertificateRequest
			if err := json.NewDecoder(req.Body).Decode(&revokeReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			revokeResp, err := client.SSL.RevokeCertificate(req.Context(), &revokeReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(revokeResp)
		})

		// SSL.EditDCVMethod (expects POST with JSON body matching namecheap.SSLEditDCVMethodRequest)
		r.Post("/ssl/editdcvmethod", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var dcvReq namecheap.SSLEditDCVMethodRequest
			if err := json.NewDecoder(req.Body).Decode(&dcvReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			dcvResp, err := client.SSL.EditDCVMethod(req.Context(), &dcvReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(dcvResp)
		})
	})

	// Users endpoints
	r.Route("/api/users", func(r chi.Router) {
		// Users.GetPricing (expects POST with JSON body matching namecheap.UserGetPricingRequest)
		r.Post("/getpricing", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var pricingReq namecheap.UserGetPricingRequest
			if err := json.NewDecoder(req.Body).Decode(&pricingReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			pricingResp, err := client.Users.GetPricing(req.Context(), &pricingReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(pricingResp)
		})

		// Users.GetBalances (expects POST with JSON body matching namecheap.UserGetBalancesRequest or empty body)
		r.Post("/getbalances", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var balancesReq namecheap.UserGetBalancesRequest
			if req.Body != nil {
				// We don't strictly care if decoding fails since the request struct is empty, but we protect against malformed JSON
				json.NewDecoder(req.Body).Decode(&balancesReq)
			}

			balancesResp, err := client.Users.GetBalances(req.Context(), &balancesReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(balancesResp)
		})

		// Users.ChangePassword (expects POST with JSON body matching namecheap.UserChangePasswordRequest)
		r.Post("/changepassword", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var changePwReq namecheap.UserChangePasswordRequest
			if err := json.NewDecoder(req.Body).Decode(&changePwReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			changePwResp, err := client.Users.ChangePassword(req.Context(), &changePwReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(changePwResp)
		})

		// Users.Update (expects POST with JSON body matching namecheap.UserUpdateRequest)
		r.Post("/update", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var updateReq namecheap.UserUpdateRequest
			if err := json.NewDecoder(req.Body).Decode(&updateReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			updateResp, err := client.Users.Update(req.Context(), &updateReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(updateResp)
		})

		// Users.CreateAddfundsRequest (expects POST with JSON body matching namecheap.UserCreateAddfundsRequestRequest)
		r.Post("/createaddfundsrequest", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var fundsReq namecheap.UserCreateAddfundsRequestRequest
			if err := json.NewDecoder(req.Body).Decode(&fundsReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			fundsResp, err := client.Users.CreateAddfundsRequest(req.Context(), &fundsReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(fundsResp)
		})

		// Users.GetAddFundsStatus (expects POST with JSON body matching namecheap.UserGetAddFundsStatusRequest)
		r.Post("/getaddfundsstatus", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var statusReq namecheap.UserGetAddFundsStatusRequest
			if err := json.NewDecoder(req.Body).Decode(&statusReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			statusResp, err := client.Users.GetAddFundsStatus(req.Context(), &statusReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(statusResp)
		})

		// Users.Create (expects POST with JSON body matching namecheap.UserCreateRequest)
		r.Post("/create", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var createReq namecheap.UserCreateRequest
			if err := json.NewDecoder(req.Body).Decode(&createReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			createResp, err := client.Users.Create(req.Context(), &createReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(createResp)
		})

		// Users.Login (expects POST with JSON body matching namecheap.UserLoginRequest)
		r.Post("/login", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var loginReq namecheap.UserLoginRequest
			if err := json.NewDecoder(req.Body).Decode(&loginReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			loginResp, err := client.Users.Login(req.Context(), &loginReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(loginResp)
		})

		// Users.ResetPassword (expects POST with JSON body matching namecheap.UserResetPasswordRequest)
		r.Post("/resetpassword", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var resetReq namecheap.UserResetPasswordRequest
			if err := json.NewDecoder(req.Body).Decode(&resetReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			resetResp, err := client.Users.ResetPassword(req.Context(), &resetReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(resetResp)
		})
	})

	// namecheap.users.address API routes
	r.Route("/api/users/address", func(r chi.Router) {
		// UsersAddress.Create (expects POST with JSON body matching namecheap.UserAddressCreateRequest)
		r.Post("/create", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var createReq namecheap.UserAddressCreateRequest
			if err := json.NewDecoder(req.Body).Decode(&createReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			createResp, err := client.UsersAddress.Create(req.Context(), &createReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(createResp)
		})

		// UsersAddress.Delete (expects POST with JSON body matching namecheap.UserAddressDeleteRequest)
		r.Post("/delete", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var deleteReq namecheap.UserAddressDeleteRequest
			if err := json.NewDecoder(req.Body).Decode(&deleteReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			deleteResp, err := client.UsersAddress.Delete(req.Context(), &deleteReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(deleteResp)
		})

		// UsersAddress.GetInfo (expects POST with JSON body matching namecheap.UserAddressGetInfoRequest)
		r.Post("/getinfo", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var getInfoReq namecheap.UserAddressGetInfoRequest
			if err := json.NewDecoder(req.Body).Decode(&getInfoReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			getInfoResp, err := client.UsersAddress.GetInfo(req.Context(), &getInfoReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(getInfoResp)
		})

		// UsersAddress.GetList (expects POST with JSON body matching namecheap.UserAddressGetListRequest or empty body)
		r.Post("/getlist", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var getListReq namecheap.UserAddressGetListRequest
			if req.Body != nil {
				json.NewDecoder(req.Body).Decode(&getListReq)
			}

			getListResp, err := client.UsersAddress.GetList(req.Context(), &getListReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(getListResp)
		})

		// UsersAddress.SetDefault (expects POST with JSON body matching namecheap.UserAddressSetDefaultRequest)
		r.Post("/setdefault", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var setDefaultReq namecheap.UserAddressSetDefaultRequest
			if err := json.NewDecoder(req.Body).Decode(&setDefaultReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			setDefaultResp, err := client.UsersAddress.SetDefault(req.Context(), &setDefaultReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(setDefaultResp)
		})

		// UsersAddress.Update (expects POST with JSON body matching namecheap.UserAddressUpdateRequest)
		r.Post("/update", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var updateReq namecheap.UserAddressUpdateRequest
			if err := json.NewDecoder(req.Body).Decode(&updateReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			updateResp, err := client.UsersAddress.Update(req.Context(), &updateReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(updateResp)
		})
	})

	// namecheap.whoisguard API routes
	r.Route("/api/domainprivacy", func(r chi.Router) {
		// DomainPrivacy.ChangeEmailAddress (expects POST with JSON body matching namecheap.DomainPrivacyChangeEmailAddressRequest)
		r.Post("/changeemailaddress", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var emailReq namecheap.DomainPrivacyChangeEmailAddressRequest
			if err := json.NewDecoder(req.Body).Decode(&emailReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			emailResp, err := client.DomainPrivacy.ChangeEmailAddress(req.Context(), &emailReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(emailResp)
		})

		// DomainPrivacy.Enable (expects POST with JSON body matching namecheap.DomainPrivacyEnableRequest)
		r.Post("/enable", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var enableReq namecheap.DomainPrivacyEnableRequest
			if err := json.NewDecoder(req.Body).Decode(&enableReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			enableResp, err := client.DomainPrivacy.Enable(req.Context(), &enableReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(enableResp)
		})

		// DomainPrivacy.Disable (expects POST with JSON body matching namecheap.DomainPrivacyDisableRequest)
		r.Post("/disable", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var disableReq namecheap.DomainPrivacyDisableRequest
			if err := json.NewDecoder(req.Body).Decode(&disableReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			disableResp, err := client.DomainPrivacy.Disable(req.Context(), &disableReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(disableResp)
		})

		// DomainPrivacy.GetList (expects POST with JSON body matching namecheap.DomainPrivacyGetListRequest or empty body)
		r.Post("/getlist", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var getListReq namecheap.DomainPrivacyGetListRequest
			if req.Body != nil {
				json.NewDecoder(req.Body).Decode(&getListReq)
			}

			getListResp, err := client.DomainPrivacy.GetList(req.Context(), &getListReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(getListResp)
		})

		// DomainPrivacy.Renew (expects POST with JSON body matching namecheap.DomainPrivacyRenewRequest)
		r.Post("/renew", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			var renewReq namecheap.DomainPrivacyRenewRequest
			if err := json.NewDecoder(req.Body).Decode(&renewReq); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusBadRequest)
				return
			}

			renewResp, err := client.DomainPrivacy.Renew(req.Context(), &renewReq)
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(renewResp)
		})
	})

	fmt.Println("Namecheap API client initialized successfully.")
	fmt.Println("Chi Server is running on http://localhost:8080")
	fmt.Println("You can now test it using Postman!")

	log.Fatal(http.ListenAndServe(":8080", r))
}
