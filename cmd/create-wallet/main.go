package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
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

// Allow base64url segments with optional '=' padding.
var jwtishRe = regexp.MustCompile(`^[A-Za-z0-9_-]+=*\.[A-Za-z0-9_-]+=*\.[A-Za-z0-9_-]+=*$`)

func sanitizeJwtLikeToken(s string) string {
	t := strings.TrimSpace(s)
	if (strings.HasPrefix(t, "\"") && strings.HasSuffix(t, "\"")) || (strings.HasPrefix(t, "'") && strings.HasSuffix(t, "'")) {
		t = strings.TrimSpace(t[1 : len(t)-1])
	}
	if strings.HasPrefix(strings.ToLower(t), "bearer ") {
		t = strings.TrimSpace(t[len("bearer "):])
	}
	return t
}

func resolveDfnsAuthToken() string {
	raw := mustGetenv("DFNS_AUTH_TOKEN")
	token := sanitizeJwtLikeToken(raw)
	if jwtishRe.MatchString(token) {
		return token
	}

	// Convenience: allow DFNS_AUTH_TOKEN to be a file path containing the JWT (1 line).
	// Also try common local filename defaults if the env var isn't a JWT (handy for onboarding).
	for _, candidatePath := range []string{token, "./authToken", "authToken"} {
		if candidatePath == "" {
			continue
		}
		if _, err := os.Stat(candidatePath); err != nil {
			continue
		}
		b, err := os.ReadFile(candidatePath)
		if err != nil {
			panic("failed reading DFNS_AUTH_TOKEN file: " + err.Error())
		}
		token2 := sanitizeJwtLikeToken(string(b))
		if jwtishRe.MatchString(token2) {
			return token2
		}
	}

	panic("invalid DFNS_AUTH_TOKEN format: expected raw JWT (3 segments separated by '.'), or a file path containing that JWT")
}

func main() {
	_ = godotenv.Load()

	baseURL := mustGetenv("DFNS_BASE_URL")
	orgID := mustGetenv("DFNS_ORG_ID")
	serviceAccountID := mustGetenv("DFNS_SERVICE_ACCOUNT_ID")
	authToken := resolveDfnsAuthToken()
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
