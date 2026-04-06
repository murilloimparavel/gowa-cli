<p align="center">
  <h1 align="center">GOWA CLI</h1>
  <p align="center">
    <img src="docs/project/logo.svg" width="200" alt="GOWA Logo">
  </p>
  <p align="center">
    <strong>आपके टर्मिनल से व्हाट्सएप। AI एजेंटों और डेवलपर्स के लिए निर्मित।</strong>
  </p>
  <p align="center">
    <a href="README.md">🇺🇸 English</a> | 
    <a href="README.pt-br.md">🇧🇷 Português</a> | 
    <a href="README.es.md">🇪🇸 Español</a> |
    <a href="README.hi.md">🇮🇳 हिन्दी</a>
  </p>
  <p align="center">
    <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go" alt="Go Version"></a>
    <a href="https://github.com/murilloimparavel/gowa-cli/releases"><img src="https://img.shields.io/github/v/release/murilloimparavel/gowa-cli?style=flat&color=blue" alt="Release"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green.svg" alt="License"></a>
    <a href="https://github.com/murilloimparavel/gowa-cli/actions"><img src="https://img.shields.io/github/actions/workflow/status/murilloimparavel/gowa-cli/ci.yml?label=CI" alt="CI"></a>
    <a href="SKILL.md"><img src="https://img.shields.io/badge/AI_Agent-Ready-blue?style=flat&logo=data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIyNCIgaGVpZ2h0PSIyNCIgdmlld0JveD0iMCAwIDI0IDI0IiBmaWxsPSJ3aGl0ZSI+PHBhdGggZD0iTTEyIDJDNi40OCAyIDIgNi40OCAyIDEyczQuNDggMTAgMTAgMTAgMTAtNC40OCAxMC0xMFMxNy41MiAyIDEyIDJ6bTAgMThjLTQuNDEgMC04LTMuNTktOC04czMuNTktOCA4LTggOCAzLjU5IDggOC0zLjU5IDgtOCA4eiIvPjwvc3ZnPg==" alt="AI Agent Ready"></a>
  </p>
</p>

<p align="center">
  संदेश भेजें, चैट पढ़ें, संपर्क खोजें, समूह प्रबंधित करें — सब कुछ एक ही बाइनरी से।<br>
  कोई डॉकर नहीं। कोई सर्वर नहीं। कोई रनटाइम निर्भरता नहीं। बस <code>gowa</code>।
</p>

---

## AI एजेंटों के लिए

> **Claude Code, Codex, Cursor, Gemini, Copilot, Windsurf और OpenCode के लिए त्वरित शुरुआत।**

**एक ही कमांड में अपने एजेंट को इंस्टॉल और कॉन्फ़िगर करें:**

```bash
curl -fsSL https://raw.githubusercontent.com/murilloimparavel/gowa-cli/main/scripts/install-skill.sh | bash
```

**एजेंट त्वरित शुरुआत:**

```bash
gowa context --json                                          # पूर्ण सिस्टम स्थिति प्राप्त करें
gowa daemon status --json                                    # कनेक्शन जांचें
gowa chat list --json                                        # चैट सूची
gowa chat search "keyword" --json                            # पूर्ण-पाठ खोज
gowa contact search "Alice" --json                           # संपर्क खोजें
gowa send text --to 919999999999 "नमस्ते" --json --accept-risk  # संदेश भेजें
```

**संसाधन:**
- [`SKILL.md`](SKILL.md) — सभी कमांड और सुरक्षा बाधाओं के साथ पूर्ण एजेंट स्किल मेनिफेस्ट
- [`gowa.tools.json`](gowa.tools.json) — मशीन-पठनीय टूल स्कीमा (34 KB)
- [ROADMAP v1.1.0](docs/project/ROADMAP_V1.1.md) — भविष्य की विशेषताएं (Webhooks, Spawners)

---

## GOWA CLI क्यों?

- **सिंगल बाइनरी** — शुद्ध Go, कोई रनtime निर्भरता नहीं।
- **एजेंट-नेटिव** — JSON आउटपुट, अर्थपूर्ण निकास कोड, और `gowa context`।
- **सुरक्षा प्रथम** — दर सीमक (Rate limiter), सर्किट ब्रेकर, ऑडिट लॉग और टाइपिंग सिमुलेशन।
- **डेमन आर्किटेक्चर** — यूनिक्स सॉकेट के माध्यम से मिलीसेकंड कमांड विलंबता।

