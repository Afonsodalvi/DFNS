# DFNS + Go — Criando sua primeira wallet (do console ao código)

Este repositório é um onboarding **copiável** para criar sua **primeira wallet** na **DFNS** usando **Golang**: chaves RSA, Service Account, `.env`, scripts auxiliares e um `main.go` mínimo para criar a wallet.

---

## Objetivo

Ao final do roteiro, você consegue:

- preencher um `.env` com variáveis DFNS
- rodar um comando `go run`
- ver no terminal o JSON de **wallet criada** (ex.: `walletId`, `address`, `network`)

---

## Pré‑requisitos

- **Conta/Org no console DFNS**: `https://app.dfns.co/`
- **OpenSSL** disponível no terminal (`openssl version`)
- **Go >= 1.25.4** instalado (`go version`)
- **Python 3** para scripts (`python3 --version`)

---

## Setup (roteiro completo, “zero to wallet”)

### 1) Gere as chaves RSA

Crie uma pasta local para as chaves (não comite isso):

```bash
mkdir -p dfns-keys
openssl genrsa -out dfns-keys/dfns-private-key.pem 2048
openssl rsa -in dfns-keys/dfns-private-key.pem -pubout -out dfns-keys/dfns-public-key.pem
```

Você vai usar:

- **Public key PEM (multi‑linha)** no **Console DFNS**
- **Private key PEM** no app Go (idealmente via secret manager; aqui usaremos `.env` para onboarding)

### 2) Formate as chaves para uso em `.env` (string “JSON‑safe” com `\\n`)

O `.env` (e JSON) não lida bem com quebras de linha literais dentro de strings. Por isso, vamos converter `\n` → `\\n`.

Garanta permissão de execução e rode:

```bash
chmod +x scripts/format-dfns-keys-for-json.sh
./scripts/format-dfns-keys-for-json.sh ./dfns-keys/dfns-private-key.pem ./dfns-keys/dfns-public-key.pem
```

Esse script imprime e salva arquivos `.txt` com as versões “1 linha” (prontas para copiar/colar no `.env`).

### 3) Crie um Service Account no Console DFNS

No console DFNS:

- **Settings → Developers → Service Accounts → New**
- Em **Public Key (PEM formatted)**, cole o conteúdo de `dfns-keys/dfns-public-key.pem` (multi‑linha, com `BEGIN/END`)
- Ao criar, o DFNS mostrará um **JWT long‑lived** (use como `DFNS_AUTH_TOKEN`)

> Dica: trate esse token como segredo.

### 4) Extraia `orgId` e `serviceAccountId` do JWT

Use o script deste repo (a fonte da verdade é o token):

```bash
python3 scripts/decode-jwt.py "SEU_JWT_LONG_LIVED_AQUI"
```

Você vai precisar de:

- `DFNS_ORG_ID` (tipicamente `sub`)
- `DFNS_SERVICE_ACCOUNT_ID` (em `https://custom/app_metadata.userId`)

### 5) Encontre o `credentialId` (Signing Key Cred ID)

Ainda no console DFNS, dentro do Service Account criado, encontre o campo **Signing Key Cred ID** (normalmente começa com **`Y...`**).

Esse valor vai no `.env` como `DFNS_CREDENTIAL_ID`.

### 6) Crie o arquivo `.env`

Crie `.env` na raiz do repo:

```bash
# DFNS
DFNS_BASE_URL="https://api.dfns.io"
DFNS_ORG_ID="or-xxxxx"
DFNS_SERVICE_ACCOUNT_ID="us-xxxxx"
DFNS_AUTH_TOKEN="eyJ0eXAiOiJKV1QiLCJhbGciOi..."
DFNS_CREDENTIAL_ID="Y2ktxxxxx" # Signing Key Cred ID (começa com Y...)

# Chave privada do Service Account (cole com \\n)
DFNS_PRIVATE_KEY_PEM="-----BEGIN PRIVATE KEY-----\\n...\\n-----END PRIVATE KEY-----"
```

**Importante sobre PEM no `.env`**:

- Cole a versão “1 linha” gerada pelo script, com `\\n`.
- No Go, você vai reconverter `\\n` → `\n` antes de usar.

### 7) Go + dependências (usando o `go.mod` do repo)

Este repositório **já inclui** `go.mod` e `cmd/create-wallet`. Então, para instalar tudo nas **versões corretas** (as do `go.mod`), basta rodar:

```bash
go mod tidy
```

> Nota: o `github.com/dfns/dfns-sdk-go` exige **Go >= 1.25.4**. Em algumas máquinas, o próprio Go pode baixar automaticamente um toolchain compatível (ex.: `go1.25.x`) quando você roda `go mod tidy` / `go run`.

### 8) (Opcional) Código do `create-wallet`

Se você quiser comparar/entender o exemplo, o entrypoint está em `cmd/create-wallet/main.go`:

```go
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
	_ = mustGetenv("DFNS_SERVICE_ACCOUNT_ID") // útil para debug/log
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

	fmt.Println(string(body))
}
```

### 9) Rode

```bash
go run ./cmd/create-wallet
```

Se estiver tudo certo, você verá o JSON de resposta da DFNS com os dados da wallet criada.

---

## Scripts incluídos (kit de onboarding)

- `scripts/decode-jwt.py`
  - decodifica o JWT do Service Account e imprime `orgId` e `serviceAccountId`
- `scripts/format-dfns-keys-for-json.sh`
  - converte PEM multi‑linha para string 1 linha com `\\n` e salva `.txt` para copiar/colar no `.env`
- `scripts/extract-and-format-keys.py`
  - alternativa para formatar chaves se você preferir colar o PEM dentro do script

---

## Checklist final (se você fizer isso, “vai”)

- [ ] Gerar chaves RSA (openssl)
- [ ] Criar Service Account no console colando a Public Key PEM
- [ ] Copiar o JWT long‑lived (`DFNS_AUTH_TOKEN`)
- [ ] Rodar `scripts/decode-jwt.py` e preencher `DFNS_ORG_ID` + `DFNS_SERVICE_ACCOUNT_ID`
- [ ] Copiar o **Signing Key Cred ID** (começa com `Y...`) para `DFNS_CREDENTIAL_ID`
- [ ] Preencher `.env` (principalmente `DFNS_PRIVATE_KEY_PEM`)
- [ ] Rodar `go run ./cmd/create-wallet`

---

## Troubleshooting (erros comuns)

- **401/403 / “not authorized”**
  - token errado/expirado, ou Service Account sem permissão
  - confira `DFNS_AUTH_TOKEN` e se o Service Account está na org correta

- **Erro de assinatura / “invalid signature”**
  - `DFNS_CREDENTIAL_ID` não corresponde ao **Signing Key Cred ID** do Service Account
  - private key no `.env` não foi reconvertida `\\n` → `\n`

- **“org mismatch” / scoped errado**
  - preencha `DFNS_ORG_ID` e `DFNS_SERVICE_ACCOUNT_ID` a partir do JWT (via `scripts/decode-jwt.py`)

---

## Segurança (não pule esta parte)

- **Nunca** comite `.env`, JWT, ou chave privada
- Em produção, prefira **Secret Manager/Vault** e rotação de credenciais

