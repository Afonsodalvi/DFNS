package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/dfns/dfns-sdk-go/credentials"
	api "github.com/dfns/dfns-sdk-go/dfnsapiclient"
	"github.com/joho/godotenv"
)

func mustGetenv(key string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		panic("missing env var: " + key)
	}
	return v
}

func main() {
	_ = godotenv.Load()

	baseURL := mustGetenv("DFNS_BASE_URL")
	orgID := mustGetenv("DFNS_ORG_ID")
	serviceAccountID := mustGetenv("DFNS_SERVICE_ACCOUNT_ID")
	authToken := mustGetenv("DFNS_AUTH_TOKEN")
	credentialID := mustGetenv("DFNS_CREDENTIAL_ID")

	privateKeyPem := mustGetenv("DFNS_PRIVATE_KEY_PEM")
	privateKeyPem = strings.ReplaceAll(privateKeyPem, "\\n", "\n")

	// 1) Signer (PrivateKey + CredID)
	signer := credentials.NewAsymmetricKeySigner(&credentials.AsymmetricKeySignerConfig{
		PrivateKey: privateKeyPem,
		CredID:     credentialID,
	})

	// 2) SDK options
	apiOptions, err := api.NewDfnsAPIOptions(&api.DfnsAPIConfig{
		OrgID:     &orgID,
		AuthToken: &authToken,
		BaseURL:   baseURL,
	}, signer)
	if err != nil {
		panic(err)
	}

	// 3) HTTP client do SDK (auth + signing)
	client := api.CreateDfnsAPIClient(apiOptions)
	client.Timeout = 90 * time.Second

	// 4) Create wallet
	reqBody := map[string]any{
		"name":    "my-first-dfns-wallet",
		"network": "PolygonAmoy",
	}
	b, _ := json.Marshal(reqBody)

	req, err := http.NewRequest("POST", baseURL+"/wallets", bytes.NewBuffer(b))
	if err != nil {
		panic(err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		panic(fmt.Sprintf("dfns api error: status=%d body=%s", resp.StatusCode, string(body)))
	}

	fmt.Println("serviceAccountId:", serviceAccountID)
	fmt.Println(string(body))
}