---

## इंस्टॉलेशन

### स्रोत से (अनुशंसित)

```bash
go install github.com/murilloimparavel/gowa-cli@latest
```

### पूर्व-निर्मित बाइनरी

[GitHub Releases](https://github.com/murilloimparavel/gowa-cli/releases) से डाउनलोड करें।

---

## कमांड सारांश

### कोर और सत्र
| कमांड | विवरण |
|---------|-------------|
| `gowa pair` | क्यूआर कोड के माध्यम से व्हाट्सएप लिंक करें |
| `gowa context` | **AI एजेंटों के लिए स्थिति डंप (अत्यधिक अनुशंसित)** |
| `gowa account [add\|list\|use\|remove]` | एकाधिक व्हाट्सएप प्रोफाइल प्रबंधित करें |
| `gowa logout [--purge]` | सत्र अनलिंक करें और स्थानीय डेटा हटाएं |

### डेमन (Daemon)
| कमांड | विवरण |
|---------|-------------|
| `gowa daemon [start\|stop\|status\|logs]` | बैकग्राउंड कनेक्शन प्रक्रिया प्रबंधित करें |

### मैसेजिंग
| कमांड | विवरण |
|---------|-------------|
| `gowa send text` | टेक्स्ट संदेश भेजें (`--reply`, `--dry-run` समर्थित) |
| `gowa send [image\|file\|voice]` | मीडिया फ़ाइलें भेजें |
| `gowa send reaction` | इमोजी प्रतिक्रियाएं जोड़ें/हटाएं |
| `gowa send edit` | पहले भेजे गए संदेशों को संपादित करें |
| `gowa send delete` | भेजे गए संदेशों को वापस लें (Revoke) |
| `gowa send forward` | चैट के बीच संदेश अग्रेषित करें |

### चैट और संपर्क
| कमांड | विवरण |
|---------|-------------|
| `gowa chat [list\|unread\|read\|mark-read]` | बातचीत प्रबंधित करें |
| `gowa chat messages JID` | संदेश इतिहास प्राप्त करें |
| `gowa chat search "query"` | वैश्विक पूर्ण-पाठ खोज (FTS5) |
| `gowa chat [archive\|pin\|mute]` | अपना इनबॉक्स व्यवस्थित करें |
| `gowa contact [list\|search]` | व्हाट्सएप संपर्क प्रबंधित करें |
| `gowa alias [set\|list\|remove]` | JID के लिए नाम वाले शॉर्टकट |

### उन्नत (Advanced)
| कमांड | विवरण |
|---------|-------------|
| `gowa group [info\|list\|create\|leave\|join]` | समूह प्रबंधन |
| `gowa channel [list\|messages\|sub\|unsub]` | चैनलों की सदस्यता लें |
| `gowa privacy [list\|set\|check]` | प्रति-JID एक्सेस कंट्रोल |
| `gowa media download` | संदेशों से फ़ाइलें डाउनलोड करें |
| `gowa sync [history\|status]` | सर्वर सिंक्रोनाइज़ेशन नियंत्रित करें |
| `gowa doctor [--fix]` | सिस्टम और कनेक्शन स्वास्थ्य का निदान करें |

---

## आर्किटेक्चर और सुरक्षा

GOWA CLI बैकग्राउंड डेमन के साथ संचार करने वाले स्टेटलेस CLI क्लाइंट का उपयोग करता है। यह प्रोटोकॉल के लिए `whatsmeow` और डेटा के लिए `SQLite` का उपयोग करता है।

**सुरक्षा परतें:**
- दर सीमित करना (3/min, 30/hr, 200/day)
- कनेक्शन सर्किट ब्रेकर
- टाइपिंग सिमुलेशन (मानव जैसा व्यवहार)
- सभी राइट ऑपरेशंस के लिए अनिवार्य `--accept-risk` फ्लैग

---

## योगदान

[CONTRIBUTING.md](CONTRIBUTING.md) देखें।

```bash
make build && make test && make lint
```

---

## लाइसेंस

[MIT](LICENSE). [Murillo Alves](https://murilloalves.com.br) द्वारा निर्मित।
