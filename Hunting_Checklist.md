# 📝 Step-by-Step API Hunting Checklist
*Autonomously synthesized from global research nodes.*

## 🔍 Phase 1: Identification
- [ ] Identify all input vectors (URL params, headers, JSON body).
- [ ] Map out the reflection points in the application response.
- [ ] Check for 'hidden' parameters using fuzzed wordlists.

## 🧪 Phase 2: Probing & Fuzzing
- [ ] Inject basic polyglots to detect filtering logic.
- [ ] Analyze behavior variations (time delays, status codes, content length).
- [ ] Cross-reference results with the `Payloads.json` in this repository.

## 🛡️ Phase 3: Bypass & Exploitation
- [ ] Attempt encoding bypasses (Double URL, Base64, Hex).
- [ ] Test for context-specific escapes (JavaScript strings, HTML attributes).
- [ ] Validate impact (Can it lead to data theft? Account takeover?).
