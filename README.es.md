<p align="center">
  <h1 align="center">GOWA CLI</h1>
  <p align="center">
    <img src="docs/project/logo.svg" width="200" alt="GOWA Logo">
  </p>
  <p align="center">
    <strong>WhatsApp desde tu terminal. Construido para agentes de IA y desarrolladores.</strong>
  </p>
  <p align="center">
    <a href="README.md">🇺🇸 English</a> | 
    <a href="README.pt-br.md">🇧🇷 Português</a> | 
    <a href="README.es.md">🇪🇸 Español</a> |
    <a href="README.hi.md">🇮🇳 हिन्दी</a>
  </p>
  <p align="center">
    <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go" alt="Versión Go"></a>
    <a href="https://github.com/murilloimparavel/gowa-cli/releases"><img src="https://img.shields.io/github/v/release/murilloimparavel/gowa-cli?style=flat&color=blue" alt="Release"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/Licencia-MIT-green.svg" alt="Licencia"></a>
    <a href="https://github.com/murilloimparavel/gowa-cli/actions"><img src="https://img.shields.io/github/actions/workflow/status/murilloimparavel/gowa-cli/ci.yml?label=CI" alt="CI"></a>
    <a href="SKILL.md"><img src="https://img.shields.io/badge/AI_Agent-Listo-blue?style=flat&logo=data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIyNCIgaGVpZ2h0PSIyNCIgdmlld0JveD0iMCAwIDI0IDI0IiBmaWxsPSJ3aGl0ZSI+PHBhdGggZD0iTTEyIDJDNi40OCAyIDIgNi40OCAyIDEyczQuNDggMTAgMTAgMTAgMTAtNC40OCAxMC0xMFMxNy41MiAyIDEyIDJ6bTAgMThjLTQuNDEgMC04LTMuNTktOC04czMuNTktOCA4LTggOCAzLjU5IDggOC0zLjU5IDgtOCA4eiIvPjwvc3ZnPg==" alt="AI Agent Ready"></a>
  </p>
</p>

<p align="center">
  Envía mensajes, lee chats, busca contactos, gestiona grupos — todo desde un solo binario.<br>
  Sin Docker. Sin servidores. Sin dependencias de runtime. Solo <code>gowa</code>.
</p>

---

## Para Agentes de IA

> **Inicio rápido para Claude Code, Codex, Cursor, Gemini, Copilot, Windsurf y OpenCode.**

**Instala y configura tu agente con un solo comando:**

```bash
curl -fsSL https://raw.githubusercontent.com/murilloimparavel/gowa-cli/main/scripts/install-skill.sh | bash
```

**Comandos rápidos para el agente:**

```bash
gowa context --json                                          # obtener el estado completo del sistema
gowa daemon status --json                                    # verificar la conexión
gowa chat list --json                                        # listar chats
gowa chat search "palabra" --json                            # búsqueda global (FTS5)
gowa contact search "Alice" --json                           # encontrar contacto
gowa send text --to 5511999999999 "Hola" --json --accept-risk  # enviar mensaje
```

**Recursos:**
- [`SKILL.md`](SKILL.md) — Manifiesto completo de la skill para agentes con todos los comandos y reglas de seguridad
- [`gowa.tools.json`](gowa.tools.json) — Esquema de herramientas (34 KB, todos los comandos/flags/códigos de salida)
- [ROADMAP v1.1.0](docs/project/ROADMAP_V1.1.md) — Próximas funcionalidades agénticas (Webhooks, Spawners)

---

## ¿Por qué GOWA CLI?

- **Binario único** — Go puro, sin dependencias de runtime.
- **Agent-native** — Salida JSON, códigos de salida semánticos, errores estructurados y `gowa context`.
- **Seguridad primero** — Limitador de tasa, circuit breaker, log de auditoría y simulación de escritura.
- **Arquitectura de Daemon** — Latencia de milisegundos a través de Unix socket.

---

## Instalación

### Desde la fuente (recomendado)

```bash
go install github.com/murilloimparavel/gowa-cli@latest
```

### Binarios pre-compilados

Descarga directamente desde [GitHub Releases](https://github.com/murilloimparavel/gowa-cli/releases).

---

## Resumen de Comandos

### Núcleo & Sesión
| Comando | Descripción |
|---------|-------------|
| `gowa pair` | Vincular WhatsApp mediante código QR |
| `gowa context` | **Estado completo para agentes de IA (muy recomendado)** |
| `gowa account [add\|list\|use\|remove]` | Gestionar múltiples perfiles de WhatsApp |
| `gowa logout [--purge]` | Cerrar sesión y eliminar datos locales |

### Daemon
| Comando | Descripción |
|---------|-------------|
| `gowa daemon [start\|stop\|status\|logs]` | Gestionar el proceso de conexión en segundo plano |

### Mensajería
| Comando | Descripción |
|---------|-------------|
| `gowa send text` | Enviar mensajes de texto (soporta `--reply`, `--dry-run`) |
| `gowa send [image\|file\|voice]` | Enviar archivos multimedia |
| `gowa send reaction` | Añadir/eliminar reacciones con emoji |
| `gowa send edit` | Editar mensajes enviados anteriormente |
| `gowa send delete` | Eliminar mensajes enviados (Revocar) |
| `gowa send forward` | Reenviar mensajes entre chats |

### Chats & Contactos
| Comando | Descripción |
|---------|-------------|
| `gowa chat [list\|unread\|read\|mark-read]` | Gestionar conversaciones |
| `gowa chat messages JID` | Obtener historial de mensajes |
| `gowa chat search "consulta"` | Búsqueda global en todos los mensajes (FTS5) |
| `gowa chat [archive\|pin\|mute]` | Organizar tu bandeja de entrada |
| `gowa contact [list\|search]` | Gestionar contactos de WhatsApp |
| `gowa alias [set\|list\|remove]` | Atajos con nombre para JIDs |

### Avanzado
| Comando | Descripción |
|---------|-------------|
| `gowa group [info\|list\|create\|leave\|join]` | Gestión de grupos |
| `gowa channel [list\|messages\|sub\|unsub]` | Suscripción a canales (newsletters) |
| `gowa privacy [list\|set\|check]` | Control de acceso por JID (lectura/escritura) |
| `gowa media download` | Descargar archivos de mensajes recibidos |
| `gowa sync [history\|status]` | Controlar la sincronización con el servidor |
| `gowa doctor [--fix]` | Diagnosticar la salud del sistema y la conexión |

---

## Arquitectura & Seguridad

GOWA CLI utiliza un **cliente CLI sin estado** que se comunica con un **daemon en segundo plano** a través de Unix Domain Sockets. Utiliza la biblioteca `whatsmeow` para el protocolo y `SQLite` para la persistencia.

**Capas de Seguridad:**
- Limitador de tasa atómico (3/min, 30/h, 200/día)
- Circuit Breaker de conexión
- Simulación de escritura (Comportamiento humano)
- Flag `--accept-risk` obligatoria para todas las operaciones de escritura

---

## Contribución

Ver [CONTRIBUTING.md](CONTRIBUTING.md).

```bash
make build && make test && make lint
```

---

## Licencia

[MIT](LICENSE). Creado por [Murillo Alves](https://murilloalves.com.br).
