# GOWA CLI

<!-- Logo placeholder -->
<!-- ![GOWA CLI Logo](docs/logo.png) -->

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Build Status](https://img.shields.io/badge/build-passing-brightgreen.svg)]()

**WhatsApp CLI powered by GOWA REST API -- built for humans and AI agents alike.**

[English](#english) | [Portugues](#portugues) | [Espanol](#espanol)

---

## English

### Why GOWA CLI?

- **Agent-friendly** -- Structured JSON output (`--json`) and deterministic exit codes make it trivial for AI agents to parse responses and handle errors programmatically.
- **Safety-first** -- Built-in rate limiter (3/min, 30/hr, 200/day), `--accept-risk` gate, phone number validation, and a full audit log protect your WhatsApp account from bans.
- **Scriptable** -- Pipe messages via stdin, chain commands in shell scripts, use `--quiet` for minimal output perfect for `$(...)` subshells.
- **Structured output** -- Three output modes (table, JSON, quiet) cover every use case from interactive terminals to CI pipelines.

### Features

- :speech_balloon: **Send messages** -- text, images, and files via WhatsApp
- :incoming_envelope: **Read chats** -- list conversations and retrieve message history with date filtering
- :iphone: **Device management** -- list, select, and login WhatsApp devices
- :closed_lock_with_key: **Authentication** -- login, status check, and logout with Basic Auth
- :shield: **Safety layer** -- rate limiting, input validation, audit logging
- :zap: **Raw API access** -- escape hatch for any GOWA endpoint not yet wrapped
- :jigsaw: **Shell completions** -- Bash, Zsh, Fish, and PowerShell
- :electric_plug: **Pipe-friendly** -- read message body from stdin, output bare values with `--quiet`

### Quick Start

#### Prerequisites

- **Go 1.24+** (for building from source)
- **GOWA server** running (e.g., `docker run -p 3000:3000 aldinokemal2104/go-whatsapp-web-multidevice`)

#### Install

**From source:**

```bash
git clone https://github.com/murilloimparavel/gowa-cli.git
cd gowa-cli
go build -o gowa .
```

**Go install:**

```bash
go install github.com/murilloimparavel/gowa-cli@latest
```

#### First login

```bash
# Interactive mode (prompts for credentials)
gowa auth login

# Non-interactive (for scripts / agents)
gowa auth login --api-url http://localhost:3000 --username admin --password secret

# Set your default device
gowa device list
gowa device use 628xxx@s.whatsapp.net
```

### Usage

#### auth -- Manage authentication

```bash
# Login (interactive)
gowa auth login

# Login (non-interactive)
gowa auth login --api-url http://localhost:3000 --username admin --password secret

# Check current status
gowa auth status

# Logout (removes stored credentials)
gowa auth logout
```

#### device -- Manage WhatsApp devices

```bash
# List all registered devices
gowa device list
gowa device list --json

# Check device connection status
gowa device status
gowa device status 628xxx@s.whatsapp.net

# Set default device for all commands
gowa device use 628xxx@s.whatsapp.net

# Login device via QR code
gowa device login 628xxx
```

#### send -- Send messages (requires `--accept-risk`)

```bash
# Send text message
gowa send text --to 5511999999999 "Hello World" --accept-risk

# Reply to a specific message
gowa send text --to 5511999999999 "Reply" --reply MSG_ID --accept-risk

# Pipe message from stdin
echo "piped message" | gowa send text --to 5511999999999 --accept-risk

# Send image
gowa send image --to 5511999999999 --file photo.jpg --accept-risk
gowa send image --to 5511999999999 --file photo.jpg --caption "Look at this!" --accept-risk

# Send file/document
gowa send file --to 5511999999999 --file report.pdf --accept-risk

# Dry-run: validate and preview without actually sending
gowa send text --to 5511999999999 "Hello" --dry-run

# Batch send using a recipients file (one phone per line)
gowa send text --to-file recipients.txt "Hello everyone"
gowa send image --to-file recipients.txt --file photo.jpg
```

> **Note:** The first time you use `--accept-risk`, it persists to config. Subsequent sends no longer require the flag.

#### chat -- Read conversations

```bash
# List chats
gowa chat list
gowa chat list --limit 20 --search "john"

# Get messages from a chat
gowa chat messages 5511999999999
gowa chat messages 5511999999999 --limit 50 --since 2024-01-15T00:00:00Z
gowa chat messages GROUP_JID --until 2024-06-01T23:59:59Z --json
```

#### api -- Direct API access (escape hatch)

```bash
# GET request
gowa api GET /devices
gowa api GET /chats --query limit=10

# POST with fields
gowa api POST /send/message --field phone=5511999999999 --field message="Hello" --accept-risk

# POST with JSON body from file
cat body.json | gowa api POST /send/message --input -

# DELETE
gowa api DELETE /devices/123
```

#### completion -- Shell completions

```bash
# Generate for your shell
gowa completion bash
gowa completion zsh
gowa completion fish
gowa completion powershell
```

#### version

```bash
gowa version
gowa version --json
```

### Output Formats

GOWA CLI supports three output formats controlled by global flags:

#### Default (table)

```
$ gowa device list
ID                          STATUS    PHONE           NAME
628xxx@s.whatsapp.net       connected 628xxx          My Phone
```

#### JSON (`--json`)

```bash
$ gowa device list --json
[
  {
    "id": "628xxx@s.whatsapp.net",
    "status": "connected",
    "phone": "628xxx",
    "name": "My Phone"
  }
]
```

When `--json` is active, errors are also output as structured JSON on **stderr**:

```json
{"error":true,"type":"auth_error","code":3,"message":"authentication failed","recovery":"Run gowa auth login"}
```

#### Quiet (`--quiet`)

Outputs only the primary field value -- ideal for scripting:

```bash
$ gowa version --quiet
dev

# Use in subshells
DEVICE_ID=$(gowa device list --quiet | head -1)
```

#### Field Filtering (`--fields`)

Use `FilterFields` in the output layer to select specific fields from JSON output, reducing payload for agents that only need certain values.

### Safety Layer

GOWA CLI includes a comprehensive safety layer to protect your WhatsApp account from being flagged or banned.

#### Rate Limiter

Conservative limits enforced **locally** before any API call:

| Window  | Limit  |
|---------|--------|
| Per minute | 3 messages |
| Per hour   | 30 messages |
| Per day    | 200 messages |

State is persisted at `~/.config/gowa/state.json` with file locking for concurrent safety. Expired entries are automatically cleaned.

When a limit is exceeded, the CLI returns **exit code 6** with a message indicating how long to wait.

#### `--accept-risk` Gate

All `send` operations require explicit risk acknowledgment because GOWA uses an **unofficial** WhatsApp Web API. This protects against accidental sends by AI agents or scripts.

```bash
# First time: pass the flag
gowa send text --to 5511999999999 "Hello" --accept-risk

# After first use: persisted in config, flag no longer needed
gowa send text --to 5511999999999 "Hello"
```

To pre-configure without sending, add to `~/.config/gowa/config.yaml`:

```yaml
risk_accepted: true
```

#### Input Validation

- **Phone numbers**: E.164 format (10-15 digits), optional WhatsApp JID suffix
- **File paths**: existence check, directory rejection
- **File extensions**: allowlist per command (images: `.jpg`, `.jpeg`, `.png`, `.gif`, `.webp`)
- **Date filters**: RFC3339 format validation for `--since` / `--until`

#### Audit Log

Every send operation is logged to `~/.config/gowa/audit.log` with:

- Timestamp (UTC, RFC3339)
- Operation type (`send_text`, `send_image`, `send_file`)
- Recipient phone number
- Result (`success` / `error`)
- Error message (if any)

The log rotates automatically at 1 MB (current file renamed to `.1`).

### Configuration

#### Config file

Location: `~/.config/gowa/config.yaml`

```yaml
api_url: http://localhost:3000
username: admin
password: secret
device_id: 628xxx@s.whatsapp.net
output: table
risk_accepted: true
```

File permissions are set to `0600` (owner read/write only).

#### Environment variables

All config keys can be overridden via environment variables with the `GOWA_` prefix:

| Variable | Config Key | Description |
|----------|-----------|-------------|
| `GOWA_API_URL` | `api_url` | GOWA server URL |
| `GOWA_USERNAME` | `username` | Basic auth username |
| `GOWA_PASSWORD` | `password` | Basic auth password |
| `GOWA_DEVICE_ID` | `device_id` | Default device JID |
| `GOWA_OUTPUT` | `output` | Default output format |
| `GOWA_RISK_ACCEPTED` | `risk_accepted` | Skip risk warning for send (`true`/`false`) |
| `GOWA_TIMEOUT` | `timeout` | HTTP request timeout (e.g., `30s`, `1m`) |

#### Global flags

| Flag | Default | Description |
|------|---------|-------------|
| `--json` | `false` | Output in JSON format |
| `--quiet` | `false` | Minimal output (bare values) |
| `--device` | — | Device JID override |
| `--api-url` | — | GOWA server URL override |
| `--timeout` | `30s` | HTTP request timeout (e.g., `10s`, `1m`) |
| `--accept-risk` | `false` | Accept risks of using unofficial WhatsApp API |
| `--no-color` | `false` | Disable colored output |

#### CLI flag overrides

Flags take precedence over env vars and config file:

```bash
gowa --api-url http://other:3000 --device 628xxx@s.whatsapp.net device status
```

### Exit Codes

| Code | Name | Description |
|------|------|-------------|
| `0` | Success | Command completed successfully |
| `1` | General Error | Unexpected error, parse failure, or unclassified issue |
| `2` | Usage Error | Bad request (HTTP 400), missing flags, or risk not accepted |
| `3` | Auth Error | Authentication failed (HTTP 401/403) |
| `4` | Not Found | Resource not found (HTTP 404) |
| `5` | Server Error | GOWA server unreachable or returned 5xx |
| `6` | Rate Limit | Rate limit exceeded (local or server HTTP 429) |

### Shell Completions

#### Bash

```bash
# Current session
source <(gowa completion bash)

# Persistent
gowa completion bash > /etc/bash_completion.d/gowa
```

#### Zsh

```bash
gowa completion zsh > "${fpath[1]}/_gowa"
```

#### Fish

```bash
# Current session
gowa completion fish | source

# Persistent
gowa completion fish > ~/.config/fish/completions/gowa.fish
```

#### PowerShell

```powershell
gowa completion powershell | Out-String | Invoke-Expression
```

### For AI Agents

GOWA CLI is designed to be consumed by AI agents (Claude, GPT, etc.) via tool-use or shell execution. Here is how to use it effectively:

#### 1. Always use `--json` for structured output

```bash
gowa device list --json
gowa auth status --json
gowa send text --to 5511999999999 "Hello" --accept-risk --json
```

JSON output is stable and machine-parseable. Never parse table output.

#### 2. Check exit codes for error handling

```bash
gowa send text --to 5511999999999 "Hello" --accept-risk
EXIT_CODE=$?

case $EXIT_CODE in
  0) echo "Sent successfully" ;;
  3) echo "Auth failed -- re-authenticate" ;;
  5) echo "Server down -- retry later" ;;
  6) echo "Rate limited -- wait and retry" ;;
  *) echo "Error: exit code $EXIT_CODE" ;;
esac
```

#### 3. Use `--quiet` for minimal parsing

```bash
# Get just the message ID after sending
MSG_ID=$(gowa send text --to 5511999999999 "Hello" --accept-risk --quiet)
```

#### 4. Pipe messages via stdin

```bash
# Generate message with another tool, pipe to gowa
echo "Daily report: $(date)" | gowa send text --to 5511999999999 --accept-risk
```

#### 5. Pre-accept risk in config

To avoid the `--accept-risk` gate in automated workflows:

```bash
mkdir -p ~/.config/gowa
echo "risk_accepted: true" >> ~/.config/gowa/config.yaml
```

#### 6. Respect rate limits

The CLI enforces 3 messages/minute, 30/hour, 200/day. Plan your sending patterns accordingly. Exit code `6` means you must wait before retrying.

### Architecture

```
gowa-cli/
├── cmd/                    # Cobra command definitions
│   ├── root.go             # Root command, global flags, RunContext
│   ├── auth.go             # auth login|status|logout
│   ├── device.go           # device list|status|use|login
│   ├── send.go             # send text|image|file + --accept-risk gate
│   ├── chat.go             # chat list|messages
│   ├── api.go              # api <METHOD> <PATH> (escape hatch)
│   ├── completion.go       # Shell completion generation
│   └── version.go          # Version info
├── internal/
│   ├── auth/               # Basic auth header management
│   ├── client/             # HTTP client with retry, error mapping
│   │   ├── client.go       # API client with rate limit integration
│   │   └── errors.go       # CLIError type, HTTP status to exit code mapping
│   ├── config/             # Viper-based config (YAML + env vars)
│   ├── output/             # Output formatters (table, JSON, quiet)
│   ├── safety/             # Safety layer
│   │   ├── ratelimit.go    # Rate limiter (3/min, 30/hr, 200/day)
│   │   ├── validate.go     # Phone, file path, file extension, date validation
│   │   ├── audit.go        # Audit log for send operations
│   │   └── state.go        # Persistent state with file locking
│   └── service/            # Business logic (send, device, chat)
├── go.mod
└── go.sum
```

**Key design decisions:**

- **Cobra** for CLI framework with subcommands
- **Viper** for config management (YAML file + env vars + flags)
- **File locking** (flock) for concurrent-safe state and audit writes
- **Atomic file writes** (temp + rename) to prevent corruption
- **No retry on send** -- POST /send/* never retries to avoid duplicate WhatsApp messages
- **Fail-safe rate limiting** -- rate check + record happen atomically before the HTTP call

### Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feat/my-feature`)
3. Follow existing code patterns and conventions
4. Write tests for new functionality
5. Use conventional commits (`feat:`, `fix:`, `docs:`, etc.)
6. Open a pull request

### License

MIT License. See [LICENSE](LICENSE) for details.

---

## Portugues

### Por que GOWA CLI?

- **Amigavel para agentes** -- Saida estruturada em JSON (`--json`) e codigos de saida deterministicos tornam trivial para agentes de IA interpretar respostas e tratar erros programaticamente.
- **Seguranca em primeiro lugar** -- Rate limiter embutido (3/min, 30/hr, 200/dia), gate `--accept-risk`, validacao de telefone e log de auditoria completo protegem sua conta WhatsApp contra banimentos.
- **Scriptavel** -- Envie mensagens via stdin, encadeie comandos em shell scripts, use `--quiet` para saida minima perfeita para subshells `$(...)`.
- **Saida estruturada** -- Tres modos de saida (tabela, JSON, quiet) cobrem todos os casos, de terminais interativos a pipelines de CI.

### Funcionalidades

- :speech_balloon: **Envio de mensagens** -- texto, imagens e arquivos via WhatsApp
- :incoming_envelope: **Leitura de chats** -- liste conversas e recupere historico com filtros de data
- :iphone: **Gerenciamento de dispositivos** -- listar, selecionar e conectar dispositivos WhatsApp
- :closed_lock_with_key: **Autenticacao** -- login, verificacao de status e logout com Basic Auth
- :shield: **Camada de seguranca** -- rate limiting, validacao de entrada, log de auditoria
- :zap: **Acesso direto a API** -- escape hatch para qualquer endpoint GOWA ainda nao coberto
- :jigsaw: **Completions de shell** -- Bash, Zsh, Fish e PowerShell
- :electric_plug: **Compativel com pipes** -- leia corpo da mensagem via stdin, saida de valores puros com `--quiet`

### Inicio Rapido

#### Pre-requisitos

- **Go 1.24+** (para compilar do codigo-fonte)
- **Servidor GOWA** rodando (ex: `docker run -p 3000:3000 aldinokemal2104/go-whatsapp-web-multidevice`)

#### Instalacao

**Do codigo-fonte:**

```bash
git clone https://github.com/murilloimparavel/gowa-cli.git
cd gowa-cli
go build -o gowa .
```

**Go install:**

```bash
go install github.com/murilloimparavel/gowa-cli@latest
```

#### Primeiro login

```bash
# Modo interativo (solicita credenciais)
gowa auth login

# Nao-interativo (para scripts / agentes)
gowa auth login --api-url http://localhost:3000 --username admin --password secret

# Defina seu dispositivo padrao
gowa device list
gowa device use 628xxx@s.whatsapp.net
```

### Uso

#### auth -- Gerenciar autenticacao

```bash
# Login (interativo)
gowa auth login

# Login (nao-interativo)
gowa auth login --api-url http://localhost:3000 --username admin --password secret

# Verificar status atual
gowa auth status

# Logout (remove credenciais armazenadas)
gowa auth logout
```

#### device -- Gerenciar dispositivos WhatsApp

```bash
# Listar todos os dispositivos registrados
gowa device list
gowa device list --json

# Verificar status de conexao do dispositivo
gowa device status
gowa device status 628xxx@s.whatsapp.net

# Definir dispositivo padrao para todos os comandos
gowa device use 628xxx@s.whatsapp.net

# Conectar dispositivo via QR code
gowa device login 628xxx
```

#### send -- Enviar mensagens (requer `--accept-risk`)

```bash
# Enviar mensagem de texto
gowa send text --to 5511999999999 "Ola Mundo" --accept-risk

# Responder a uma mensagem especifica
gowa send text --to 5511999999999 "Resposta" --reply MSG_ID --accept-risk

# Enviar mensagem via pipe
echo "mensagem via pipe" | gowa send text --to 5511999999999 --accept-risk

# Enviar imagem
gowa send image --to 5511999999999 --file foto.jpg --accept-risk
gowa send image --to 5511999999999 --file foto.jpg --caption "Veja isso!" --accept-risk

# Enviar arquivo/documento
gowa send file --to 5511999999999 --file relatorio.pdf --accept-risk

# Dry-run: validar e visualizar sem enviar de fato
gowa send text --to 5511999999999 "Ola" --dry-run

# Envio em lote usando arquivo de destinatarios (um telefone por linha)
gowa send text --to-file destinatarios.txt "Ola a todos"
gowa send image --to-file destinatarios.txt --file foto.jpg
```

> **Nota:** Na primeira vez que usar `--accept-risk`, a aceitacao e salva no config. Envios subsequentes nao precisam mais da flag.

#### chat -- Ler conversas

```bash
# Listar chats
gowa chat list
gowa chat list --limit 20 --search "joao"

# Obter mensagens de um chat
gowa chat messages 5511999999999
gowa chat messages 5511999999999 --limit 50 --since 2024-01-15T00:00:00Z
gowa chat messages JID_GRUPO --until 2024-06-01T23:59:59Z --json
```

#### api -- Acesso direto a API (escape hatch)

```bash
# Requisicao GET
gowa api GET /devices
gowa api GET /chats --query limit=10

# POST com campos
gowa api POST /send/message --field phone=5511999999999 --field message="Ola" --accept-risk

# POST com JSON de arquivo
cat body.json | gowa api POST /send/message --input -

# DELETE
gowa api DELETE /devices/123
```

#### completion -- Completions de shell

```bash
gowa completion bash
gowa completion zsh
gowa completion fish
gowa completion powershell
```

#### version

```bash
gowa version
gowa version --json
```

### Formatos de Saida

GOWA CLI suporta tres formatos de saida controlados por flags globais:

#### Padrao (tabela)

```
$ gowa device list
ID                          STATUS    PHONE           NAME
628xxx@s.whatsapp.net       connected 628xxx          My Phone
```

#### JSON (`--json`)

```bash
$ gowa device list --json
[
  {
    "id": "628xxx@s.whatsapp.net",
    "status": "connected",
    "phone": "628xxx",
    "name": "My Phone"
  }
]
```

Quando `--json` esta ativo, erros tambem sao emitidos como JSON estruturado no **stderr**:

```json
{"error":true,"type":"auth_error","code":3,"message":"autenticacao falhou","recovery":"Execute gowa auth login"}
```

#### Quiet (`--quiet`)

Retorna apenas o valor do campo primario -- ideal para scripts:

```bash
$ gowa version --quiet
dev

# Use em subshells
DEVICE_ID=$(gowa device list --quiet | head -1)
```

#### Filtragem de Campos (`--fields`)

Use `FilterFields` na camada de saida para selecionar campos especificos do JSON, reduzindo o payload para agentes que precisam apenas de certos valores.

### Camada de Seguranca

GOWA CLI inclui uma camada de seguranca abrangente para proteger sua conta WhatsApp contra sinalizacao ou banimento.

#### Rate Limiter

Limites conservadores aplicados **localmente** antes de qualquer chamada de API:

| Janela    | Limite         |
|-----------|----------------|
| Por minuto | 3 mensagens   |
| Por hora   | 30 mensagens  |
| Por dia    | 200 mensagens |

O estado e persistido em `~/.config/gowa/state.json` com file locking para seguranca em acessos concorrentes. Entradas expiradas sao limpas automaticamente.

Quando um limite e excedido, o CLI retorna **codigo de saida 6** com uma mensagem indicando quanto tempo esperar.

#### Gate `--accept-risk`

Todas as operacoes `send` requerem reconhecimento explicito de risco porque o GOWA usa uma API **nao-oficial** do WhatsApp Web. Isso protege contra envios acidentais por agentes de IA ou scripts.

```bash
# Primeira vez: passe a flag
gowa send text --to 5511999999999 "Ola" --accept-risk

# Apos o primeiro uso: salvo no config, flag nao mais necessaria
gowa send text --to 5511999999999 "Ola"
```

Para pre-configurar sem enviar, adicione ao `~/.config/gowa/config.yaml`:

```yaml
risk_accepted: true
```

#### Validacao de Entrada

- **Numeros de telefone**: formato E.164 (10-15 digitos), sufixo JID WhatsApp opcional
- **Caminhos de arquivo**: verificacao de existencia, rejeicao de diretorios
- **Extensoes de arquivo**: allowlist por comando (imagens: `.jpg`, `.jpeg`, `.png`, `.gif`, `.webp`)
- **Filtros de data**: validacao de formato RFC3339 para `--since` / `--until`

#### Log de Auditoria

Toda operacao de envio e registrada em `~/.config/gowa/audit.log` com:

- Timestamp (UTC, RFC3339)
- Tipo de operacao (`send_text`, `send_image`, `send_file`)
- Numero de telefone do destinatario
- Resultado (`success` / `error`)
- Mensagem de erro (se houver)

O log rotaciona automaticamente em 1 MB (arquivo atual renomeado para `.1`).

### Configuracao

#### Arquivo de configuracao

Localizacao: `~/.config/gowa/config.yaml`

```yaml
api_url: http://localhost:3000
username: admin
password: secret
device_id: 628xxx@s.whatsapp.net
output: table
risk_accepted: true
```

Permissoes do arquivo definidas como `0600` (leitura/escrita apenas pelo proprietario).

#### Variaveis de ambiente

Todas as chaves de config podem ser sobrescritas via variaveis de ambiente com prefixo `GOWA_`:

| Variavel | Chave Config | Descricao |
|----------|-------------|-----------|
| `GOWA_API_URL` | `api_url` | URL do servidor GOWA |
| `GOWA_USERNAME` | `username` | Usuario Basic auth |
| `GOWA_PASSWORD` | `password` | Senha Basic auth |
| `GOWA_DEVICE_ID` | `device_id` | JID do dispositivo padrao |
| `GOWA_OUTPUT` | `output` | Formato de saida padrao |
| `GOWA_RISK_ACCEPTED` | `risk_accepted` | Pular aviso de risco para send (`true`/`false`) |
| `GOWA_TIMEOUT` | `timeout` | Timeout de requisicao HTTP (ex: `30s`, `1m`) |

#### Flags globais

| Flag | Padrao | Descricao |
|------|--------|-----------|
| `--json` | `false` | Saida em formato JSON |
| `--quiet` | `false` | Saida minima (valores puros) |
| `--device` | — | Override do JID do dispositivo |
| `--api-url` | — | Override da URL do servidor GOWA |
| `--timeout` | `30s` | Timeout de requisicao HTTP (ex: `10s`, `1m`) |
| `--accept-risk` | `false` | Aceitar riscos de usar a API nao-oficial do WhatsApp |
| `--no-color` | `false` | Desativar saida colorida |

#### Sobrescrita via flags

Flags tem precedencia sobre variaveis de ambiente e arquivo de config:

```bash
gowa --api-url http://outro:3000 --device 628xxx@s.whatsapp.net device status
```

### Codigos de Saida

| Codigo | Nome | Descricao |
|--------|------|-----------|
| `0` | Sucesso | Comando completado com sucesso |
| `1` | Erro Geral | Erro inesperado, falha de parse ou problema nao classificado |
| `2` | Erro de Uso | Requisicao invalida (HTTP 400), flags faltando ou risco nao aceito |
| `3` | Erro de Auth | Autenticacao falhou (HTTP 401/403) |
| `4` | Nao Encontrado | Recurso nao encontrado (HTTP 404) |
| `5` | Erro de Servidor | Servidor GOWA inacessivel ou retornou 5xx |
| `6` | Rate Limit | Limite de taxa excedido (local ou servidor HTTP 429) |

### Completions de Shell

#### Bash

```bash
# Sessao atual
source <(gowa completion bash)

# Persistente
gowa completion bash > /etc/bash_completion.d/gowa
```

#### Zsh

```bash
gowa completion zsh > "${fpath[1]}/_gowa"
```

#### Fish

```bash
# Sessao atual
gowa completion fish | source

# Persistente
gowa completion fish > ~/.config/fish/completions/gowa.fish
```

#### PowerShell

```powershell
gowa completion powershell | Out-String | Invoke-Expression
```

### Para Agentes de IA

GOWA CLI foi projetado para ser consumido por agentes de IA (Claude, GPT, etc.) via tool-use ou execucao em shell. Veja como usa-lo de forma eficaz:

#### 1. Sempre use `--json` para saida estruturada

```bash
gowa device list --json
gowa auth status --json
gowa send text --to 5511999999999 "Ola" --accept-risk --json
```

A saida JSON e estavel e parseavel por maquinas. Nunca faca parse da saida em tabela.

#### 2. Verifique codigos de saida para tratamento de erros

```bash
gowa send text --to 5511999999999 "Ola" --accept-risk
EXIT_CODE=$?

case $EXIT_CODE in
  0) echo "Enviado com sucesso" ;;
  3) echo "Auth falhou -- re-autentique" ;;
  5) echo "Servidor fora -- tente mais tarde" ;;
  6) echo "Rate limited -- aguarde e tente novamente" ;;
  *) echo "Erro: codigo de saida $EXIT_CODE" ;;
esac
```

#### 3. Use `--quiet` para parsing minimo

```bash
# Obtenha apenas o ID da mensagem apos envio
MSG_ID=$(gowa send text --to 5511999999999 "Ola" --accept-risk --quiet)
```

#### 4. Envie mensagens via stdin

```bash
# Gere mensagem com outra ferramenta, envie via pipe para gowa
echo "Relatorio diario: $(date)" | gowa send text --to 5511999999999 --accept-risk
```

#### 5. Pre-aceite o risco no config

Para evitar o gate `--accept-risk` em workflows automatizados:

```bash
mkdir -p ~/.config/gowa
echo "risk_accepted: true" >> ~/.config/gowa/config.yaml
```

#### 6. Respeite os limites de taxa

O CLI impoe 3 mensagens/minuto, 30/hora, 200/dia. Planeje seus padroes de envio adequadamente. Codigo de saida `6` significa que voce deve aguardar antes de tentar novamente.

### Arquitetura

```
gowa-cli/
├── cmd/                    # Definicoes de comandos Cobra
│   ├── root.go             # Comando raiz, flags globais, RunContext
│   ├── auth.go             # auth login|status|logout
│   ├── device.go           # device list|status|use|login
│   ├── send.go             # send text|image|file + gate --accept-risk
│   ├── chat.go             # chat list|messages
│   ├── api.go              # api <METHOD> <PATH> (escape hatch)
│   ├── completion.go       # Geracao de shell completions
│   └── version.go          # Info de versao
├── internal/
│   ├── auth/               # Gerenciamento de header Basic auth
│   ├── client/             # Cliente HTTP com retry, mapeamento de erros
│   │   ├── client.go       # Cliente API com integracao de rate limit
│   │   └── errors.go       # Tipo CLIError, mapeamento HTTP status para exit code
│   ├── config/             # Config baseado em Viper (YAML + env vars)
│   ├── output/             # Formatadores de saida (tabela, JSON, quiet)
│   ├── safety/             # Camada de seguranca
│   │   ├── ratelimit.go    # Rate limiter (3/min, 30/hr, 200/dia)
│   │   ├── validate.go     # Validacao de telefone, caminho, extensao, data
│   │   ├── audit.go        # Log de auditoria para operacoes de envio
│   │   └── state.go        # Estado persistente com file locking
│   └── service/            # Logica de negocio (send, device, chat)
├── go.mod
└── go.sum
```

**Decisoes de design chave:**

- **Cobra** como framework CLI com subcomandos
- **Viper** para gerenciamento de config (arquivo YAML + env vars + flags)
- **File locking** (flock) para escrita concorrente segura de estado e auditoria
- **Escrita atomica** (temp + rename) para prevenir corrupcao
- **Sem retry em send** -- POST /send/* nunca faz retry para evitar mensagens duplicadas no WhatsApp
- **Rate limiting fail-safe** -- verificacao + registro acontecem atomicamente antes da chamada HTTP

### Contribuindo

1. Faca fork do repositorio
2. Crie uma branch de feature (`git checkout -b feat/minha-feature`)
3. Siga os padroes e convencoes existentes no codigo
4. Escreva testes para nova funcionalidade
5. Use conventional commits (`feat:`, `fix:`, `docs:`, etc.)
6. Abra um pull request

### Licenca

Licenca MIT. Veja [LICENSE](LICENSE) para detalhes.

---

## Espanol

### Por que GOWA CLI?

- **Amigable para agentes** -- Salida estructurada en JSON (`--json`) y codigos de salida deterministicos hacen trivial para agentes de IA parsear respuestas y manejar errores programaticamente.
- **Seguridad primero** -- Rate limiter incorporado (3/min, 30/hr, 200/dia), gate `--accept-risk`, validacion de telefono y log de auditoria completo protegen tu cuenta de WhatsApp contra baneos.
- **Scriptable** -- Envia mensajes via stdin, encadena comandos en shell scripts, usa `--quiet` para salida minima perfecta para subshells `$(...)`.
- **Salida estructurada** -- Tres modos de salida (tabla, JSON, quiet) cubren todos los casos, desde terminales interactivos hasta pipelines de CI.

### Funcionalidades

- :speech_balloon: **Envio de mensajes** -- texto, imagenes y archivos via WhatsApp
- :incoming_envelope: **Lectura de chats** -- lista conversaciones y recupera historial con filtros de fecha
- :iphone: **Gestion de dispositivos** -- listar, seleccionar y conectar dispositivos WhatsApp
- :closed_lock_with_key: **Autenticacion** -- login, verificacion de status y logout con Basic Auth
- :shield: **Capa de seguridad** -- rate limiting, validacion de entrada, log de auditoria
- :zap: **Acceso directo a la API** -- escape hatch para cualquier endpoint GOWA aun no cubierto
- :jigsaw: **Completions de shell** -- Bash, Zsh, Fish y PowerShell
- :electric_plug: **Compatible con pipes** -- lee cuerpo del mensaje via stdin, salida de valores puros con `--quiet`

### Inicio Rapido

#### Prerrequisitos

- **Go 1.24+** (para compilar desde el codigo fuente)
- **Servidor GOWA** ejecutandose (ej: `docker run -p 3000:3000 aldinokemal2104/go-whatsapp-web-multidevice`)

#### Instalacion

**Desde el codigo fuente:**

```bash
git clone https://github.com/murilloimparavel/gowa-cli.git
cd gowa-cli
go build -o gowa .
```

**Go install:**

```bash
go install github.com/murilloimparavel/gowa-cli@latest
```

#### Primer login

```bash
# Modo interactivo (solicita credenciales)
gowa auth login

# No interactivo (para scripts / agentes)
gowa auth login --api-url http://localhost:3000 --username admin --password secret

# Establece tu dispositivo predeterminado
gowa device list
gowa device use 628xxx@s.whatsapp.net
```

### Uso

#### auth -- Gestionar autenticacion

```bash
# Login (interactivo)
gowa auth login

# Login (no interactivo)
gowa auth login --api-url http://localhost:3000 --username admin --password secret

# Verificar status actual
gowa auth status

# Logout (elimina credenciales almacenadas)
gowa auth logout
```

#### device -- Gestionar dispositivos WhatsApp

```bash
# Listar todos los dispositivos registrados
gowa device list
gowa device list --json

# Verificar status de conexion del dispositivo
gowa device status
gowa device status 628xxx@s.whatsapp.net

# Establecer dispositivo predeterminado para todos los comandos
gowa device use 628xxx@s.whatsapp.net

# Conectar dispositivo via codigo QR
gowa device login 628xxx
```

#### send -- Enviar mensajes (requiere `--accept-risk`)

```bash
# Enviar mensaje de texto
gowa send text --to 5511999999999 "Hola Mundo" --accept-risk

# Responder a un mensaje especifico
gowa send text --to 5511999999999 "Respuesta" --reply MSG_ID --accept-risk

# Enviar mensaje via pipe
echo "mensaje via pipe" | gowa send text --to 5511999999999 --accept-risk

# Enviar imagen
gowa send image --to 5511999999999 --file foto.jpg --accept-risk
gowa send image --to 5511999999999 --file foto.jpg --caption "Mira esto!" --accept-risk

# Enviar archivo/documento
gowa send file --to 5511999999999 --file reporte.pdf --accept-risk

# Dry-run: validar y previsualizar sin enviar realmente
gowa send text --to 5511999999999 "Hola" --dry-run

# Envio por lotes usando archivo de destinatarios (un telefono por linea)
gowa send text --to-file destinatarios.txt "Hola a todos"
gowa send image --to-file destinatarios.txt --file foto.jpg
```

> **Nota:** La primera vez que uses `--accept-risk`, la aceptacion se guarda en el config. Envios posteriores no necesitan la flag.

#### chat -- Leer conversaciones

```bash
# Listar chats
gowa chat list
gowa chat list --limit 20 --search "juan"

# Obtener mensajes de un chat
gowa chat messages 5511999999999
gowa chat messages 5511999999999 --limit 50 --since 2024-01-15T00:00:00Z
gowa chat messages JID_GRUPO --until 2024-06-01T23:59:59Z --json
```

#### api -- Acceso directo a la API (escape hatch)

```bash
# Peticion GET
gowa api GET /devices
gowa api GET /chats --query limit=10

# POST con campos
gowa api POST /send/message --field phone=5511999999999 --field message="Hola" --accept-risk

# POST con JSON desde archivo
cat body.json | gowa api POST /send/message --input -

# DELETE
gowa api DELETE /devices/123
```

#### completion -- Completions de shell

```bash
gowa completion bash
gowa completion zsh
gowa completion fish
gowa completion powershell
```

#### version

```bash
gowa version
gowa version --json
```

### Formatos de Salida

GOWA CLI soporta tres formatos de salida controlados por flags globales:

#### Predeterminado (tabla)

```
$ gowa device list
ID                          STATUS    PHONE           NAME
628xxx@s.whatsapp.net       connected 628xxx          My Phone
```

#### JSON (`--json`)

```bash
$ gowa device list --json
[
  {
    "id": "628xxx@s.whatsapp.net",
    "status": "connected",
    "phone": "628xxx",
    "name": "My Phone"
  }
]
```

Cuando `--json` esta activo, los errores tambien se emiten como JSON estructurado en **stderr**:

```json
{"error":true,"type":"auth_error","code":3,"message":"autenticacion fallo","recovery":"Ejecuta gowa auth login"}
```

#### Quiet (`--quiet`)

Retorna solo el valor del campo primario -- ideal para scripts:

```bash
$ gowa version --quiet
dev

# Usa en subshells
DEVICE_ID=$(gowa device list --quiet | head -1)
```

#### Filtrado de Campos (`--fields`)

Usa `FilterFields` en la capa de salida para seleccionar campos especificos del JSON, reduciendo el payload para agentes que solo necesitan ciertos valores.

### Capa de Seguridad

GOWA CLI incluye una capa de seguridad integral para proteger tu cuenta de WhatsApp contra senalizacion o baneo.

#### Rate Limiter

Limites conservadores aplicados **localmente** antes de cualquier llamada a la API:

| Ventana    | Limite          |
|------------|-----------------|
| Por minuto | 3 mensajes      |
| Por hora   | 30 mensajes     |
| Por dia    | 200 mensajes    |

El estado se persiste en `~/.config/gowa/state.json` con file locking para seguridad en accesos concurrentes. Las entradas expiradas se limpian automaticamente.

Cuando se excede un limite, el CLI retorna **codigo de salida 6** con un mensaje indicando cuanto tiempo esperar.

#### Gate `--accept-risk`

Todas las operaciones `send` requieren reconocimiento explicito de riesgo porque GOWA usa una API **no oficial** de WhatsApp Web. Esto protege contra envios accidentales por agentes de IA o scripts.

```bash
# Primera vez: pasa la flag
gowa send text --to 5511999999999 "Hola" --accept-risk

# Despues del primer uso: guardado en config, flag ya no necesaria
gowa send text --to 5511999999999 "Hola"
```

Para preconfigurar sin enviar, agrega a `~/.config/gowa/config.yaml`:

```yaml
risk_accepted: true
```

#### Validacion de Entrada

- **Numeros de telefono**: formato E.164 (10-15 digitos), sufijo JID WhatsApp opcional
- **Rutas de archivo**: verificacion de existencia, rechazo de directorios
- **Extensiones de archivo**: allowlist por comando (imagenes: `.jpg`, `.jpeg`, `.png`, `.gif`, `.webp`)
- **Filtros de fecha**: validacion de formato RFC3339 para `--since` / `--until`

#### Log de Auditoria

Toda operacion de envio se registra en `~/.config/gowa/audit.log` con:

- Timestamp (UTC, RFC3339)
- Tipo de operacion (`send_text`, `send_image`, `send_file`)
- Numero de telefono del destinatario
- Resultado (`success` / `error`)
- Mensaje de error (si aplica)

El log rota automaticamente en 1 MB (archivo actual renombrado a `.1`).

### Configuracion

#### Archivo de configuracion

Ubicacion: `~/.config/gowa/config.yaml`

```yaml
api_url: http://localhost:3000
username: admin
password: secret
device_id: 628xxx@s.whatsapp.net
output: table
risk_accepted: true
```

Permisos del archivo establecidos en `0600` (lectura/escritura solo por el propietario).

#### Variables de entorno

Todas las claves de config pueden sobreescribirse via variables de entorno con prefijo `GOWA_`:

| Variable | Clave Config | Descripcion |
|----------|-------------|-------------|
| `GOWA_API_URL` | `api_url` | URL del servidor GOWA |
| `GOWA_USERNAME` | `username` | Usuario Basic auth |
| `GOWA_PASSWORD` | `password` | Contrasena Basic auth |
| `GOWA_DEVICE_ID` | `device_id` | JID del dispositivo predeterminado |
| `GOWA_OUTPUT` | `output` | Formato de salida predeterminado |
| `GOWA_RISK_ACCEPTED` | `risk_accepted` | Omitir aviso de riesgo para send (`true`/`false`) |
| `GOWA_TIMEOUT` | `timeout` | Timeout de peticion HTTP (ej: `30s`, `1m`) |

#### Flags globales

| Flag | Predeterminado | Descripcion |
|------|----------------|-------------|
| `--json` | `false` | Salida en formato JSON |
| `--quiet` | `false` | Salida minima (valores puros) |
| `--device` | — | Override del JID del dispositivo |
| `--api-url` | — | Override de la URL del servidor GOWA |
| `--timeout` | `30s` | Timeout de peticion HTTP (ej: `10s`, `1m`) |
| `--accept-risk` | `false` | Aceptar riesgos de usar la API no oficial de WhatsApp |
| `--no-color` | `false` | Desactivar salida con color |

#### Sobreescritura via flags

Las flags tienen precedencia sobre variables de entorno y archivo de config:

```bash
gowa --api-url http://otro:3000 --device 628xxx@s.whatsapp.net device status
```

### Codigos de Salida

| Codigo | Nombre | Descripcion |
|--------|--------|-------------|
| `0` | Exito | Comando completado exitosamente |
| `1` | Error General | Error inesperado, fallo de parse o problema no clasificado |
| `2` | Error de Uso | Peticion invalida (HTTP 400), flags faltantes o riesgo no aceptado |
| `3` | Error de Auth | Autenticacion fallo (HTTP 401/403) |
| `4` | No Encontrado | Recurso no encontrado (HTTP 404) |
| `5` | Error de Servidor | Servidor GOWA inaccesible o retorno 5xx |
| `6` | Rate Limit | Limite de tasa excedido (local o servidor HTTP 429) |

### Completions de Shell

#### Bash

```bash
# Sesion actual
source <(gowa completion bash)

# Persistente
gowa completion bash > /etc/bash_completion.d/gowa
```

#### Zsh

```bash
gowa completion zsh > "${fpath[1]}/_gowa"
```

#### Fish

```bash
# Sesion actual
gowa completion fish | source

# Persistente
gowa completion fish > ~/.config/fish/completions/gowa.fish
```

#### PowerShell

```powershell
gowa completion powershell | Out-String | Invoke-Expression
```

### Para Agentes de IA

GOWA CLI fue disenado para ser consumido por agentes de IA (Claude, GPT, etc.) via tool-use o ejecucion en shell. Asi es como usarlo efectivamente:

#### 1. Siempre usa `--json` para salida estructurada

```bash
gowa device list --json
gowa auth status --json
gowa send text --to 5511999999999 "Hola" --accept-risk --json
```

La salida JSON es estable y parseable por maquinas. Nunca parsees la salida en tabla.

#### 2. Verifica codigos de salida para manejo de errores

```bash
gowa send text --to 5511999999999 "Hola" --accept-risk
EXIT_CODE=$?

case $EXIT_CODE in
  0) echo "Enviado exitosamente" ;;
  3) echo "Auth fallo -- re-autenticar" ;;
  5) echo "Servidor caido -- reintentar despues" ;;
  6) echo "Rate limited -- esperar y reintentar" ;;
  *) echo "Error: codigo de salida $EXIT_CODE" ;;
esac
```

#### 3. Usa `--quiet` para parsing minimo

```bash
# Obtener solo el ID del mensaje despues de enviar
MSG_ID=$(gowa send text --to 5511999999999 "Hola" --accept-risk --quiet)
```

#### 4. Envia mensajes via stdin

```bash
# Genera mensaje con otra herramienta, envia via pipe a gowa
echo "Reporte diario: $(date)" | gowa send text --to 5511999999999 --accept-risk
```

#### 5. Pre-acepta el riesgo en config

Para evitar el gate `--accept-risk` en workflows automatizados:

```bash
mkdir -p ~/.config/gowa
echo "risk_accepted: true" >> ~/.config/gowa/config.yaml
```

#### 6. Respeta los limites de tasa

El CLI impone 3 mensajes/minuto, 30/hora, 200/dia. Planifica tus patrones de envio adecuadamente. Codigo de salida `6` significa que debes esperar antes de reintentar.

### Arquitectura

```
gowa-cli/
├── cmd/                    # Definiciones de comandos Cobra
│   ├── root.go             # Comando raiz, flags globales, RunContext
│   ├── auth.go             # auth login|status|logout
│   ├── device.go           # device list|status|use|login
│   ├── send.go             # send text|image|file + gate --accept-risk
│   ├── chat.go             # chat list|messages
│   ├── api.go              # api <METHOD> <PATH> (escape hatch)
│   ├── completion.go       # Generacion de shell completions
│   └── version.go          # Info de version
├── internal/
│   ├── auth/               # Gestion de header Basic auth
│   ├── client/             # Cliente HTTP con retry, mapeo de errores
│   │   ├── client.go       # Cliente API con integracion de rate limit
│   │   └── errors.go       # Tipo CLIError, mapeo HTTP status a exit code
│   ├── config/             # Config basado en Viper (YAML + env vars)
│   ├── output/             # Formateadores de salida (tabla, JSON, quiet)
│   ├── safety/             # Capa de seguridad
│   │   ├── ratelimit.go    # Rate limiter (3/min, 30/hr, 200/dia)
│   │   ├── validate.go     # Validacion de telefono, ruta, extension, fecha
│   │   ├── audit.go        # Log de auditoria para operaciones de envio
│   │   └── state.go        # Estado persistente con file locking
│   └── service/            # Logica de negocio (send, device, chat)
├── go.mod
└── go.sum
```

**Decisiones de diseno clave:**

- **Cobra** como framework CLI con subcomandos
- **Viper** para gestion de config (archivo YAML + env vars + flags)
- **File locking** (flock) para escritura concurrente segura de estado y auditoria
- **Escritura atomica** (temp + rename) para prevenir corrupcion
- **Sin retry en send** -- POST /send/* nunca reintenta para evitar mensajes duplicados en WhatsApp
- **Rate limiting fail-safe** -- verificacion + registro ocurren atomicamente antes de la llamada HTTP

### Contribuir

1. Haz fork del repositorio
2. Crea una rama de feature (`git checkout -b feat/mi-feature`)
3. Sigue los patrones y convenciones existentes en el codigo
4. Escribe tests para nueva funcionalidad
5. Usa conventional commits (`feat:`, `fix:`, `docs:`, etc.)
6. Abre un pull request

### Licencia

Licencia MIT. Ver [LICENSE](LICENSE) para detalles.
