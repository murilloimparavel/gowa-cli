---
name: gowa-cli
description: "CLI Universal de WhatsApp para agentes de IA (Claude Code, Gemini CLI, Cursor, Codex, etc.). Permite enviar mensajes, buscar chats, administrar grupos y leer contactos con salida JSON estructurada, códigos de salida semánticos y seguridad integrada. Requiere una sesión emparejada de WhatsApp y el daemon gowa en ejecución."
---

# GOWA CLI — WhatsApp para Agentes de IA

CLI de WhatsApp en un solo binario con arquitectura de daemon, salida JSON estructurada y seguridad multicapa. Diseñado para una integración perfecta con agentes de IA y flujos de trabajo autónomos.

## Inicio rápido

```bash
# Instalación (macOS/Linux)
brew install murilloimparavel/tap/gowa

# O descargar el binario
curl -fsSL https://github.com/murilloimparavel/gowa-cli/releases/latest/download/gowa_$(uname -s)_$(uname -m).tar.gz | tar xz -C /usr/local/bin/

# O compilar desde el código fuente
go install github.com/murilloimparavel/gowa-cli@latest
```

## Configuración (única, interactiva — requiere un humano)

```bash
gowa pair          # escanear código QR con WhatsApp en el teléfono
gowa daemon start  # iniciar daemon en segundo plano
```

## Diagnóstico y Contexto (Principal para Agentes)

Antes de realizar cualquier acción, usa `gowa context` para entender el estado actual del sistema.

```bash
# Obtener el estado completo del sistema (daemon, configuración, límites, chats no leídos)
gowa context --json
```

## Flujos de Trabajo Comunes

### Envío de mensajes
```bash
# Mensaje de texto
gowa send text --to 5511999999999 "Hola desde el agente" --json --accept-risk

# Imagen con descripción
gowa send image --to 5511999999999 ./chart.png --caption "Resultados del Q4" --json --accept-risk

# Validar sin enviar (sin efectos secundarios, no consume límite de tasa)
gowa send text --to 5511999999999 "prueba" --dry-run --json
```

### Lectura de datos
```bash
# Listar chats con recuento de no leídos
gowa chat list --json

# Buscar mensajes (búsqueda global de texto completo FTS5)
gowa chat search "factura" --json

# Obtener mensajes de un chat específico
gowa chat messages 5511999999999@s.whatsapp.net --json --limit 20
```

### Grupos y Canales
```bash
# Listar grupos
gowa group list --json

# Suscribirse a un canal
gowa channel subscribe https://whatsapp.com/channel/...
```

## Salida y Errores

| Modo | Flag | Uso |
|------|------|-------|
| **JSON** | `--json` | Estándar para análisis por agentes |
| **Silencioso** | `--quiet` | Valores sin formato para scripts shell |
| **Campos** | `--fields id,name` | Seleccionar columnas específicas |

**Códigos de salida:** 0=Éxito, 1=Error General/Daemon, 2=Entrada Inválida, 5=Error de WhatsApp, 6=Límite de Tasa, 7=Sesión Expirada.

## Solución de Problemas y Feedback

Si encuentras bugs, comportamiento inesperado o necesitas una nueva característica, por favor repórtalo directamente usando GitHub CLI:

```bash
# Reportar un bug (incluir versión y contexto del sistema)
gh issue create --repo murilloimparavel/gowa-cli --title "bug: [Descripción corta]" --body "$(gowa version && gowa context --json)" --label "bug"

# Solicitar una característica
gh issue create --repo murilloimparavel/gowa-cli --title "feat: [Nombre de la característica]" --body "Descripción del caso de uso..." --label "enhancement"
```

## Restricciones de Seguridad (siempre activas)

- **Límites de tasa:** 3 msjs/min, 30/hora, 200/día.
- **Circuit breaker:** 5 fallos en 30min → pausa de 30min.
- **Puerta de riesgo:** `--accept-risk` requerido para envíos (o `GOWA_RISK_ACCEPTED=true`).
- **Registro de auditoría:** Cada envío se registra en `~/.config/gowa/audit.log`.

## Manifiestos

- **Esquema de Herramientas:** [`gowa.tools.json`](https://github.com/murilloimparavel/gowa-cli/blob/main/gowa.tools.json) (Legible por máquina)
- **Hoja de ruta:** [`docs/project/ROADMAP_V1.1.md`](https://github.com/murilloimparavel/gowa-cli/blob/main/docs/project/ROADMAP_V1.1.md)
