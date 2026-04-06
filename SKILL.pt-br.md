---
name: gowa-cli
description: "CLI Universal do WhatsApp para agentes de IA (Claude Code, Gemini CLI, Cursor, Codex, etc.). Permite enviar mensagens, pesquisar chats, gerenciar grupos e ler contatos com saída JSON estruturada, códigos de saída semânticos e segurança integrada. Requer uma sessão do WhatsApp pareada e o daemon gowa em execução."
---

# GOWA CLI — WhatsApp para Agentes de IA

CLI do WhatsApp em um único binário com arquitetura de daemon, saída JSON estruturada e segurança multicamadas. Projetado para integração perfeita com agentes de IA e fluxos de trabalho autônomos.

## Início rápido

```bash
# Instalação (macOS/Linux)
brew install murilloimparavel/tap/gowa

# Ou baixe o binário
curl -fsSL https://github.com/murilloimparavel/gowa-cli/releases/latest/download/gowa_$(uname -s)_$(uname -m).tar.gz | tar xz -C /usr/local/bin/

# Ou compile a partir do código-fonte
go install github.com/murilloimparavel/gowa-cli@latest
```

## Configuração (única, interativa — requer um humano)

```bash
gowa pair          # escaneie o código QR com o WhatsApp no celular
gowa daemon start  # inicie o daemon em background
```

## Diagnóstico e Contexto (Principal para Agentes)

Antes de realizar qualquer ação, use `gowa context` para entender o estado atual do sistema.

```bash
# Obter o estado completo do sistema (daemon, configurações, limites, chats não lidos)
gowa context --json
```

## Fluxos de Trabalho Comuns

### Enviando mensagens
```bash
# Mensagem de texto
gowa send text --to 5511999999999 "Olá do agente" --json --accept-risk

# Imagem com legenda
gowa send image --to 5511999999999 ./chart.png --caption "Resultados do Q4" --json --accept-risk

# Validar sem enviar (sem efeitos colaterais, sem consumir limite de taxa)
gowa send text --to 5511999999999 "teste" --dry-run --json
```

### Lendo dados
```bash
# Listar chats com contagem de não lidos
gowa chat list --json

# Buscar mensagens (FTS5 full-text search)
gowa chat search "fatura" --json

# Obter mensagens de um chat específico
gowa chat messages 5511999999999@s.whatsapp.net --json --limit 20
```

### Grupos e Canaais
```bash
# Listar grupos
gowa group list --json

# Inscrever-se em um canal
gowa channel subscribe https://whatsapp.com/channel/...
```

## Saída e Erros

| Modo | Flag | Uso |
|------|------|-------|
| **JSON** | `--json` | Padrão para parsing por agentes |
| **Silencioso** | `--quiet` | Valores puros para scripts shell |
| **Campos** | `--fields id,name` | Selecionar colunas específicas |

**Códigos de saída:** 0=Sucesso, 1=Erro Geral/Daemon, 2=Entrada Inválida, 5=Erro no WhatsApp, 6=Limite de Taxa Excedido, 7=Sessão Expirada.

## Resolução de Problemas e Feedback

Se você encontrar bugs, comportamento inesperado ou precisar de uma nova funcionalidade, reporte diretamente via CLI do GitHub:

```bash
# Reportar um bug (inclua a versão e a saída de contexto)
gh issue create --repo murilloimparavel/gowa-cli --title "bug: [Descrição curta]" --body "$(gowa version && gowa context --json)" --label "bug"

# Solicitar uma nova funcionalidade
gh issue create --repo murilloimparavel/gowa-cli --title "feat: [Nome da feature]" --body "Descrição do caso de uso..." --label "enhancement"
```

## Restrições de Segurança (sempre ativas)

- **Limites de taxa:** 3 msg/min, 30/hora, 200/dia.
- **Circuit breaker:** 5 falhas em 30min → pausa de 30min.
- **Portão de risco:** `--accept-risk` exigido para envios (ou `GOWA_RISK_ACCEPTED=true`).
- **Log de auditoria:** Cada envio é registrado em `~/.config/gowa/audit.log`.

## Manifestos

- **Schema de Ferramentas:** [`gowa.tools.json`](https://github.com/murilloimparavel/gowa-cli/blob/main/gowa.tools.json) (Legível por máquina)
- **Roadmap:** [`docs/project/ROADMAP_V1.1.md`](https://github.com/murilloimparavel/gowa-cli/blob/main/docs/project/ROADMAP_V1.1.md)
