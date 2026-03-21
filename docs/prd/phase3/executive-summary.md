# Executive Summary

Replace the external GOWA REST API dependency with the embedded whatsmeow library. The CLI becomes a single binary with zero external dependencies (no Docker, no server). Uses a lazy daemon pattern for persistent WhatsApp connection with automatic lifecycle management.

**Target:** Single Go binary that an AI agent can use to send/receive WhatsApp messages without any infrastructure setup.

**Scope:** 6 user stories (MVP), with 2 deferred to Phase 3.1, 3 implementation phases (Foundation, Daemon, Integration), estimated 14-18 hours of development time.
