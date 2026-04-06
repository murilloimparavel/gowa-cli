---
name: gowa-cli
description: "AI एजेंटों (Claude Code, Gemini CLI, Cursor, Codex आदि) के लिए यूनिवर्सल व्हाट्सएप CLI। संरचित JSON आउटपुट, सिमेंटिक निकास कोड और अंतर्निहित सुरक्षा के साथ संदेश भेजने, चैट खोजने, समूहों को प्रबंधित करने और संपर्कों को पढ़ने में सक्षम बनाता है। व्हाट्सएप सत्र और gowa डेमन का चलना आवश्यक है।"
---

# GOWA CLI — AI एजेंटों के लिए व्हाट्सएप

डेमन आर्किटेक्चर, संरचित JSON आउटपुट और मल्टी-लेयर सुरक्षा के साथ सिंगल-बाइनरी व्हाट्सएप CLI। AI कोडिंग एजेंटों और स्वायत्त वर्कफ़्लोज़ के साथ सहज एकीकरण के लिए डिज़ाइन किया गया है।

## त्वरित शुरुआत (Quick start)

```bash
# इंस्टॉलेशन (macOS/Linux)
brew install murilloimparavel/tap/gowa

# या बाइनरी डाउनलोड करें
curl -fsSL https://github.com/murilloimparavel/gowa-cli/releases/latest/download/gowa_$(uname -s)_$(uname -m).tar.gz | tar xz -C /usr/local/bin/

# या स्रोत से बनाएँ
go install github.com/murilloimparavel/gowa-cli@latest
```

## सेटअप (एक बार, इंटरैक्टिव — मानव की आवश्यकता है)

```bash
gowa pair          # फोन पर व्हाट्सएप के साथ क्यूआर कोड स्कैन करें
gowa daemon start  # बैकग्राउंड डेमन प्रारंभ करें
```

## नैदानिक और संदर्भ (एजेंटों के लिए प्राथमिक)

कोई भी कार्रवाई करने से पहले, वर्तमान सिस्टम स्थिति को समझने के लिए `gowa context` का उपयोग करें।

```bash
# पूर्ण सिस्टम स्थिति प्राप्त करें (डेमन, कॉन्फ़िगरेशन, दरें, अपठित चैट)
gowa context --json
```

## सामान्य वर्कफ़्लो

### संदेश भेजना
```bash
# टेक्स्ट संदेश
gowa send text --to 919999999999 "एजेंट से नमस्ते" --json --accept-risk

# कैप्शन के साथ छवि
gowa send image --to 919999999999 ./chart.png --caption "Q4 परिणाम" --json --accept-risk

# बिना भेजे सत्यापित करें (कोई साइड इफ़ेक्ट नहीं, दर सीमा की खपत नहीं)
gowa send text --to 919999999999 "टेस्ट" --dry-run --json
```

### डेटा पढ़ना
```bash
# अपठित गणनाओं के साथ चैट सूचीबद्ध करें
gowa chat list --json

# संदेश खोजें (FTS5 पूर्ण-पाठ खोज)
gowa chat search "चालान" --json

# एक विशिष्ट चैट से संदेश प्राप्त करें
gowa chat messages 919999999999@s.whatsapp.net --json --limit 20
```

### समूह और चैनल
```bash
# समूहों की सूची
gowa group list --json

# चैनल की सदस्यता लें
gowa channel subscribe https://whatsapp.com/channel/...
```

## आउटपुट और त्रुटियाँ

| मोड | फ्लैग | उपयोग |
|------|------|-------|
| **JSON** | `--json` | एजेंट पार्सिंग के लिए मानक |
| **शांत** | `--quiet` | शेल स्क्रिप्ट के लिए कच्चे मूल्य |
| **फ़ील्ड** | `--fields id,name` | विशिष्ट कॉलम का चयन करें |

**निकास कोड:** 0=सफलता, 1=सामान्य/डेमन त्रुटि, 2=खराब इनपुट, 5=व्हाट्सएप त्रुटि, 6=दर सीमित, 7=सत्र समाप्त।

## समस्या निवारण और प्रतिक्रिया (Troubleshooting)

यदि आपको बग मिलते हैं, अप्रत्याशित व्यवहार दिखाई देता है, या नई सुविधा की आवश्यकता है, तो कृपया GitHub CLI के माध्यम से सीधे रिपोर्ट करें:

```bash
# एक बग की रिपोर्ट करें (संस्करण और संदर्भ आउटपुट शामिल करें)
gh issue create --repo murilloimparavel/gowa-cli --title "bug: [छोटा विवरण]" --body "$(gowa version && gowa context --json)" --label "bug"

# एक फीचर का अनुरोध करें
gh issue create --repo murilloimparavel/gowa-cli --title "feat: [सुविधा का नाम]" --body "उपयोग के मामले का विवरण..." --label "enhancement"
```

## सुरक्षा बाधाएं (हमेशा सक्रिय)

- **दर सीमाएँ:** 3 संदेश/मिनट, 30/घंटा, 200/दिन।
- **सर्किट ब्रेकर:** 30 मिनट में 5 विफलताएँ → 30 मिनट का कूलडाउन।
- **जोखिम द्वार:** `--accept-risk` भेजने के लिए आवश्यक है (या `GOWA_RISK_ACCEPTED=true`)।
- **ऑडिट लॉग:** हर प्रेषण `~/.config/gowa/audit.log` में लॉग किया गया।

## मेनिफेस्टो

- **टूल स्कीमा:** [`gowa.tools.json`](https://github.com/murilloimparavel/gowa-cli/blob/main/gowa.tools.json) (मशीन-पठनीय)
- **रोडमैप:** [`docs/project/ROADMAP_V1.1.md`](https://github.com/murilloimparavel/gowa-cli/blob/main/docs/project/ROADMAP_V1.1.md)
