// seed popula o ambiente sandbox com dados de demonstração via API HTTP:
// 2 clientes com KYC aprovado, beneficiários e remessas em vários estados.
//
// Uso: API_URL=http://localhost:8080 API_KEY=dev-key go run ./tools/seed
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

var (
	apiURL = getenv("API_URL", "http://localhost:8080")
	apiKey = getenv("API_KEY", "dev-key")
)

func main() {
	// Cliente 1: remessa completa até paid
	c1 := createCustomer("Amélia dos Santos", "amelia@sandbox.futuro.ao", "+351911000001")
	b1 := createBeneficiary(c1, "Kiala dos Santos", "phone", "+244923000001")
	r1 := createRemittance(c1, b1, 50000, "seed-r1")
	step(r1, "collect", map[string]any{"customer_ref": "SEED-C1"})
	step(r1, "compliance", map[string]any{
		"sender_name": "Amélia dos Santos", "sender_country": "PT",
		"receiver_name": "Kiala dos Santos", "receiver_country": "AO",
		"purpose": "family_support",
	})
	step(r1, "pay", map[string]any{
		"beneficiary_name": "Kiala dos Santos", "lookup_key_type": "phone", "lookup_key": "+244923000001",
	})
	log.Printf("✓ remessa paga: %s", r1)

	// Cliente 2: remessa parada em quoted (para demonstrar o fluxo no dashboard)
	c2 := createCustomer("Baptista Ferreira", "baptista@sandbox.futuro.ao", "+351911000002")
	b2 := createBeneficiary(c2, "Nzinga Ferreira", "iban", "AO06004400006729503010102")
	r2 := createRemittance(c2, b2, 120000, "seed-r2")
	log.Printf("✓ remessa cotada: %s", r2)

	// Cliente 2: remessa que falha no AML (nome bloqueado) e é compensada
	r3 := createRemittance(c2, b2, 30000, "seed-r3")
	step(r3, "collect", map[string]any{"customer_ref": "SEED-C2"})
	stepExpectFail(r3, "compliance", map[string]any{
		"sender_name": "TERROR FINANCING CORP", "sender_country": "XX",
		"receiver_name": "Nzinga Ferreira", "receiver_country": "AO",
	})
	step(r3, "compensate", map[string]any{})
	log.Printf("✓ remessa compensada: %s", r3)

	log.Println("sandbox pronto")
}

func createCustomer(name, email, phone string) string {
	resp := post("/v1/customers", map[string]any{
		"full_name": name, "email": email, "phone": phone,
		"date_of_birth": "1985-06-20", "nationality": "PT",
		"document_type": "passport", "document_number": "SB" + phone[len(phone)-6:],
		"document_expiry": "2032-12-31",
		"address_line":    "Av. de Sandbox 1", "postal_code": "1000-100",
		"city": "Lisboa", "country": "PT", "selfie_ref": "s3://sandbox",
	}, "")
	return resp["id"].(string)
}

func createBeneficiary(customerID, name, keyType, key string) string {
	resp := post(fmt.Sprintf("/v1/customers/%s/beneficiaries", customerID), map[string]any{
		"name": name, "lookup_key_type": keyType, "lookup_key": key,
	}, "")
	return resp["id"].(string)
}

func createRemittance(customerID, beneficiaryID string, amountMinor int64, idemKey string) string {
	resp := post("/v1/remittances", map[string]any{
		"customer_id": customerID, "beneficiary_id": beneficiaryID,
		"amount_minor": amountMinor, "currency": "EUR",
	}, idemKey)
	return resp["id"].(string)
}

func step(remittanceID, action string, body map[string]any) {
	post(fmt.Sprintf("/v1/remittances/%s/%s", remittanceID, action), body, "")
}

func stepExpectFail(remittanceID, action string, body map[string]any) {
	doPost(fmt.Sprintf("/v1/remittances/%s/%s", remittanceID, action), body, "", true)
}

func post(path string, body map[string]any, idemKey string) map[string]any {
	return doPost(path, body, idemKey, false)
}

func doPost(path string, body map[string]any, idemKey string, allowFail bool) map[string]any {
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, apiURL+path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Key", apiKey)
	if idemKey != "" {
		req.Header.Set("Idempotency-Key", idemKey)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("POST %s: %v", path, err)
	}
	defer resp.Body.Close()

	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if resp.StatusCode >= 400 && !allowFail {
		log.Fatalf("POST %s → %d: %v", path, resp.StatusCode, out)
	}
	return out
}

func getenv(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
