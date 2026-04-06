# GOWA CLI — QA Backlog (2026-04-05)

Auditoria de QA completa executada após reestruturação para `cmd/gowa`. Foram encontrados problemas críticos de integridade do Git e inconsistências de experiência do agente (AX).

---

## Story 1: Git Hygiene & Core Integrity (1 CRITICAL, 1 HIGH)
- [ ] **CRITICAL**: `cmd/gowa/main.go` não está rastreado pelo Git. O ponto de entrada do projeto está órfão devido ao `.gitignore` genérico.
- [ ] **HIGH**: Atualizar `.gitignore` para ignorar apenas o binário na raiz (`/gowa`) e não todos os diretórios/arquivos chamados `gowa`. Atualmente impede o commit do core.
- [ ] **MEDIUM**: Remover resíduos untracked no root: `.codex`, `.cursor`, `.gemini`, `.code-review-graph`. Estão marcados como "outdated" no gitignore mas ainda ocupam espaço.
- [ ] **LOW**: Limpar diretórios ignorados mas presentes se não forem necessários para o ambiente atual (`.playwright-cli`, `.dev-archive`, `bin/`).

## Story 2: Agent Experience (AX) (3 HIGH)
- [ ] **HIGH**: Corrigir `.claude/CLAUDE.md`: Comando de build `go build -o gowa .` falha. Alterar para `go build -o gowa ./cmd/gowa`.
- [ ] **HIGH**: Atualizar `README.md`: Diversas referências a `go build .` e `go run .` na raiz que agora falham com "no Go files".
- [ ] **MEDIUM**: Mover `SKILL.md` e `gowa.tools.json` para dentro de `.claude/` ou `.gemini/` para despoluir a raiz do repositório, se o workflow permitir.
- [ ] **LOW**: Sincronizar seção de "Architecture" no `.claude/CLAUDE.md` para refletir explicitamente a separação entre `cmd/` (comandos) e `cmd/gowa/` (entrypoint).

## Story 3: Broken Links & References (2 MEDIUM)
- [ ] **MEDIUM**: Corrigir `docs/architecture-map.md`: Ainda aponta `main.go` no root e fluxo simplificado de 2024.
- [ ] **MEDIUM**: Corrigir `docs/prd/competitive-evolution.md`: Referências a variáveis de versão no `main.go` que precisam ser validadas no novo path.
- [ ] **LOW**: Buscar e atualizar qualquer script em `scripts/` que dependa do binário ser gerado no root sem o prefixo `bin/`.

## Story 4: Build & Structure (2 LOW)
- [ ] **LOW**: Expandir `Makefile` com alvos de `coverage`, `install` e `docker` (para ambiente isolado de testes).
- [ ] **LOW**: Adicionar `golangci-lint` ao workflow do GitHub Actions para garantir que `internal/` isolation continue sendo respeitado em PRs.

---

**Total: 4 stories, 14 issues**
Prioridade: Story 1 (Integridade) > Story 2 (AX) > Story 3 (Docs) > Story 4 (Quality)

Status: **INCOMPLETE** (Falha crítica detectada: Entrypoint untracked)
