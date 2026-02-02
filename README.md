## DFNS + Go — Create your first wallet (console to code)

[English](#english) • [Português](#português)

---

## English

This repository is a **copy/paste-friendly onboarding** to create your **first wallet** on **DFNS** using **Go**: RSA keys, Service Account, `.env`, helper scripts, and a minimal `main.go` that creates a wallet.

---

### Goal

By the end of this guide, you can:

- set up a `.env` with DFNS variables
- run a single `go run` command
- see the **created wallet** JSON in your terminal (e.g. `id`, `address`, `network`)

---

### Prerequisites

- **DFNS console access**: `https://app.dfns.co/`
- **OpenSSL** available (`openssl version`)
- **Go >= 1.25.4** (`go version`)
- **Python 3** for scripts (`python3 --version`)

---

### Setup (zero‑to‑wallet)

#### 0) Clone this repository

Repo: [Afonsodalvi/DFNS](https://github.com/Afonsodalvi/DFNS)

```bash
git clone https://github.com/Afonsodalvi/DFNS.git
cd DFNS
```

#### 1) Generate RSA keys

Create a local folder for keys (do not commit this):

```bash
mkdir -p dfns-keys
openssl genrsa -out dfns-keys/dfns-private-key.pem 2048
openssl rsa -in dfns-keys/dfns-private-key.pem -pubout -out dfns-keys/dfns-public-key.pem
```

You will use:

- **Public key PEM (multi‑line)** in the **DFNS Console** (paste the contents of `dfns-keys/dfns-public-key.pem`, including `BEGIN/END`)
  - ![Public Key PEM example in DFNS Console](image.png)
- **Private key PEM** in the Go app (ideally via a secret manager; here we use `.env` for onboarding)

#### 2) Format keys for `.env` (JSON‑safe string with `\\n`)

`.env` (and JSON strings) are not friendly with literal line breaks inside a single-line value. So we convert `\n` → `\\n`.

Make sure the script is executable and run:

```bash
chmod +x scripts/format-dfns-keys-for-json.sh
./scripts/format-dfns-keys-for-json.sh ./dfns-keys/dfns-private-key.pem ./dfns-keys/dfns-public-key.pem
```

This script prints and saves `.txt` files with “single-line” versions (ready to copy/paste into `.env`).

#### 3) Create a Service Account in the DFNS Console

In the DFNS Console:

- **Settings → Developers → Service Accounts → New**
- In **Public Key (PEM formatted)**, paste `dfns-keys/dfns-public-key.pem` (multi‑line, including `BEGIN/END`)
- After creation, DFNS will show a **long‑lived JWT** (use it as `DFNS_AUTH_TOKEN`)
  - ![Result — copy your JWT](image2.png)

> Treat this token as a secret.

#### 4) Extract `orgId` and `serviceAccountId` from the JWT

Use the repo script (the token is the source of truth):

```bash
python3 scripts/decode-jwt.py "YOUR_LONG_LIVED_JWT_HERE"
```

You need:

- `DFNS_ORG_ID` (typically `sub`)
- `DFNS_SERVICE_ACCOUNT_ID` (under `https://custom/app_metadata.userId`)

#### 5) Find `credentialId` (Signing Key Cred ID)

In the Service Account details, locate **Signing Key Cred ID** (it usually starts with **`Y...`**).

- ![Signing Key Cred ID example](image3.png)

Use it as `DFNS_CREDENTIAL_ID` in your `.env`.

#### 6) Create the `.env` file

Create `.env` at the repo root:

```bash
# DFNS
DFNS_BASE_URL="https://api.dfns.io"
DFNS_ORG_ID="or-xxxxx"
DFNS_SERVICE_ACCOUNT_ID="us-xxxxx"
DFNS_AUTH_TOKEN="eyJ0eXAiOiJKV1QiLCJhbGciOi..." # or point to a file: "./authToken"
DFNS_CREDENTIAL_ID="Y2ktxxxxx" # Signing Key Cred ID (starts with Y...)

# Service Account private key (paste with \\n)
DFNS_PRIVATE_KEY_PEM="-----BEGIN PRIVATE KEY-----\\n...\\n-----END PRIVATE KEY-----"
```

**PEM in `.env`**:

- paste the single-line version with `\\n`
- in Go we convert `\\n` → `\n` before using it

#### 7) Go + dependencies (using the repo `go.mod`)

This repository already includes `go.mod` and `cmd/create-wallet`. To install dependencies using the **exact versions from `go.mod`**, run:

```bash
go mod tidy
```

> Note: `github.com/dfns/dfns-sdk-go` requires **Go >= 1.25.4**. On some machines, Go will automatically download a compatible toolchain (e.g. `go1.25.x`) when you run `go mod tidy` / `go run`.

#### 8) (Optional) `create-wallet` code

The entrypoint lives at `cmd/create-wallet/main.go`:

```go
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

	// 3) SDK HTTP client (auth + signing)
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
```

#### 9) Run

```bash
go run ./cmd/create-wallet
```

If everything is correct, you will see the DFNS JSON response with the created wallet.

---

### Included scripts (onboarding toolkit)

- `scripts/decode-jwt.py`
  - decodes the Service Account JWT and prints `orgId` and `serviceAccountId`
- `scripts/format-dfns-keys-for-json.sh`
  - converts multi-line PEM into a single-line string with `\\n` and saves `.txt` files for `.env` copy/paste
- `scripts/extract-and-format-keys.py`
  - alternative helper to format keys if you prefer pasting PEM into the script

---

### Final checklist (if you do this, it works)

- [ ] Generate RSA keys (openssl)
- [ ] Create the Service Account in DFNS Console (paste the Public Key PEM)
- [ ] Copy the long‑lived JWT (`DFNS_AUTH_TOKEN`)
- [ ] Run `scripts/decode-jwt.py` and fill `DFNS_ORG_ID` + `DFNS_SERVICE_ACCOUNT_ID`
- [ ] Copy **Signing Key Cred ID** (starts with `Y...`) into `DFNS_CREDENTIAL_ID`
- [ ] Fill `.env` (especially `DFNS_PRIVATE_KEY_PEM`)
- [ ] Run `go run ./cmd/create-wallet`

---

### Troubleshooting

- **`invalid JWT format`**
  - `DFNS_AUTH_TOKEN` is not a JWT (it must have **3 parts** separated by `.` — i.e. **2 dots**)
  - make sure you did not include the `Bearer ` prefix
  - if you saved the token in a file, set `DFNS_AUTH_TOKEN` to the file path (e.g. `./authToken`) containing the JWT on one line

- **401/403 / “not authorized”**
  - wrong/expired token, or Service Account permissions missing
  - double-check `DFNS_AUTH_TOKEN` and that the Service Account belongs to the correct org

- **Signing error / “invalid signature”**
  - `DFNS_CREDENTIAL_ID` does not match the Service Account **Signing Key Cred ID**
  - your private key in `.env` was not converted back from `\\n` → `\n`

- **“org mismatch” / wrong scope**
  - fill `DFNS_ORG_ID` and `DFNS_SERVICE_ACCOUNT_ID` from the JWT itself (via `scripts/decode-jwt.py`)

---

### Security (don’t skip this)

- never commit `.env`, JWTs, or private keys
- in production, use a **Secret Manager/Vault** and rotate credentials

---

## Português

Este repositório é um onboarding **copiável** para criar sua **primeira wallet** na **DFNS** usando **Golang**: chaves RSA, Service Account, `.env`, scripts auxiliares e um `main.go` mínimo para criar a wallet.

---

### Objetivo

Ao final do roteiro, você consegue:

- preencher um `.env` com variáveis DFNS
- rodar um comando `go run`
- ver no terminal o JSON de **wallet criada** (ex.: `id`, `address`, `network`)

---

### Pré‑requisitos

- **Conta/Org no console DFNS**: `https://app.dfns.co/`
- **OpenSSL** disponível no terminal (`openssl version`)
- **Go >= 1.25.4** instalado (`go version`)
- **Python 3** para scripts (`python3 --version`)

---

### Setup (roteiro completo, “zero to wallet”)

#### 0) Clone este repositório

Repo: [Afonsodalvi/DFNS](https://github.com/Afonsodalvi/DFNS)

```bash
git clone https://github.com/Afonsodalvi/DFNS.git
cd DFNS
```

#### 1) Gere as chaves RSA

Crie uma pasta local para as chaves (não comite isso):

```bash
mkdir -p dfns-keys
openssl genrsa -out dfns-keys/dfns-private-key.pem 2048
openssl rsa -in dfns-keys/dfns-private-key.pem -pubout -out dfns-keys/dfns-public-key.pem
```

Você vai usar:

- **Public key PEM (multi‑linha)** no **Console DFNS** (cole o conteúdo de `dfns-keys/dfns-public-key.pem`, incluindo `BEGIN/END`)
  - ![Exemplo de Public Key PEM no Console DFNS](image.png)
- **Private key PEM** no app Go (idealmente via secret manager; aqui usaremos `.env` para onboarding)

#### 2) Formate as chaves para uso em `.env` (string “JSON‑safe” com `\\n`)

O `.env` (e JSON) não lida bem com quebras de linha literais dentro de strings. Por isso, vamos converter `\n` → `\\n`.

Garanta permissão de execução e rode:

```bash
chmod +x scripts/format-dfns-keys-for-json.sh
./scripts/format-dfns-keys-for-json.sh ./dfns-keys/dfns-private-key.pem ./dfns-keys/dfns-public-key.pem
```

Esse script imprime e salva arquivos `.txt` com as versões “1 linha” (prontas para copiar/colar no `.env`).

#### 3) Crie um Service Account no Console DFNS

No console DFNS:

- **Settings → Developers → Service Accounts → New**
- Em **Public Key (PEM formatted)**, cole o conteúdo de `dfns-keys/dfns-public-key.pem` (multi‑linha, com `BEGIN/END`)
- Ao criar, o DFNS mostrará um **JWT long‑lived** (use como `DFNS_AUTH_TOKEN`)
  - ![Resultado - copie a sua JWT](image2.png)

> Dica: trate esse token como segredo.

#### 4) Extraia `orgId` e `serviceAccountId` do JWT

Use o script deste repo (a fonte da verdade é o token):

```bash
python3 scripts/decode-jwt.py "SEU_JWT_LONG_LIVED_AQUI"
```

Você vai precisar de:

- `DFNS_ORG_ID` (tipicamente `sub`)
- `DFNS_SERVICE_ACCOUNT_ID` (em `https://custom/app_metadata.userId`)

#### 5) Encontre o `credentialId` (Signing Key Cred ID)

No detalhe do Service Account criado, procure o campo **Signing Key Cred ID** (normalmente começa com **`Y...`**).

- ![Signing Key Cred ID - example](image3.png)

Esse valor vai no `.env` como `DFNS_CREDENTIAL_ID`.

#### 6) Crie o arquivo `.env`

Crie `.env` na raiz do repo:

```bash
# DFNS
DFNS_BASE_URL="https://api.dfns.io"
DFNS_ORG_ID="or-xxxxx"
DFNS_SERVICE_ACCOUNT_ID="us-xxxxx"
DFNS_AUTH_TOKEN="eyJ0eXAiOiJKV1QiLCJhbGciOi..." # ou aponte para um arquivo: "./authToken"
DFNS_CREDENTIAL_ID="Y2ktxxxxx" # Signing Key Cred ID (começa com Y...)

# Chave privada do Service Account (cole com \\n)
DFNS_PRIVATE_KEY_PEM="-----BEGIN PRIVATE KEY-----\\n...\\n-----END PRIVATE KEY-----"
```

**Importante sobre PEM no `.env`**:

- Cole a versão “1 linha” gerada pelo script, com `\\n`.
- No Go, você vai reconverter `\\n` → `\n` antes de usar.

#### 7) Go + dependências (usando o `go.mod` do repo)

Este repositório **já inclui** `go.mod` e `cmd/create-wallet`. Então, para instalar tudo nas **versões corretas** (as do `go.mod`), basta rodar:

```bash
go mod tidy
```

> Nota: o `github.com/dfns/dfns-sdk-go` exige **Go >= 1.25.4**. Em algumas máquinas, o próprio Go pode baixar automaticamente um toolchain compatível (ex.: `go1.25.x`) quando você roda `go mod tidy` / `go run`.

#### 8) (Opcional) Código do `create-wallet`

O entrypoint está em `cmd/create-wallet/main.go`:

```go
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
```

#### 9) Rode

```bash
go run ./cmd/create-wallet
```

Se estiver tudo certo, você verá o JSON de resposta da DFNS com os dados da wallet criada.

---

### Scripts incluídos (kit de onboarding)

- `scripts/decode-jwt.py`
  - decodifica o JWT do Service Account e imprime `orgId` e `serviceAccountId`
- `scripts/format-dfns-keys-for-json.sh`
  - converte PEM multi‑linha para string 1 linha com `\\n` e salva `.txt` para copiar/colar no `.env`
- `scripts/extract-and-format-keys.py`
  - alternativa para formatar chaves se você preferir colar o PEM dentro do script

---

### Checklist final (se você fizer isso, “vai”)

- [ ] Gerar chaves RSA (openssl)
- [ ] Criar Service Account no console colando a Public Key PEM
- [ ] Copiar o JWT long‑lived (`DFNS_AUTH_TOKEN`)
- [ ] Rodar `scripts/decode-jwt.py` e preencher `DFNS_ORG_ID` + `DFNS_SERVICE_ACCOUNT_ID`
- [ ] Copiar o **Signing Key Cred ID** (começa com `Y...`) para `DFNS_CREDENTIAL_ID`
- [ ] Preencher `.env` (principalmente `DFNS_PRIVATE_KEY_PEM`)
- [ ] Rodar `go run ./cmd/create-wallet`

---

### Troubleshooting (erros comuns)

- **`invalid JWT format`**
  - o `DFNS_AUTH_TOKEN` não está no formato de JWT (ele precisa ter **3 partes** separadas por `.` — ou seja, **2 pontos**)
  - confira se você não colou com prefixo `Bearer `
  - se você salvou o token em arquivo, você pode apontar `DFNS_AUTH_TOKEN` para o caminho do arquivo (ex.: `./authToken`) contendo o JWT em 1 linha

- **401/403 / “not authorized”**
  - token errado/expirado, ou Service Account sem permissão
  - confira `DFNS_AUTH_TOKEN` e se o Service Account está na org correta

- **Erro de assinatura / “invalid signature”**
  - `DFNS_CREDENTIAL_ID` não corresponde ao **Signing Key Cred ID** do Service Account
  - private key no `.env` não foi reconvertida `\\n` → `\n`

- **“org mismatch” / scoped errado**
  - preencha `DFNS_ORG_ID` e `DFNS_SERVICE_ACCOUNT_ID` a partir do JWT (via `scripts/decode-jwt.py`)

---

### Segurança (não pule esta parte)

- **Nunca** comite `.env`, JWT, ou chave privada
- Em produção, prefira **Secret Manager/Vault** e rotação de credenciais

