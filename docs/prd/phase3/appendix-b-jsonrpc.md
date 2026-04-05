# Appendix B: JSON-RPC 2.0 Protocol Specification

All daemon IPC uses JSON-RPC 2.0 over Unix domain sockets.

## Request Format
```json
{
    "jsonrpc": "2.0",
    "method": "send.text",
    "params": {
        "to": "5511999999999",
        "message": "Hello World",
        "reply_to": ""
    },
    "id": 1
}
```

## Success Response
```json
{
    "jsonrpc": "2.0",
    "result": {
        "message_id": "3EB0ABC123456789",
        "timestamp": 1710849600,
        "status": "sent"
    },
    "id": 1
}
```

## Error Response
```json
{
    "jsonrpc": "2.0",
    "error": {
        "code": -32000,
        "message": "Rate limit exceeded: 3 messages sent in last minute",
        "data": {
            "type": "rate_limit",
            "exit_code": 6,
            "recovery": "Wait 45 seconds before sending again"
        }
    },
    "id": 1
}
```

## Error Codes

| Code | Meaning |
|------|---------|
| -32700 | Parse error (malformed JSON) |
| -32600 | Invalid request (missing required fields) |
| -32601 | Method not found |
| -32602 | Invalid params |
| -32603 | Internal error |
| -32000 | Application error (rate limit, auth, etc.) - see `data.type` for specifics |

## Connection Protocol
1. CLI opens Unix socket connection
2. CLI writes JSON-RPC request (one line, newline-terminated)
3. Daemon reads request, processes, writes JSON-RPC response (one line, newline-terminated)
4. Connection closed by both sides
5. No persistent connections, no multiplexing, no streaming
