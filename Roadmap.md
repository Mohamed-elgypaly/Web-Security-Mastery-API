# Comprehensive API Roadmap

### Source: cerberauth_awesome-openid-connect

# Awesome OpenID Connect [![Awesome](https://awesome.re/badge-flat.svg)](https://awesome.re)

> [OpenID Connect](https://openid.net/#introduction) is an authentication protocol and identity layer on top of OAuth 2.0 used in many SSO and adopted in many social logins (Apple, Facebook, Google, etc). Basically, it allows a user to authenticate to a service using an existing account from an OpenID Connect Provider (OP), sharing some identity information after the user consent, and get an access token to access resources on a Relying Party (RP) application.

> Find this curated list of providers, services, libraries, and resources to adopt it and know more about existing and draft specs.

## Contents

- [OpenID Providers (OP)](#openid-providers-op)
- [Relying Parties (RP) Libraries](#relying-parties-rp-libraries)
    - [C](#c)
    - [C#](#c-1)
    - [Dart](#dart)
    - [Erlang](#erlang)
    - [Golang](#golang)
    - [Java](#java)
    - [JavaScript](#javascript)
    - [OCaml](#ocaml)
    - [PHP](#php)
    - [Python](#python)
    - [Ruby](#ruby)
    - [Rust](#rust)
- [Relying Parties (RP) Software Plugins](#relying-parties-rp-software-plugins)
- [Resources](#resources)
    - [Flows / Grant Types Specifications](#flows--grant-types-specifications)
    - [Specifications](#specifications)
    - [Websites](#websites)
    - [Thematic Articles](#thematic-articles)
    - [Playgrounds](#playgrounds)
    - [Testing Utilities](#testing-utilities)
    - [Books](#books)

---

## OpenID Providers (OP)

*OpenID Connect Providers as SaaS and Open Source solutions.*

- [Auth0](https://auth0.com/docs/authenticate/protocols/openid-connect-protocol) - OpenID Connect and OAuth 2.0 service that is available on the cloud as a SaaS.
- [Authelia](https://www.authelia.com/) - Open Source authentication, authorization server and portal fulfilling the identity and access management (IAM) role of information security in providing single sign-on (SSO).
- [Authentik](https://github.com/goauthentik/auth...

---
### Source: capitulo-9

http://localhost:8080/oauth/authorize?client_id=cliente-app&response_type=code&redirect_uri=http://localhost:9000/callback


http://localhost:8080/oauth/authorize?client_id=cliente-app&response_type=code&redirect_uri=http%3A%2F%2Flocalhost%3A9000%2Fcallback&state=teste



curl -X POST -H "Authorization: Basic Y2xpZW50ZS1hcHA6MTIzNDU2" \
-H "Content-Type: application/x-www-form-urlencoded" \
-d 'grant_type=authorization_code&redirect_uri=http://localhost:9000/callback&scope=read write&code=BoEHea' "http://localhost:8080/oauth/token"


curl -X GET -H "Authorization: Bearer 9b0a07ae-78cc-4aaa-9883-e7f8e9b4ab52" \
"http://localhost:8080/api/v2/livros"
...

---
### Source: capitulo-13

curl -X POST -H "Authorization: Basic Y2xpZW50ZS1hcHA6MTIzNDU2" \
-H "Content-Type: application/x-www-form-urlencoded" \
-H "Accept: application/json" \
-d 'grant_type=password&username=jujuba@mailinator.com&password=123&scope=read write' \
"http://localhost:8080/oauth/token"
...

---
### Source: capitulo-12

## Testes com refresh token

curl -X POST --user cliente-app:123456 \
-d 'grant_type=refresh_token&refresh_token=313abf0f-fbd2-4958-8dfd-992cbbefca8f&scope=read write' \
"http://localhost:8080/oauth/token"


curl -X POST --user cliente-app:123456 \
-d 'grant_type=refresh_token&refresh_token=313abf0f-fbd2-4958-8dfd-992cbbefca8f&scope=read write' \
"http://localhost:8080/oauth/token"


## URL de autorização (Configuração dos endpoints com escopo)

http://localhost:8080/oauth/authorize?client_id=cliente-app&response_type=code&redirect_uri=http%3A%2F%2Flocalhost%3A9000%2Fcallback&scope=read+write&state=teste


curl -X POST --user cliente-app:123456 \
-H "Content-Type: application/x-www-form-urlencoded" \
-d 'grant_type=authorization_code&redirect_uri=http://localhost:9000/callback&scope=read write&code=qpKtTC' "http://localhost:8080/oauth/token"


curl -X GET -H "Authorization: Bearer fa8ceb23-02fd-40e4-b889-64f520417c53" \
"http://localhost:8080/api/v2/livros"
...

---
### Source: capitulo-10

http://localhost:8080/oauth/authorize?response_type=token&redirect_uri=http%3A%2F%2Flocalhost%3A9000%2Fimplicit&client_id=cliente-app&scope=read+write&state=teste


http://localhost:9000/implicit#access_token=812ca2c4-23c2-4712-92da-5a58ad9971b3&token_type=bearer&state=teste&expires_in=43199
...

---
### Source: capitulo-7

curl -X POST \
-H "Authorization: Basic Y2xpZW50ZS1hcHA6MTIzNDU2" \
-H "Content-Type: application/x-www-form-urlencoded" \
-H "Accept: application/json"  \
-d 'grant_type=password&username=jujuba@mailinator.com&password=123&scope=read write' "http://localhost:8080/oauth/token"



curl -X GET -H "Authorization: Bearer 51ec40fb-368c-4a91-8191-cfe8f5ce25b2" \
"http://localhost:8080/api/v2/livros"
...

---
### Source: capitulo-3

git clone git@github.com:adolfoweloy/livro-spring-oauth2.git

java -jar ~/Downloads/lombok.jar
...

---
### Source: capitulo-11

curl -X POST -H "Content-Type: application/x-www-form-urlencoded" \
-H "Authorization: Basic Y2xpZW50ZS1hZG1pbjoxMjNhYmM=" \
-d 'grant_type=client_credentials' \
"http://localhost:8080/oauth/token"



curl -X GET -H "Authorization: Bearer 1b4ea189-21a4-4c7d-b2e6-5eb016b50746" \
"http://localhost:8080/api/v2/admin/total_livros"
...

---
### Source: capitulo-4

curl -X GET --user oauth@mailinator.com:123 "http://localhost:8080/api/livros"
...

---
### Source: capitulo-15

curl -X POST -H "Authorization: Basic Y2xpZW50ZS1hcHA6MTIzNDU2" \
-H "Content-Type: application/x-www-form-urlencoded" \
-H "Accept: application/json" \
-d 'grant_type=password&username=oauth@mailinator.com&password=123&scope=read write' \
"http://localhost:8080/oauth/token"


curl -X GET -H "Authorization: Basic cmVzb3VyY2Utc2VydmVyOmFiY2Q=" \
"http://localhost:8080/oauth/check_token?token=0f184456-dea3-4b65-b78a-c498979b5bef"


curl -X POST -H "Authorization: Basic Y2xpZW50ZS1hcHA6MTIzNDU2" \
-H "Content-Type: application/x-www-form-urlencoded" \
-H "Accept: application/json" \
-d 'grant_type=password&username=oauth@mailinator.com&password=123&scope=read' "http://localhost:8080/oauth/token"



curl -X GET -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOlsiYm9va3MiXSwidXNlcl9uYW1lIjoib2F1dGhAbWFpbGluYXRvci5jb20iLCJzY29wZSI6WyJyZWFkIiwid3JpdGUiXSwiZXhwIjoxNDkxODM4MjIyLCJhdXRob3JpdGllcyI6WyJST0xFX1VTVUFSSU9fQ09NVU0iLCJyZWFkIl0sImp0aSI6IjRkMzk0ODI3LTA2YmMtNDFhMy1hMjdjLWU1MTg1NmMwN2YzMCIsImNsaWVudF9pZCI6ImNsaWVudGUtYXBwIn0.vqmPrX7GIuvNvtjmjlVKIB7gyC0CfaGOTpSPawwEczI" "http://localhost:8080/api/v2/livros"
...

---
### Source: SecDevice

# 安全设备默认口令 (SecDevice_pass)

## 深信服

```
sangfor/sangfor
sangfor/sangfor@2018
sangfor/sangfor@2019
admin/admin
```

**深信服科技 AD**
```
/dlanrecover
```

**深信服科技 AD3.6**
```
admin/admin
```

**深信服科技 AD3.9**
```
admin/admin
```

**深信服 WAC ( WNS V2.6)**
```
admin/admin
```

**深信服VPN**
```
Admin/Admin
```

**深信服 ipsec-VPN (SSL 5.5)**
```
Admin/Admin
```

**深信服 AC 6.0**
```
admin/admin
```

**SANGFOR 防火墙**
```
admin/sangfor
```

**深信服 AF（NGAF V2.2）**
```
admin/sangfor
```

**深信服 NGAF下一代应用防火墙(NGAF V4.3)**
```
admin/admin
```

**深信服上网行为管理设备数据中心**
```
Admin/空
```

**SANGFOR_AD_v5.1**
```
admin/admin
```

**深信服防火墙**
```
admin/admin
```

---

## 安恒信息

**网络安全审计系统（中科新业）**
```
admin/123456
```

**明御 WEB 应用防火墙**
```
admin/admin
admin/adminadmin
```

**明御攻防实验室平台**
```
root/123456
```

**明御安全网关**
```
admin/adminadmin
```

**明御运维审计与册风险控制系统**
```
admin/1q2w3e
system/1q2w3e4r
auditor/1q2w3e4r
operator/1q2w3e4r
```

**明御网站卫士**
```
sysmanager/sysmanager888
```

**明御防火墙**
```
admin/adminadmin
```

---

## 启明星辰

```
admin/admin@123
admin/bane@7766
```

**天阗入侵检测与管理系统 V7.0**
```
Admin/venus70
Audit/venus70
adm/venus60
```

**天阗入侵检测与管理系统 V6.0**
```
Admin/venus70
Audit/venus70
adm/venus60
```

**天玥网络安全审计系统**
```
Admin/cyberaudit
```

**天清汉马 USG 防火墙**
```
admin/venus.fw
Audit/venus.audit
useradmin/venus.user
```

**启明泰合信息安全运营中心**
```
sysadmin/venus.sysadmin
useradmin/venus.useradmin
auditor/venus
```

---

## 奇安信

```
admin/firewall
firewall/firewall
```

---

## 网御星云

**网御 WAF 集中控制中心（V3.0R5.0）**
```
admin/leadsec.waf
audit/leadsec.waf
adm/leadsec.waf
```

**网御漏洞扫描系统**
```
leadsec/leadsec
```

**网御入侵检测系统 V3.2.72.0**
```
adm/leadsec32
admin/leadsec32
```

---

## 威努特

```
WNT
WNT123
```

---

## 联想网御

**联想网御**
```
administrator/administrator
admin/leadsec@7766
admin/administrator
admin/bane@7766
```

**网御事件服务器**
```
admin/admin123
```

**联想网御防火墙 PowerV**
```
administrator/administrator
```

**联想网御入侵检测系统**
```
lenovo/default
```

**联想网御入侵检测系统 IDS**
```
root/111111
admin/admin123
```

---

## 科来

*...

---
### Source: Teycir_BurpAPISecuritySuite

## [1.4.16] - 2026-04-23

### Added
- New `Kiterunner` tab beside `FFUF`:
  - configurable `kr` binary path plus local `.kite` file or Assetnote alias input,
  - shared `Fast` / `Balanced` / `Deep` profile control with `Balanced` selected by default plus tooltip guidance for the coverage/runtime tradeoffs,
  - `Use Custom Targets` checkbox plus `Custom Targets...` popup for popup-defined base URLs (same sanitized canonical base-URL model as ApiHunter),
  - FFUF-parity actions: `Run`, `Stop`, `Target Bases...`, `PKill Tools`, `Export Results`, `Send to Intruder`, `Clear`, `Copy`, `Append Report`, and `To AI`.

### Changed
- Added scoped Kiterunner target collection from Recon-filtered first-party traffic using host-base URLs instead of path fuzz targets.
- Kiterunner target collection now truly consumes the current Recon filtered view when custom targets are off, matching the tab’s `Recon filtered scope` messaging and letting the default-on Recon `Filter Noise` selection compress the downstream target set.
- Kiterunner profile tuning is now runtime-bounded instead of open-ended:
  - Fast keeps only the top-ranked hosts, caps Assetnote routes, and stops after 10 minutes,
  - Balanced broadens to more ranked hosts and a larger route budget but still stops after 15 minutes,
  - Deep now spends that same 15-minute ceiling on fewer hosts with the largest route budget and full-scan posture.
- Kiterunner profile selection now opens on `Balanced` by default so the first run starts from the broader ranked-host posture instead of the narrower Fast cap.
- Kiterunner runner now favors bounded host-level discovery with WAF-friendlier pacing:
  - lower host concurrency,
  - per-host delay,
  - forwarded-IP spoof headers,
  - redirect quarantine controls,
  - `--kitebuilder-full-scan` on non-fast profiles.
  - Assetnote alias route budgets now normalize to the local `kr`-compatible `alias:N` syntax, including semicolon-capped operator input.
  - default `Accept` header is now `Acce...

---
### Source: Teycir_BurpAPISecuritySuite

<!-- donation:eth:start -->
<div align="center">

## Support Development

If this project helps your work, support ongoing maintenance and new features.

**ETH Donation Wallet**  
`0x11282eE5726B3370c8B480e321b3B2aA13686582`

<a href="https://etherscan.io/address/0x11282eE5726B3370c8B480e321b3B2aA13686582">
  <img src="publiceth.svg" alt="Ethereum donation QR code" width="220" />
</a>

_Scan the QR code or copy the wallet address above._

</div>
<!-- donation:eth:end -->


# BurpAPISecuritySuite

<p align="center">
  <img src="public/banner.png" alt="BurpAPISecuritySuite Banner" width="250" height="200">
</p>

<p align="center">
  <img src="public/API%20security%20suite.gif" alt="Demo" width="800">
</p>

![Python](https://img.shields.io/badge/jython-2.7-blue.svg)
![Burp Suite](https://img.shields.io/badge/Burp%20Suite-Pro%20%7C%20Community-orange.svg)
![License](https://img.shields.io/badge/license-MIT-green.svg)
![Version](https://img.shields.io/badge/version-1.4.15-brightgreen.svg)
![Attack Types](https://img.shields.io/badge/attack%20types-15-red.svg)
![Payloads](https://img.shields.io/badge/payloads-108%2B-purple.svg)
![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey.svg)
![API Testing](https://img.shields.io/badge/API-REST%20%7C%20GraphQL%20%7C%20SOAP-blue.svg)
![Security](https://img.shields.io/badge/security-OWASP%20API%20Top%2010-critical.svg)

Professional-grade Burp Suite extension for comprehensive API reconnaissance, intelligent fuzzing, and AI-powered security testing.

## Why One Extension with Multiple Tabs?

BurpAPISecuritySuite consolidates functionality that would typically require 10+ separate extensions into a single, optimized extension. This architectural decision provides significant performance benefits:

**Memory Efficiency**: Running multiple Burp extensions simultaneously creates substantial memory pressure. Each extension maintains its own state, UI components, and event listeners. A single ex...

---
### Source: docs

# Nuclei Optimization - Change Summary

## Version: 1.2.1
## Date: 2026-04-05

## Problem Statement
Nuclei integration was timing out after 15 minutes on allocine.fr with no results due to:
- Too many template tags (10 tags)
- Slow timeout settings (12s per request)
- Too many retries (2)
- Low throughput (50 req/s, 10 concurrent)

## Solution Implemented

### 1. Code Changes (`BurpAPISecuritySuite.py`)

#### Tag Optimization (Line ~4474)
```python
# Before:
include_tags = "exposure,config,api,swagger,openapi,graphql,auth,jwt,files,paths"
exclude_tags = "dos,intrusive,headless,cve,fuzz"

# After:
include_tags = "exposure,api,swagger,openapi"
exclude_tags = "dos,intrusive,headless,cve,fuzz,fuzzing,brute-force"
```

#### Performance Constants (Lines 354-357)
```python
# Before:
NUCLEI_REQUEST_TIMEOUT_SECONDS = 12
NUCLEI_RETRIES = 2
NUCLEI_RATE_LIMIT = 50
NUCLEI_CONCURRENCY = 10

# After:
NUCLEI_REQUEST_TIMEOUT_SECONDS = 8
NUCLEI_RETRIES = 1
NUCLEI_RATE_LIMIT = 100
NUCLEI_CONCURRENCY = 20
```

#### UI Message Update (Line ~4445)
```python
# Before:
"[*] Tags: exposure,config,api,swagger,openapi,graphql,auth,jwt,files,paths (fast API coverage)\n"

# After:
"[*] Tags: exposure,api,swagger,openapi (optimized for speed)\n"
```

#### Preset Command Update (Lines 1653-1655)
```python
# Before:
"Recon Fast",
'{nuclei_path} -list {targets_file} -tags exposure,config,api,swagger,openapi,graphql,auth,jwt,files,paths -etags dos,intrusive,headless,cve,fuzz -timeout 12 -retries 2 -rate-limit 50 -c 10 ...'

# After:
"Recon Fast",
'{nuclei_path} -list {targets_file} -tags exposure,api,swagger,openapi -etags dos,intrusive,headless,cve,fuzz,fuzzing,brute-force -timeout 8 -retries 1 -rate-limit 100 -c 20 ...'
```

### 2. Documentation Changes

#### New Files Created:
1. **NUCLEI_OPTIMIZATION.md** - Detailed explanation of optimizations
2. **NUCLEI_OPTIMIZATION_SUMMARY.md** - This file

#### Updated Files:
1. **CHANGELOG.md** - Added v1.2.1 entry
2. **README.md** - Updated version badge ...

---
### Source: docs

# Deployment Checklist - v1.2.1

## ✅ All Changes Verified and Ready

### Code Changes
- ✅ Optimized Nuclei tags (4 tags instead of 10)
- ✅ Faster timeout (8s instead of 12s)
- ✅ Fewer retries (1 instead of 2)
- ✅ Higher rate limit (100 instead of 50)
- ✅ More concurrency (20 instead of 10)
- ✅ Updated UI messages
- ✅ Updated preset commands

### Documentation
- ✅ CHANGELOG.md updated with v1.2.1
- ✅ README.md version badge updated (1.2.0 → 1.2.1)
- ✅ README.md Recent Updates section updated
- ✅ NUCLEI_OPTIMIZATION.md created
- ✅ NUCLEI_OPTIMIZATION_SUMMARY.md created

### Testing
- ✅ Manual testing on allocine.fr successful (~30s completion)
- ✅ All optimization checks passed
- ✅ No breaking changes
- ✅ Backward compatible

## Performance Improvements

### Before:
- Scan time: 15+ minutes (timeout)
- Template count: ~500+
- Result: Timeout with no findings

### After:
- Scan time: 2-5 minutes (estimated)
- Template count: ~50-100
- Result: Completes successfully
- **Speed improvement: 5-10x faster**

## User Impact

### Positive:
- ✅ No more 15-minute timeouts
- ✅ Faster scans (2-5 minutes)
- ✅ More reliable results
- ✅ Better user experience
- ✅ Still supports custom commands for comprehensive scans

### Trade-offs:
- ⚠️ Less comprehensive by default (focused on API discovery)
- ⚠️ May miss some security findings (auth, jwt, config)
- ✅ Users can still use custom commands for full scans

## Deployment Steps

1. **Commit Changes:**
   ```bash
   git add BurpAPISecuritySuite.py CHANGELOG.md README.md NUCLEI_OPTIMIZATION*.md
   git commit -m "v1.2.1: Optimize Nuclei for 5-10x faster scans"
   ```

2. **Tag Release:**
   ```bash
   git tag -a v1.2.1 -m "Nuclei Performance Optimization"
   git push origin main --tags
   ```

3. **Update Release Notes:**
   - Copy content from CHANGELOG.md v1.2.1 section
   - Highlight 5-10x speed improvement
   - Mention trade-offs and custom command option

## Communication Points

### For Users:
- "Nuclei scans are now 5-10x faster!"...

---
### Source: docs

# Documentation Index

**BurpAPISecuritySuite Documentation**

## Quick Access

### Getting Started
- **[README.md](../README.md)** - Main extension documentation and installation guide

### Performance & Optimization
- **[NUCLEI_OPTIMIZATION.md](NUCLEI_OPTIMIZATION.md)** - Nuclei performance optimization guide
- **[NUCLEI_OPTIMIZATION_SUMMARY.md](NUCLEI_OPTIMIZATION_SUMMARY.md)** - Technical optimization summary
- **[DEPLOYMENT_CHECKLIST.md](DEPLOYMENT_CHECKLIST.md)** - v1.2.1 deployment checklist

### Reference
- **[loggerpp_tags.md](loggerpp_tags.md)** - Logger++ tags reference
- **[Architecture.md](Architecture.md)** - One-page architecture for State Matrix, Golden Ticket, and AI evidence graph

## Documentation Structure

```
BurpAPISecuritySuite/
├── README.md                          # Main extension documentation
├── CHANGELOG.md                       # Version history
└── docs/
    ├── DOCUMENTATION-INDEX.md         # This file
    ├── Architecture.md                # Core architecture overview
    ├── NUCLEI_OPTIMIZATION.md         # Nuclei performance guide
    ├── NUCLEI_OPTIMIZATION_SUMMARY.md # Technical optimization summary
    ├── DEPLOYMENT_CHECKLIST.md        # v1.2.1 deployment checklist
    └── loggerpp_tags.md               # Logger++ tags reference
```

## By Use Case

### First-Time Setup
1. [README.md](../README.md) - Install BurpAPISecuritySuite
2. Configure Jython in Burp Suite
3. Load extension and start capturing traffic

### Performance Optimization
1. [NUCLEI_OPTIMIZATION.md](NUCLEI_OPTIMIZATION.md) - Understand Nuclei optimizations
2. [NUCLEI_OPTIMIZATION_SUMMARY.md](NUCLEI_OPTIMIZATION_SUMMARY.md) - Technical details
3. [DEPLOYMENT_CHECKLIST.md](DEPLOYMENT_CHECKLIST.md) - Deployment guide

### Troubleshooting
1. [README.md](../README.md) - FAQ section
2. [NUCLEI_OPTIMIZATION.md](NUCLEI_OPTIMIZATION.md) - Nuclei-specific issues

## Key Features by Document

### README.md
- Extension overview
- Installation instructions
- Feature list (...

---
### Source: docs

# Nuclei Optimization for allocine.fr

## Problem
The original Nuclei configuration was timing out after 15 minutes with no results on allocine.fr due to:
- Too many tags (exposure,config,api,swagger,openapi,graphql,auth,jwt,files,paths)
- Slow timeout settings (12s per request)
- Too many retries (2)
- Low rate limit (50 req/s)
- Low concurrency (10)

## Solution
Optimized Nuclei configuration for **fast API endpoint discovery**:

### Tag Optimization
**Before:**
```
-tags exposure,config,api,swagger,openapi,graphql,auth,jwt,files,paths
-etags dos,intrusive,headless,cve,fuzz
```

**After:**
```
-tags exposure,api,swagger,openapi
-etags dos,intrusive,headless,cve,fuzz,fuzzing,brute-force
```

**Rationale:**
- Removed slow/noisy tags: `config`, `graphql`, `auth`, `jwt`, `files`, `paths`
- Kept only fast API discovery tags: `exposure`, `api`, `swagger`, `openapi`
- Added more exclusions: `fuzzing`, `brute-force`

### Performance Parameters
**Before:**
```python
NUCLEI_REQUEST_TIMEOUT_SECONDS = 12
NUCLEI_RETRIES = 2
NUCLEI_RATE_LIMIT = 50
NUCLEI_CONCURRENCY = 10
```

**After:**
```python
NUCLEI_REQUEST_TIMEOUT_SECONDS = 8
NUCLEI_RETRIES = 1
NUCLEI_RATE_LIMIT = 100
NUCLEI_CONCURRENCY = 20
```

**Rationale:**
- Faster timeout (8s vs 12s) = 33% faster per request
- Fewer retries (1 vs 2) = less time wasted on dead endpoints
- Higher rate limit (100 vs 50) = 2x throughput
- More concurrency (20 vs 10) = 2x parallel execution

### Expected Results
- **Scan time:** ~2-5 minutes (vs 15+ minutes timeout)
- **Template count:** ~50-100 templates (vs 500+ templates)
- **Focus:** API endpoint discovery only (swagger, openapi, exposed APIs)
- **Trade-off:** Less comprehensive coverage, but much faster and more reliable

### Testing Results
Manual testing on allocine.fr showed:
```bash
# Single target test (www.allocine.fr)
nuclei -u https://www.allocine.fr -tags exposure,api,swagger,openapi \
  -timeout 8 -rate-limit 100 -c 20 -silent

# Result: Completed in ~30 seconds with no fin...

---
### Source: docs

# BurpAPISecuritySuite Architecture

This page explains the core analysis pipeline behind three advanced features:
- State Transition Matrix
- Golden Ticket analysis
- AI Evidence Graph

## High-Level Flow

1. Capture traffic in Recon/Logger (`processHttpMessage` / `processProxyMessage`).
2. Normalize requests into endpoint keys (`METHOD:/normalized/path`) with bounded samples.
3. Build deep-logic artifacts from the captured snapshot:
   - Sequence invariants
   - Golden Ticket findings
   - State Transition Matrix findings
4. Build AI context exports:
   - Vulnerability + behavioral context
   - Cross-tab context
   - AI prep layer (invariant hints, sequence candidates, evidence graph)
5. Export structured JSON bundles for operator review and LLM-assisted triage.

## Analysis Matrix

The suite uses a layered matrix view of captured behavior:

- **Endpoint Matrix**: method/path/auth/params/status/content-type by endpoint key.
- **State Transition Matrix**: inferred resource transitions and write/read drift risks.
- **Auth Context Matrix**: where auth modes differ for similar resources/paths.

This matrix is passive and non-destructive: it uses observed traffic, not active mutation.

## Golden Ticket Model

Golden Ticket analysis looks for token overreach patterns using captured sessions only:

- one token touching many unrelated resources
- privilege/context mismatch signals across endpoints
- cross-role access patterns that look like master-key behavior

The output is a findings list plus a confidence ledger to keep the signal explainable.

## AI Evidence Graph

The AI prep layer builds a graph to keep reasoning grounded:

- **Nodes**: endpoints, parameters, auth contexts, attack candidates
- **Edges**: `has_param`, `uses_auth`, `flagged_as`
- **Purpose**: provide structured context so AI workflows reason over relationships, not only raw text blocks

This graph is additive: it does not suppress runtime detection paths.

## Design Principles

- **Capture-first**: br...

---
### Source: docs

# GraphQL Fuzzing Validation

Live testing results for enhanced GraphQL fuzzing capabilities (v1.2.2).

## Test Targets

1. **Countries API**: https://countries.trevorblades.com/graphql
2. **Rick and Morty API**: https://rickandmortyapi.com/graphql

## Validation Results

### ✅ Introspection Queries

**Basic Schema Extraction**
```bash
curl -s "https://countries.trevorblades.com/graphql" \
  -H "Content-Type: application/json" \
  -d '{"query":"query{__schema{types{name}}}"}'
```
**Result**: Successfully extracted 23 types (Boolean, Continent, Country, Query, etc.)

**Advanced QueryType Introspection**
```bash
curl -s "https://countries.trevorblades.com/graphql" \
  -H "Content-Type: application/json" \
  -d '{"query":"query{__schema{queryType{name,fields{name,args{name,type{name}}}}}}"}'
```
**Result**: Successfully extracted query fields (continent, continents, countries, etc.) with arguments

### ✅ Alias Batching

**Test Query**
```bash
curl -s "https://countries.trevorblades.com/graphql" \
  -H "Content-Type: application/json" \
  -d '{"query":"query{a1:__typename a2:__typename a3:__typename a4:__typename a5:__typename a6:__typename}"}'
```
**Result**: Successfully executed 6 aliased queries in single request
```json
{
  "data": {
    "a1": "Query",
    "a2": "Query",
    "a3": "Query",
    "a4": "Query",
    "a5": "Query",
    "a6": "Query"
  }
}
```

**Rick and Morty API Test**
```bash
curl -s "https://rickandmortyapi.com/graphql" \
  -H "Content-Type: application/json" \
  -d '{"query":"query{c1:characters{results{name}} c2:characters{results{name}} c3:characters{results{name}}}"}'
```
**Result**: Successfully batched 3 character queries via aliases

### ✅ Field Suggestion (Typo-based Discovery)

**Test Query**
```bash
curl -s "https://countries.trevorblades.com/graphql" \
  -H "Content-Type: application/json" \
  -d '{"query":"query{__schema{directive}}"}'
```
**Result**: Server suggested correct field name
```json
{
  "errors": [{
    "message": "Cannot que...

---
### Source: docs

# Logger++ Tags for BurpAPISecuritySuite

## Tested & Working Tags

### 1. API Endpoint Detection ✓
```
Tag: api_endpoint
Filter: Request.Path CONTAINS "/api/" OR Request.Path CONTAINS "/v1/" OR Request.Path CONTAINS "/v2/" OR Request.Path CONTAINS "/graphql" OR Response.Headers CONTAINS "application/json"
Color: Blue
```

### 2. Authentication Endpoints ✓
```
Tag: auth
Filter: Request.Path CONTAINS "/auth" OR Request.Path CONTAINS "/login" OR Request.Path CONTAINS "/token" OR Request.Headers CONTAINS "Authorization"
Color: Purple
```

### 3. IDOR/BOLA Candidates ✓
```
Tag: idor_risk
Filter: Request.Path MATCHES ".*/[0-9]+$" OR Request.Path MATCHES ".*/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}" OR Request.Path MATCHES ".*/[0-9a-f]{24}$"
Color: Red
```

### 4. Sensitive Data Exposure ✓
```
Tag: sensitive
Filter: Response.Body CONTAINS "password" OR Response.Body CONTAINS "token" OR Response.Body CONTAINS "secret" OR Response.Body CONTAINS "api_key" OR Response.Body CONTAINS "credit"
Color: Orange
```

### 5. Write Operations ✓
```
Tag: write_ops
Filter: Request.Method == "POST" OR Request.Method == "PUT" OR Request.Method == "PATCH" OR Request.Method == "DELETE"
Color: Green
```

### 7. JWT Detection ✓
```
Tag: jwt
Filter: Request.Headers CONTAINS "Bearer" OR Request.Cookies MATCHES ".*eyJ[A-Za-z0-9_-]+\\.eyJ[A-Za-z0-9_-]+.*"
Color: Cyan
```

### 8. Admin/Debug Endpoints ✓
```
Tag: admin_debug
Filter: Request.Path CONTAINS "/admin" OR Request.Path CONTAINS "/debug" OR Request.Path CONTAINS "/test" OR Request.Path CONTAINS "/.env" OR Request.Path CONTAINS "/swagger"
Color: Magenta
```

### 9. Reflected Parameters (XSS Risk) ⚠️
```
Tag: reflected
Filter: Response.Body CONTAINS Request.Query
Color: Pink
Note: CPU-intensive on large datasets
```

### 10. Unauthenticated API Calls (FIXED)
```
Tag: no_auth
Filter: Request.Path CONTAINS "/api/" AND NOT Request.Headers CONTAINS "Authorization"
Color: Gray
```

## Performance Tips

**⚠️ Burp can freeze when...

---
### Source: hoodoer_JS-Tap

# JS-Tap
### v2.23

## This tool is intended to be used on systems you are authorized to attack. Do not use this tool for illegal purposes, or I will be very angry in your general direction.

## Changelogs
Major changes are documented in the project Announcements:<br>
<https://github.com/hoodoer/JS-Tap/discussions/categories/announcements>

## Demo
You can read the original blog post about JS-Tap here:<br>
<https://trustedsec.com/blog/js-tap-weaponizing-javascript-for-red-teams>

Short demo from ShmooCon of JS-Tap version 1:<br>
<https://youtu.be/IDLMMiqV6ss?si=XunvnVarqSIjx_x0&t=19814>

Demo of JS-Tap version 2 at HackSpaceCon, including C2 and how to use it as a post exploitation implant:<br>
<https://youtu.be/aWvNLJnqObQ?t=11719>

Demo of the automatic payload generator, uses intercepted form posts and JavaScript network traffic as a blueprint for generating custom C2 payloads:<br>
<https://www.youtube.com/watch?v=cU915mxLfTo>

Demo at CactusCon of v2 including mimic feature:<br>
<https://youtu.be/O7-zxAmP13o?si=gchYwOJksutCCUPH>


## Upgrade warning
I do not plan on creating migration scripts for the database, and version number bumps often involve database schema changes (check the changelogs). You should probably delete your jsTap.db database on version bumps. If you have custom payloads in your JS-Tap server, make sure you export them before you delete the database files. 


## Introduction
JS-Tap is a generic JavaScript payload and supporting software to help red teamers attack webapps. The JS-Tap payload can be used as an XSS payload or as a post exploitation implant. 

The payload does not require the targeted user running the payload to be authenticated to the application being attacked, and it does not require any prior knowledge of the application beyond finding a way to get the JavaScript into the application. 

Instead of attacking the application server itself, the JS-Tap payload focuses on the client-side of the application and heavily instruments t...

---
### Source: brace-expansion

# brace-expansion

[Brace expansion](https://www.gnu.org/software/bash/manual/html_node/Brace-Expansion.html), 
as known from sh/bash, in JavaScript.

[![build status](https://secure.travis-ci.org/juliangruber/brace-expansion.svg)](http://travis-ci.org/juliangruber/brace-expansion)
[![downloads](https://img.shields.io/npm/dm/brace-expansion.svg)](https://www.npmjs.org/package/brace-expansion)
[![Greenkeeper badge](https://badges.greenkeeper.io/juliangruber/brace-expansion.svg)](https://greenkeeper.io/)

[![testling badge](https://ci.testling.com/juliangruber/brace-expansion.png)](https://ci.testling.com/juliangruber/brace-expansion)

## Example

```js
var expand = require('brace-expansion');

expand('file-{a,b,c}.jpg')
// => ['file-a.jpg', 'file-b.jpg', 'file-c.jpg']

expand('-v{,,}')
// => ['-v', '-v', '-v']

expand('file{0..2}.jpg')
// => ['file0.jpg', 'file1.jpg', 'file2.jpg']

expand('file-{a..c}.jpg')
// => ['file-a.jpg', 'file-b.jpg', 'file-c.jpg']

expand('file{2..0}.jpg')
// => ['file2.jpg', 'file1.jpg', 'file0.jpg']

expand('file{0..4..2}.jpg')
// => ['file0.jpg', 'file2.jpg', 'file4.jpg']

expand('file-{a..e..2}.jpg')
// => ['file-a.jpg', 'file-c.jpg', 'file-e.jpg']

expand('file{00..10..5}.jpg')
// => ['file00.jpg', 'file05.jpg', 'file10.jpg']

expand('{{A..C},{a..c}}')
// => ['A', 'B', 'C', 'a', 'b', 'c']

expand('ppp{,config,oe{,conf}}')
// => ['ppp', 'pppconfig', 'pppoe', 'pppoeconf']
```

## API

```js
var expand = require('brace-expansion');
```

### var expanded = expand(str)

Return an array of all possible and valid expansions of `str`. If none are
found, `[str]` is returned.

Valid expansions are:

```js
/^(.*,)+(.+)?$/
// {a,b,...}
```

A comma separated list of options, like `{a,b}` or `{a,{b,c}}` or `{,a,}`.

```js
/^-?\d+\.\.-?\d+(\.\.-?\d+)?$/
// {x..y[..incr]}
```

A numeric sequence from `x` to `y` inclusive, with optional increment.
If `x` or `y` start with a leading `0`, all the numbers will be padded
to have equal length. Negative numbe...

---
### Source: inherits

Browser-friendly inheritance fully compatible with standard node.js
[inherits](http://nodejs.org/api/util.html#util_util_inherits_constructor_superconstructor).

This package exports standard `inherits` from node.js `util` module in
node environment, but also provides alternative browser-friendly
implementation through [browser
field](https://gist.github.com/shtylman/4339901). Alternative
implementation is a literal copy of standard one located in standalone
module to avoid requiring of `util`. It also has a shim for old
browsers with no `Object.create` support.

While keeping you sure you are using standard `inherits`
implementation in node.js environment, it allows bundlers such as
[browserify](https://github.com/substack/node-browserify) to not
include full `util` package to your client code if all you need is
just `inherits` function. It worth, because browser shim for `util`
package is large and `inherits` is often the single function you need
from it.

It's recommended to use this package instead of
`require('util').inherits` for any code that has chances to be used
not only in node.js but in browser too.

## usage

```js
var inherits = require('inherits');
// then use exactly as the standard one
```

## note on version ~1.0

Version ~1.0 had completely different motivation and is not compatible
neither with 2.0 nor with standard node.js `inherits`.

If you are using version ~1.0 and planning to switch to ~2.0, be
careful:

* new version uses `super_` instead of `super` for referencing
  superclass
* new version overwrites current prototype while old one preserves any
  existing fields on it
...

---
### Source: parseargs

<!-- omit in toc -->
# parseArgs

[![Coverage][coverage-image]][coverage-url]

Polyfill of `util.parseArgs()`

## `util.parseArgs([config])`

<!-- YAML
added: v18.3.0
changes:
  - version: REPLACEME
    pr-url: https://github.com/nodejs/node/pull/43459
    description: add support for returning detailed parse information
                 using `tokens` in input `config` and returned properties.
-->

> Stability: 1 - Experimental

* `config` {Object} Used to provide arguments for parsing and to configure
  the parser. `config` supports the following properties:
  * `args` {string\[]} array of argument strings. **Default:** `process.argv`
    with `execPath` and `filename` removed.
  * `options` {Object} Used to describe arguments known to the parser.
    Keys of `options` are the long names of options and values are an
    {Object} accepting the following properties:
    * `type` {string} Type of argument, which must be either `boolean` or `string`.
    * `multiple` {boolean} Whether this option can be provided multiple
      times. If `true`, all values will be collected in an array. If
      `false`, values for the option are last-wins. **Default:** `false`.
    * `short` {string} A single character alias for the option.
    * `default` {string | boolean | string\[] | boolean\[]} The default option
      value when it is not set by args. It must be of the same type as the
      the `type` property. When `multiple` is `true`, it must be an array.
  * `strict` {boolean} Should an error be thrown when unknown arguments
    are encountered, or when arguments are passed that do not match the
    `type` configured in `options`.
    **Default:** `true`.
  * `allowPositionals` {boolean} Whether this command accepts positional
    arguments.
    **Default:** `false` if `strict` is `true`, otherwise `true`.
  * `tokens` {boolean} Return the parsed tokens. This is useful for extending
    the built-in behavior, from adding additional checks through to reprocessing
    the tok...

---
### Source: path-scurry

# path-scurry

Extremely high performant utility for building tools that read
the file system, minimizing filesystem and path string munging
operations to the greatest degree possible.

## Ugh, yet another file traversal thing on npm?

Yes. None of the existing ones gave me exactly what I wanted.

## Well what is it you wanted?

While working on [glob](http://npm.im/glob), I found that I
needed a module to very efficiently manage the traversal over a
folder tree, such that:

1. No `readdir()` or `stat()` would ever be called on the same
   file or directory more than one time.
2. No `readdir()` calls would be made if we can be reasonably
   sure that the path is not a directory. (Ie, a previous
   `readdir()` or `stat()` covered the path, and
   `ent.isDirectory()` is false.)
3. `path.resolve()`, `dirname()`, `basename()`, and other
   string-parsing/munging operations are be minimized. This
   means it has to track "provisional" child nodes that may not
   exist (and if we find that they _don't_ exist, store that
   information as well, so we don't have to ever check again).
4. The API is not limited to use as a stream/iterator/etc. There
   are many cases where an API like node's `fs` is preferrable.
5. It's more important to prevent excess syscalls than to be up
   to date, but it should be smart enough to know what it
   _doesn't_ know, and go get it seamlessly when requested.
6. Do not blow up the JS heap allocation if operating on a
   directory with a huge number of entries.
7. Handle all the weird aspects of Windows paths, like UNC paths
   and drive letters and wrongway slashes, so that the consumer
   can return canonical platform-specific paths without having to
   parse or join or do any error-prone string munging.

## PERFORMANCE

JavaScript people throw around the word "blazing" a lot. I hope
that this module doesn't blaze anyone. But it does go very fast,
in the cases it's optimized for, if used properly.

PathScurry provides ample opportunities to ge...

---
### Source: editorconfig

# EditorConfig JavaScript Core

[![Tests](https://github.com/editorconfig/editorconfig-core-js/actions/workflows/node.js.yml/badge.svg)](https://github.com/editorconfig/editorconfig-core-js/actions/workflows/node.js.yml)
[![Coverage Status](https://coveralls.io/repos/github/editorconfig/editorconfig-core-js/badge.svg?branch=master)](https://coveralls.io/github/editorconfig/editorconfig-core-js?branch=master)

The EditorConfig JavaScript core will provide the same functionality as the
[EditorConfig C Core][] and [EditorConfig Python Core][].

## Installation

You need [node][] to use this package.

To install the package locally:

```bash
$ npm install editorconfig
```

To install the package system-wide:

```bash
$ npm install -g editorconfig
```

## Usage

### Options

Most of the API takes an `options` object, which has the following defaults:

```js
{
  config: '.editorconfig',
  version: pkg.version,
  root: '/',
  files: undefined,
  cache: undefined,
};
```

<dl>
  <dt>config</dt>
  <dd>The name of the config file to look for in the current and every parent
      directory.</dd>

  <dt>version</dt>
  <dd>Which editorconfig spec version to use.  Earlier versions had different
      defaults.</dd>

  <dt>root</dt>
  <dd>What directory to stop processing in, even if we haven't found a file
      containing root=true.  Defaults to the root of the filesystem containing
      `process.cwd()`.</dd>

  <dt>files</dt>
  <dd>Pass in an empty array, which will be filled with one object for each
      config file processed.  The objects will have the shape
      `{filename: "[DIRECTORY]/.editorconfig", glob: "*"}`</dd>

  <dt>cache</dt>
  <dd>If you are going to process more than one file in the same project, pass
      in a cache object.  It must have `get(string): object|undefined` and
      `set(string, object)` methods, like a JavaScript Map.  A long-running
      process might want to consider that this cache might grow over time,
      and that the config files migh...

---
### Source: core

<!-- <HEADER> // IGNORE IT -->
<p align="center">
  <img src="https://rawcdn.githack.com/popperjs/popper-core/8805a5d7599e14619c9e7ac19a3713285d8e5d7f/docs/src/images/popper-logo-outlined.svg" alt="Popper" height="300px"/>
</p>

<div align="center">
  <h1>Tooltip & Popover Positioning Engine</h1>
</div>

<p align="center">
  <a href="https://www.npmjs.com/package/@popperjs/core">
    <img src="https://img.shields.io/npm/v/@popperjs/core?style=for-the-badge" alt="npm version" />
  </a>
  <a href="https://www.npmjs.com/package/@popperjs/core">
    <img src="https://img.shields.io/endpoint?style=for-the-badge&url=https://runkit.io/fezvrasta/combined-npm-downloads/1.0.0?packages=popper.js,@popperjs/core" alt="npm downloads per month (popper.js + @popperjs/core)" />
  </a>
  <a href="https://rollingversions.com/popperjs/popper-core">
    <img src="https://img.shields.io/badge/Rolling%20Versions-Enabled-brightgreen?style=for-the-badge" alt="Rolling Versions" />
  </a>
</p>

<br />
<!-- </HEADER> // NOW BEGINS THE README -->

**Positioning tooltips and popovers is difficult. Popper is here to help!**

Given an element, such as a button, and a tooltip element describing it, Popper
will automatically put the tooltip in the right place near the button.

It will position _any_ UI element that "pops out" from the flow of your document
and floats near a target element. The most common example is a tooltip, but it
also includes popovers, drop-downs, and more. All of these can be generically
described as a "popper" element.

## Demo

[![Popper visualized](https://i.imgur.com/F7qWsmV.jpg)](https://popper.js.org)

## Docs

- [v2.x (latest)](https://popper.js.org/docs/v2/)
- [v1.x](https://popper.js.org/docs/v1/)

We've created a
[Migration Guide](https://popper.js.org/docs/v2/migration-guide/) to help you
migrate from Popper 1 to Popper 2.

To contribute to the Popper website and documentation, please visit the
[dedicated repository](https://github.com/popperjs/website).

## Why not...

---
### Source: signal-exit

# signal-exit

When you want to fire an event no matter how a process exits:

- reaching the end of execution.
- explicitly having `process.exit(code)` called.
- having `process.kill(pid, sig)` called.
- receiving a fatal signal from outside the process

Use `signal-exit`.

```js
// Hybrid module, either works
import { onExit } from 'signal-exit'
// or:
// const { onExit } = require('signal-exit')

onExit((code, signal) => {
  console.log('process exited!', code, signal)
})
```

## API

`remove = onExit((code, signal) => {}, options)`

The return value of the function is a function that will remove
the handler.

Note that the function _only_ fires for signals if the signal
would cause the process to exit. That is, there are no other
listeners, and it is a fatal signal.

If the global `process` object is not suitable for this purpose
(ie, it's unset, or doesn't have an `emit` method, etc.) then the
`onExit` function is a no-op that returns a no-op `remove` method.

### Options

- `alwaysLast`: Run this handler after any other signal or exit
  handlers. This causes `process.emit` to be monkeypatched.

### Capturing Signal Exits

If the handler returns an exact boolean `true`, and the exit is a
due to signal, then the signal will be considered handled, and
will _not_ trigger a synthetic `process.kill(process.pid,
signal)` after firing the `onExit` handlers.

In this case, it your responsibility as the caller to exit with a
signal (for example, by calling `process.kill()`) if you wish to
preserve the same exit status that would otherwise have occurred.
If you do not, then the process will likely exit gracefully with
status 0 at some point, assuming that no other terminating signal
or other exit trigger occurs.

Prior to calling handlers, the `onExit` machinery is unloaded, so
any subsequent exits or signals will not be handled, even if the
signal is captured and the exit is thus prevented.

Note that numeric code exits may indicate that the process is
already committed ...

---
### Source: balanced-match

# balanced-match

Match balanced string pairs, like `{` and `}` or `<b>` and `</b>`. Supports regular expressions as well!

[![build status](https://secure.travis-ci.org/juliangruber/balanced-match.svg)](http://travis-ci.org/juliangruber/balanced-match)
[![downloads](https://img.shields.io/npm/dm/balanced-match.svg)](https://www.npmjs.org/package/balanced-match)

[![testling badge](https://ci.testling.com/juliangruber/balanced-match.png)](https://ci.testling.com/juliangruber/balanced-match)

## Example

Get the first matching pair of braces:

```js
var balanced = require('balanced-match');

console.log(balanced('{', '}', 'pre{in{nested}}post'));
console.log(balanced('{', '}', 'pre{first}between{second}post'));
console.log(balanced(/\s+\{\s+/, /\s+\}\s+/, 'pre  {   in{nest}   }  post'));
```

The matches are:

```bash
$ node example.js
{ start: 3, end: 14, pre: 'pre', body: 'in{nested}', post: 'post' }
{ start: 3,
  end: 9,
  pre: 'pre',
  body: 'first',
  post: 'between{second}post' }
{ start: 3, end: 17, pre: 'pre', body: 'in{nest}', post: 'post' }
```

## API

### var m = balanced(a, b, str)

For the first non-nested matching pair of `a` and `b` in `str`, return an
object with those keys:

* **start** the index of the first match of `a`
* **end** the index of the matching `b`
* **pre** the preamble, `a` and `b` not included
* **body** the match, `a` and `b` not included
* **post** the postscript, `a` and `b` not included

If there's no match, `undefined` will be returned.

If the `str` contains more `a` than `b` / there are unmatched pairs, the first match that was closed will be used. For example, `{{a}` will match `['{', 'a', '']` and `{a}}` will match `['', 'a', '}']`.

### var r = balanced.range(a, b, str)

For the first non-nested matching pair of `a` and `b` in `str`, return an
array with indexes: `[ <a index>, <b index> ]`.

If there's no match, `undefined` will be returned.

If the `str` contains more `a` than `b` / there are unmatched pairs, the first mat...

---
### Source: ansi-regex

# ansi-regex

> Regular expression for matching [ANSI escape codes](https://en.wikipedia.org/wiki/ANSI_escape_code)

## Install

```
$ npm install ansi-regex
```

## Usage

```js
import ansiRegex from 'ansi-regex';

ansiRegex().test('\u001B[4mcake\u001B[0m');
//=> true

ansiRegex().test('cake');
//=> false

'\u001B[4mcake\u001B[0m'.match(ansiRegex());
//=> ['\u001B[4m', '\u001B[0m']

'\u001B[4mcake\u001B[0m'.match(ansiRegex({onlyFirst: true}));
//=> ['\u001B[4m']

'\u001B]8;;https://github.com\u0007click\u001B]8;;\u0007'.match(ansiRegex());
//=> ['\u001B]8;;https://github.com\u0007', '\u001B]8;;\u0007']
```

## API

### ansiRegex(options?)

Returns a regex for matching ANSI escape codes.

#### options

Type: `object`

##### onlyFirst

Type: `boolean`\
Default: `false` *(Matches any ANSI escape codes in a string)*

Match only the first ANSI escape.

## FAQ

### Why do you test for codes not in the ECMA 48 standard?

Some of the codes we run as a test are codes that we acquired finding various lists of non-standard or manufacturer specific codes. We test for both standard and non-standard codes, as most of them follow the same or similar format and can be safely matched in strings without the risk of removing actual string content. There are a few non-standard control codes that do not follow the traditional format (i.e. they end in numbers) thus forcing us to exclude them from the test because we cannot reliably match them.

On the historical side, those ECMA standards were established in the early 90's whereas the VT100, for example, was designed in the mid/late 70's. At that point in time, control codes were still pretty ungoverned and engineers used them for a multitude of things, namely to activate hardware ports that may have been proprietary. Somewhere else you see a similar 'anarchy' of codes is in the x86 architecture for processors; there are a ton of "interrupts" that can mean different things on certain brands of processors, most of which have been phased ...

---
### Source: path-key

# path-key [![Build Status](https://travis-ci.org/sindresorhus/path-key.svg?branch=master)](https://travis-ci.org/sindresorhus/path-key)

> Get the [PATH](https://en.wikipedia.org/wiki/PATH_(variable)) environment variable key cross-platform

It's usually `PATH`, but on Windows it can be any casing like `Path`...


## Install

```
$ npm install path-key
```


## Usage

```js
const pathKey = require('path-key');

const key = pathKey();
//=> 'PATH'

const PATH = process.env[key];
//=> '/usr/local/bin:/usr/bin:/bin'
```


## API

### pathKey(options?)

#### options

Type: `object`

##### env

Type: `object`<br>
Default: [`process.env`](https://nodejs.org/api/process.html#process_process_env)

Use a custom environment variables object.

#### platform

Type: `string`<br>
Default: [`process.platform`](https://nodejs.org/api/process.html#process_process_platform)

Get the PATH key for a specific platform.


---

<div align="center">
	<b>
		<a href="https://tidelift.com/subscription/pkg/npm-path-key?utm_source=npm-path-key&utm_medium=referral&utm_campaign=readme">Get professional support for this package with a Tidelift subscription</a>
	</b>
	<br>
	<sub>
		Tidelift helps make open source sustainable for maintainers while giving companies<br>assurances about security, maintenance, and licensing for their dependencies.
	</sub>
</div>
...

---
### Source: color-convert

# color-convert

[![Build Status](https://travis-ci.org/Qix-/color-convert.svg?branch=master)](https://travis-ci.org/Qix-/color-convert)

Color-convert is a color conversion library for JavaScript and node.
It converts all ways between `rgb`, `hsl`, `hsv`, `hwb`, `cmyk`, `ansi`, `ansi16`, `hex` strings, and CSS `keyword`s (will round to closest):

```js
var convert = require('color-convert');

convert.rgb.hsl(140, 200, 100);             // [96, 48, 59]
convert.keyword.rgb('blue');                // [0, 0, 255]

var rgbChannels = convert.rgb.channels;     // 3
var cmykChannels = convert.cmyk.channels;   // 4
var ansiChannels = convert.ansi16.channels; // 1
```

# Install

```console
$ npm install color-convert
```

# API

Simply get the property of the _from_ and _to_ conversion that you're looking for.

All functions have a rounded and unrounded variant. By default, return values are rounded. To get the unrounded (raw) results, simply tack on `.raw` to the function.

All 'from' functions have a hidden property called `.channels` that indicates the number of channels the function expects (not including alpha).

```js
var convert = require('color-convert');

// Hex to LAB
convert.hex.lab('DEADBF');         // [ 76, 21, -2 ]
convert.hex.lab.raw('DEADBF');     // [ 75.56213190997677, 20.653827952644754, -2.290532499330533 ]

// RGB to CMYK
convert.rgb.cmyk(167, 255, 4);     // [ 35, 0, 98, 0 ]
convert.rgb.cmyk.raw(167, 255, 4); // [ 34.509803921568626, 0, 98.43137254901961, 0 ]
```

### Arrays
All functions that accept multiple arguments also support passing an array.

Note that this does **not** apply to functions that convert from a color that only requires one value (e.g. `keyword`, `ansi256`, `hex`, etc.)

```js
var convert = require('color-convert');

convert.rgb.hex(123, 45, 67);      // '7B2D43'
convert.rgb.hex([123, 45, 67]);    // '7B2D43'
```

## Routing

Conversions that don't have an _explicitly_ defined conversion (in [conversions.js](conversions.js)), but ...

---
### Source: ini

An ini format parser and serializer for node.

Sections are treated as nested objects.  Items before the first
heading are saved on the object directly.

## Usage

Consider an ini-file `config.ini` that looks like this:

    ; this comment is being ignored
    scope = global

    [database]
    user = dbuser
    password = dbpassword
    database = use_this_database

    [paths.default]
    datadir = /var/lib/data
    array[] = first value
    array[] = second value
    array[] = third value

You can read, manipulate and write the ini-file like so:

    var fs = require('fs')
      , ini = require('ini')

    var config = ini.parse(fs.readFileSync('./config.ini', 'utf-8'))

    config.scope = 'local'
    config.database.database = 'use_another_database'
    config.paths.default.tmpdir = '/tmp'
    delete config.paths.default.datadir
    config.paths.default.array.push('fourth value')

    fs.writeFileSync('./config_modified.ini', ini.stringify(config, { section: 'section' }))

This will result in a file called `config_modified.ini` being written
to the filesystem with the following content:

    [section]
    scope=local
    [section.database]
    user=dbuser
    password=dbpassword
    database=use_another_database
    [section.paths.default]
    tmpdir=/tmp
    array[]=first value
    array[]=second value
    array[]=third value
    array[]=fourth value


## API

### decode(inistring)

Decode the ini-style formatted `inistring` into a nested object.

### parse(inistring)

Alias for `decode(inistring)`

### encode(object, [options])

Encode the object `object` into an ini-style formatted string. If the
optional parameter `section` is given, then all top-level properties
of the object are put into this section and the `section`-string is
prepended to all sub-sections, see the usage example above.

The `options` object may contain the following:

* `section` A string which will be the first `section` in the encoded
  ini data.  Defaults to none.
* `whitespace` Boolea...

---
### Source: glob

# Glob

Match files using the patterns the shell uses.

The most correct and second fastest glob implementation in
JavaScript. (See **Comparison to Other JavaScript Glob
Implementations** at the bottom of this readme.)

![a fun cartoon logo made of glob characters](https://github.com/isaacs/node-glob/raw/main/logo/glob.png)

## Usage

Install with npm

```
npm i glob
```

**Note** the npm package name is _not_ `node-glob` that's a
different thing that was abandoned years ago. Just `glob`.

```js
// load using import
import { glob, globSync, globStream, globStreamSync, Glob } from 'glob'
// or using commonjs, that's fine, too
const {
  glob,
  globSync,
  globStream,
  globStreamSync,
  Glob,
} = require('glob')

// the main glob() and globSync() resolve/return array of filenames

// all js files, but don't look in node_modules
const jsfiles = await glob('**/*.js', { ignore: 'node_modules/**' })

// pass in a signal to cancel the glob walk
const stopAfter100ms = await glob('**/*.css', {
  signal: AbortSignal.timeout(100),
})

// multiple patterns supported as well
const images = await glob(['css/*.{png,jpeg}', 'public/*.{png,jpeg}'])

// but of course you can do that with the glob pattern also
// the sync function is the same, just returns a string[] instead
// of Promise<string[]>
const imagesAlt = globSync('{css,public}/*.{png,jpeg}')

// you can also stream them, this is a Minipass stream
const filesStream = globStream(['**/*.dat', 'logs/**/*.log'])

// construct a Glob object if you wanna do it that way, which
// allows for much faster walks if you have to look in the same
// folder multiple times.
const g = new Glob('**/foo', {})
// glob objects are async iterators, can also do globIterate() or
// g.iterate(), same deal
for await (const file of g) {
  console.log('found a foo file:', file)
}
// pass a glob as the glob options to reuse its settings and caches
const g2 = new Glob('**/bar', g)
// sync iteration works as well
for (const file of g2) {
  console.log('...

---
### Source: shebang-command

# shebang-command [![Build Status](https://travis-ci.org/kevva/shebang-command.svg?branch=master)](https://travis-ci.org/kevva/shebang-command)

> Get the command from a shebang


## Install

```
$ npm install shebang-command
```


## Usage

```js
const shebangCommand = require('shebang-command');

shebangCommand('#!/usr/bin/env node');
//=> 'node'

shebangCommand('#!/bin/bash');
//=> 'bash'
```


## API

### shebangCommand(string)

#### string

Type: `string`

String containing a shebang.
...

---
### Source: abbrev

# abbrev-js

Just like [ruby's Abbrev](http://apidock.com/ruby/Abbrev).

Usage:

    var abbrev = require("abbrev");
    abbrev("foo", "fool", "folding", "flop");
    
    // returns:
    { fl: 'flop'
    , flo: 'flop'
    , flop: 'flop'
    , fol: 'folding'
    , fold: 'folding'
    , foldi: 'folding'
    , foldin: 'folding'
    , folding: 'folding'
    , foo: 'foo'
    , fool: 'fool'
    }

This is handy for command-line scripts, or other cases where you want to be able to accept shorthands.
...

---
### Source: string-width

# string-width

> Get the visual width of a string - the number of columns required to display it

Some Unicode characters are [fullwidth](https://en.wikipedia.org/wiki/Halfwidth_and_fullwidth_forms) and use double the normal width. [ANSI escape codes](https://en.wikipedia.org/wiki/ANSI_escape_code) are stripped and doesn't affect the width.

Useful to be able to measure the actual width of command-line output.

## Install

```
$ npm install string-width
```

## Usage

```js
import stringWidth from 'string-width';

stringWidth('a');
//=> 1

stringWidth('古');
//=> 2

stringWidth('\u001B[1m古\u001B[22m');
//=> 2
```

## API

### stringWidth(string, options?)

#### string

Type: `string`

The string to be counted.

#### options

Type: `object`

##### ambiguousIsNarrow

Type: `boolean`\
Default: `false`

Count [ambiguous width characters](https://www.unicode.org/reports/tr11/#Ambiguous) as having narrow width (count of 1) instead of wide width (count of 2).

## Related

- [string-width-cli](https://github.com/sindresorhus/string-width-cli) - CLI for this module
- [string-length](https://github.com/sindresorhus/string-length) - Get the real length of a string
- [widest-line](https://github.com/sindresorhus/widest-line) - Get the visual width of the widest line in a string

---

<div align="center">
	<b>
		<a href="https://tidelift.com/subscription/pkg/npm-string-width?utm_source=npm-string-width&utm_medium=referral&utm_campaign=readme">Get professional support for this package with a Tidelift subscription</a>
	</b>
	<br>
	<sub>
		Tidelift helps make open source sustainable for maintainers while giving companies<br>assurances about security, maintenance, and licensing for their dependencies.
	</sub>
</div>
...

---
### Source: js-cookie

<p align="center">
  <img src="https://cloud.githubusercontent.com/assets/835857/14581711/ba623018-0436-11e6-8fce-d2ccd4d379c9.gif">
</p>

# JavaScript Cookie [![CI](https://github.com/js-cookie/js-cookie/actions/workflows/ci.yml/badge.svg)](https://github.com/js-cookie/js-cookie/actions/workflows/ci.yml) [![BrowserStack](https://github.com/js-cookie/js-cookie/actions/workflows/browserstack.yml/badge.svg)](https://github.com/js-cookie/js-cookie/actions/workflows/browserstack.yml) [![JavaScript Style Guide](https://img.shields.io/badge/code_style-standard-brightgreen.svg)](https://standardjs.com) [![Code Climate](https://codeclimate.com/github/js-cookie/js-cookie.svg)](https://codeclimate.com/github/js-cookie/js-cookie) [![npm](https://img.shields.io/github/package-json/v/js-cookie/js-cookie)](https://www.npmjs.com/package/js-cookie) [![size](https://img.shields.io/bundlephobia/minzip/js-cookie/3)](https://www.npmjs.com/package/js-cookie) [![jsDelivr Hits](https://data.jsdelivr.com/v1/package/npm/js-cookie/badge?style=rounded)](https://www.jsdelivr.com/package/npm/js-cookie)

A simple, lightweight JavaScript API for handling cookies

- Works in [all](https://www.browserstack.com/automate/public-build/b3VDaHAxVDg0NDdCRmtUOWg0SlQzK2NsRVhWTjlDQS9qdGJoak1GMzJiVT0tLVhwZHNvdGRoY284YVRrRnI3eU1JTnc9PQ==--5e88ffb3ca116001d7ef2cfb97a4128ac31174c2) browsers
- Accepts [any](#encoding) character
- [Heavily](test) tested
- No dependency
- Supports ES modules
- Supports AMD/CommonJS
- [RFC 6265](https://tools.ietf.org/html/rfc6265) compliant
- Useful [Wiki](https://github.com/js-cookie/js-cookie/wiki)
- Enable [custom encoding/decoding](#converters)
- **< 800 bytes** gzipped!

**👉👉 If you're viewing this at https://github.com/js-cookie/js-cookie, you're reading the documentation for the main branch.
[View documentation for the latest release.](https://github.com/js-cookie/js-cookie/tree/latest#readme) 👈👈**

## Installation

### NPM

JavaScript Cookie supports [npm](https://www.npmj...

---
### Source: ansi-styles

# ansi-styles

> [ANSI escape codes](https://en.wikipedia.org/wiki/ANSI_escape_code#Colors_and_Styles) for styling strings in the terminal

You probably want the higher-level [chalk](https://github.com/chalk/chalk) module for styling your strings.

![](screenshot.png)

## Install

```sh
npm install ansi-styles
```

## Usage

```js
import styles from 'ansi-styles';

console.log(`${styles.green.open}Hello world!${styles.green.close}`);


// Color conversion between 256/truecolor
// NOTE: When converting from truecolor to 256 colors, the original color
//       may be degraded to fit the new color palette. This means terminals
//       that do not support 16 million colors will best-match the
//       original color.
console.log(`${styles.color.ansi(styles.rgbToAnsi(199, 20, 250))}Hello World${styles.color.close}`)
console.log(`${styles.color.ansi256(styles.rgbToAnsi256(199, 20, 250))}Hello World${styles.color.close}`)
console.log(`${styles.color.ansi16m(...styles.hexToRgb('#abcdef'))}Hello World${styles.color.close}`)
```

## API

### `open` and `close`

Each style has an `open` and `close` property.

### `modifierNames`, `foregroundColorNames`, `backgroundColorNames`, and `colorNames`

All supported style strings are exposed as an array of strings for convenience. `colorNames` is the combination of `foregroundColorNames` and `backgroundColorNames`.

This can be useful if you need to validate input:

```js
import {modifierNames, foregroundColorNames} from 'ansi-styles';

console.log(modifierNames.includes('bold'));
//=> true

console.log(foregroundColorNames.includes('pink'));
//=> false
```

## Styles

### Modifiers

- `reset`
- `bold`
- `dim`
- `italic` *(Not widely supported)*
- `underline`
- `overline` *Supported on VTE-based terminals, the GNOME terminal, mintty, and Git Bash.*
- `inverse`
- `hidden`
- `strikethrough` *(Not widely supported)*

### Colors

- `black`
- `red`
- `green`
- `yellow`
- `blue`
- `magenta`
- `cyan`
- `white`
- `blackBright` (alias: `gray`...

---
### Source: js-beautify

<p align="center"><img src="https://raw.githubusercontent.com/beautifier/js-beautify/7db71fc/web/wordmark-light.svg" height="200px" align="center" alt="JS Beautifier"/></p>

<p align="center"><a href="https://github.com/beautifier/js-beautify/actions/workflows/main.yml"><img alt="CI" src="https://github.com/beautifier/js-beautify/workflows/CI/badge.svg"/></a>&#32;<a href="https://greenkeeper.io/" target="_blank"><img alt="Greenkeeper badge" src="https://badges.greenkeeper.io/beautifier/js-beautify.svg"/></a></p>

<p align="center"><a href="https://pypi.python.org/pypi/jsbeautifier" target="_blank"><img alt="PyPI version" src="https://img.shields.io/pypi/v/jsbeautifier.svg"/></a>&#32;<a href="https://cdnjs.com/libraries/js-beautify" target="_blank"><img alt="CDNJS version" src="https://img.shields.io/cdnjs/v/js-beautify.svg"/></a>&#32;<a href="https://www.npmjs.com/package/js-beautify" target="_blank"><img alt="NPM @latest" src="https://img.shields.io/npm/v/js-beautify.svg"/></a>&#32;<a href="https://www.npmjs.com/package/js-beautify?activeTab=versions" target="_blank"><img alt="NPM @next" src="https://img.shields.io/npm/v/js-beautify/next.svg"/></a></p>

<p align="center"><a href="https://gitter.im/beautifier/js-beautify?utm_source=badge&utm_medium=badge&utm_campaign=pr-badge&utm_content=badge" target="_blank"><img alt="Join the chat at https://gitter.im/beautifier/js-beautify" src="https://badges.gitter.im/Join%20Chat.svg"></a>&#32;<a href="https://twitter.com/intent/user?screen_name=js_beautifier" target="_blank"><img alt="Twitter Follow" src="https://img.shields.io/twitter/follow/js_beautifier.svg?style=social&label=Follow"/></a></p>

<p align="center"><a href="https://www.npmjs.org/package/js-beautify" target="_blank"><img alt="NPM stats" src=https://nodei.co/npm/js-beautify.svg?downloadRank=true&downloads=true"/></a></p>

This little beautifier will reformat and re-indent bookmarklets, ugly
JavaScript, unpack scripts packed by Dean Edward’s popular packer,
as w...

---
### Source: is-fullwidth-code-point

# is-fullwidth-code-point [![Build Status](https://travis-ci.org/sindresorhus/is-fullwidth-code-point.svg?branch=master)](https://travis-ci.org/sindresorhus/is-fullwidth-code-point)

> Check if the character represented by a given [Unicode code point](https://en.wikipedia.org/wiki/Code_point) is [fullwidth](https://en.wikipedia.org/wiki/Halfwidth_and_fullwidth_forms)


## Install

```
$ npm install is-fullwidth-code-point
```


## Usage

```js
const isFullwidthCodePoint = require('is-fullwidth-code-point');

isFullwidthCodePoint('谢'.codePointAt(0));
//=> true

isFullwidthCodePoint('a'.codePointAt(0));
//=> false
```


## API

### isFullwidthCodePoint(codePoint)

#### codePoint

Type: `number`

The [code point](https://en.wikipedia.org/wiki/Code_point) of a character.


## License

MIT © [Sindre Sorhus](https://sindresorhus.com)
...

---
### Source: wrap-ansi

# wrap-ansi

> Wordwrap a string with [ANSI escape codes](https://en.wikipedia.org/wiki/ANSI_escape_code#Colors_and_Styles)

## Install

```
$ npm install wrap-ansi
```

## Usage

```js
import chalk from 'chalk';
import wrapAnsi from 'wrap-ansi';

const input = 'The quick brown ' + chalk.red('fox jumped over ') +
	'the lazy ' + chalk.green('dog and then ran away with the unicorn.');

console.log(wrapAnsi(input, 20));
```

<img width="331" src="screenshot.png">

## API

### wrapAnsi(string, columns, options?)

Wrap words to the specified column width.

#### string

Type: `string`

String with ANSI escape codes. Like one styled by [`chalk`](https://github.com/chalk/chalk). Newline characters will be normalized to `\n`.

#### columns

Type: `number`

Number of columns to wrap the text to.

#### options

Type: `object`

##### hard

Type: `boolean`\
Default: `false`

By default the wrap is soft, meaning long words may extend past the column width. Setting this to `true` will make it hard wrap at the column width.

##### wordWrap

Type: `boolean`\
Default: `true`

By default, an attempt is made to split words at spaces, ensuring that they don't extend past the configured columns. If wordWrap is `false`, each column will instead be completely filled splitting words as necessary.

##### trim

Type: `boolean`\
Default: `true`

Whitespace on all lines is removed by default. Set this option to `false` if you don't want to trim.

## Related

- [slice-ansi](https://github.com/chalk/slice-ansi) - Slice a string with ANSI escape codes
- [cli-truncate](https://github.com/sindresorhus/cli-truncate) - Truncate a string to a specific width in the terminal
- [chalk](https://github.com/chalk/chalk) - Terminal string styling done right
- [jsesc](https://github.com/mathiasbynens/jsesc) - Generate ASCII-only output from Unicode strings. Useful for creating test fixtures.

## Maintainers

- [Sindre Sorhus](https://github.com/sindresorhus)
- [Josh Junon](https://github.com/qix-)
- [Benjamin ...

---
### Source: minipass

# minipass

A _very_ minimal implementation of a [PassThrough
stream](https://nodejs.org/api/stream.html#stream_class_stream_passthrough)

[It's very
fast](https://docs.google.com/spreadsheets/d/1K_HR5oh3r80b8WVMWCPPjfuWXUgfkmhlX7FGI6JJ8tY/edit?usp=sharing)
for objects, strings, and buffers.

Supports `pipe()`ing (including multi-`pipe()` and backpressure
transmission), buffering data until either a `data` event handler
or `pipe()` is added (so you don't lose the first chunk), and
most other cases where PassThrough is a good idea.

There is a `read()` method, but it's much more efficient to
consume data from this stream via `'data'` events or by calling
`pipe()` into some other stream. Calling `read()` requires the
buffer to be flattened in some cases, which requires copying
memory.

If you set `objectMode: true` in the options, then whatever is
written will be emitted. Otherwise, it'll do a minimal amount of
Buffer copying to ensure proper Streams semantics when `read(n)`
is called.

`objectMode` can only be set at instantiation. Attempting to
write something other than a String or Buffer without having set
`objectMode` in the options will throw an error.

This is not a `through` or `through2` stream. It doesn't
transform the data, it just passes it right through. If you want
to transform the data, extend the class, and override the
`write()` method. Once you're done transforming the data however
you want, call `super.write()` with the transform output.

For some examples of streams that extend Minipass in various
ways, check out:

- [minizlib](http://npm.im/minizlib)
- [fs-minipass](http://npm.im/fs-minipass)
- [tar](http://npm.im/tar)
- [minipass-collect](http://npm.im/minipass-collect)
- [minipass-flush](http://npm.im/minipass-flush)
- [minipass-pipeline](http://npm.im/minipass-pipeline)
- [tap](http://npm.im/tap)
- [tap-parser](http://npm.im/tap-parser)
- [treport](http://npm.im/treport)
- [minipass-fetch](http://npm.im/minipass-fetch)
- [pacote](http://npm.im/...

---
### Source: codemirror

# CodeMirror 5

**NOTE:** [CodeMirror 6](https://codemirror.net/) exists, and is more mobile-friendly, more accessible, better designed, and much more actively maintained.

[![Build Status](https://github.com/codemirror/codemirror5/workflows/main/badge.svg)](https://github.com/codemirror/codemirror5/actions)

CodeMirror is a versatile text editor implemented in JavaScript for
the browser. It is specialized for editing code, and comes with over
100 language modes and various addons that implement more advanced
editing functionality. Every language comes with fully-featured code
and syntax highlighting to help with reading and editing complex code.

A rich programming API and a CSS theming system are available for
customizing CodeMirror to fit your application, and extending it with
new functionality.

You can find more information (and the
[manual](https://codemirror.net/5/doc/manual.html)) on the [project
page](https://codemirror.net/5/). For questions and discussion, use the
[discussion forum](https://discuss.codemirror.net/).

See
[CONTRIBUTING.md](https://github.com/codemirror/CodeMirror/blob/master/CONTRIBUTING.md)
for contributing guidelines.

The CodeMirror community aims to be welcoming to everybody. We use the
[Contributor Covenant
(1.1)](http://contributor-covenant.org/version/1/1/0/) as our code of
conduct.

### Installation

Either get the [zip file](https://codemirror.net/5/codemirror.zip) with
the latest version, or make sure you have [Node](https://nodejs.org/)
installed and run:

    npm install codemirror@5

**NOTE**: This is the source repository for the library, and not the
distribution channel. Cloning it is not the recommended way to install
the library, and will in fact not work unless you also run the build
step.

### Quickstart

To build the project, make sure you have Node.js installed (at least version 6)
and then `npm install`. To run, just open `index.html` in your
browser (you don't need to run a webserver). Run the tests with `npm test`....

---
### Source: semver

semver(1) -- The semantic versioner for npm
===========================================

## Install

```bash
npm install semver
````

## Usage

As a node module:

```js
const semver = require('semver')

semver.valid('1.2.3') // '1.2.3'
semver.valid('a.b.c') // null
semver.clean('  =v1.2.3   ') // '1.2.3'
semver.satisfies('1.2.3', '1.x || >=2.5.0 || 5.0.0 - 7.2.3') // true
semver.gt('1.2.3', '9.8.7') // false
semver.lt('1.2.3', '9.8.7') // true
semver.minVersion('>=1.0.0') // '1.0.0'
semver.valid(semver.coerce('v2')) // '2.0.0'
semver.valid(semver.coerce('42.6.7.9.3-alpha')) // '42.6.7'
```

You can also just load the module for the function that you care about, if
you'd like to minimize your footprint.

```js
// load the whole API at once in a single object
const semver = require('semver')

// or just load the bits you need
// all of them listed here, just pick and choose what you want

// classes
const SemVer = require('semver/classes/semver')
const Comparator = require('semver/classes/comparator')
const Range = require('semver/classes/range')

// functions for working with versions
const semverParse = require('semver/functions/parse')
const semverValid = require('semver/functions/valid')
const semverClean = require('semver/functions/clean')
const semverInc = require('semver/functions/inc')
const semverDiff = require('semver/functions/diff')
const semverMajor = require('semver/functions/major')
const semverMinor = require('semver/functions/minor')
const semverPatch = require('semver/functions/patch')
const semverPrerelease = require('semver/functions/prerelease')
const semverCompare = require('semver/functions/compare')
const semverRcompare = require('semver/functions/rcompare')
const semverCompareLoose = require('semver/functions/compare-loose')
const semverCompareBuild = require('semver/functions/compare-build')
const semverSort = require('semver/functions/sort')
const semverRsort = require('semver/functions/rsort')

// low-level comparators between versions
cons...

---
### Source: lru-cache

# lru cache

A cache object that deletes the least-recently-used items.

[![Build Status](https://travis-ci.org/isaacs/node-lru-cache.svg?branch=master)](https://travis-ci.org/isaacs/node-lru-cache) [![Coverage Status](https://coveralls.io/repos/isaacs/node-lru-cache/badge.svg?service=github)](https://coveralls.io/github/isaacs/node-lru-cache)

## Installation:

```javascript
npm install lru-cache --save
```

## Usage:

```javascript
var LRU = require("lru-cache")
  , options = { max: 500
              , length: function (n, key) { return n * 2 + key.length }
              , dispose: function (key, n) { n.close() }
              , maxAge: 1000 * 60 * 60 }
  , cache = new LRU(options)
  , otherCache = new LRU(50) // sets just the max size

cache.set("key", "value")
cache.get("key") // "value"

// non-string keys ARE fully supported
// but note that it must be THE SAME object, not
// just a JSON-equivalent object.
var someObject = { a: 1 }
cache.set(someObject, 'a value')
// Object keys are not toString()-ed
cache.set('[object Object]', 'a different value')
assert.equal(cache.get(someObject), 'a value')
// A similar object with same keys/values won't work,
// because it's a different object identity
assert.equal(cache.get({ a: 1 }), undefined)

cache.reset()    // empty the cache
```

If you put more stuff in it, then items will fall out.

If you try to put an oversized thing in it, then it'll fall out right
away.

## Options

* `max` The maximum size of the cache, checked by applying the length
  function to all values in the cache.  Not setting this is kind of
  silly, since that's the whole purpose of this lib, but it defaults
  to `Infinity`.  Setting it to a non-number or negative number will
  throw a `TypeError`.  Setting it to 0 makes it be `Infinity`.
* `maxAge` Maximum age in ms.  Items are not pro-actively pruned out
  as they age, but if you try to get an item that is too old, it'll
  drop it and return undefined instead of giving it to you.
  Setting this...

---
### Source: isexe

# isexe

Minimal module to check if a file is executable, and a normal file.

Uses `fs.stat` and tests against the `PATHEXT` environment variable on
Windows.

## USAGE

```javascript
var isexe = require('isexe')
isexe('some-file-name', function (err, isExe) {
  if (err) {
    console.error('probably file does not exist or something', err)
  } else if (isExe) {
    console.error('this thing can be run')
  } else {
    console.error('cannot be run')
  }
})

// same thing but synchronous, throws errors
var isExe = isexe.sync('some-file-name')

// treat errors as just "not executable"
isexe('maybe-missing-file', { ignoreErrors: true }, callback)
var isExe = isexe.sync('maybe-missing-file', { ignoreErrors: true })
```

## API

### `isexe(path, [options], [callback])`

Check if the path is executable.  If no callback provided, and a
global `Promise` object is available, then a Promise will be returned.

Will raise whatever errors may be raised by `fs.stat`, unless
`options.ignoreErrors` is set to true.

### `isexe.sync(path, [options])`

Same as `isexe` but returns the value and throws any errors raised.

### Options

* `ignoreErrors` Treat all errors as "no, this is not executable", but
  don't raise them.
* `uid` Number to use as the user id
* `gid` Number to use as the group id
* `pathExt` List of path extensions to use instead of `PATHEXT`
  environment variable on Windows.
...

---
### Source: yallist

# yallist

Yet Another Linked List

There are many doubly-linked list implementations like it, but this
one is mine.

For when an array would be too big, and a Map can't be iterated in
reverse order.


[![Build Status](https://travis-ci.org/isaacs/yallist.svg?branch=master)](https://travis-ci.org/isaacs/yallist) [![Coverage Status](https://coveralls.io/repos/isaacs/yallist/badge.svg?service=github)](https://coveralls.io/github/isaacs/yallist)

## basic usage

```javascript
var yallist = require('yallist')
var myList = yallist.create([1, 2, 3])
myList.push('foo')
myList.unshift('bar')
// of course pop() and shift() are there, too
console.log(myList.toArray()) // ['bar', 1, 2, 3, 'foo']
myList.forEach(function (k) {
  // walk the list head to tail
})
myList.forEachReverse(function (k, index, list) {
  // walk the list tail to head
})
var myDoubledList = myList.map(function (k) {
  return k + k
})
// now myDoubledList contains ['barbar', 2, 4, 6, 'foofoo']
// mapReverse is also a thing
var myDoubledListReverse = myList.mapReverse(function (k) {
  return k + k
}) // ['foofoo', 6, 4, 2, 'barbar']

var reduced = myList.reduce(function (set, entry) {
  set += entry
  return set
}, 'start')
console.log(reduced) // 'startfoo123bar'
```

## api

The whole API is considered "public".

Functions with the same name as an Array method work more or less the
same way.

There's reverse versions of most things because that's the point.

### Yallist

Default export, the class that holds and manages a list.

Call it with either a forEach-able (like an array) or a set of
arguments, to initialize the list.

The Array-ish methods all act like you'd expect.  No magic length,
though, so if you change that it won't automatically prune or add
empty spots.

### Yallist.create(..)

Alias for Yallist function.  Some people like factories.

#### yallist.head

The first node in the list

#### yallist.tail

The last node in the list

#### yallist.length

The number of nodes in the list.  (Change th...

---
### Source: lru-cache

# lru-cache

A cache object that deletes the least-recently-used items.

Specify a max number of the most recently used items that you
want to keep, and this cache will keep that many of the most
recently accessed items.

This is not primarily a TTL cache, and does not make strong TTL
guarantees. There is no preemptive pruning of expired items by
default, but you _may_ set a TTL on the cache or on a single
`set`. If you do so, it will treat expired items as missing, and
delete them when fetched. If you are more interested in TTL
caching than LRU caching, check out
[@isaacs/ttlcache](http://npm.im/@isaacs/ttlcache).

As of version 7, this is one of the most performant LRU
implementations available in JavaScript, and supports a wide
diversity of use cases. However, note that using some of the
features will necessarily impact performance, by causing the
cache to have to do more work. See the "Performance" section
below.

## Installation

```bash
npm install lru-cache --save
```

## Usage

```js
// hybrid module, either works
import { LRUCache } from 'lru-cache'
// or:
const { LRUCache } = require('lru-cache')
// or in minified form for web browsers:
import { LRUCache } from 'http://unpkg.com/lru-cache@9/dist/mjs/index.min.mjs'

// At least one of 'max', 'ttl', or 'maxSize' is required, to prevent
// unsafe unbounded storage.
//
// In most cases, it's best to specify a max for performance, so all
// the required memory allocation is done up-front.
//
// All the other options are optional, see the sections below for
// documentation on what each one does.  Most of them can be
// overridden for specific items in get()/set()
const options = {
  max: 500,

  // for use with tracking overall storage size
  maxSize: 5000,
  sizeCalculation: (value, key) => {
    return 1
  },

  // for use when you need to clean up something when objects
  // are evicted from the cache
  dispose: (value, key) => {
    freeFromMemoryOrWhatever(value)
  },

  // how long to live in ms
  ttl: 10...

---
### Source: ansi-regex

# ansi-regex

> Regular expression for matching [ANSI escape codes](https://en.wikipedia.org/wiki/ANSI_escape_code)


## Install

```
$ npm install ansi-regex
```


## Usage

```js
const ansiRegex = require('ansi-regex');

ansiRegex().test('\u001B[4mcake\u001B[0m');
//=> true

ansiRegex().test('cake');
//=> false

'\u001B[4mcake\u001B[0m'.match(ansiRegex());
//=> ['\u001B[4m', '\u001B[0m']

'\u001B[4mcake\u001B[0m'.match(ansiRegex({onlyFirst: true}));
//=> ['\u001B[4m']

'\u001B]8;;https://github.com\u0007click\u001B]8;;\u0007'.match(ansiRegex());
//=> ['\u001B]8;;https://github.com\u0007', '\u001B]8;;\u0007']
```


## API

### ansiRegex(options?)

Returns a regex for matching ANSI escape codes.

#### options

Type: `object`

##### onlyFirst

Type: `boolean`<br>
Default: `false` *(Matches any ANSI escape codes in a string)*

Match only the first ANSI escape.


## FAQ

### Why do you test for codes not in the ECMA 48 standard?

Some of the codes we run as a test are codes that we acquired finding various lists of non-standard or manufacturer specific codes. We test for both standard and non-standard codes, as most of them follow the same or similar format and can be safely matched in strings without the risk of removing actual string content. There are a few non-standard control codes that do not follow the traditional format (i.e. they end in numbers) thus forcing us to exclude them from the test because we cannot reliably match them.

On the historical side, those ECMA standards were established in the early 90's whereas the VT100, for example, was designed in the mid/late 70's. At that point in time, control codes were still pretty ungoverned and engineers used them for a multitude of things, namely to activate hardware ports that may have been proprietary. Somewhere else you see a similar 'anarchy' of codes is in the x86 architecture for processors; there are a ton of "interrupts" that can mean different things on certain brands of processors, most of which have ...

---
### Source: bootstrap-table

ChangeLog
---------

### 1.22.0

#### Core

- **New:** Added `sortBy` method.
- **New:** Added `switchableLabel` column option.
- **New:** Added support for `class` attribute in toolbar buttons.
- **Update:** Removed title from columns button.

#### Extensions

- **Update(addrbar):** Fixed clear search bug when clicking clearSearch button.
- **Update(filter-control):** Fixed pagination server side not working bug.

### 1.21.4

#### Core

- **New:** Added searchable table option to enable sending searchable (columns) parameters.
- **Update:** Fixed Maximum call stack size exceeded error.
- **Update:** Fixed getData bug with hidden rows.
- **Update:** Added support for `select` form to the `searchSelector` option.

#### Extensions

- **Update(filter-control):** Fixed inputs losing their content when using nested attributes.
- **Update(reorder-rows):** Fixed reorder row bug when side-pagination is server.

### 1.21.3

#### Core

- **New:** Added `escapeTitle` table option.
- **New:** Added Aria Label to the search input for screenreaders.
- **New:** Persist data attributes for the header(`th`).
- **Update:** Fixed wrong condition for searching with server-side pagination.
- **Update:** Fixed overwriting the `filterOptions` after rebuild.
- **Update:** Fixed apostrophe issue when table via `html`.
- **Update:** Updated extend util instead of `$.extend`.
- **Update:** Updated Constructor.EVENTS to events.
- **Update:** Updated packages to the latest version.

#### Extensions

- **Update(cookie):** Fixed issue with hidden and radio/checkbox columns.
- **Update(export):** Fixed `exportTypes` option not working bug.
- **Update(filter-control):** Fixed selector scope issues with multiple tables.
- **Update(filter-control):** Fixed filtering values issue of select with `html` value.
- **Update(reorder-columns):** Fixed same internal function name with `reorder-rows`.
- **Update(treegrid):** Fixed `treegrid` not working when id is text.

### 1.21.2

#### Core

- **New:** Added...

---
### Source: cross-spawn

# Changelog

All notable changes to this project will be documented in this file. See [standard-version](https://github.com/conventional-changelog/standard-version) for commit guidelines.

### [7.0.3](https://github.com/moxystudio/node-cross-spawn/compare/v7.0.2...v7.0.3) (2020-05-25)


### Bug Fixes

* detect path key based on correct environment ([#133](https://github.com/moxystudio/node-cross-spawn/issues/133)) ([159e7e9](https://github.com/moxystudio/node-cross-spawn/commit/159e7e9785e57451cba034ae51719f97135074ae))

### [7.0.2](https://github.com/moxystudio/node-cross-spawn/compare/v7.0.1...v7.0.2) (2020-04-04)


### Bug Fixes

* fix worker threads in Node >=11.10.0 ([#132](https://github.com/moxystudio/node-cross-spawn/issues/132)) ([6c5b4f0](https://github.com/moxystudio/node-cross-spawn/commit/6c5b4f015814a6c4f6b33230dfd1a860aedc0aaf))

### [7.0.1](https://github.com/moxystudio/node-cross-spawn/compare/v7.0.0...v7.0.1) (2019-10-07)


### Bug Fixes

* **core:** support worker threads ([#127](https://github.com/moxystudio/node-cross-spawn/issues/127)) ([cfd49c9](https://github.com/moxystudio/node-cross-spawn/commit/cfd49c9))

## [7.0.0](https://github.com/moxystudio/node-cross-spawn/compare/v6.0.5...v7.0.0) (2019-09-03)


### ⚠ BREAKING CHANGES

* drop support for Node.js < 8

* drop support for versions below Node.js 8 ([#125](https://github.com/moxystudio/node-cross-spawn/issues/125)) ([16feb53](https://github.com/moxystudio/node-cross-spawn/commit/16feb53))

<a name="6.0.5"></a>
## [6.0.5](https://github.com/moxystudio/node-cross-spawn/compare/v6.0.4...v6.0.5) (2018-03-02)


### Bug Fixes

* avoid using deprecated Buffer constructor ([#94](https://github.com/moxystudio/node-cross-spawn/issues/94)) ([d5770df](https://github.com/moxystudio/node-cross-spawn/commit/d5770df)), closes [/nodejs.org/api/deprecations.html#deprecations_dep0005](https://github.com//nodejs.org/api/deprecations.html/issues/deprecations_dep0005)



<a name="6.0.4"></a>
## [6.0.4](https:/...

---
### Source: cross-spawn

# cross-spawn

[![NPM version][npm-image]][npm-url] [![Downloads][downloads-image]][npm-url] [![Build Status][travis-image]][travis-url] [![Build status][appveyor-image]][appveyor-url] [![Coverage Status][codecov-image]][codecov-url] [![Dependency status][david-dm-image]][david-dm-url] [![Dev Dependency status][david-dm-dev-image]][david-dm-dev-url]

[npm-url]:https://npmjs.org/package/cross-spawn
[downloads-image]:https://img.shields.io/npm/dm/cross-spawn.svg
[npm-image]:https://img.shields.io/npm/v/cross-spawn.svg
[travis-url]:https://travis-ci.org/moxystudio/node-cross-spawn
[travis-image]:https://img.shields.io/travis/moxystudio/node-cross-spawn/master.svg
[appveyor-url]:https://ci.appveyor.com/project/satazor/node-cross-spawn
[appveyor-image]:https://img.shields.io/appveyor/ci/satazor/node-cross-spawn/master.svg
[codecov-url]:https://codecov.io/gh/moxystudio/node-cross-spawn
[codecov-image]:https://img.shields.io/codecov/c/github/moxystudio/node-cross-spawn/master.svg
[david-dm-url]:https://david-dm.org/moxystudio/node-cross-spawn
[david-dm-image]:https://img.shields.io/david/moxystudio/node-cross-spawn.svg
[david-dm-dev-url]:https://david-dm.org/moxystudio/node-cross-spawn?type=dev
[david-dm-dev-image]:https://img.shields.io/david/dev/moxystudio/node-cross-spawn.svg

A cross platform solution to node's spawn and spawnSync.


## Installation

Node.js version 8 and up:
`$ npm install cross-spawn`

Node.js version 7 and under:
`$ npm install cross-spawn@6`

## Why

Node has issues when using spawn on Windows:

- It ignores [PATHEXT](https://github.com/joyent/node/issues/2318)
- It does not support [shebangs](https://en.wikipedia.org/wiki/Shebang_(Unix))
- Has problems running commands with [spaces](https://github.com/nodejs/node/issues/7367)
- Has problems running commands with posix relative paths (e.g.: `./my-folder/my-executable`)
- Has an [issue](https://github.com/moxystudio/node-cross-spawn/issues/82) with command shims (files in `node_modules/.bin/`), wher...

---
### Source: cliui

# @isaacs/cliui

Temporary fork of [cliui](http://npm.im/cliui).

![ci](https://github.com/yargs/cliui/workflows/ci/badge.svg)
[![NPM version](https://img.shields.io/npm/v/cliui.svg)](https://www.npmjs.com/package/cliui)
[![Conventional Commits](https://img.shields.io/badge/Conventional%20Commits-1.0.0-yellow.svg)](https://conventionalcommits.org)
![nycrc config on GitHub](https://img.shields.io/nycrc/yargs/cliui)

easily create complex multi-column command-line-interfaces.

## Example

```js
const ui = require('cliui')()

ui.div('Usage: $0 [command] [options]')

ui.div({
  text: 'Options:',
  padding: [2, 0, 1, 0]
})

ui.div(
  {
    text: "-f, --file",
    width: 20,
    padding: [0, 4, 0, 4]
  },
  {
    text: "the file to load." +
      chalk.green("(if this description is long it wraps).")
    ,
    width: 20
  },
  {
    text: chalk.red("[required]"),
    align: 'right'
  }
)

console.log(ui.toString())
```

## Deno/ESM Support

As of `v7` `cliui` supports [Deno](https://github.com/denoland/deno) and
[ESM](https://nodejs.org/api/esm.html#esm_ecmascript_modules):

```typescript
import cliui from "https://deno.land/x/cliui/deno.ts";

const ui = cliui({})

ui.div('Usage: $0 [command] [options]')

ui.div({
  text: 'Options:',
  padding: [2, 0, 1, 0]
})

ui.div({
  text: "-f, --file",
  width: 20,
  padding: [0, 4, 0, 4]
})

console.log(ui.toString())
```

<img width="500" src="screenshot.png">

## Layout DSL

cliui exposes a simple layout DSL:

If you create a single `ui.div`, passing a string rather than an
object:

* `\n`: characters will be interpreted as new rows.
* `\t`: characters will be interpreted as new columns.
* `\s`: characters will be interpreted as padding.

**as an example...**

```js
var ui = require('./')({
  width: 60
})

ui.div(
  'Usage: node ./bin/foo.js\n' +
  '  <regex>\t  provide a regex\n' +
  '  <glob>\t  provide a glob\t [required]'
)

console.log(ui.toString())
```

**will output:**

```shell
Usage: node ./bin/foo.js
  <regex>  provide...

---
### Source: wrap-ansi-cjs

# wrap-ansi [![Build Status](https://travis-ci.com/chalk/wrap-ansi.svg?branch=master)](https://travis-ci.com/chalk/wrap-ansi) [![Coverage Status](https://coveralls.io/repos/github/chalk/wrap-ansi/badge.svg?branch=master)](https://coveralls.io/github/chalk/wrap-ansi?branch=master)

> Wordwrap a string with [ANSI escape codes](https://en.wikipedia.org/wiki/ANSI_escape_code#Colors_and_Styles)

## Install

```
$ npm install wrap-ansi
```

## Usage

```js
const chalk = require('chalk');
const wrapAnsi = require('wrap-ansi');

const input = 'The quick brown ' + chalk.red('fox jumped over ') +
	'the lazy ' + chalk.green('dog and then ran away with the unicorn.');

console.log(wrapAnsi(input, 20));
```

<img width="331" src="screenshot.png">

## API

### wrapAnsi(string, columns, options?)

Wrap words to the specified column width.

#### string

Type: `string`

String with ANSI escape codes. Like one styled by [`chalk`](https://github.com/chalk/chalk). Newline characters will be normalized to `\n`.

#### columns

Type: `number`

Number of columns to wrap the text to.

#### options

Type: `object`

##### hard

Type: `boolean`\
Default: `false`

By default the wrap is soft, meaning long words may extend past the column width. Setting this to `true` will make it hard wrap at the column width.

##### wordWrap

Type: `boolean`\
Default: `true`

By default, an attempt is made to split words at spaces, ensuring that they don't extend past the configured columns. If wordWrap is `false`, each column will instead be completely filled splitting words as necessary.

##### trim

Type: `boolean`\
Default: `true`

Whitespace on all lines is removed by default. Set this option to `false` if you don't want to trim.

## Related

- [slice-ansi](https://github.com/chalk/slice-ansi) - Slice a string with ANSI escape codes
- [cli-truncate](https://github.com/sindresorhus/cli-truncate) - Truncate a string to a specific width in the terminal
- [chalk](https://github.com/chalk/chalk) - Terminal str...

---
### Source: ansi-styles

# ansi-styles [![Build Status](https://travis-ci.org/chalk/ansi-styles.svg?branch=master)](https://travis-ci.org/chalk/ansi-styles)

> [ANSI escape codes](https://en.wikipedia.org/wiki/ANSI_escape_code#Colors_and_Styles) for styling strings in the terminal

You probably want the higher-level [chalk](https://github.com/chalk/chalk) module for styling your strings.

<img src="screenshot.svg" width="900">

## Install

```
$ npm install ansi-styles
```

## Usage

```js
const style = require('ansi-styles');

console.log(`${style.green.open}Hello world!${style.green.close}`);


// Color conversion between 16/256/truecolor
// NOTE: If conversion goes to 16 colors or 256 colors, the original color
//       may be degraded to fit that color palette. This means terminals
//       that do not support 16 million colors will best-match the
//       original color.
console.log(style.bgColor.ansi.hsl(120, 80, 72) + 'Hello world!' + style.bgColor.close);
console.log(style.color.ansi256.rgb(199, 20, 250) + 'Hello world!' + style.color.close);
console.log(style.color.ansi16m.hex('#abcdef') + 'Hello world!' + style.color.close);
```

## API

Each style has an `open` and `close` property.

## Styles

### Modifiers

- `reset`
- `bold`
- `dim`
- `italic` *(Not widely supported)*
- `underline`
- `inverse`
- `hidden`
- `strikethrough` *(Not widely supported)*

### Colors

- `black`
- `red`
- `green`
- `yellow`
- `blue`
- `magenta`
- `cyan`
- `white`
- `blackBright` (alias: `gray`, `grey`)
- `redBright`
- `greenBright`
- `yellowBright`
- `blueBright`
- `magentaBright`
- `cyanBright`
- `whiteBright`

### Background colors

- `bgBlack`
- `bgRed`
- `bgGreen`
- `bgYellow`
- `bgBlue`
- `bgMagenta`
- `bgCyan`
- `bgWhite`
- `bgBlackBright` (alias: `bgGray`, `bgGrey`)
- `bgRedBright`
- `bgGreenBright`
- `bgYellowBright`
- `bgBlueBright`
- `bgMagentaBright`
- `bgCyanBright`
- `bgWhiteBright`

## Advanced usage

By default, you get a map of styles, but the styles are also available as groups. They ar...

---
### Source: volkandindar_agartha

# Agartha
###### Payload Injection (LFI, RCE, SQLi, with optional BCheck), Auth Issues (Access Matrix, HTTP 403), Copy as JavaScript, and Bambdas
<hr/>

Agartha, specializes in advance payload generation and access control assessment. It adeptly identifies vulnerabilities related to injection attacks, and authentication/authorization issues. The dynamic payload generator crafts extensive wordlists for various injection vectors, including SQL Injection, Local File Inclusion (LFI), and Remote Code Execution(RCE). Furthermore, the extension constructs a comprehensive user access matrix, revealing potential access violations and privilege escalation paths. It also assists in performing HTTP 403 bypass checks, shedding light on auth misconfigurations. Additionally, it can convert HTTP requests to JavaScript code to help digging up XSS issues more.

In summary:

- **Payload Generator**: It dynamically constructs comprehensive wordlists for injection attacks, incorporating various encoding and escaping characters to enhance the effectiveness of security testing. These wordlists cover critical vulnerabilities such as SQL Injection (SQLi), Local File Inclusion (LFI), Remote Code Execution (RCE), and now also support BCheck syntax for seamless integration with Burp's BCheck framework.
	- **Local File Inclusion, Path Traversal:** It helps identifying vulnerabilities that allow attackers to access files on the server's filesystem.
	- **Remote Code Execution, Command Injection:** It aims to detects potential command injection points, enabling robust testing for code execution vulnerabilities.
	- **SQL Injection:** It assists to uncover SQL Injection vulnerabilities, including Stacked Queries, Boolean-Based, Union-Based, and Time-Based.
- **Auth Matrix**: By constructing a comprehensive access matrix, the tool reveals potential access violations and privilege escalation paths. This feature enhances security posture by addressing authentication and authorization issues. 
	- You ca...

---
### Source: reddelexc_hackerone-reports

Tops of HackerOne reports. All reports' raw info stored in `data.csv`.
Scripts to update this file are written in Python 3 and require `chromedriver` and `Chromium` executables at `PATH`.
Every script contains some info about how it works.
The run order of scripts:

1) `fetcher.py`
1) `uniquer.py`
1) `filler.py`
1) `rater.py`

Tops 100.

- [Top 100 upvoted reports](tops_100/TOP100UPVOTED.md)
- [Top 100 paid reports](tops_100/TOP100PAID.md)

Tops by bug type.

- [Top XSS reports](tops_by_bug_type/TOPXSS.md)
- [Top XXE reports](tops_by_bug_type/TOPXXE.md)
- [Top CSRF reports](tops_by_bug_type/TOPCSRF.md)
- [Top IDOR reports](tops_by_bug_type/TOPIDOR.md)
- [Top RCE reports](tops_by_bug_type/TOPRCE.md)
- [Top SQLi reports](tops_by_bug_type/TOPSQLI.md)
- [Top SSRF reports](tops_by_bug_type/TOPSSRF.md)
- [Top Race Condition reports](tops_by_bug_type/TOPRACECONDITION.md)
- [Top Subdomain Takeover reports](tops_by_bug_type/TOPSUBDOMAINTAKEOVER.md)
- [Top Open Redirect reports](tops_by_bug_type/TOPOPENREDIRECT.md)
- [Top Clickjacking reports](tops_by_bug_type/TOPCLICKJACKING.md)
- [Top DoS reports](tops_by_bug_type/TOPDOS.md)
- [Top OAuth reports](tops_by_bug_type/TOPOAUTH.md)
- [Top Account Takeover reports](tops_by_bug_type/TOPACCOUNTTAKEOVER.md)
- [Top Business Logic reports](tops_by_bug_type/TOPBUSINESSLOGIC.md)
- [Top REST API reports](tops_by_bug_type/TOPAPI.md)
- [Top GraphQL reports](tops_by_bug_type/TOPGRAPHQL.md)
- [Top Information Disclosure reports](tops_by_bug_type/TOPINFODISCLOSURE.md)
- [Top Web Cache reports](tops_by_bug_type/TOPWEBCACHE.md)
- [Top SSTI reports](tops_by_bug_type/TOPSSTI.md)
- [Top Upload reports](tops_by_bug_type/TOPUPLOAD.md)
- [Top HTTP Request Smuggling reports](tops_by_bug_type/TOPREQUESTSMUGGLING.md)
- [Top OpenID reports](tops_by_bug_type/TOPOPENID.md)
- [Top Mobile reports](tops_by_bug_type/TOPMOBILE.md)
- [Top File Reading reports](tops_by_bug_type/TOPFILEREADING.md)
- [Top Authorization Bypass reports](tops_by_bug_type/TOPAUTHORIZATI...

---
### Source: tops_by_bug_type

Top Business Logic reports from HackerOne:

1. [Project Template functionality can be used to copy private project data, such as repository, confidential issues, snippets, and merge requests](https://hackerone.com/reports/689314) to GitLab - 455 upvotes, $12000
2. [Account takeover through the combination of cookie manipulation and XSS](https://hackerone.com/reports/534450) to Superhuman (formerly Grammarly) - 288 upvotes, $0
3. [Ethereum account balance manipulation](https://hackerone.com/reports/300748) to Coinbase - 272 upvotes, $0
4. [SSRF  leaking internal google cloud data through upload function [SSH Keys, etc..]](https://hackerone.com/reports/549882) to Vimeo - 272 upvotes, $0
5. [Account Takeover via Email ID Change and Forgot Password Functionality](https://hackerone.com/reports/1089467) to New Relic - 214 upvotes, $2048
6. [Blind SQL injection and making any profile comments from any users to disappear using "like" function (2 in 1 issues)](https://hackerone.com/reports/363815) to Pornhub - 211 upvotes, $0
7. [OLO Total price manipulation using negative quantities](https://hackerone.com/reports/364843) to Upserve  - 165 upvotes, $0
8. [Abusing "Report as abuse" functionality to delete any user's post.](https://hackerone.com/reports/411075) to Vanilla - 160 upvotes, $300
9. [Server Side Request Forgery (SSRF) in webhook functionality](https://hackerone.com/reports/2301565) to HackerOne - 130 upvotes, $2500
10. [Business Logic Error – Bypass of OTP Verification During Signup on hover.com](https://hackerone.com/reports/3255473) to Tucows (VDP) - 129 upvotes, $0
11. [Exploitable live argument in onClick Function leads to Data Leakage of Inactive/Suspended Products](https://hackerone.com/reports/2295958) to TikTok - 123 upvotes, $0
12. [Unserialize leading to arbitrary PHP function invoke](https://hackerone.com/reports/210741) to Rockstar Games - 118 upvotes, $0
13. [HTTP Request Smuggling in Transform Rules using hexadecimal escape sequences in the concat() f...

---
### Source: tops_by_bug_type

Top GraphQL reports from HackerOne:

1. [Confidential data of users and limited metadata of programs and reports accessible via GraphQL](https://hackerone.com/reports/489146) to HackerOne - 1028 upvotes, $0
2. [Email address of any user can be queried on Report Invitation GraphQL type when username is known](https://hackerone.com/reports/792927) to HackerOne - 668 upvotes, $0
3. [IDOR - Delete all Licenses and certifications from users account using CreateOrUpdateHackerCertification GraphQL query](https://hackerone.com/reports/2122671) to HackerOne - 378 upvotes, $12500
4. [Private list members disclosure via GraphQL](https://hackerone.com/reports/885539) to X / xAI - 343 upvotes, $0
5. [SSRF in graphQL query (pwapi.ex2b.com)](https://hackerone.com/reports/1864188) to EXNESS - 251 upvotes, $3000
6. [Github Apps can use Scoped-User-To-Server Tokens to Obtain Full Access to User's Projects in Project V2 GraphQL api](https://hackerone.com/reports/1711938) to GitHub - 196 upvotes, $0
7. [Disclosure of `payment_transactions` for programs via GraphQL query](https://hackerone.com/reports/707433) to HackerOne - 176 upvotes, $0
8. [IDOR on GraphQL queries BillingDocumentDownload and BillDetails](https://hackerone.com/reports/2207248) to Shopify - 175 upvotes, $5000
9. [GraphQL AdminGenerateSessionPayload is leaked to staff with no permission](https://hackerone.com/reports/898528) to Shopify - 173 upvotes, $0
10. [SQL injection in GraphQL endpoint through embedded_submission_form_uuid parameter](https://hackerone.com/reports/435066) to HackerOne - 172 upvotes, $0
11. [Undocumented `fileCopy` GraphQL API](https://hackerone.com/reports/981472) to Shopify - 153 upvotes, $2000
12. [Team object in GraphQL disclosed private_comment](https://hackerone.com/reports/978143) to HackerOne - 144 upvotes, $2500
13. [Bug in GraphQL and API integration leads to limited user address disclosure](https://hackerone.com/reports/473742) to Starbucks - 143 upvotes, $0
14. [Unauthorized user can obt...

---
### Source: tops_by_bug_type

Top RCE reports from HackerOne:

1. [RCE on Steam Client via buffer overflow in Server Info](https://hackerone.com/reports/470520) to Valve - 1287 upvotes, $0
2. [Potential pre-auth RCE on Twitter VPN](https://hackerone.com/reports/591295) to X / xAI - 1234 upvotes, $20160
3. [RCE via npm misconfig -- installing internal libraries from the public registry](https://hackerone.com/reports/925585) to PayPal - 927 upvotes, $30000
4. [H1514 Remote Code Execution on kitcrm using bulk customer update of Priority Products](https://hackerone.com/reports/422944) to Shopify - 829 upvotes, $0
5. [Remote Code Execution on www.semrush.com/my_reports on Logo upload](https://hackerone.com/reports/403417) to Semrush - 823 upvotes, $0
6. [Git flag injection - local file overwrite to remote code execution](https://hackerone.com/reports/658013) to GitLab - 777 upvotes, $12000
7. [RCE and Complete Server Takeover of http://www.█████.starbucks.com.sg/](https://hackerone.com/reports/502758) to Starbucks - 569 upvotes, $0
8. [Remote Code Execution in Slack desktop apps + bonus](https://hackerone.com/reports/783877) to Slack - 506 upvotes, $0
9. [RCE when removing metadata with ExifTool](https://hackerone.com/reports/1154542) to GitLab - 504 upvotes, $20000
10. [SQL injection on contactws.contact-sys.com in TScenObject action ScenObjects leads to remote code execution](https://hackerone.com/reports/816254) to QIWI - 475 upvotes, $0
11. [RCE via unsafe inline Kramdown options when rendering certain Wiki pages](https://hackerone.com/reports/1125425) to GitLab - 425 upvotes, $20000
12. [Panorama UI XSS leads to Remote Code Execution via Kick/Disconnect Message](https://hackerone.com/reports/631956) to Valve - 417 upvotes, $0
13. [Remote code execution on Basecamp.com](https://hackerone.com/reports/365271) to Basecamp - 415 upvotes, $5000
14. [Multiple bugs leads to RCE on TikTok for Android](https://hackerone.com/reports/1065500) to TikTok - 370 upvotes, $0
15. [RCE via the DecompressedArchiveS...

---
### Source: tops_by_bug_type

Top Upload reports from HackerOne:

1. [Remote Code Execution on www.semrush.com/my_reports on Logo upload](https://hackerone.com/reports/403417) to Semrush - 823 upvotes, $0
2. [Webshell via File Upload on ecjobs.starbucks.com.cn](https://hackerone.com/reports/506646) to Starbucks - 686 upvotes, $0
3. [Blind XSS on image upload](https://hackerone.com/reports/1010466) to CS Money - 444 upvotes, $1000
4. [Unrestricted file upload on [ambassador.mail.ru] ](https://hackerone.com/reports/854032) to Mail.ru - 404 upvotes, $3000
5. [[ RCE ] Through stopping the redirect in /admin/* the attacker able to bypass Authentication And Upload Malicious File](https://hackerone.com/reports/683957) to Mail.ru - 340 upvotes, $0
6. [SSRF  leaking internal google cloud data through upload function [SSH Keys, etc..]](https://hackerone.com/reports/549882) to Vimeo - 272 upvotes, $0
7. [Unrestricted file upload leads to Stored XSS](https://hackerone.com/reports/808862) to Visma Public - 268 upvotes, $250
8. [Arbitrary File Upload to Stored XSS](https://hackerone.com/reports/808821) to Visma Public - 245 upvotes, $250
9. [Unrestricted File Upload Leads to RCE on mobile.starbucks.com.sg](https://hackerone.com/reports/1027822) to Starbucks - 244 upvotes, $0
10. [Admin Management - Login Using Default Password - Leads to Image Upload Backdoor/Shell](https://hackerone.com/reports/699030) to Razer - 199 upvotes, $200
11. [External SSRF and Local File Read via video upload due to vulnerable FFmpeg HLS processing](https://hackerone.com/reports/1062888) to TikTok - 155 upvotes, $2727
12. [Unrestricted file upload in www.semrush.com \> /my_reports/api/v1/upload/image](https://hackerone.com/reports/748903) to Semrush - 131 upvotes, $0
13. [User can upload files even after closing his account](https://hackerone.com/reports/1020371) to Basecamp - 122 upvotes, $0
14. [Any user could upload attachments to pentest scoping form they don't have access to](https://hackerone.com/reports/2450215) to HackerOne...

---
### Source: tops_by_bug_type

Top CSRF reports from HackerOne:

1. [CSRF on connecting Paypal as Payment Provider](https://hackerone.com/reports/807924) to Shopify - 303 upvotes, $0
2. [Account Takeover using Linked Accounts due to lack of CSRF protection](https://hackerone.com/reports/463330) to Rockstar Games - 237 upvotes, $0
3. [Periscope android app deeplink leads to CSRF in follow action](https://hackerone.com/reports/583987) to X / xAI - 223 upvotes, $1540
4. [Chaining Bugs: Leakage of CSRF token which leads to Stored XSS and Account Takeover (xs1.tribalwars.cash)](https://hackerone.com/reports/604120) to InnoGames - 186 upvotes, $1100
5. [Improper CSRF token validation allows attackers to access victim's accounts linked to Hackerone](https://hackerone.com/reports/1727221) to HackerOne - 163 upvotes, $0
6. [Site wide CSRF affecting both job seeker and Employer account on glassdoor.com](https://hackerone.com/reports/790061) to Glassdoor - 162 upvotes, $0
7. [CSRF protection bypass in GitHub Enterprise management console](https://hackerone.com/reports/1497169) to GitHub - 149 upvotes, $10000
8. [Slack integration setup lacks CSRF protection](https://hackerone.com/reports/170552) to HackerOne - 146 upvotes, $2500
9. [CSRF leads to a stored self xss](https://hackerone.com/reports/323005) to Imgur - 143 upvotes, $0
10. [Lack of CSRF header validation at https://g-mail.grammarly.com/profile](https://hackerone.com/reports/629892) to Superhuman (formerly Grammarly) - 136 upvotes, $0
11. [CSRF token validation system is disabled on Stripe Dashboard](https://hackerone.com/reports/1483327) to Stripe - 112 upvotes, $0
12. [Cross-Site Request Forgery ](https://hackerone.com/reports/2041007) to ownCloud - 110 upvotes, $0
13. [Cross-Site Request Forgery (CSRF) vulnerability on API endpoint allows account takeovers](https://hackerone.com/reports/419891) to Khan Academy - 107 upvotes, $0
14. [CSRF Vulnerability on https://signin.rockstargames.com/tpa/facebook/link/](https://hackerone.com/reports/474833) t...

---
### Source: tops_by_bug_type

Top Request Smuggling reports from HackerOne:

1. [Mass account takeovers using HTTP Request Smuggling on https://slackb.com/ to steal session cookies](https://hackerone.com/reports/737140) to Slack - 864 upvotes, $0
2. [Request smuggling on admin-official.line.me could lead to account takeover](https://hackerone.com/reports/740037) to LY Corporation - 563 upvotes, $0
3. [Stealing Zomato X-Access-Token: in Bulk using HTTP Request Smuggling on api.zomato.com](https://hackerone.com/reports/771666) to Eternal - 557 upvotes, $0
4. [Password theft login.newrelic.com via Request Smuggling](https://hackerone.com/reports/498052) to New Relic - 490 upvotes, $3000
5. [HTTP request Smuggling](https://hackerone.com/reports/867952) to Helium - 299 upvotes, $0
6. [HTTP Request Smuggling via HTTP/2](https://hackerone.com/reports/1211724) to Basecamp - 298 upvotes, $7500
7. [HTTP request smuggling (?) canpol.deti.mail.ru](https://hackerone.com/reports/957881) to Mail.ru - 241 upvotes, $5000
8. [HTTP Request Smuggling on https://labs.data.gov](https://hackerone.com/reports/726773) to GSA Bounty - 159 upvotes, $750
9. [HTTP Request Smuggling at app.workbox.dk](https://hackerone.com/reports/919988) to Visma Public - 139 upvotes, $500
10. [HTTP Request Smuggling due to CR-to-Hyphen conversion](https://hackerone.com/reports/922597) to Node.js - 134 upvotes, $0
11. [HTTP Request Smuggling on vpn.lob.com](https://hackerone.com/reports/694604) to Lob - 123 upvotes, $500
12. [HTTP Request Smuggling in Transform Rules using hexadecimal escape sequences in the concat() function](https://hackerone.com/reports/1478633) to Cloudflare Public Bug Bounty - 114 upvotes, $6000
13. [HTTP request smuggling using malformed Transfer-Encoding header](https://hackerone.com/reports/735748) to Node.js - 103 upvotes, $0
14. [Possibility of Request smuggling attack](https://hackerone.com/reports/2280391) to Internet Bug Bounty - 92 upvotes, $4660
15. [CVE-2024-21733 Apache Tomcat HTTP Request Smuggling (Client...

---
### Source: tops_by_bug_type

Top Clickjacking reports from HackerOne:

1. [RCE of Burp  Scanner / Crawler via Clickjacking ](https://hackerone.com/reports/1274695) to PortSwigger Web Security - 170 upvotes, $3000
2. [Twitter Periscope Clickjacking Vulnerability](https://hackerone.com/reports/591432) to X / xAI - 139 upvotes, $1120
3. [Highly wormable clickjacking in player card](https://hackerone.com/reports/85624) to X / xAI - 134 upvotes, $0
4. [Clickjacking on donation page](https://hackerone.com/reports/921709) to WordPress - 89 upvotes, $0
5. [Clickjacking in main domain https://topechelon.com/](https://hackerone.com/reports/2964441) to Top Echelon Software - 79 upvotes, $0
6. [Viral Direct Message Clickjacking via link truncation leading to capture of both Google credentials & installation of malicious 3rd party Twitter App](https://hackerone.com/reports/643274) to X / xAI - 64 upvotes, $0
7. [Sensitive Clickjacking on admin login page.](https://hackerone.com/reports/389145) to Shipt - 55 upvotes, $0
8. [Double Clickjacking Attack on WakaTime OAuth Authorization Flow at https://wakatime.com/oauth/authorize](https://hackerone.com/reports/3287060) to WakaTime - 55 upvotes, $0
9. [Stealing User emails by clickjacking cards.twitter.com/xxx/xxx](https://hackerone.com/reports/154963) to X / xAI - 49 upvotes, $0
10. [Clickjacking vkpay](https://hackerone.com/reports/374817) to VK.com - 44 upvotes, $0
11. [[api.tumblr.com] Exploiting clickjacking vulnerability to trigger self DOM-based XSS](https://hackerone.com/reports/953579) to Automattic - 30 upvotes, $0
12. [URL is vulnerable to clickjacking  https://app.passit.io/](https://hackerone.com/reports/530008) to Passit - 28 upvotes, $0
13. [Clickjacking Vulnerability Can Leads To Delete Developer APP](https://hackerone.com/reports/1416612) to TikTok - 26 upvotes, $500
14. [Clickjacking at ylands.com](https://hackerone.com/reports/405342) to BOHEMIA INTERACTIVE a.s. - 22 upvotes, $80
15. [Clickjacking in the admin page](https://hackerone.com/report...

---
### Source: tops_by_bug_type

Top Race Condition reports from HackerOne:

1. [Race Condition allows to redeem multiple times gift cards which leads to free "money"](https://hackerone.com/reports/759247) to Reverb.com - 303 upvotes, $0
2. [Race condition in performing retest allows duplicated payments](https://hackerone.com/reports/429026) to HackerOne - 237 upvotes, $0
3. [Client-Side Race Condition using Marketo, allows sending user to data-protocol in Safari when form without onSuccess is submitted on www.hackerone.com](https://hackerone.com/reports/381356) to HackerOne - 152 upvotes, $0
4. [Race Condition leads to undeletable group member](https://hackerone.com/reports/604534) to HackerOne - 150 upvotes, $0
5. [Race condition in activating email resulting in infinite amount of diamonds received](https://hackerone.com/reports/509629) to InnoGames - 137 upvotes, $2000
6. [Bypassing HackerOne 2FA due to race condition](https://hackerone.com/reports/2598548) to HackerOne - 132 upvotes, $0
7. [Race Conditions in Popular reports feature.](https://hackerone.com/reports/146845) to HackerOne - 124 upvotes, $0
8. [Race Condition when following a user](https://hackerone.com/reports/927384) to Staging.every.org - 109 upvotes, $0
9. [Race Condition : Exploiting the loyalty claim https://xxx.vendhq.com/loyalty/claim/email/xxxxx url and gain x amount of loyalty bonus/cash](https://hackerone.com/reports/331940) to Vend VDP - 93 upvotes, $0
10. [Race Condition Enables Bypassing Verification Check](https://hackerone.com/reports/2110030) to Tools for Humanity - 92 upvotes, $3000
11. [Race Condition in Flag Submission](https://hackerone.com/reports/454949) to HackerOne - 91 upvotes, $0
12. [Race condition on add 1 free domain](https://hackerone.com/reports/2616045) to Automattic - 89 upvotes, $0
13. [Race condition leads to duplicate payouts](https://hackerone.com/reports/220445) to HackerOne - 72 upvotes, $0
14. [Race condition in joining CTF group](https://hackerone.com/reports/1540969) to HackerOne - 70 upvot...

---
### Source: tops_by_bug_type

Top REST API reports from HackerOne:

1. [Exposed Kubernetes API - RCE/Exposed Creds](https://hackerone.com/reports/455645) to Snapchat - 1181 upvotes, $25000
2. [JumpCloud API Key leaked via Open Github Repository.](https://hackerone.com/reports/716292) to Starbucks - 734 upvotes, $0
3. [Flickr Account Takeover using AWS Cognito API](https://hackerone.com/reports/1342088) to Flickr - 436 upvotes, $0
4. [[Pre-Submission][H1-4420-2019] API access to Phabricator on code.uberinternal.com from leaked certificate in git repo](https://hackerone.com/reports/591813) to Uber - 429 upvotes, $39999
5. [Denial of service to WP-JSON API by cache poisoning the CORS allow origin header](https://hackerone.com/reports/591302) to Automattic - 405 upvotes, $0
6. [Blind SSRF to internal services in matrix preview_link API](https://hackerone.com/reports/1960765) to Reddit - 332 upvotes, $6000
7. [Blind SQLi leading to RCE, from Unauthenticated access to a test API Webservice](https://hackerone.com/reports/592400) to Starbucks - 233 upvotes, $0
8. [Google API key leaked to Public](https://hackerone.com/reports/1065041) to FetLife - 225 upvotes, $0
9. [Github Apps can use Scoped-User-To-Server Tokens to Obtain Full Access to User's Projects in Project V2 GraphQL api](https://hackerone.com/reports/1711938) to GitHub - 196 upvotes, $0
10. [[IDOR] API endpoint leaking sensitive user information](https://hackerone.com/reports/723118) to Razer - 172 upvotes, $375
11. [Unauthorized Access to TikTok Account [Private Videos] via API Endpoint](https://hackerone.com/reports/2868084) to TikTok - 161 upvotes, $0
12. [Undocumented `fileCopy` GraphQL API](https://hackerone.com/reports/981472) to Shopify - 153 upvotes, $2000
13. [Public and secret api key leaked  in JavaScript source](https://hackerone.com/reports/983331) to Stripo Inc - 146 upvotes, $0
14. [Bug in GraphQL and API integration leads to limited user address disclosure](https://hackerone.com/reports/473742) to Starbucks - 143 upvotes, $0
1...

---
### Source: tops_by_bug_type

Top File Reading reports from HackerOne:

1. [HTML-injection in PDF-export leads to LFI](https://hackerone.com/reports/809819) to Visma Public - 330 upvotes, $500
2. [Full read SSRF in www.evernote.com that can leak aws metadata and local file inclusion](https://hackerone.com/reports/1189367) to Evernote - 257 upvotes, $0
3. [Misuse of an authentication cookie combined with a path traversal on app.starbucks.com permitted access to restricted data](https://hackerone.com/reports/876295) to Starbucks - 236 upvotes, $0
4. [Keybase client (Windows 10): Write files anywhere in userland using relative path in "download attachement" feature](https://hackerone.com/reports/713006) to Keybase - 196 upvotes, $5000
5. [Worker container escape lead to arbitrary file reading in host machine [again]](https://hackerone.com/reports/697055) to Semmle - 177 upvotes, $2000
6. [Path traversal in filename in LINE Mac client](https://hackerone.com/reports/727727) to LY Corporation - 173 upvotes, $0
7. [Mozilla VPN Clients: RCE via file write and path traversal](https://hackerone.com/reports/2995025) to Mozilla - 166 upvotes, $6000
8. [XSS Reflected on reddit.com via url path](https://hackerone.com/reports/1051373) to Reddit - 155 upvotes, $0
9. [Path traversal, SSTI and RCE on a MailRu acquisition ](https://hackerone.com/reports/536130) to Mail.ru - 152 upvotes, $2000
10. [[portswigger.net] Path Traversal al /cms/audioitems](https://hackerone.com/reports/2424815) to PortSwigger Web Security - 143 upvotes, $0
11. [Path traversal, to RCE](https://hackerone.com/reports/733072) to GitLab - 140 upvotes, $12000
12. [Directory Traversal in uftpd 2.6-2.10](https://hackerone.com/reports/694141) to ██████ - 136 upvotes, $0
13. [Unauthenticated LFI revealing log information](https://hackerone.com/reports/272578) to Slack - 122 upvotes, $0
14. [Wordpress unzip_file path traversal](https://hackerone.com/reports/205481) to WordPress - 118 upvotes, $0
15. [Path Traversal Vulnerability in Lila Project](ht...

---
### Source: tops_by_bug_type

Top MFA reports from HackerOne:

1. [2FA bypass by sending blank code](https://hackerone.com/reports/897385) to Glassdoor - 303 upvotes, $0
2. [Hacker can bypass 2FA requirement and reporter blacklist through embedded submission form](https://hackerone.com/reports/418767) to HackerOne - 203 upvotes, $10000
3. [2FA Bypass leads to  impersonation of legimate users](https://hackerone.com/reports/2885636) to Drugs.com - 203 upvotes, $0
4. [TikTok 2FA Bypass](https://hackerone.com/reports/1247108) to TikTok - 189 upvotes, $1564
5. [Previously created sessions continue being valid after MFA activation](https://hackerone.com/reports/667739) to Superhuman (formerly Grammarly) - 172 upvotes, $0
6. [Enable 2FA without verifying the email](https://hackerone.com/reports/649533) to Moneybird - 144 upvotes, $0
7. [Bypassing HackerOne 2FA due to race condition](https://hackerone.com/reports/2598548) to HackerOne - 132 upvotes, $0
8. [Password not checked when disabling 2FA on HackerOne](https://hackerone.com/reports/587910) to HackerOne - 92 upvotes, $0
9. [2FA requirement bypass when inviting team members](https://hackerone.com/reports/3356149) to Omise - 92 upvotes, $0
10. [Account takeover w/o interaction for a user that doesn't have 2fa enabled via 2fa linking and improper auth at /api/2fa/verify](https://hackerone.com/reports/810880) to Helium - 89 upvotes, $100
11. [Session Doesn't expire after 2fa and also other session can change passsword ](https://hackerone.com/reports/2234736) to SideFX - 85 upvotes, $300
12. [2FA bypass possible on https://authsvc.singlestore.com](https://hackerone.com/reports/3329361) to SingleStore - 84 upvotes, $0
13. [“email” MFA mode allows bypassing MFA from victim’s device when the device trust is not expired](https://hackerone.com/reports/665722) to Superhuman (formerly Grammarly) - 82 upvotes, $2500
14. [Information disclosure -\> 2fa bypass -\> POST exploitation ](https://hackerone.com/reports/1276373) to Algolia - 75 upvotes, $0
15. [2FA doe...

---
### Source: tops_by_bug_type

Top Account Takeover reports from HackerOne:

1. [Account takeover via leaked session cookie](https://hackerone.com/reports/745324) to HackerOne - 1620 upvotes, $20000
2. [Account Takeover via Password Reset without user interactions](https://hackerone.com/reports/2293343) to GitLab - 901 upvotes, $35000
3. [Mass account takeovers using HTTP Request Smuggling on https://slackb.com/ to steal session cookies](https://hackerone.com/reports/737140) to Slack - 864 upvotes, $0
4. [Bypassing Digits origin validation which leads to account takeover](https://hackerone.com/reports/129873) to X / xAI - 614 upvotes, $0
5. [Request smuggling on admin-official.line.me could lead to account takeover](https://hackerone.com/reports/740037) to LY Corporation - 563 upvotes, $0
6. [Flickr Account Takeover using AWS Cognito API](https://hackerone.com/reports/1342088) to Flickr - 436 upvotes, $0
7. [Full account takeover](https://hackerone.com/reports/314808) to Reverb.com - 409 upvotes, $0
8. [Account Takeover worki.ru](https://hackerone.com/reports/744662) to Mail.ru - 391 upvotes, $1700
9. [CVE-2019-5765: 1-click HackerOne account takeover on all Android devices](https://hackerone.com/reports/563870) to Chrome - 375 upvotes, $0
10. [[CSRF] TikTok Careers Portal Account Takeover](https://hackerone.com/reports/1010522) to TikTok - 365 upvotes, $0
11. [Account TakeOver at my.33slona.ru](https://hackerone.com/reports/773519) to Mail.ru - 359 upvotes, $1700
12. [[cs.money] Open Redirect Leads to Account Takeover](https://hackerone.com/reports/905607) to CS Money - 355 upvotes, $0
13. [yelp.com XSS ATO (via login keylogger, link Google account)](https://hackerone.com/reports/2010530) to Yelp - 321 upvotes, $0
14. [Change any Uber user's password through /rt/users/passwordless-signup - Account Takeover (critical)](https://hackerone.com/reports/143717) to Uber - 308 upvotes, $0
15. [Account takeover through the combination of cookie manipulation and XSS](https://hackerone.com/reports/534450) ...

---
### Source: tops_by_bug_type

Top Authentication reports from HackerOne:

1. [Potential pre-auth RCE on Twitter VPN](https://hackerone.com/reports/591295) to X / xAI - 1234 upvotes, $20160
2. [Improper Authentication - any user can login as other user with otp/logout & otp/login](https://hackerone.com/reports/921780) to Snapchat - 962 upvotes, $0
3. [Subdomain Takeover to Authentication bypass ](https://hackerone.com/reports/335330) to Roblox - 776 upvotes, $0
4. [[ RCE ] Through stopping the redirect in /admin/* the attacker able to bypass Authentication And Upload Malicious File](https://hackerone.com/reports/683957) to Mail.ru - 340 upvotes, $0
5. [Shopify admin authentication bypass using partners.shopify.com](https://hackerone.com/reports/270981) to Shopify - 308 upvotes, $0
6. [Bypass Password Authentication for updating email and phone number - Security Vulnerability](https://hackerone.com/reports/770504) to X / xAI - 285 upvotes, $0
7. [Misuse of an authentication cookie combined with a path traversal on app.starbucks.com permitted access to restricted data](https://hackerone.com/reports/876295) to Starbucks - 236 upvotes, $0
8. [Spring Actuator endpoints publicly available and broken authentication](https://hackerone.com/reports/838635) to LY Corporation - 232 upvotes, $12500
9. [1 Click Account Takeover via Auth Token Theft on marketing.hostinger.com](https://hackerone.com/reports/3081691) to hostinger  - 207 upvotes, $0
10. [Through blocking the redirect in /* the attacker able to bypass Authentication To see Sensitive Data sush as Game Keys , Emails ,..](https://hackerone.com/reports/736273) to Razer - 196 upvotes, $1000
11. [Authentication bypass on auth.uber.com via subdomain takeover of saostatic.uber.com](https://hackerone.com/reports/219205) to Uber - 181 upvotes, $0
12. [Authentication bypass on gist.github.com through SSH Certificates](https://hackerone.com/reports/1901040) to GitHub - 176 upvotes, $10000
13. [Account Takeover via Authentication Bypass in TikTok Account Recove...

---
### Source: tops_by_bug_type

Top Mobile reports from HackerOne:

1. [CVE-2019-5765: 1-click HackerOne account takeover on all Android devices](https://hackerone.com/reports/563870) to Chrome - 375 upvotes, $0
2. [Multiple bugs leads to RCE on TikTok for Android](https://hackerone.com/reports/1065500) to TikTok - 370 upvotes, $0
3. [AWS bucket leading to iOS test build code and configuration exposure](https://hackerone.com/reports/404822) to Slack - 321 upvotes, $1500
4. [[Razer Pay  Mobile App] Broken access control allowing other user's bank account to be deleted](https://hackerone.com/reports/757095) to Razer - 311 upvotes, $1000
5. [Golden techniques to bypass host validations in Android apps](https://hackerone.com/reports/431002) to ██████ - 278 upvotes, $0
6. [Periscope android app deeplink leads to CSRF in follow action](https://hackerone.com/reports/583987) to X / xAI - 223 upvotes, $1540
7. [read new emails from any inbox IOS APP in notification center](https://hackerone.com/reports/977212) to Mail.ru - 186 upvotes, $10000
8. [url that twitter mobile site can not load](https://hackerone.com/reports/500686) to X / xAI - 141 upvotes, $1120
9. [XSS via message subject - mobile application](https://hackerone.com/reports/368912) to Mail.ru - 139 upvotes, $1000
10. [Changing email address on Twitter for Android unsets "Protect your Tweets"](https://hackerone.com/reports/472013) to X / xAI - 118 upvotes, $2940
11. [Possible to steal any protected files on Android](https://hackerone.com/reports/377107) to ownCloud - 114 upvotes, $750
12. [Disclosure of all uploads to Cloudinary via hardcoded api secret in Android app](https://hackerone.com/reports/351555) to Reverb.com - 92 upvotes, $0
13. [Bypass of biometrics security functionality is possible in Android application (com.shopify.mobile)](https://hackerone.com/reports/637194) to Shopify - 88 upvotes, $500
14. [Ability to Add and Verify Uncontrolled Mobile Numbers Leading to Account Takeover (ATO)](https://hackerone.com/reports/2762462) to MTN ...

---
### Source: tops_by_bug_type

Top DoS reports from HackerOne:

1. [DoS on PayPal via web cache poisoning](https://hackerone.com/reports/622122) to PayPal - 848 upvotes, $9700
2. [profile-picture name parameter with large value lead to DoS for other users and programs on the platform](https://hackerone.com/reports/764434) to HackerOne - 474 upvotes, $0
3. [Denial of service to WP-JSON API by cache poisoning the CORS allow origin header](https://hackerone.com/reports/591302) to Automattic - 405 upvotes, $0
4. [DoS Vulnerability via Cache Poisoning on cdn.shopify.com and shopify-assets.shopifycdn.com](https://hackerone.com/reports/1695604) to Shopify - 254 upvotes, $3800
5. [Denial of service via cache poisoning](https://hackerone.com/reports/409370) to HackerOne - 252 upvotes, $2500
6. [Ability to DOS any organization's SSO and open up the door to account takeovers](https://hackerone.com/reports/976603) to Superhuman (formerly Grammarly) - 251 upvotes, $10500
7. [Uploading large payload on domain instructions causes server-side DoS](https://hackerone.com/reports/887321) to HackerOne - 205 upvotes, $2500
8. [xmlrpc.php FILE IS enable it will used for Bruteforce attack and Denial of Service(DoS)](https://hackerone.com/reports/752073) to Nord Security - 162 upvotes, $0
9. [Node disk DOS by writing to container /etc/hosts](https://hackerone.com/reports/867699) to Kubernetes - 161 upvotes, $1000
10. [DoS on the Issue page by exploiting Mermaid.](https://hackerone.com/reports/470067) to GitLab - 144 upvotes, $3000
11. [character limitation bypass can lead to DoS on Twitter App and 500 Internal Server Error](https://hackerone.com/reports/819088) to X / xAI - 140 upvotes, $0
12. [a very long name in hey.com can prevent anyone from accessing their contacts and probably can cause denial of service](https://hackerone.com/reports/1018037) to Basecamp - 131 upvotes, $1000
13. [Permanent DoS with one click.](https://hackerone.com/reports/975827) to Automattic - 127 upvotes, $0
14. [DOS of RSKJ server](https://h...

---
### Source: tops_by_bug_type

Top Subdomain Takeover reports from HackerOne:

1. [Subdomain Takeover to Authentication bypass ](https://hackerone.com/reports/335330) to Roblox - 776 upvotes, $0
2. [Subdomain takeover of datacafe-cert.starbucks.com](https://hackerone.com/reports/665398) to Starbucks - 310 upvotes, $0
3. [Authentication bypass on auth.uber.com via subdomain takeover of saostatic.uber.com](https://hackerone.com/reports/219205) to Uber - 181 upvotes, $0
4. [Subdomain takeover of storybook.lystit.com](https://hackerone.com/reports/779442) to Lyst - 162 upvotes, $1000
5. [Hacker.One Subdomain Takeover](https://hackerone.com/reports/159156) to HackerOne - 154 upvotes, $0
6. [ Subdomain Takeover Via Insecure CloudFront Distribution cdn.grab.com](https://hackerone.com/reports/352869) to Grab - 140 upvotes, $1000
7. [Subdomain takeover at info.hacker.one](https://hackerone.com/reports/202767) to HackerOne - 134 upvotes, $0
8. [Multiple Subdomain Takeovers: fly.staging.shipt.com, fly.us-west-2.staging.shipt.com, fly.us-east-1.staging.shipt.com](https://hackerone.com/reports/576857) to Shipt - 128 upvotes, $0
9. [Subdomain takeover of mydailydev.starbucks.com](https://hackerone.com/reports/570651) to Starbucks - 122 upvotes, $0
10. [Subdomain takeover of d02-1-ag.productioncontroller.starbucks.com](https://hackerone.com/reports/661751) to Starbucks - 122 upvotes, $0
11. [Subdomain takeover on http://fastly.sc-cdn.net/](https://hackerone.com/reports/154425) to Snapchat - 113 upvotes, $3000
12. [Subdomain takeover on svcgatewayus.starbucks.com](https://hackerone.com/reports/325336) to Starbucks - 109 upvotes, $0
13. [Subdomain takeover on happymondays.starbucks.com due to non-used AWS S3 DNS record](https://hackerone.com/reports/186766) to Starbucks - 105 upvotes, $0
14. [Subdomain takeover on usclsapipma.cv.ford.com](https://hackerone.com/reports/484420) to Ford - 104 upvotes, $0
15. [Subdomain takeover of fr1.vpn.zomans.com](https://hackerone.com/reports/1182864) to Eternal - 96 upvotes, $3...

---
### Source: tops_by_bug_type

Top Open Redirect reports from HackerOne:

1. [[cs.money] Open Redirect Leads to Account Takeover](https://hackerone.com/reports/905607) to CS Money - 355 upvotes, $0
2. [XSS and Open Redirect on MoPub Login](https://hackerone.com/reports/683298) to X / xAI - 247 upvotes, $1540
3. [Open Redirect in secure.showmax.com](https://hackerone.com/reports/749338) to Showmax - 225 upvotes, $550
4. [Open redirect at https://inventory.upserve.com/http://google.com/](https://hackerone.com/reports/469803) to Upserve  - 177 upvotes, $1200
5. [Open Redirect in Logout & Login](https://hackerone.com/reports/1788006) to Expedia Group Bug Bounty - 168 upvotes, $1000
6. [Open redirect due to scanning QR code via brave browser](https://hackerone.com/reports/1946534) to Brave Software - 145 upvotes, $0
7. [Open Redirect on central.uber.com allows for account takeover](https://hackerone.com/reports/206591) to Uber - 141 upvotes, $0
8. [Open redirect](https://hackerone.com/reports/2957962) to XVIDEOS - 137 upvotes, $0
9. [CRLF to XSS & Open Redirection](https://hackerone.com/reports/2012519) to TikTok - 95 upvotes, $0
10. [Twitter lite(Android): Vulnerable to local file steal, Javascript injection, Open redirect ](https://hackerone.com/reports/499348) to X / xAI - 93 upvotes, $0
11. [Open redirect vulnerability](https://hackerone.com/reports/380760) to Rockstar Games - 83 upvotes, $250
12. [Open redirect](https://hackerone.com/reports/753399) to Nord Security - 81 upvotes, $0
13. [Open Redirect on ███████](https://hackerone.com/reports/2265413) to Fastly VDP - 74 upvotes, $0
14. [Open Redirect](https://hackerone.com/reports/1213580) to Affirm - 73 upvotes, $250
15. [[dev.twitter.com] XSS and Open Redirect](https://hackerone.com/reports/260744) to X / xAI - 72 upvotes, $1120
16. [open redirected by host header](https://hackerone.com/reports/2828499) to Localize - 72 upvotes, $0
17. [Open Redirect](https://hackerone.com/reports/504751) to Omise - 71 upvotes, $100
18. [Chained open redirects ...

---
### Source: tops_by_bug_type

Top XXE reports from HackerOne:

1. [XXE at ecjobs.starbucks.com.cn/retail/hxpublic_v6/hxdynamicpage6.aspx](https://hackerone.com/reports/500515) to Starbucks - 318 upvotes, $0
2. [XXE on pulse.mail.ru](https://hackerone.com/reports/505947) to Mail.ru - 264 upvotes, $6000
3. [XXE on sms-be-vip.twitter.com in SXMP Processor](https://hackerone.com/reports/248668) to X / xAI - 258 upvotes, $0
4. [XXE on https://duckduckgo.com](https://hackerone.com/reports/483774) to DuckDuckGo - 217 upvotes, $0
5. [Phone Call to XXE via Interactive Voice Response](https://hackerone.com/reports/395296) to ██████ - 172 upvotes, $0
6. [Partial bypass of #483774 with Blind XXE on https://duckduckgo.com](https://hackerone.com/reports/486732) to DuckDuckGo - 158 upvotes, $0
7. [Multiple endpoints are vulnerable to XML External Entity injection (XXE) ](https://hackerone.com/reports/72272) to Pornhub - 138 upvotes, $2500
8. [XXE through injection of a payload in the XMP metadata of a JPEG file](https://hackerone.com/reports/836877) to Informatica - 137 upvotes, $0
9. [XXE in Site Audit function exposing file and directory contents](https://hackerone.com/reports/312543) to Semrush - 112 upvotes, $0
10. [XXE Injection through SVG image upload leads to SSRF](https://hackerone.com/reports/897244) to Zivver - 112 upvotes, $0
11. [XXE in DoD website that may lead to RCE](https://hackerone.com/reports/227880) to U.S. Dept Of Defense - 96 upvotes, $0
12. [[RCE] Unserialize to XXE - file disclosure on ams.upload.pornhub.com](https://hackerone.com/reports/142562) to Pornhub - 90 upvotes, $0
13. [Blind XXE via Powerpoint files](https://hackerone.com/reports/334488) to Open-Xchange - 86 upvotes, $2000
14. [LFI and SSRF via XXE in emblem editor](https://hackerone.com/reports/347139) to Rockstar Games - 78 upvotes, $1500
15. [blind XXE in autodiscover parser](https://hackerone.com/reports/315837) to Mail.ru - 70 upvotes, $0
16. [Blind OOB XXE At "http://ubermovement.com/"](https://hackerone.com/reports/154...

---
### Source: tops_by_bug_type

Top Information Disclosure reports from HackerOne:

1. [Sensitive user information disclosure at bonjour.uber.com/marketplace/_rpc via the 'userUuid' parameter](https://hackerone.com/reports/542340) to Uber - 641 upvotes, $0
2. [[Grab Android/iOS] Insecure deeplink leads to sensitive information disclosure](https://hackerone.com/reports/401793) to Grab - 543 upvotes, $0
3. [Web cache poisoning attack leads to user information and more](https://hackerone.com/reports/492841) to Postmates - 343 upvotes, $500
4. [Information Disclosure in /skills call](https://hackerone.com/reports/188719) to HackerOne - 283 upvotes, $10000
5. [sdrc.starbucks.com - Information Disclosure via unsecured attachment directory](https://hackerone.com/reports/769016) to Starbucks - 197 upvotes, $0
6. [Unauthenticated access to sensitive user information](https://hackerone.com/reports/702677) to Razer - 184 upvotes, $500
7. [Information Disclosure through Sentry Instance ███████](https://hackerone.com/reports/697512) to Eternal - 176 upvotes, $750
8. [[IDOR] API endpoint leaking sensitive user information](https://hackerone.com/reports/723118) to Razer - 172 upvotes, $375
9. [Information disclosure with sensitive data](https://hackerone.com/reports/703600) to Mail.ru - 156 upvotes, $1500
10. [Information disclosure via a misconfigured third-party product](https://hackerone.com/reports/739251) to Algolia - 155 upvotes, $0
11. [information disclosure of secret_key_base via encoding charcters](https://hackerone.com/reports/460545) to GitLab - 145 upvotes, $3500
12. [[c-api.city-mobil.ru] Client authentication bypass leads to information disclosure](https://hackerone.com/reports/772118) to Mail.ru - 143 upvotes, $0
13. [[Information Disclosure] Amazon S3 Bucket of Shopify Ping (iOS) have public access of other users image](https://hackerone.com/reports/1021906) to Shopify - 133 upvotes, $2900
14. [IDOR at mtnmobad.mtnbusiness.com.ng leads to PII leakage. ](https://hackerone.com/reports/1773609) to ...

---
### Source: tops_100

Top 100 paid reports from HackerOne:

1. [Github access token exposure](https://hackerone.com/reports/1087489) to Shopify - $50000, 1498 upvotes
2. [[Pre-Submission][H1-4420-2019] API access to Phabricator on code.uberinternal.com from leaked certificate in git repo](https://hackerone.com/reports/591813) to Uber - $39999, 429 upvotes
3. [Account Takeover via Password Reset without user interactions](https://hackerone.com/reports/2293343) to GitLab - $35000, 901 upvotes
4. [Незащищённый экземпляр Zeppelin ](https://hackerone.com/reports/992564) to Mail.ru - $35000, 169 upvotes
5. [Remote Command Execution via Github import](https://hackerone.com/reports/1679624) to GitLab - $33510, 378 upvotes
6. [RCE via the DecompressedArchiveSizeValidator and Project BulkImports (behind feature flag)](https://hackerone.com/reports/1609965) to GitLab - $33510, 367 upvotes
7. [RCE via npm misconfig -- installing internal libraries from the public registry](https://hackerone.com/reports/925585) to PayPal - $30000, 927 upvotes
8. [Arbitrary file read  via the bulk imports UploadsPipeline](https://hackerone.com/reports/1439593) to GitLab - $29000, 321 upvotes
9. [Exposed Kubernetes API - RCE/Exposed Creds](https://hackerone.com/reports/455645) to Snapchat - $25000, 1181 upvotes
10. [The /reports/:id.json endpoint discloses potentially sensitive user attributes when reporter summary is present](https://hackerone.com/reports/3000510) to HackerOne - $25000, 612 upvotes
11. [SQL Injection in report_xml.php through countryFilter[] parameter](https://hackerone.com/reports/383127) to Valve - $25000, 398 upvotes
12. [Disclosing  PolicyPageAssetGroup in Private Programs via /graphql `gid://hackerone/PolicyPageAssetGroupsIndex::PolicyPageAssetGroup/{id}`](https://hackerone.com/reports/1618347) to HackerOne - $25000, 275 upvotes
13. [RepositoryPipeline allows importing of local git repos](https://hackerone.com/reports/1685822) to GitLab - $22300, 81 upvotes
14. [access list owner can escalate his...

---
### Source: tops_100

Top 100 upvoted reports from HackerOne:

1. [Takeover an account that doesn't have a Shopify ID and more](https://hackerone.com/reports/867513) to Shopify - 2982 upvotes, $0
2. [Bypass for #488147 enables stored XSS on https://paypal.com/signin again](https://hackerone.com/reports/510152) to PayPal - 2671 upvotes, $20000
3. [Email Confirmation Bypass in myshop.myshopify.com that Leads to Full Privilege Escalation to Any Shop Owner by Taking Advantage of the Shopify SSO](https://hackerone.com/reports/791775) to Shopify - 1907 upvotes, $0
4. [Account takeover via leaked session cookie](https://hackerone.com/reports/745324) to HackerOne - 1620 upvotes, $20000
5. [Github access token exposure](https://hackerone.com/reports/1087489) to Shopify - 1498 upvotes, $50000
6. [Arbitrary file read via the UploadsRewriter when moving and issue](https://hackerone.com/reports/827052) to GitLab - 1495 upvotes, $20000
7. [Token leak in security challenge flow allows retrieving victim's PayPal email and plain text password](https://hackerone.com/reports/739737) to PayPal - 1402 upvotes, $15300
8. [RCE on Steam Client via buffer overflow in Server Info](https://hackerone.com/reports/470520) to Valve - 1287 upvotes, $0
9. [Potential pre-auth RCE on Twitter VPN](https://hackerone.com/reports/591295) to X / xAI - 1234 upvotes, $20160
10. [Exposed Kubernetes API - RCE/Exposed Creds](https://hackerone.com/reports/455645) to Snapchat - 1181 upvotes, $25000
11. [Confidential data of users and limited metadata of programs and reports accessible via GraphQL](https://hackerone.com/reports/489146) to HackerOne - 1028 upvotes, $0
12. [Improper Authentication - any user can login as other user with otp/logout & otp/login](https://hackerone.com/reports/921780) to Snapchat - 962 upvotes, $0
13. [RCE via npm misconfig -- installing internal libraries from the public registry](https://hackerone.com/reports/925585) to PayPal - 927 upvotes, $30000
14. [Account Takeover via Password Reset without user int...

---
### Source: tops_by_program

Top reports from TikTok program at HackerOne:

1. [Cross-Site-Scripting on www.tiktok.com and m.tiktok.com leading to Data Exfiltration](https://hackerone.com/reports/968082) to TikTok - 467 upvotes, $0
2. [Multiple bugs leads to RCE on TikTok for Android](https://hackerone.com/reports/1065500) to TikTok - 370 upvotes, $0
3. [[CSRF] TikTok Careers Portal Account Takeover](https://hackerone.com/reports/1010522) to TikTok - 365 upvotes, $0
4. [Reflected XSS in TikTok endpoints](https://hackerone.com/reports/1350887) to TikTok - 355 upvotes, $0
5. [RCE on TikTok Ads Portal](https://hackerone.com/reports/1024575) to TikTok - 309 upvotes, $0
6. [Stored-XSS-ads.tiktok.com](https://hackerone.com/reports/2306491) to TikTok - 309 upvotes, $0
7. [Incorrect authorization to the intelbot service leading to ticket information](https://hackerone.com/reports/1328546) to TikTok - 216 upvotes, $15000
8. [IDOR delete any Tickets on ads.tiktok.com](https://hackerone.com/reports/1475520) to TikTok - 214 upvotes, $0
9. [Stored XSS on TikTok Ads](https://hackerone.com/reports/1504202) to TikTok - 200 upvotes, $2500
10. [Blocked user can see live video](https://hackerone.com/reports/1067967) to TikTok - 197 upvotes, $418
11. [Reflected XSS on Pangle Endpoint ](https://hackerone.com/reports/2352968) to TikTok - 192 upvotes, $5000
12. [TikTok 2FA Bypass](https://hackerone.com/reports/1247108) to TikTok - 189 upvotes, $1564
13. [Account Takeover via Authentication Bypass in TikTok Account Recovery](https://hackerone.com/reports/2443228) to TikTok - 164 upvotes, $12000
14. [Unauthorized Access to TikTok Account [Private Videos] via API Endpoint](https://hackerone.com/reports/2868084) to TikTok - 161 upvotes, $0
15. [External SSRF and Local File Read via video upload due to vulnerable FFmpeg HLS processing](https://hackerone.com/reports/1062888) to TikTok - 155 upvotes, $2727
16. [HTML Injection on TikTok Ads](https://hackerone.com/reports/2299529) to TikTok - 152 upvotes, $250
17. [DOM XSS in...

---
### Source: tops_by_program

[Back](../README.md)

Top reports from Razer program at HackerOne:

1. [🐞 OS Command Injection at https://sea-web.gold.razer.com/lab/ws-lookup via IP parameter](https://hackerone.com/reports/821962) to Razer - 676 upvotes, $2000
2. [🐞 OS Command Injection at https://sea-web.gold.razer.com/lab/ws-lookup via IP parameter](https://hackerone.com/reports/821962) to Razer - 676 upvotes, $2000
3. [SQL injection at https://sea-web.gold.razer.com/ajax-get-status.php via txid parameter](https://hackerone.com/reports/819738) to Razer - 580 upvotes, $2000
4. [SQL Injection in https://api-my.pay.razer.com/inviteFriend/getInviteHistoryLog](https://hackerone.com/reports/811111) to Razer - 528 upvotes, $2000
5. [OTP token bypass in accessing user settings](https://hackerone.com/reports/699082) to Razer - 339 upvotes, $1000
6. [[Razer Pay  Mobile App] Broken access control allowing other user's bank account to be deleted](https://hackerone.com/reports/757095) to Razer - 311 upvotes, $1000
7. [[Razer Pay  Mobile App] Broken access control allowing other user's bank account to be deleted](https://hackerone.com/reports/757095) to Razer - 311 upvotes, $1000
8. [Reflected XSS at https://pay.gold.razer.com escalated to account takeover](https://hackerone.com/reports/723060) to Razer - 287 upvotes, $750
9. [SQL Injection at https://sea-web.gold.razer.com/lab/cash-card-incomplete-translog-resend via period-hour Parameter](https://hackerone.com/reports/781205) to Razer - 240 upvotes, $2000
10. [[api.easy2pay.co]  SQL Injection at fortumo via TransID parameter [Bypassing Signature Validation🔥]](https://hackerone.com/reports/894325) to Razer - 232 upvotes, $4000
11. [[api.easy2pay.co]  SQL Injection at fortumo via TransID parameter [Bypassing Signature Validation🔥]](https://hackerone.com/reports/894325) to Razer - 232 upvotes, $4000
12. [Admin Management - Login Using Default Password - Leads to Image Upload Backdoor/Shell](https://hackerone.com/reports/699030) to Razer - 199 upvotes, $200
13....

---
### Source: tops_by_program

Top reports from ownCloud program at HackerOne:

1. [Possible to steal any protected files on Android](https://hackerone.com/reports/377107) to ownCloud - 114 upvotes, $750
2. [Cross-Site Request Forgery ](https://hackerone.com/reports/2041007) to ownCloud - 110 upvotes, $0
3. [Authentication Bypass with usage of PreSignedURL](https://hackerone.com/reports/2337427) to ownCloud - 40 upvotes, $2000
4. [Federated share permissions can be increased by recipient](https://hackerone.com/reports/1990443) to ownCloud - 29 upvotes, $500
5. [Banner Grabbing - Apache Server Version Disclousure](https://hackerone.com/reports/269467) to ownCloud - 19 upvotes, $0
6. [Arbitrary Code Injection in ownCloud’s Windows Client](https://hackerone.com/reports/155657) to ownCloud - 16 upvotes, $0
7. [Remote Code Execution through Deserialization Attack in OwnBackup app.](https://hackerone.com/reports/562335) to ownCloud - 16 upvotes, $0
8. [GitHub Security Lab (GHSL) Vulnerability Report: Insufficient path validation in ReceiveExternalFilesActivity.java (GHSL-2022-060)](https://hackerone.com/reports/1650270) to ownCloud - 14 upvotes, $50
9. [Remote Code Execution through "Files_antivirus" plugin](https://hackerone.com/reports/903872) to ownCloud - 14 upvotes, $0
10. [GitHub Security Lab (GHSL) Vulnerability Report: SQLInjection in FileContentProvider.kt (GHSL-2022-059)](https://hackerone.com/reports/1650264) to ownCloud - 12 upvotes, $300
11. [Theft of protected files on Android](https://hackerone.com/reports/1454002) to ownCloud - 11 upvotes, $50
12. [Protocol Smuggling over LDAP password field](https://hackerone.com/reports/1054282) to ownCloud - 11 upvotes, $0
13. [RCE in ci.owncloud.com / ci.owncloud.org](https://hackerone.com/reports/98559) to ownCloud - 10 upvotes, $0
14. [SMB User Authentication Bypass and Persistence](https://hackerone.com/reports/148151) to ownCloud - 10 upvotes, $0
15. [User Information Disclosure via REST API](https://hackerone.com/reports/197786) to ownCloud - 1...

---
### Source: tops_by_program

Top reports from h1-ctf program at HackerOne:

1. [How The Hackers Saved Christmas](https://hackerone.com/reports/1069335) to h1-ctf - 179 upvotes, $0
2. [[H1-415 2020] CTF Writeup](https://hackerone.com/reports/776634) to h1-ctf - 107 upvotes, $0
3. [[h1-415 2020] Spent a week and failed at solving the last step.](https://hackerone.com/reports/781265) to h1-ctf - 98 upvotes, $0
4. [[H1-2006 2020] I successfully solved it!](https://hackerone.com/reports/887818) to h1-ctf - 64 upvotes, $0
5. [[h1-415 2020] Multiple vulnerabilities leading to leaking of secret user files](https://hackerone.com/reports/780036) to h1-ctf - 56 upvotes, $0
6. [12 Days of Hacky Holidays write-up, but as a text-based RPG?](https://hackerone.com/reports/1066851) to h1-ctf - 44 upvotes, $0
7. [[H1-2006 2020]  Connecting the dots to send hackers their Bug Bounty](https://hackerone.com/reports/889886) to h1-ctf - 30 upvotes, $0
8. [[H1-2006 2020] I made the CEO's bounty payment!](https://hackerone.com/reports/887816) to h1-ctf - 28 upvotes, $0
9. [H1-CTF 100k Solution - Congratz on the 100k Rep todayisnew](https://hackerone.com/reports/1216408) to h1-ctf - 25 upvotes, $0
10. [[H1-2006 2020] Bypassing access control checks by modifying the URL, internal application state, or the HTML page, or using a custom API attack tool](https://hackerone.com/reports/895172) to h1-ctf - 23 upvotes, $0
11. [[H1-2006 2020] H1-2006 CTF Writeup](https://hackerone.com/reports/887611) to h1-ctf - 22 upvotes, $0
12. [[h1-415 2020] I got the flag](https://hackerone.com/reports/777099) to h1-ctf - 20 upvotes, $0
13. [Saving Christmas from Grinchy Gods](https://hackerone.com/reports/1434017) to h1-ctf - 19 upvotes, $0
14. [[h1-415 2020] I found Joberts missing file!](https://hackerone.com/reports/780676) to h1-ctf - 18 upvotes, $0
15. [[h1-415 2020] Multiple chained vulnerabilities lead to leaking secret document](https://hackerone.com/reports/777241) to h1-ctf - 18 upvotes, $0
16. [[H1-2006 2020] Flag for H1-CTF](http...

---
### Source: tops_by_program

Top reports from Legal Robot program at HackerOne:

1. [Remote Code Execution (upload)](https://hackerone.com/reports/116575) to Legal Robot - 60 upvotes, $0
2. [Subdomain takeover at api.legalrobot.com due to non-used domain in Modulus.io.](https://hackerone.com/reports/148770) to Legal Robot - 33 upvotes, $0
3. [Big XSS vulnerability!](https://hackerone.com/reports/216330) to Legal Robot - 31 upvotes, $0
4. [Privilege Escalation to Admin-level Account](https://hackerone.com/reports/261285) to Legal Robot - 25 upvotes, $0
5. [Bypass 8 chars password complexity with 6 chars only due to insecure password reset functionaliy](https://hackerone.com/reports/173195) to Legal Robot - 21 upvotes, $0
6. [Intercom chat session information persists after logout](https://hackerone.com/reports/249798) to Legal Robot - 20 upvotes, $0
7. [AWS hosting bucket for Legal Robots set as public browse and list contents: s3://legalrobot](https://hackerone.com/reports/166861) to Legal Robot - 20 upvotes, $0
8. [Password complexity requirements not enforced](https://hackerone.com/reports/191643) to Legal Robot - 17 upvotes, $0
9. [Homograph IDNs displayed in Description](https://hackerone.com/reports/260938) to Legal Robot - 17 upvotes, $0
10. [Near-duplicate accounts allowed with ignored email mutations](https://hackerone.com/reports/171337) to Legal Robot - 15 upvotes, $0
11. [Domain takeover (legalrobot.co.za)](https://hackerone.com/reports/230525) to Legal Robot - 15 upvotes, $0
12. [2FA manual entry uses wrong encoding](https://hackerone.com/reports/260390) to Legal Robot - 15 upvotes, $0
13. [Email Length Verification ](https://hackerone.com/reports/263589) to Legal Robot - 14 upvotes, $0
14. [Legal Robot AWS S3 Bucket Directory Listing](https://hackerone.com/reports/194142) to Legal Robot - 14 upvotes, $0
15. [content spoofing](https://hackerone.com/reports/167380) to Legal Robot - 13 upvotes, $0
16. [2FA Error Handling on Google Authenticator](https://hackerone.com/reports/249695) t...

---
### Source: tops_by_program

[Back](../README.md)

Top reports from Phabricator program at HackerOne:

1. [Command injection on Phabricator instance with an evil hg branch name](https://hackerone.com/reports/288704) to Phabricator - 38 upvotes, $1000
2. [Phabricator is vulnerable to padding oracle attacks and chosen-ciphertext attacks.](https://hackerone.com/reports/216746) to Phabricator - 21 upvotes, $750
3. [SSRF in notifications.server configuration](https://hackerone.com/reports/850114) to Phabricator - 20 upvotes, $300
4. [Markdown parsing issue enables insertion of malicious tags](https://hackerone.com/reports/758002) to Phabricator - 18 upvotes, $500
5. [Window.opener protection  Bypass](https://hackerone.com/reports/306414) to Phabricator - 18 upvotes, $300
6. [IDOR bug to See hidden slowvote of any user even when you dont have access right](https://hackerone.com/reports/661978) to Phabricator - 15 upvotes, $300
7. [User with only Viewing Privilege can send message to Room](https://hackerone.com/reports/202499) to Phabricator - 14 upvotes, $300
8. [HTML in Diffusion not escaped in certain circumstances](https://hackerone.com/reports/148865) to Phabricator - 12 upvotes, $600
9. [Window.opener fix bypass](https://hackerone.com/reports/317243) to Phabricator - 12 upvotes, $300
10. [Exposing voting results on the Slowvote application without actually voting](https://hackerone.com/reports/434116) to Phabricator - 11 upvotes, $300
11. [Differential "Show Raw File" feature exposes generated files to unauthorised users](https://hackerone.com/reports/213942) to Phabricator - 10 upvotes, $600
12. [Log in a user to another account](https://hackerone.com/reports/774) to Phabricator - 10 upvotes, $300
13. [Administrator can create user without entering high security mode](https://hackerone.com/reports/351361) to Phabricator - 10 upvotes, $300
14. [Broken Authentication and Session Management](https://hackerone.com/reports/17474) to Phabricator - 7 upvotes, $300
15. [Fetching binaries (for software ...

---
### Source: tops_by_program

Top reports from Pornhub program at HackerOne:

1. [[phpobject in cookie] Remote shell/command execution](https://hackerone.com/reports/141956) to Pornhub - 607 upvotes, $20000
2. [Deserialization of untrusted data at https://www.redtube.com/media/hls?s=data](https://hackerone.com/reports/1312641) to Pornhub - 271 upvotes, $10000
3. [idor allows you to delete photos and album from a gallery](https://hackerone.com/reports/380410) to Pornhub - 266 upvotes, $1500
4. [IDOR allows any user to edit others videos](https://hackerone.com/reports/681473) to Pornhub - 248 upvotes, $1500
5. [Publicly exposed SVN repository, ht.pornhub.com](https://hackerone.com/reports/72243) to Pornhub - 211 upvotes, $10000
6. [Blind SQL injection and making any profile comments from any users to disappear using "like" function (2 in 1 issues)](https://hackerone.com/reports/363815) to Pornhub - 211 upvotes, $0
7. [Blind SQL injection in Hall of Fap](https://hackerone.com/reports/295841) to Pornhub - 179 upvotes, $0
8. [CRITICAL ISSUE : Leak of all accounts mail login md5 pass and more](https://hackerone.com/reports/514488) to Pornhub - 157 upvotes, $0
9. [Multiple endpoints are vulnerable to XML External Entity injection (XXE) ](https://hackerone.com/reports/72272) to Pornhub - 138 upvotes, $2500
10. [View storyboard of private video @ ht.pornhub.com](https://hackerone.com/reports/138703) to Pornhub - 130 upvotes, $750
11. [vulnerabilitie](https://hackerone.com/reports/137723) to Pornhub - 127 upvotes, $0
12. [XSS via JavaScript evaluation of an attacker controlled resource at www.pornhub.com](https://hackerone.com/reports/944518) to Pornhub - 109 upvotes, $250
13. [[RCE] Unserialize to XXE - file disclosure on ams.upload.pornhub.com](https://hackerone.com/reports/142562) to Pornhub - 90 upvotes, $0
14. [xss](https://hackerone.com/reports/306554) to Pornhub - 84 upvotes, $0
15. [Reflect XSS on Mobile Search page ](https://hackerone.com/reports/380246) to Pornhub - 79 upvotes, $250
16. [Unsecur...

---
### Source: tops_by_program

Top reports from curl program at HackerOne:

1. [CVE-2021-22901: TLS session caching disaster](https://hackerone.com/reports/1180380) to curl - 75 upvotes, $0
2. [HTTP/3 Stream Dependency Cycle Exploit](https://hackerone.com/reports/3125832) to curl - 59 upvotes, $0
3. [CVE-2025-5399: WebSocket endless loop](https://hackerone.com/reports/3168039) to curl - 57 upvotes, $0
4. [CVE-2020-8177: curl overwrite local file with -J](https://hackerone.com/reports/887462) to curl - 55 upvotes, $0
5. [CVE-2023-38545: socks5 heap buffer overflow](https://hackerone.com/reports/2187833) to curl - 54 upvotes, $0
6. [Memory Leak in libcurl via Location Header Handling (CWE-770)](https://hackerone.com/reports/3158093) to curl - 54 upvotes, $0
7. [CVE-2025-5025: No QUIC certificate pinning with wolfSSL](https://hackerone.com/reports/3153497) to curl - 54 upvotes, $0
8. [CVE-2024-7264: ASN.1 date parser overread](https://hackerone.com/reports/2629968) to curl - 53 upvotes, $0
9. [Buffer overflow in strcpy](https://hackerone.com/reports/2823554) to curl - 52 upvotes, $0
10. [CVE-2020-8286: Inferior OCSP verification](https://hackerone.com/reports/1048457) to curl - 51 upvotes, $0
11. [CVE-2024-9681: HSTS subdomain overwrites parent cache entry](https://hackerone.com/reports/2764830) to curl - 49 upvotes, $0
12. [Hackers Attack Curl Vulnerability Accessing Sensitive Information](https://hackerone.com/reports/2912277) to curl - 48 upvotes, $0
13. [Integer Underflow in src/var.c](https://hackerone.com/reports/3523349) to curl - 46 upvotes, $0
14. [Buffer Overflow Vulnerability in strcpy() Leading to Remote Code Execution](https://hackerone.com/reports/2871792) to curl - 45 upvotes, $0
15. [`Curl_socketpair()` fallback vulnerable to man-in-the-middle attack](https://hackerone.com/reports/3148937) to curl - 45 upvotes, $0
16. [MQTT Protocol Packet Injection via Unchecked CONNACK Remaining Length](https://hackerone.com/reports/3531216) to curl - 45 upvotes, $0
17. [Security check up](https://...

---
### Source: tops_by_program

Top reports from Ubiquiti Inc. program at HackerOne:

1. [Privilege Escalation From user to SYSTEM via unauthenticated command execution ](https://hackerone.com/reports/544928) to Ubiquiti Inc. - 551 upvotes, $0
2. [Privilege-0 to Root Privilege Escalation on EdgeSwitch](https://hackerone.com/reports/511025) to Ubiquiti Inc. - 82 upvotes, $0
3. [Public Jenkins instance with /script enabled](https://hackerone.com/reports/403402) to Ubiquiti Inc. - 74 upvotes, $0
4. [Remote Code Execution at http://tw.corp.ubnt.com](https://hackerone.com/reports/269066) to Ubiquiti Inc. - 61 upvotes, $0
5. [Subdomain takeover on partners.ubnt.com due to non-used CloudFront DNS entry](https://hackerone.com/reports/145224) to Ubiquiti Inc. - 57 upvotes, $0
6. [Login as root without password on EdgeSwitchX](https://hackerone.com/reports/512958) to Ubiquiti Inc. - 56 upvotes, $0
7. [CORS Misconfiguration leading to Private Information Disclosure](https://hackerone.com/reports/430249) to Ubiquiti Inc. - 56 upvotes, $0
8. [Ability to log in as any user without authentication if █████████ is empty](https://hackerone.com/reports/215053) to Ubiquiti Inc. - 54 upvotes, $0
9. [Authentication bypass on sso.ubnt.com via subdomain takeover of ping.ubnt.com](https://hackerone.com/reports/172137) to Ubiquiti Inc. - 53 upvotes, $0
10. [Unrestricted File System Access via Twig Template Injection on dev-ucrm-billing-demo.ubnt.com](https://hackerone.com/reports/301406) to Ubiquiti Inc. - 47 upvotes, $0
11. [Read-Only user can execute arbitraty shell commands on AirOS](https://hackerone.com/reports/139398) to Ubiquiti Inc. - 44 upvotes, $0
12. [View Only to Root Privilege Escalation on UniFi Protect](https://hackerone.com/reports/825764) to Ubiquiti Inc. - 42 upvotes, $0
13. [Firmware download/install vulnerable to CSRF](https://hackerone.com/reports/323852) to Ubiquiti Inc. - 35 upvotes, $0
14. [sqli](https://hackerone.com/reports/207695) to Ubiquiti Inc. - 33 upvotes, $0
15. [[dev-nightly.ubnt.com] Loca...

---
### Source: tops_by_program

Top reports from LocalTapiola program at HackerOne:

1. [Oracle Webcenter Sites administrative and hi-privilege access available directly from the internet (/cs/Satellite)](https://hackerone.com/reports/170532) to LocalTapiola - 264 upvotes, $18000
2. [RCE using bash command injection on /system/images (toimitilat.lahitapiola.fi)](https://hackerone.com/reports/303061) to LocalTapiola - 209 upvotes, $0
3. [CORS misconfiguration allows to steal client's "password", Authorization token and the customer details e.g. names, SSN, bank account etc.](https://hackerone.com/reports/688567) to LocalTapiola - 86 upvotes, $0
4. [CORS misconfiguration allows to steal customers data ](https://hackerone.com/reports/577969) to LocalTapiola - 84 upvotes, $0
5. [Blind Stored XSS Against Lahitapiola Employees - Session and Information leakage](https://hackerone.com/reports/135154) to LocalTapiola - 70 upvotes, $5000
6. [Blind Stored XSS Against Lahitapiola Employees - Session and Information leakage](https://hackerone.com/reports/159498) to LocalTapiola - 70 upvotes, $0
7. [User able to access company details in yrityspalvelu without proper permissions](https://hackerone.com/reports/213418) to LocalTapiola - 63 upvotes, $2000
8. [SQL Injection /webApp/oma_conf ctx parameter (viestinta.lahitapiola.fi)](https://hackerone.com/reports/181803) to LocalTapiola - 50 upvotes, $1350
9. [SQL Injection on /webApp/omatalousuk (viestinta.lahitapiola.fi)](https://hackerone.com/reports/179751) to LocalTapiola - 41 upvotes, $0
10. [PHPMYADMIN Setup is accessible without authentication on https://lml.lahitapiola.fi/](https://hackerone.com/reports/297339) to LocalTapiola - 38 upvotes, $0
11. [Cookie exfiltration through XSS on the main search request of www.lahitapiola.fi](https://hackerone.com/reports/1322322) to LocalTapiola - 36 upvotes, $500
12. [SQL Injection in sijoitustalous_peruutus (viestinta.lahitapiola.fi)](https://hackerone.com/reports/190434) to LocalTapiola - 36 upvotes, $0
13. [Wordpress ...

---
### Source: tops_by_program

Top reports from WordPress program at HackerOne:

1. [Stored XSS Vulnerability](https://hackerone.com/reports/643908) to WordPress - 393 upvotes, $500
2. [Stored XSS in Private Message component (BuddyPress)](https://hackerone.com/reports/487081) to WordPress - 331 upvotes, $500
3. [RCE as Admin defeats WordPress hardening and file permissions](https://hackerone.com/reports/436928) to WordPress - 158 upvotes, $800
4. [Stored XSS on byddypress Plug-in via groups name](https://hackerone.com/reports/592316) to WordPress - 131 upvotes, $450
5. [Wordpress unzip_file path traversal](https://hackerone.com/reports/205481) to WordPress - 113 upvotes, $800
6. [Reflected XSS on https://make.wordpress.org via 'channel' parameter](https://hackerone.com/reports/659419) to WordPress - 95 upvotes, $387
7. [CSRF to HTML Injection in Comments](https://hackerone.com/reports/428019) to WordPress - 94 upvotes, $950
8. [Clickjacking on donation page](https://hackerone.com/reports/921709) to WordPress - 88 upvotes, $50
9. [Privilege Escalation via REST API to Administrator leads to RCE](https://hackerone.com/reports/1107282) to WordPress - 86 upvotes, $1125
10. [Potential unprivileged Stored XSS through wp_targeted_link_rel](https://hackerone.com/reports/509930) to WordPress - 80 upvotes, $650
11. [Mssing Authorization on Private Message replies (BuddyPress)](https://hackerone.com/reports/490782) to WordPress - 63 upvotes, $375
12. [plugins.trac.wordpress.org likely vulnerable to Cross Site Tracing (xst), TRACE HTTP method should be disabled](https://hackerone.com/reports/222692) to WordPress - 55 upvotes, $150
13. [Authenticated XXE](https://hackerone.com/reports/1095645) to WordPress - 39 upvotes, $600
14. [Multiple stored XSS in WordPress](https://hackerone.com/reports/221507) to WordPress - 35 upvotes, $1200
15. ["Bad Protocols Validation" Bypass in "wp_kses_bad_protocol_once" using HTML-encoding without trailing semicolons](https://hackerone.com/reports/339483) to WordPress - 34 upvo...

---
### Source: tops_by_program

Top reports from Uber program at HackerOne:

1. [Sensitive user information disclosure at bonjour.uber.com/marketplace/_rpc via the 'userUuid' parameter](https://hackerone.com/reports/542340) to Uber - 641 upvotes, $0
2. [[Pre-Submission][H1-4420-2019] API access to Phabricator on code.uberinternal.com from leaked certificate in git repo](https://hackerone.com/reports/591813) to Uber - 429 upvotes, $39999
3. [Chained Bugs to Leak Victim's Uber's FB Oauth Token](https://hackerone.com/reports/202781) to Uber - 423 upvotes, $0
4. [Reflected XSS and sensitive data exposure, including payment details, on lioncityrentals.com.sg](https://hackerone.com/reports/340431) to Uber - 376 upvotes, $4000
5. [RCE via npm misconfig -- installing internal libraries from the public registry](https://hackerone.com/reports/1007014) to Uber - 325 upvotes, $9000
6. [Change any Uber user's password through /rt/users/passwordless-signup - Account Takeover (critical)](https://hackerone.com/reports/143717) to Uber - 308 upvotes, $0
7. [XSS At "pages.et.uber.com"](https://hackerone.com/reports/156098) to Uber - 259 upvotes, $0
8. [Stored XSS in developer.uber.com](https://hackerone.com/reports/131450) to Uber - 223 upvotes, $7500
9. [Unauthorized access to █████████.com allows access to Uber Brazil tax documents and system.](https://hackerone.com/reports/530441) to Uber - 207 upvotes, $4500
10. [Authentication bypass on auth.uber.com via subdomain takeover of saostatic.uber.com](https://hackerone.com/reports/219205) to Uber - 181 upvotes, $0
11. [Reading Emails in Uber Subdomains](https://hackerone.com/reports/156536) to Uber - 141 upvotes, $0
12. [Open Redirect on central.uber.com allows for account takeover](https://hackerone.com/reports/206591) to Uber - 141 upvotes, $0
13. [uber.com may RCE by Flask Jinja2 Template Injection](https://hackerone.com/reports/125980) to Uber - 132 upvotes, $10000
14. [[First 30] Stored XSS on login.uber.com/oauth/v2/authorize via redirect_uri parameter](https:/...

---
### Source: tops_by_program

Top reports from Sifchain program at HackerOne:

1. [Subdomain Takeover At the Main Domain Of Your Site ](https://hackerone.com/reports/1183296) to Sifchain - 32 upvotes, $200
2. [xmlrpc.php And /wp-json/wp/v2/users FILE IS enable it will used for bruteforce attack and denial of service](https://hackerone.com/reports/1147449) to Sifchain - 17 upvotes, $50
3. [Clickjacking Vulnerability in sifchain.finance](https://hackerone.com/reports/1185949) to Sifchain - 11 upvotes, $0
4. [Information Disclosure on https://rpc.sifchain.finance/](https://hackerone.com/reports/1197035) to Sifchain - 10 upvotes, $0
5. [Wrong implementation of Telegram link on the main page for PC users](https://hackerone.com/reports/1194293) to Sifchain - 7 upvotes, $100
6. [Subdomain Takeover on proxies.sifchain.finance pointing to vercel](https://hackerone.com/reports/1487793) to Sifchain - 6 upvotes, $100
7. [Vulnerable for clickjacking attack](https://hackerone.com/reports/1188639) to Sifchain - 6 upvotes, $0
8. [Email Spoofing on sifchain.finance](https://hackerone.com/reports/1191209) to Sifchain - 6 upvotes, $0
9. [Path Transversal inside saveContracts.js](https://hackerone.com/reports/1196917) to Sifchain - 6 upvotes, $0
10. [Clickjacking misconfiguration bug](https://hackerone.com/reports/1176104) to Sifchain - 6 upvotes, $0
11. [wrong url in hackerone \> goes to wix.com \> unconnected](https://hackerone.com/reports/1187018) to Sifchain - 5 upvotes, $200
12. [Wrong Url in Main Page](https://hackerone.com/reports/1188629) to Sifchain - 4 upvotes, $200
13. [Private RSA key for Vagrant exposed in GitHub repository](https://hackerone.com/reports/1183502) to Sifchain - 4 upvotes, $0
14. [A password in plain text in conf file](https://hackerone.com/reports/1188188) to Sifchain - 4 upvotes, $0
15. [Cross Origin Resource Sharing Misconfiguration | Lead to sensitive information.](https://hackerone.com/reports/1189363) to Sifchain - 4 upvotes, $0
16. [Flaws In Social media Icon on error page which c...

---
### Source: tops_by_program

[Back](../README.md)

Top reports from Vimeo program at HackerOne:

1. [SSRF  leaking internal google cloud data through upload function [SSH Keys, etc..]](https://hackerone.com/reports/549882) to Vimeo - 229 upvotes, $5000
2. [Domain pointing to vimeo portfolio are prone to takeover using on-demand.](https://hackerone.com/reports/387307) to Vimeo - 69 upvotes, $1500
3. [Improper Authentication in Vimeo's API 'versions' endpoint.](https://hackerone.com/reports/328724) to Vimeo - 52 upvotes, $2000
4. [Reflected File Download (RFD) in download video](https://hackerone.com/reports/378941) to Vimeo - 52 upvotes, $700
5. [Watch any Password Video without password](https://hackerone.com/reports/155618) to Vimeo - 43 upvotes, $500
6. [Downloading password protected / restricted videos](https://hackerone.com/reports/145467) to Vimeo - 40 upvotes, $600
7. [All Vimeo Private videos disclosure via Authorization Bypass](https://hackerone.com/reports/137502) to Vimeo - 29 upvotes, $600
8. [OAuth 2 Authorization Bypass via CSRF and Cross Site Flashing](https://hackerone.com/reports/136582) to Vimeo - 28 upvotes, $1000
9. [Make API calls on behalf of another user (CSRF protection bypass)](https://hackerone.com/reports/44146) to Vimeo - 23 upvotes, $1000
10. [Disclosure of sensitive information through Google Cloud Storage bucket](https://hackerone.com/reports/176013) to Vimeo - 22 upvotes, $500
11. [XSS on vimeo.com/home after other user follows you](https://hackerone.com/reports/87854) to Vimeo - 16 upvotes, $1500
12. [Images and Subtitles Leakage from private videos](https://hackerone.com/reports/136850) to Vimeo - 16 upvotes, $125
13. [CSRF on Vimeo via cross site flashing leading to info disclosure and private videos go public](https://hackerone.com/reports/136481) to Vimeo - 14 upvotes, $750
14. [URGENT - Subdomain Takeover on status.vimeo.com due to unclaimed domain pointing to statuspage.io](https://hackerone.com/reports/49663) to Vimeo - 13 upvotes, $100
15. [Vimeo.com Ins...

---
### Source: tops_by_program

Top reports from VK.com program at HackerOne:

1. [CVE-2018-0296](https://hackerone.com/reports/377542) to VK.com - 80 upvotes, $0
2. [Reflected XSS в /video](https://hackerone.com/reports/1052856) to VK.com - 79 upvotes, $500
3. [local file disclosure via FFmpeg hls processing](https://hackerone.com/reports/226756) to VK.com - 77 upvotes, $1000
4. [Stored XSS в личных сообщениях](https://hackerone.com/reports/181823) to VK.com - 67 upvotes, $0
5. [Определение id по номеру телефона](https://hackerone.com/reports/331040) to VK.com - 60 upvotes, $5000
6. [Path Traversal в iOS приложении](https://hackerone.com/reports/1050231) to VK.com - 55 upvotes, $700
7. [Уязвимость в приложении для Android](https://hackerone.com/reports/1343528) to VK.com - 51 upvotes, $3000
8. [Stealing Private Information in VK Android App through PlayerProxy Port Remotely](https://hackerone.com/reports/292761) to VK.com - 50 upvotes, $700
9. [XSS в сюжетах.](https://hackerone.com/reports/1115763) to VK.com - 49 upvotes, $500
10. [XSS Reflected in m.vk.com](https://hackerone.com/reports/1011463) to VK.com - 48 upvotes, $0
11. [Вставляем свой код в мобильном приложении в разделе помощи сообществам](https://hackerone.com/reports/433904) to VK.com - 44 upvotes, $300
12. [Clickjacking vkpay](https://hackerone.com/reports/374817) to VK.com - 44 upvotes, $0
13. [Выполнение API-методов при открытии сообщества/приложения](https://hackerone.com/reports/1354452) to VK.com - 43 upvotes, $2000
14. [[VK Android] Access to app protected components leads to arbitrary code execution](https://hackerone.com/reports/1095633) to VK.com - 43 upvotes, $0
15. [Bypass User Interaction to initiate a VoIP call to Another User](https://hackerone.com/reports/386144) to VK.com - 41 upvotes, $500
16. [Мини-уязвимость в обработке ссылок](https://hackerone.com/reports/726063) to VK.com - 41 upvotes, $0
17. [XSS в upload.php](https://hackerone.com/reports/142135) to VK.com - 38 upvotes, $1500
18. [Reflected Xss On https://vk.co...

---
### Source: tops_by_program

Top reports from MTN Group program at HackerOne:

1. [ SQL Injection on cookie parameter](https://hackerone.com/reports/761304) to MTN Group - 320 upvotes, $0
2. [SQLi | in URL paths](https://hackerone.com/reports/2958619) to MTN Group - 147 upvotes, $0
3. [Yet Another OTP code Leaked in the API Response](https://hackerone.com/reports/2635315) to MTN Group - 130 upvotes, $0
4. [IDOR at mtnmobad.mtnbusiness.com.ng leads to PII leakage. ](https://hackerone.com/reports/1773609) to MTN Group - 127 upvotes, $0
5. [FULL ACCOUNT TAKEOVER](https://hackerone.com/reports/2542372) to MTN Group - 122 upvotes, $0
6. [SQL injection in URL path leads to Database Access](https://hackerone.com/reports/2633959) to MTN Group - 110 upvotes, $0
7. [Authentication Bypass Leads To  Complete Account TakeveOver on ██████████](https://hackerone.com/reports/1709881) to MTN Group - 101 upvotes, $0
8. [Reflected cross site scripting (XSS) attacks Reflected XSS attacks, ](https://hackerone.com/reports/1799197) to MTN Group - 100 upvotes, $0
9. [DOM Based Reflected Cross Site Scripting](https://hackerone.com/reports/2321874) to MTN Group - 100 upvotes, $0
10. [IDOR Leads To  User Profile Modification https://mtnmobad.mtnbusiness.com.ng/app/updateUser](https://hackerone.com/reports/1714638) to MTN Group - 95 upvotes, $0
11. [Ability to Add and Verify Uncontrolled Mobile Numbers Leading to Account Takeover (ATO)](https://hackerone.com/reports/2762462) to MTN Group - 88 upvotes, $0
12. [Remote code execution [CVE-2023-36845]](https://hackerone.com/reports/2182202) to MTN Group - 87 upvotes, $0
13. [Improper Access Controls(Admin Path)](https://hackerone.com/reports/2342461) to MTN Group - 85 upvotes, $0
14. [cross site scripting reflected ](https://hackerone.com/reports/1496897) to MTN Group - 80 upvotes, $0
15. [Unauthorized access to PII leads to Administrator account Takeover](https://hackerone.com/reports/2450685) to MTN Group - 80 upvotes, $0
16. [Admin Dashboard Access Leads to Updating Mercha...

---
### Source: tops_by_program

Top reports from Eternal program at HackerOne:

1. [Stealing Zomato X-Access-Token: in Bulk using HTTP Request Smuggling on api.zomato.com](https://hackerone.com/reports/771666) to Eternal - 557 upvotes, $0
2. [[www.zomato.com] SQLi - /php/██████████ - item_id](https://hackerone.com/reports/403616) to Eternal - 321 upvotes, $4500
3. [Improper Validation at Partners Login](https://hackerone.com/reports/990048) to Eternal - 250 upvotes, $2000
4. [[www.zomato.com] CORS Misconfiguration, could lead to disclosure of sensitive information](https://hackerone.com/reports/426165) to Eternal - 242 upvotes, $550
5. [[www.zomato.com] Availing Zomato Gold membership for free by tampering plan id(s) ](https://hackerone.com/reports/511044) to Eternal - 229 upvotes, $0
6. [SQL Injection in www.hyperpure.com](https://hackerone.com/reports/1044716) to Eternal - 228 upvotes, $2000
7. [[www.zomato.com] Blind XSS on one of the Admin Dashboard](https://hackerone.com/reports/724889) to Eternal - 220 upvotes, $750
8. [Information Disclosure through Sentry Instance ███████](https://hackerone.com/reports/697512) to Eternal - 176 upvotes, $750
9. [Solr Injection in `user_id` parameter at :/v2/leaderboard_v2.json](https://hackerone.com/reports/952501) to Eternal - 137 upvotes, $2000
10. [[api.zomato.com] Able to manipulate order amount](https://hackerone.com/reports/512968) to Eternal - 134 upvotes, $0
11. [Able to manipulate order amount by removing cancellation amount and cause financial impact](https://hackerone.com/reports/614523) to Eternal - 129 upvotes, $0
12. [Add upto 10K rupees to a wallet by paying an arbitrary amount](https://hackerone.com/reports/1408782) to Eternal - 128 upvotes, $2000
13. [Availing Zomato gold by using a random third-party `wallet_id`](https://hackerone.com/reports/938021) to Eternal - 115 upvotes, $2000
14. [[Zomato Order] Insecure deeplink leads to sensitive information disclosure](https://hackerone.com/reports/532225) to Eternal - 112 upvotes, $750
15. [[www....

---
### Source: tops_by_program

Top reports from Node.js program at HackerOne:

1. [HTTP Request Smuggling due to CR-to-Hyphen conversion](https://hackerone.com/reports/922597) to Node.js - 134 upvotes, $0
2. [Improper HTTP header block termination in llhttp](https://hackerone.com/reports/2054283) to Node.js - 122 upvotes, $0
3. [HTTP request smuggling using malformed Transfer-Encoding header](https://hackerone.com/reports/735748) to Node.js - 103 upvotes, $0
4. [TLS PSK/ALPN Callback Exceptions Bypass Error Handlers, Causing DoS and FD Leak](https://hackerone.com/reports/3473882) to Node.js - 78 upvotes, $0
5. ["Assertion failed" in node::http2::Http2Session::~Http2Session() leads to HTTP/2 server crash](https://hackerone.com/reports/2319584) to Node.js - 65 upvotes, $0
6. [Path traversal by drive name in Windows environment](https://hackerone.com/reports/2307225) to Node.js - 59 upvotes, $0
7. [Corrupted pointer in node::fs::ReadFileUtf8(const FunctionCallbackInfo\<Value\>& args) when args[0] is a string.](https://hackerone.com/reports/3083428) to Node.js - 59 upvotes, $0
8. [CWE-195 in ExternalMemoryAccounter::Increase()](https://hackerone.com/reports/3302484) to Node.js - 54 upvotes, $0
9. [HashDoS in V8](https://hackerone.com/reports/3131758) to Node.js - 52 upvotes, $0
10. [Node.js permission model bypass via unchecked Unix Domain Socket connections (UDS)](https://hackerone.com/reports/3465156) to Node.js - 48 upvotes, $0
11. [Http request splitting](https://hackerone.com/reports/409943) to Node.js - 45 upvotes, $0
12. [WASI sandbox escape via symlink](https://hackerone.com/reports/2084280) to Node.js - 44 upvotes, $0
13. [Worker permission bypass via InternalWorker leak in diagnostics](https://hackerone.com/reports/2575105) to Node.js - 42 upvotes, $0
14. [Timeout-based race conditions make Uint8Array/Buffer.alloc non-zerofilled](https://hackerone.com/reports/3405778) to Node.js - 42 upvotes, $0
15. [Assertion error in node_url.cc via malformed URL format leads to Node.js crash](https://hac...

---
### Source: tops_by_program

Top reports from Open-Xchange program at HackerOne:

1. [Arbitrary local system file read on open-xchange server ](https://hackerone.com/reports/303744) to Open-Xchange - 125 upvotes, $2000
2. [Null pointer dereference in SMTP server function smtp_string_parse](https://hackerone.com/reports/827729) to Open-Xchange - 105 upvotes, $1500
3. [Blind XXE via Powerpoint files](https://hackerone.com/reports/334488) to Open-Xchange - 86 upvotes, $2000
4. [Path Traversal in dict-fs and no-check Escape Character in oauth2-jwt](https://hackerone.com/reports/1132160) to Open-Xchange - 57 upvotes, $982
5. [CSRF combined with IDOR within Document Converter exposes files](https://hackerone.com/reports/398316) to Open-Xchange - 52 upvotes, $500
6. [SSRF - Unchecked Snippet IDs for distributed files](https://hackerone.com/reports/997926) to Open-Xchange - 49 upvotes, $1500
7. [SSRF in VCARD photo upload functionality](https://hackerone.com/reports/296045) to Open-Xchange - 49 upvotes, $850
8. [OX (Guard): Stored Cross-Site Scripting via Incoming Email](https://hackerone.com/reports/156258) to Open-Xchange - 48 upvotes, $1000
9. [Memory corruption in imap-parser.c](https://hackerone.com/reports/537550) to Open-Xchange - 46 upvotes, $5000
10. [SSRF - Blacklist bypass for mail account addition](https://hackerone.com/reports/303378) to Open-Xchange - 43 upvotes, $500
11. [SSRF - Image Sources in HTML Snippets - 727234 bypass](https://hackerone.com/reports/737163) to Open-Xchange - 41 upvotes, $400
12. [[XSS] Style/Event Filter Bypass v3.0](https://hackerone.com/reports/314204) to Open-Xchange - 39 upvotes, $500
13. [SSRF - Office Documents - Image URL](https://hackerone.com/reports/738015) to Open-Xchange - 37 upvotes, $450
14. [SSRF - URL Attachments - 725307 bypass](https://hackerone.com/reports/737161) to Open-Xchange - 37 upvotes, $400
15. [Another window.opener issue](https://hackerone.com/reports/537840) to Open-Xchange - 33 upvotes, $900
16. [SSRF - RSS feed, blacklist bypass (301...

---
### Source: tops_by_program

[Back](../README.md)

Top reports from OLX program at HackerOne:

1. [XSS - main page - search[user_id] parameter](https://hackerone.com/reports/477771) to OLX - 135 upvotes, $0
2. [[Critical] Delete any account ](https://hackerone.com/reports/158872) to OLX - 112 upvotes, $0
3. [SQL Injection on https://www.olx.co.id](https://hackerone.com/reports/639876) to OLX - 71 upvotes, $0
4. [web cache deception in https://tradus.com lead to name/user_id enumeration and other info](https://hackerone.com/reports/537564) to OLX - 59 upvotes, $0
5. [SQL Injection https://www.olx.co.id](https://hackerone.com/reports/446293) to OLX - 48 upvotes, $0
6. [Reflected XSS on https://www.olx.co.id/iklan/*.html via "ad_type" parameter](https://hackerone.com/reports/630265) to OLX - 35 upvotes, $0
7. [XSS inside HTML Link Tag](https://hackerone.com/reports/504984) to OLX - 29 upvotes, $0
8. [Public Vulnerable Version of Confluence https://confluence.olx.com](https://hackerone.com/reports/207013) to OLX - 29 upvotes, $0
9. [Reflected XSS in www.olx.co.id](https://hackerone.com/reports/639796) to OLX - 27 upvotes, $0
10. [Able to list user's public name, username, phone number, address, facebook ID...](https://hackerone.com/reports/167206) to OLX - 19 upvotes, $0
11. [Search Page Reflected XSS on sharjah.dubizzle.com through unencoded output of GET parameter in JavaScript](https://hackerone.com/reports/363571) to OLX - 18 upvotes, $0
12. [Updating and Deleting any Ads on OLX Philippines ](https://hackerone.com/reports/150631) to OLX - 17 upvotes, $0
13. [Cross Site Scripting -\> Reflected XSS](https://hackerone.com/reports/150568) to OLX - 17 upvotes, $0
14. [XSS Reflected at SEARCH \>\>](https://hackerone.com/reports/429647) to OLX - 17 upvotes, $0
15. [Subdomain Takeover (http://docs.olx.ph/ , http://calendar.olx.ph/, http://sites.olx.ph/)](https://hackerone.com/reports/206516) to OLX - 16 upvotes, $0
16. [Reflective XSS at olx.ph](https://hackerone.com/reports/361647) to OLX - 15 upvotes...

---
### Source: tops_by_program

Top reports from GitLab program at HackerOne:

1. [Arbitrary file read via the UploadsRewriter when moving and issue](https://hackerone.com/reports/827052) to GitLab - 1495 upvotes, $20000
2. [Account Takeover via Password Reset without user interactions](https://hackerone.com/reports/2293343) to GitLab - 901 upvotes, $35000
3. [Git flag injection - local file overwrite to remote code execution](https://hackerone.com/reports/658013) to GitLab - 777 upvotes, $12000
4. [Exfiltrate and mutate repository and project data through injected templated service](https://hackerone.com/reports/446585) to GitLab - 756 upvotes, $11000
5. [Stored XSS in Wiki pages](https://hackerone.com/reports/526325) to GitLab - 619 upvotes, $0
6. [Local files could be overwritten in GitLab, leading to remote command execution](https://hackerone.com/reports/587854) to GitLab - 540 upvotes, $12000
7. [RCE when removing metadata with ExifTool](https://hackerone.com/reports/1154542) to GitLab - 504 upvotes, $20000
8. [Project Template functionality can be used to copy private project data, such as repository, confidential issues, snippets, and merge requests](https://hackerone.com/reports/689314) to GitLab - 455 upvotes, $12000
9. [RCE via unsafe inline Kramdown options when rendering certain Wiki pages](https://hackerone.com/reports/1125425) to GitLab - 425 upvotes, $20000
10. [gitlab-workhorse bypass in Gitlab::Middleware::Multipart allowing files in `allowed_paths` to be read](https://hackerone.com/reports/850447) to GitLab - 409 upvotes, $10000
11. [Remote Command Execution via Github import](https://hackerone.com/reports/1679624) to GitLab - 378 upvotes, $33510
12. [RCE via the DecompressedArchiveSizeValidator and Project BulkImports (behind feature flag)](https://hackerone.com/reports/1609965) to GitLab - 367 upvotes, $33510
13. [JSON serialization of any Project model results in all Runner tokens being exposed through Quick Actions](https://hackerone.com/reports/509924) to GitLab - 363 upvot...

---
### Source: tops_by_program

Top reports from X / xAI program at HackerOne:

1. [Potential pre-auth RCE on Twitter VPN](https://hackerone.com/reports/591295) to X / xAI - 1234 upvotes, $20160
2. [Bypassing Digits origin validation which leads to account takeover](https://hackerone.com/reports/129873) to X / xAI - 614 upvotes, $0
3. [CRLF injection](https://hackerone.com/reports/446271) to X / xAI - 437 upvotes, $0
4. [Read-only application can publish/delete fleets](https://hackerone.com/reports/1032468) to X / xAI - 398 upvotes, $0
5. [Blind XSS on Twitter's internal Big Data panel at █████████████](https://hackerone.com/reports/1207040) to X / xAI - 355 upvotes, $0
6. [Private list members disclosure via GraphQL](https://hackerone.com/reports/885539) to X / xAI - 343 upvotes, $0
7. [[Urgent] Invalidating OAuth2 Bearer token makes TweetDeck unavailable](https://hackerone.com/reports/210779) to X / xAI - 322 upvotes, $0
8. [Bypass Password Authentication for updating email and phone number - Security Vulnerability](https://hackerone.com/reports/770504) to X / xAI - 285 upvotes, $0
9. [Insufficient OAuth callback validation which leads to Periscope account takeover](https://hackerone.com/reports/110293) to X / xAI - 273 upvotes, $0
10. [Insufficient validation on Digits bridge](https://hackerone.com/reports/168116) to X / xAI - 261 upvotes, $0
11. [XXE on sms-be-vip.twitter.com in SXMP Processor](https://hackerone.com/reports/248668) to X / xAI - 258 upvotes, $0
12. [XSS and Open Redirect on MoPub Login](https://hackerone.com/reports/683298) to X / xAI - 247 upvotes, $1540
13. [XSS via Direct Message deeplinks](https://hackerone.com/reports/341908) to X / xAI - 234 upvotes, $0
14. [Stored XSS on reports.](https://hackerone.com/reports/485748) to X / xAI - 230 upvotes, $700
15. [Periscope android app deeplink leads to CSRF in follow action](https://hackerone.com/reports/583987) to X / xAI - 223 upvotes, $1540
16. [ Github Account hijack through broken link in developer.twitter.com](https://hacker...

---
### Source: tops_by_program

Top reports from GitHub Security Lab program at HackerOne:

1. [Java (Maven): Actually fix the use of insecure protocol to download/upload artifacts](https://hackerone.com/reports/807440) to GitHub Security Lab - 283 upvotes, $4000
2. [[Python] CWE-400: Regular Expression Injection](https://hackerone.com/reports/1196124) to GitHub Security Lab - 72 upvotes, $4500
3. [Initial websocket support for Javascript (SockJS)](https://hackerone.com/reports/854439) to GitHub Security Lab - 67 upvotes, $1800
4. [Java: CWE-749 Unsafe resource loading in Android WebView leaking to injection attacks](https://hackerone.com/reports/1011956) to GitHub Security Lab - 60 upvotes, $2300
5. [[ruby]: ZipSlip/TarSlip vulnerability detection](https://hackerone.com/reports/1914118) to GitHub Security Lab - 57 upvotes, $0
6. [Java/CWE-036: Calling openStream on URLs created from remote source can lead to file disclosure](https://hackerone.com/reports/844327) to GitHub Security Lab - 52 upvotes, $1800
7. [CodeQL query for finding LDAP Injection (CWE-90) vulnerabilities in Java](https://hackerone.com/reports/787113) to GitHub Security Lab - 51 upvotes, $3000
8. [[CPP]: Add query for CWE-805: Buffer Access with Incorrect Length Value using some functions](https://hackerone.com/reports/1864507) to GitHub Security Lab - 43 upvotes, $1800
9. [[Java] CWE-326: Query to detect weak encryption with an insufficient key size](https://hackerone.com/reports/1094343) to GitHub Security Lab - 41 upvotes, $4500
10. [[Java] CWE-555: Query to detect password in Java EE configuration files](https://hackerone.com/reports/1072078) to GitHub Security Lab - 38 upvotes, $1800
11. [[Python] CWE-090: LDAP Injection ](https://hackerone.com/reports/1212273) to GitHub Security Lab - 33 upvotes, $4500
12. [Java (Maven): Use of insecure protocol to download/upload artifacts](https://hackerone.com/reports/767348) to GitHub Security Lab - 33 upvotes, $2300
13. [Java: Fix NashornScriptEngine detection in ScriptEngine query](ht...

---
### Source: tops_by_program

Top reports from Slack program at HackerOne:

1. [Mass account takeovers using HTTP Request Smuggling on https://slackb.com/ to steal session cookies](https://hackerone.com/reports/737140) to Slack - 864 upvotes, $0
2. [Remote Code Execution in Slack desktop apps + bonus](https://hackerone.com/reports/783877) to Slack - 506 upvotes, $0
3. [XSS vulnerable parameter in a location hash](https://hackerone.com/reports/146336) to Slack - 452 upvotes, $0
4. [URL link spoofing](https://hackerone.com/reports/481472) to Slack - 360 upvotes, $250
5. [AWS bucket leading to iOS test build code and configuration exposure](https://hackerone.com/reports/404822) to Slack - 321 upvotes, $1500
6. [TURN server allows TCP and UDP proxying to internal network, localhost and meta-data services](https://hackerone.com/reports/333419) to Slack - 320 upvotes, $3500
7. [Slack DTLS uses a private key that is in the public domain, which may lead to SRTP stream hijack](https://hackerone.com/reports/531032) to Slack - 168 upvotes, $2000
8. [XSS in gist integration](https://hackerone.com/reports/11073) to Slack - 157 upvotes, $500
9. [Unauthenticated LFI revealing log information](https://hackerone.com/reports/272578) to Slack - 122 upvotes, $0
10. [Stealing xoxs-tokens using weak postMessage / call-popup redirect to current team domain](https://hackerone.com/reports/207170) to Slack - 120 upvotes, $0
11. [Denial of Service via Hyperlinks in Posts](https://hackerone.com/reports/1077136) to Slack - 109 upvotes, $1500
12. [Team members can trigger arbitrary code execution in Slack Desktop Apps via HTML Notifications](https://hackerone.com/reports/816156) to Slack - 105 upvotes, $0
13. [Ability to join an arbitrary workspace by utilizing a proxy to manipulate invite links](https://hackerone.com/reports/1716016) to Slack - 105 upvotes, $0
14. [SSRF via Office file thumbnails](https://hackerone.com/reports/671935) to Slack - 104 upvotes, $4000
15. [Stored XSS on team.slack.com using new Markdown editor ...

---
### Source: tops_by_program

Top reports from Zomato program at HackerOne:

1. [Stealing Zomato X-Access-Token: in Bulk using HTTP Request Smuggling on api.zomato.com](https://hackerone.com/reports/771666) to Zomato - 551 upvotes, $0
2. [[www.zomato.com] SQLi - /php/██████████ - item_id](https://hackerone.com/reports/403616) to Zomato - 314 upvotes, $4500
3. [Improper Validation at Partners Login](https://hackerone.com/reports/990048) to Zomato - 244 upvotes, $2000
4. [[www.zomato.com] CORS Misconfiguration, could lead to disclosure of sensitive information](https://hackerone.com/reports/426165) to Zomato - 232 upvotes, $550
5. [[www.zomato.com] Availing Zomato Gold membership for free by tampering plan id(s) ](https://hackerone.com/reports/511044) to Zomato - 225 upvotes, $0
6. [SQL Injection in www.hyperpure.com](https://hackerone.com/reports/1044716) to Zomato - 221 upvotes, $2000
7. [[www.zomato.com] Blind XSS on one of the Admin Dashboard](https://hackerone.com/reports/724889) to Zomato - 216 upvotes, $750
8. [Information Disclosure through Sentry Instance ███████](https://hackerone.com/reports/697512) to Zomato - 173 upvotes, $750
9. [Solr Injection in `user_id` parameter at :/v2/leaderboard_v2.json](https://hackerone.com/reports/952501) to Zomato - 134 upvotes, $2000
10. [[api.zomato.com] Able to manipulate order amount](https://hackerone.com/reports/512968) to Zomato - 132 upvotes, $0
11. [Able to manipulate order amount by removing cancellation amount and cause financial impact](https://hackerone.com/reports/614523) to Zomato - 125 upvotes, $0
12. [Add upto 10K rupees to a wallet by paying an arbitrary amount](https://hackerone.com/reports/1408782) to Zomato - 117 upvotes, $2000
13. [[Zomato Order] Insecure deeplink leads to sensitive information disclosure](https://hackerone.com/reports/532225) to Zomato - 110 upvotes, $750
14. [[www.zomato.com] Leaking Email Addresses of merchants via reset password feature](https://hackerone.com/reports/293490) to Zomato - 110 upvotes, $0
15. [Avail...

---
### Source: tops_by_program

Top reports from HackerOne program at HackerOne:

1. [Account takeover via leaked session cookie](https://hackerone.com/reports/745324) to HackerOne - 1620 upvotes, $20000
2. [Confidential data of users and limited metadata of programs and reports accessible via GraphQL](https://hackerone.com/reports/489146) to HackerOne - 1028 upvotes, $0
3. [WannaCrypt “Killswitch”](https://hackerone.com/reports/228648) to HackerOne - 808 upvotes, $0
4. [Email address of any user can be queried on Report Invitation GraphQL type when username is known](https://hackerone.com/reports/792927) to HackerOne - 668 upvotes, $0
5. [The /reports/:id.json endpoint discloses potentially sensitive user attributes when reporter summary is present](https://hackerone.com/reports/3000510) to HackerOne - 612 upvotes, $25000
6. [Customer private program can disclose email any users through invited via username](https://hackerone.com/reports/807448) to HackerOne - 587 upvotes, $7500
7. [Server Side Request Forgery (SSRF) via Analytics Reports](https://hackerone.com/reports/2262382) to HackerOne - 510 upvotes, $0
8. [profile-picture name parameter with large value lead to DoS for other users and programs on the platform](https://hackerone.com/reports/764434) to HackerOne - 474 upvotes, $0
9. [How the Bug stole hacking](https://hackerone.com/reports/762510) to HackerOne - 470 upvotes, $0
10. [An attacker can can view any hacker email via  /SaveCollaboratorsMutation operation name ](https://hackerone.com/reports/2032716) to HackerOne - 422 upvotes, $12500
11. [June 2022 Incident Report](https://hackerone.com/reports/1622449) to HackerOne - 421 upvotes, $0
12. [Reflected XSS on www.hackerone.com and resources.hackerone.com](https://hackerone.com/reports/840759) to HackerOne - 385 upvotes, $500
13. [IDOR - Delete all Licenses and certifications from users account using CreateOrUpdateHackerCertification GraphQL query](https://hackerone.com/reports/2122671) to HackerOne - 378 upvotes, $12500
14. [[CVE-2022-...

---
### Source: tops_by_program

Top reports from Coinbase program at HackerOne:

1. [Double Payout via PayPal](https://hackerone.com/reports/307239) to Coinbase - 267 upvotes, $10000
2. [Ethereum account balance manipulation](https://hackerone.com/reports/300748) to Coinbase - 251 upvotes, $10000
3. [ETH contract handling errors](https://hackerone.com/reports/328526) to Coinbase - 200 upvotes, $21000
4. [HTML injection in apps user review ](https://hackerone.com/reports/104543) to Coinbase - 26 upvotes, $200
5. [[buy.coinbase.com]Content Injection](https://hackerone.com/reports/218680) to Coinbase - 23 upvotes, $100
6. [Authentication Issue](https://hackerone.com/reports/176979) to Coinbase - 22 upvotes, $200
7. [Prepopulation of email address and name leaks information provided to other merchants](https://hackerone.com/reports/316290) to Coinbase - 15 upvotes, $250
8. [Stored CSS Injection](https://hackerone.com/reports/315865) to Coinbase - 15 upvotes, $100
9. [XSSI (Cross Site Script Inclusion)](https://hackerone.com/reports/118631) to Coinbase - 13 upvotes, $200
10. [Captcha Bypass in Coinbase SignUp Form](https://hackerone.com/reports/246801) to Coinbase - 13 upvotes, $100
11. [Requestor Email Disclosure via Email Notification](https://hackerone.com/reports/202361) to Coinbase - 13 upvotes, $0
12. [Application error message](https://hackerone.com/reports/147577) to Coinbase - 12 upvotes, $100
13. [Email leak in transcations in Android app](https://hackerone.com/reports/126376) to Coinbase - 11 upvotes, $500
14. [Bypassing 2FA for BTC transfers](https://hackerone.com/reports/10554) to Coinbase - 10 upvotes, $1000
15. [Blacklist bypass on Callback URLs](https://hackerone.com/reports/53004) to Coinbase - 10 upvotes, $100
16. [Coinbase Android Application - Bitcoin Wallet Leaks OAuth Response Code](https://hackerone.com/reports/5314) to Coinbase - 9 upvotes, $1000
17. [Session Issue Maybe Can lead to huge loss [CRITICAL]](https://hackerone.com/reports/112496) to Coinbase - 9 upvotes, $1000
18. [S...

---
### Source: tops_by_program

Top reports from Automattic program at HackerOne:

1. [Denial of service to WP-JSON API by cache poisoning the CORS allow origin header](https://hackerone.com/reports/591302) to Automattic - 405 upvotes, $0
2. [Stored XSS in wordpress.com](https://hackerone.com/reports/733248) to Automattic - 355 upvotes, $0
3. [IDOR when editing users leads to Account Takeover without User Interaction at CrowdSignal](https://hackerone.com/reports/915114) to Automattic - 199 upvotes, $0
4. [IDOR leads to Edit Anyone's Blogs / Websites](https://hackerone.com/reports/974222) to Automattic - 175 upvotes, $0
5. [Sql injection on docs.atavist.com](https://hackerone.com/reports/1039315) to Automattic - 168 upvotes, $0
6. [SQL Injection Union Based](https://hackerone.com/reports/1046084) to Automattic - 135 upvotes, $0
7. [[intensedebate.com] SQL Injection Time Based On /js/commentAction/](https://hackerone.com/reports/1044698) to Automattic - 128 upvotes, $0
8. [Permanent DoS with one click.](https://hackerone.com/reports/975827) to Automattic - 127 upvotes, $0
9. [Email Verification bypass on signup](https://hackerone.com/reports/1040047) to Automattic - 127 upvotes, $0
10. [Stored XSS vulnerability in comments on *.wordpress.com](https://hackerone.com/reports/707720) to Automattic - 118 upvotes, $0
11. [XSS in Email Input [intensedebate.com]](https://hackerone.com/reports/1037714) to Automattic - 104 upvotes, $0
12. [SQL Injection  intensedebate.com](https://hackerone.com/reports/1069561) to Automattic - 100 upvotes, $0
13. [Stored XSS on app.crowdsignal.com + your-subdomain.survey.fm via Embed Media](https://hackerone.com/reports/920005) to Automattic - 95 upvotes, $0
14. [Woocommerce SQL Injection in WC_Report_Coupon_Usage](https://hackerone.com/reports/3198980) to Automattic - 93 upvotes, $0
15. [IDOR when moving contents at CrowdSignal](https://hackerone.com/reports/915127) to Automattic - 92 upvotes, $0
16. [DOM-Based XSS in tumblr.com](https://hackerone.com/reports/882546) to Auto...

---
### Source: tops_by_program

Top reports from Node.js third-party modules program at HackerOne:

1. [[http_server] Stored XSS in the filename when directories listing](https://hackerone.com/reports/578138) to Node.js third-party modules - 61 upvotes, $0
2. [Server-Side Request Forgery (SSRF) in Ghost CMS ](https://hackerone.com/reports/793704) to Node.js third-party modules - 42 upvotes, $0
3. [property-expr - Prototype pollution](https://hackerone.com/reports/910206) to Node.js third-party modules - 33 upvotes, $0
4. [[socket.io] Cross-Site Websocket Hijacking ](https://hackerone.com/reports/931197) to Node.js third-party modules - 27 upvotes, $0
5. [Fastify denial-of-service vulnerability with large JSON payloads](https://hackerone.com/reports/303632) to Node.js third-party modules - 25 upvotes, $0
6. [Pixel flood attack cause the javascript heap out of memory](https://hackerone.com/reports/842462) to Node.js third-party modules - 25 upvotes, $0
7. [[Uppy] Internal Server side request forgery (bypass of #786956)](https://hackerone.com/reports/891270) to Node.js third-party modules - 23 upvotes, $0
8. [Server Side Request Forgery in Uppy npm module](https://hackerone.com/reports/786956) to Node.js third-party modules - 22 upvotes, $0
9. [[takeapeek] XSS via HTML tag injection in directory lisiting page](https://hackerone.com/reports/490728) to Node.js third-party modules - 21 upvotes, $0
10. [[seeftl] Stored XSS when directory listing via filename.](https://hackerone.com/reports/665302) to Node.js third-party modules - 20 upvotes, $0
11. [Prototype pollution attack (lodash)](https://hackerone.com/reports/712065) to Node.js third-party modules - 20 upvotes, $0
12. [[glance] Access unlisted internal files/folders revealing sensitive information](https://hackerone.com/reports/490379) to Node.js third-party modules - 19 upvotes, $0
13. [bunyan - RCE via insecure command formatting](https://hackerone.com/reports/902739) to Node.js third-party modules - 17 upvotes, $0
14. [[buttle] Unsafe rendering ...

---
### Source: tops_by_program

Top reports from Acronis program at HackerOne:

1. [SQL Injection in agent-manager](https://hackerone.com/reports/962889) to Acronis - 235 upvotes, $0
2. [bypass sql injection #1109311](https://hackerone.com/reports/1224660) to Acronis - 162 upvotes, $0
3. [IDOR vulnerability (Price manipulation)](https://hackerone.com/reports/1403176) to Acronis - 145 upvotes, $0
4. [Ticket Trick at https://account.acronis.com](https://hackerone.com/reports/999765) to Acronis - 141 upvotes, $0
5. [[oem.acronis.com] Reflected Cross Site Scripting ](https://hackerone.com/reports/2038943) to Acronis - 132 upvotes, $100
6. [Stored XSS in backup scanning plan name](https://hackerone.com/reports/961046) to Acronis - 120 upvotes, $500
7. [IP restriction bypass via X-Forwarded-For header](https://hackerone.com/reports/1224089) to Acronis - 120 upvotes, $250
8. [SQL injection on admin.acronis.host development web service](https://hackerone.com/reports/923020) to Acronis - 117 upvotes, $250
9. [Attacker Can Access to any Ticket Support on https://www.devicelock.com/support/](https://hackerone.com/reports/1124974) to Acronis - 107 upvotes, $0
10. [Rate limit bypass on passport.acronis.work using X-Forwarded-For request header](https://hackerone.com/reports/2627062) to Acronis - 103 upvotes, $250
11. [SQL injection in  https://www.acronis.cz/ via the log parameter](https://hackerone.com/reports/1109311) to Acronis - 100 upvotes, $0
12. [Flash Based Reflected XSS on www.grouplogic.com/jwplayer/player.swf](https://hackerone.com/reports/859806) to Acronis - 88 upvotes, $0
13. [Reflected XSS on http://www.grouplogic.com/files/glidownload/verify.asp](https://hackerone.com/reports/859395) to Acronis - 84 upvotes, $0
14. [ Potential XSS Vulnerability in Acronis Login Callback URL](https://hackerone.com/reports/2611305) to Acronis - 81 upvotes, $0
15. [Delete any user's added Email,Telephone,Fax,Address,Skype via csrf in (https://academy.acronis.com/)](https://hackerone.com/reports/709537) to Acronis ...

---
### Source: tops_by_program

Top reports from QIWI program at HackerOne:

1. [SQL injection on contactws.contact-sys.com in TScenObject action ScenObjects leads to remote code execution](https://hackerone.com/reports/816254) to QIWI - 475 upvotes, $0
2. [Unauthenticated SSRF in jira.tochka.com leading to RCE in confluence.bank24.int](https://hackerone.com/reports/713900) to QIWI - 221 upvotes, $0
3. [Remote Code Execution on contactws.contact-sys.com via SQL injection in TCertObject operation "Delete"](https://hackerone.com/reports/816086) to QIWI - 194 upvotes, $0
4. [MobileIron Unauthenticated RCE on mdm.qiwi.com with WAF bypass](https://hackerone.com/reports/983548) to QIWI - 148 upvotes, $0
5. [SQL injection on contactws.contact-sys.com in TRateObject.AddForOffice in USER_ID parameter leads to remote code execution](https://hackerone.com/reports/816560) to QIWI - 118 upvotes, $0
6. [account takeover https://qiwi.me ](https://hackerone.com/reports/685304) to QIWI - 106 upvotes, $0
7. [account takeover https://idea.qiwi.com/ ](https://hackerone.com/reports/464426) to QIWI - 87 upvotes, $0
8. [Remote Code Execution on contactws.contact-sys.com via SQL injection in TAktifBankObject.GetOrder in parameter DOC_ID](https://hackerone.com/reports/1104120) to QIWI - 84 upvotes, $0
9. [SSRF на https://qiwi.com с помощью "Prerender HAR Capturer"](https://hackerone.com/reports/1153862) to QIWI - 77 upvotes, $0
10. [DOM XSS triggered in secure support desk](https://hackerone.com/reports/512065) to QIWI - 66 upvotes, $0
11. [account takeover through password reset in url https://reklama.tochka.com/](https://hackerone.com/reports/1379842) to QIWI - 57 upvotes, $0
12. [Обход комиссии на переводы](https://hackerone.com/reports/604560) to QIWI - 56 upvotes, $0
13. [XXE on ██████████ by bypassing WAF ████](https://hackerone.com/reports/433996) to QIWI - 53 upvotes, $0
14. [Remote Code Execution on contactws.contact-sys.com via SQL injection in TPrabhuObject.BeginOrder in parameter DOC_ID](https://hackerone.com/...

---
### Source: tops_by_program

Top reports from Nextcloud program at HackerOne:

1. [Code injection possible with malformed Nextcloud Talk chat commands](https://hackerone.com/reports/851807) to Nextcloud - 317 upvotes, $0
2. [User can delete data in shared folders he's not autorized to access](https://hackerone.com/reports/642515) to Nextcloud - 172 upvotes, $0
3. [Access to all files of remote user through shared file](https://hackerone.com/reports/258084) to Nextcloud - 151 upvotes, $0
4. [Attacker can obtain write access to any federated share/public link](https://hackerone.com/reports/1170024) to Nextcloud - 142 upvotes, $4000
5. [Missing ownership check on remote wipe endpoint](https://hackerone.com/reports/819807) to Nextcloud - 139 upvotes, $500
6. [Remote Code Execution via Extract App Plugin](https://hackerone.com/reports/546753) to Nextcloud - 124 upvotes, $0
7. [Sensitive Information Disclosure via Back Button Post Logout on https://apps.nextcloud.com/account/](https://hackerone.com/reports/2946927) to Nextcloud - 112 upvotes, $0
8. [Re-Sharing allows increase of privileges](https://hackerone.com/reports/889243) to Nextcloud - 91 upvotes, $0
9. [No rate limiting for confirmation email lead to huge Mass mailings](https://hackerone.com/reports/997070) to Nextcloud - 82 upvotes, $0
10. [WebAuthn app was updated based on public key](https://hackerone.com/reports/3360354) to Nextcloud - 81 upvotes, $750
11. [RCE on Wordpress website](https://hackerone.com/reports/2248328) to Nextcloud - 80 upvotes, $0
12. [Stored XSS Vulnerability via SVG File](https://hackerone.com/reports/3357808) to Nextcloud - 79 upvotes, $150
13. [User deletion is not handled properly everywhere](https://hackerone.com/reports/1200700) to Nextcloud - 78 upvotes, $1000
14. [CSRF protection on OIDC login is broken](https://hackerone.com/reports/1878381) to Nextcloud - 76 upvotes, $500
15. [Arbitrary SQL command injection](https://hackerone.com/reports/508487) to Nextcloud - 76 upvotes, $0
16. [Nextcloud Desktop Client RC...

---
### Source: tops_by_program

Top reports from Starbucks program at HackerOne:

1. [SQL Injection Extracts Starbucks Enterprise Accounting, Financial, Payroll Database](https://hackerone.com/reports/531051) to Starbucks - 788 upvotes, $0
2. [JumpCloud API Key leaked via Open Github Repository.](https://hackerone.com/reports/716292) to Starbucks - 734 upvotes, $0
3. [Webshell via File Upload on ecjobs.starbucks.com.cn](https://hackerone.com/reports/506646) to Starbucks - 686 upvotes, $0
4. [RCE and Complete Server Takeover of http://www.█████.starbucks.com.sg/](https://hackerone.com/reports/502758) to Starbucks - 569 upvotes, $0
5. [XXE at ecjobs.starbucks.com.cn/retail/hxpublic_v6/hxdynamicpage6.aspx](https://hackerone.com/reports/500515) to Starbucks - 318 upvotes, $0
6. [Subdomain takeover of datacafe-cert.starbucks.com](https://hackerone.com/reports/665398) to Starbucks - 310 upvotes, $0
7. [Singapore - Account Takeover via IDOR](https://hackerone.com/reports/876300) to Starbucks - 257 upvotes, $0
8. [Unrestricted File Upload Leads to RCE on mobile.starbucks.com.sg](https://hackerone.com/reports/1027822) to Starbucks - 244 upvotes, $0
9. [Misuse of an authentication cookie combined with a path traversal on app.starbucks.com permitted access to restricted data](https://hackerone.com/reports/876295) to Starbucks - 236 upvotes, $0
10. [Blind SQLi leading to RCE, from Unauthenticated access to a test API Webservice](https://hackerone.com/reports/592400) to Starbucks - 233 upvotes, $0
11. [Blind SQL Injection on starbucks.com.gt and WAF Bypass  :*](https://hackerone.com/reports/549355) to Starbucks - 208 upvotes, $0
12. [sdrc.starbucks.com - Information Disclosure via unsecured attachment directory](https://hackerone.com/reports/769016) to Starbucks - 197 upvotes, $0
13. [Reflected Cross site Scripting (XSS) on www.starbucks.com](https://hackerone.com/reports/438240) to Starbucks - 180 upvotes, $0
14. [Bug in GraphQL and API integration leads to limited user address disclosure](https://hackerone.c...

---
### Source: tops_by_program

Top reports from PHP (IBB) program at HackerOne:

1. [In correct casting from size_t to int lead to heap overflow in mcrypt_generic](https://hackerone.com/reports/152398) to PHP (IBB) - 81 upvotes, $1000
2. [Heap Buffer Overflow (READ: 4) in phar_parse_pharfile](https://hackerone.com/reports/477344) to PHP (IBB) - 72 upvotes, $1500
3. [GMP Deserialization Type Confusion Vulnerability [MyBB \<= 1.8.3 RCE Vulnerability]](https://hackerone.com/reports/198734) to PHP (IBB) - 64 upvotes, $1500
4. [Type Confusion Vulnerability - SOAP / make_http_soap_request()](https://hackerone.com/reports/116773) to PHP (IBB) - 64 upvotes, $1000
5. [Out-of-bounds read in iconv.c:_php_iconv_mime_decode() due to integer overflow](https://hackerone.com/reports/593229) to PHP (IBB) - 58 upvotes, $1500
6. [Inappropriate URL parsing may cause security risk!](https://hackerone.com/reports/305974) to PHP (IBB) - 52 upvotes, $1000
7. [Heap overflow in mysqlnd related to BIT fields (CVE-2016-7412)](https://hackerone.com/reports/176279) to PHP (IBB) - 50 upvotes, $1000
8. [DOS in stream filters](https://hackerone.com/reports/505278) to PHP (IBB) - 44 upvotes, $1500
9. [Int Overflow lead to Heap OverFlow in exif_thumbnail_extract of exif.c](https://hackerone.com/reports/384477) to PHP (IBB) - 42 upvotes, $500
10. [mb_strtolower (UTF-32LE): stack-buffer-overflow at php_unicode_tolower_full (CVE-2020-7065)](https://hackerone.com/reports/838127) to PHP (IBB) - 40 upvotes, $1500
11. [CVE-2019-11043: a buffer underflow in fpm_main.c can lead to RCE in php-fpm](https://hackerone.com/reports/722327) to PHP (IBB) - 36 upvotes, $1500
12. [PHP mbstring / Oniguruma multiple remote heap/stack corruptions](https://hackerone.com/reports/237915) to PHP (IBB) - 35 upvotes, $1500
13. [select_colors write out-of-bounds](https://hackerone.com/reports/161189) to PHP (IBB) - 23 upvotes, $1000
14. [Out of Bounds Memory Read in exif_scan_thumbnail](https://hackerone.com/reports/675578) to PHP (IBB) - 20 upvotes, $1500
15...

---
### Source: tops_by_program

Top reports from The Internet program at HackerOne:

1. [Key Reinstallation Attacks: Breaking WPA2 by forcing nonce reuse](https://hackerone.com/reports/286740) to The Internet - 190 upvotes, $25000
2. [Ubuntu Linux privilege escalation (dirty_sock)](https://hackerone.com/reports/496285) to The Internet - 101 upvotes, $1000
3. [RCE via ssh:// URIs in multiple VCS ](https://hackerone.com/reports/260005) to The Internet - 38 upvotes, $3000
4. [Race Conditions in OAuth 2 API implementations](https://hackerone.com/reports/55140) to The Internet - 35 upvotes, $2500
5. [ACME TLS-SNI-01/02 challenge vulnerable when combined with shared hosting providers](https://hackerone.com/reports/304378) to The Internet - 34 upvotes, $0
6. [ZeroMQ libzmq remote code execution](https://hackerone.com/reports/477073) to The Internet - 29 upvotes, $1000
7. [Mailsploit: a sender spoofing bug in over 30 email clients](https://hackerone.com/reports/295339) to The Internet - 27 upvotes, $0
8. [4 severe remote + several minor OpenVPN vulnerabilities](https://hackerone.com/reports/242579) to The Internet - 27 upvotes, $0
9. [DOMPurify bypass](https://hackerone.com/reports/1024734) to The Internet - 23 upvotes, $0
10. [Insufficient shell characters filtering leads to (potentially remote) code execution (CVE-2016-3714)](https://hackerone.com/reports/143966) to The Internet - 21 upvotes, $7500
11. [TLS Virtual Host Confusion](https://hackerone.com/reports/501) to The Internet - 19 upvotes, $7500
12. [Multiple HTTP Smuggling reports](https://hackerone.com/reports/648434) to The Internet - 16 upvotes, $0
13. [GNU Bourne-Again Shell (Bash) 'Shellshock' Vulnerability](https://hackerone.com/reports/29839) to The Internet - 15 upvotes, $20000
14. [CVE-2019-5736: Escape from Docker and Kubernetes containers to root on host](https://hackerone.com/reports/495495) to The Internet - 14 upvotes, $1000
15. [TLS Triple Handshake Attack](https://hackerone.com/reports/7277) to The Internet - 12 upvotes, $7500
16. ...

---
### Source: tops_by_program

Top reports from Shopify program at HackerOne:

1. [Takeover an account that doesn't have a Shopify ID and more](https://hackerone.com/reports/867513) to Shopify - 2982 upvotes, $0
2. [Email Confirmation Bypass in myshop.myshopify.com that Leads to Full Privilege Escalation to Any Shop Owner by Taking Advantage of the Shopify SSO](https://hackerone.com/reports/791775) to Shopify - 1907 upvotes, $0
3. [Github access token exposure](https://hackerone.com/reports/1087489) to Shopify - 1498 upvotes, $50000
4. [[Part II] Email Confirmation Bypass in myshop.myshopify.com that Leads to Full Privilege Escalation](https://hackerone.com/reports/796808) to Shopify - 893 upvotes, $0
5. [H1514 Remote Code Execution on kitcrm using bulk customer update of Priority Products](https://hackerone.com/reports/422944) to Shopify - 829 upvotes, $0
6. [SSRF in Exchange leads to ROOT access in all instances](https://hackerone.com/reports/341876) to Shopify - 574 upvotes, $0
7. [Email Confirmation Bypass in your-store.myshopify.com which leads to privilege escalation](https://hackerone.com/reports/910300) to Shopify - 557 upvotes, $0
8. [Shopify Stocky App OAuth Misconfiguration](https://hackerone.com/reports/740989) to Shopify - 524 upvotes, $0
9. [H1514 Server Side Template Injection in Return Magic email templates?](https://hackerone.com/reports/423541) to Shopify - 408 upvotes, $0
10. [H1514 Ability to MiTM Shopify PoS Session to Takeover Communications](https://hackerone.com/reports/423467) to Shopify - 371 upvotes, $0
11. [XSS while logging using Google](https://hackerone.com/reports/691611) to Shopify - 340 upvotes, $1750
12. [Stored XSS in my staff name fired in another your internal panel](https://hackerone.com/reports/946053) to Shopify - 324 upvotes, $0
13. [Shopify admin authentication bypass using partners.shopify.com](https://hackerone.com/reports/270981) to Shopify - 308 upvotes, $0
14. [Able to Takeover Merchants Accounts Even They Have Already Setup SSO, After Bypassing the...

---
### Source: tops_by_program

Top reports from Weblate program at HackerOne:

1. [exposure of personal IP address via email.](https://hackerone.com/reports/3179850) to Weblate - 60 upvotes, $0
2. [Reset password cookie leads to account takeover](https://hackerone.com/reports/1004536) to Weblate - 38 upvotes, $0
3. [no captcha for register user and weak question attacker can spam email](https://hackerone.com/reports/236398) to Weblate - 29 upvotes, $0
4. [CSRF with logout action](https://hackerone.com/reports/1971589) to Weblate - 29 upvotes, $0
5. [Open Github Repo Leaking WEBLATE SECRET KEY](https://hackerone.com/reports/942146) to Weblate - 22 upvotes, $0
6. [HTML injection and information disclosure in support panel](https://hackerone.com/reports/634312) to Weblate - 20 upvotes, $0
7. [Race Condition allows to get more free trials and get more than 100 languages and strings for free](https://hackerone.com/reports/1087188) to Weblate - 19 upvotes, $0
8. [Uploaded XLF files result in External Entity Execution](https://hackerone.com/reports/232614) to Weblate - 18 upvotes, $0
9. [Rate Limit Bypass on login Page](https://hackerone.com/reports/224460) to Weblate - 17 upvotes, $0
10. [Broken Authentication – Session Token bug](https://hackerone.com/reports/400826) to Weblate - 17 upvotes, $0
11. [Insecure Account Removal #2](https://hackerone.com/reports/229532) to Weblate - 16 upvotes, $0
12. [Password Restriction](https://hackerone.com/reports/229920) to Weblate - 12 upvotes, $0
13. [DKIM records not present, Email Hijacking is possible.....](https://hackerone.com/reports/253926) to Weblate - 12 upvotes, $0
14. [No rate limiting for Remove Account lead to huge Mass mailings](https://hackerone.com/reports/1723445) to Weblate - 12 upvotes, $0
15. [no notification send to victim if attacker hacks/accesses his victims WebLate account.](https://hackerone.com/reports/282772) to Weblate - 11 upvotes, $0
16. [flood of comment no rate  limit on commnets \>\>  by using different user agent ](https://hacker...

---
### Source: tops_by_program

Top reports from New Relic program at HackerOne:

1. [Password theft login.newrelic.com via Request Smuggling](https://hackerone.com/reports/498052) to New Relic - 490 upvotes, $3000
2. [Unsafe charts embedding implementation leads to cross-account stored XSS and SSRF](https://hackerone.com/reports/708589) to New Relic - 225 upvotes, $0
3. [Account Takeover via Email ID Change and Forgot Password Functionality](https://hackerone.com/reports/1089467) to New Relic - 214 upvotes, $2048
4. [Cross-account stored XSS at embedded charts](https://hackerone.com/reports/709883) to New Relic - 158 upvotes, $0
5. [Stored XSS in notes (charts) because of insecure chart data JSON generation](https://hackerone.com/reports/507132) to New Relic - 147 upvotes, $0
6. [Reflected XSS in VPN Appliance](https://hackerone.com/reports/1386438) to New Relic - 104 upvotes, $0
7. [CSTI at Plugin page leading to active stored XSS (Publisher name)](https://hackerone.com/reports/587829) to New Relic - 92 upvotes, $0
8. [Stored XSS via malicious key value of Synthetics monitor tag when visiting an Insights dashboard with filtering enabled](https://hackerone.com/reports/1067321) to New Relic - 86 upvotes, $2123
9. [Urgent! Stored XSS at plugin's violations leading to account takeover](https://hackerone.com/reports/602527) to New Relic - 79 upvotes, $0
10. [IDOR via internal_api "users" endpoint ](https://hackerone.com/reports/349291) to New Relic - 77 upvotes, $1500
11. [Host Header Injection](https://hackerone.com/reports/698416) to New Relic - 70 upvotes, $0
12. [Internal API endpoint discloses full account name of email address associated with unconfirmed user](https://hackerone.com/reports/332381) to New Relic - 63 upvotes, $1500
13. [Insecure Infrastructure Integrations YML Loading leads to Windows Privilege Escalation](https://hackerone.com/reports/363971) to New Relic - 63 upvotes, $0
14. [[synthetics.newrelic.com] SMTP header injection leads to (mass) arbitrary email sending](https://hacker...

---
### Source: Don-No7_Hack-SQL

--
-- File generated with SQLiteStudio v3.2.1 on Sun JUNUARY 1 11:28:28 2022
--
-- Text encoding used: System
--
PRAGMA foreign_keys = off;
BEGIN TRANSACTION;

-- Table: Commands
CREATE TABLE Commands (Command_No INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL, Name TEXT REFERENCES Programs (Name) NOT NULL, Description TEXT NOT NULL, Command TEXT, File BLOB);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (1, 'Kerbrute', 'brute single user password', 'kerbrute bruteuers [flags]', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (2, 'Kerbrute', 'brute username:password combos from file or stdin', 'kerbrute brutforce [flags]', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (3, 'Kerbrute', 'test a single password agains a list of users', 'kerbrute passwordspray [flags]', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (4, 'Kerbrute', 'Enumerate valid domain usernames via kerberos', 'kerbrute userenum [flags]', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (5, 'Name-That-Hash', 'Find the hash type of a string', 'nth --text ''<hash>''', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (6, 'Name-That-Hash', 'Find the hash type of a file', 'nth --file <hash file>', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (7, 'Nmap', 'scan for vulnerabilites', 'nmap --script vuln <HOST_IP>', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (8, 'Nikto', 'Scan host for vulnerabilites', 'nikto -h <HOST_IP>', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (9, 'SMBClient', 'check for misconfigured anonymous login', 'smbclient -L \\\\<HOST_IP>', NULL);
INSERT INTO Commands (Command_No, Name, Description, Command, File) VALUES (10, 'Hydra', 'Brutforce a webpage looking for usernames', 'hydra -l <use...

---
### Source: who0xac_Pinakastra

# 🔱 Pinakastra

**AI-Powered Penetration Testing Framework with Automated Reconnaissance**

Pinakastra is an advanced reconnaissance and exploitation tool that combines passive/active enumeration with AI-powered vulnerability detection and exploitation. Built for penetration testers and bug bounty hunters.

[![GitHub stars](https://img.shields.io/github/stars/who0xac/Pinakastra?style=flat-square&logo=github)](https://github.com/who0xac/Pinakastra/stargazers)
[![Version](https://img.shields.io/badge/version-v1.0-brightgreen.svg)](https://github.com/who0xac/Pinakastra/releases)
[![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8.svg)](https://go.dev)
[![Platform](https://img.shields.io/badge/platform-Linux-green.svg)](https://www.linux.org)

---

## ✨ What Does Pinakastra Do?

1. **Discovers subdomains** - subfinder, findomain, assetfinder, sublist3r, chaos, crtsh, shodan, puredns
2. **Probes live hosts** - httpx
3. **Resolves IPs** - dnsx with ASN and geolocation
4. **Discovers URLs** - Katana (crawler) + GAU (archive scraper)
5. **Scans ports** - Nmap with AI-powered CVE detection
6. **Analyzes security** - Headers, CORS, TLS, secrets, cloud assets, takeover
7. **Actively exploits** - XSS, SQLi, SSRF, Open Redirect, Path Traversal, IDOR, JWT
8. **Generates reports** - JSON, CSV, TXT formats

---

## 🚀 Features

### 🔍 Reconnaissance
- **Subdomain Discovery** - 8 passive sources + DNS bruteforce
- **HTTP Probing** - Live host detection with tech fingerprinting
- **IP Resolution** - ASN lookups and geolocation
- **URL Discovery** - Katana + GAU with smart filtering
- **Port Scanning** - Nmap with service detection

**Smart URL Filtering:**
- Removes static assets (images, CSS, fonts) while preserving sensitive files
- Keeps .env, .sql, .bak, .config, .js files for security testing
- Prioritizes API, admin, auth, and upload endpoints
- Limits to 150 URLs/subdomain, 5 URLs/pattern (70% reduction)
- Ensures no sensitive points are missed

### 🛡️ Security Analysis
...

---
### Source: Flows

# OAuth 2.0 Flows Overview:    
OAuth 2.0 is an **authorization** protocol, but extending the protocol's functionality using OpenID Connect (OIDC) allows for **authentication** as well. 
Below is a brief overview of each flow. For more details and execution steps, refer to the specific directories for each flow.

> [!NOTE] If you are interested in digging further into the spec, check out [**RFC 6749**](https://datatracker.ietf.org/doc/html/rfc6749).


## Authorization Code Grant Flow    
This flow is used to acquire an Authorization Code (`auth_Code`) from the **`/authorize`** endpoint with the desired scope, which the user must first login (authentication) and consent to (authorization). 
    
The application will then need to redeem this `auth_code` for an `access_token` by making a request to the **`/token`** endpoint providing the `auth_code` and it's `client_secret`.    
    
Putting it all together: Once having an `access_token`, the application can access the resource(s) it was given permission to via the `scope` in the original request.

> [!NOTE] 💡 Auth Code Flow provides a secure, two-step process for obtaining tokens; best for server-side applications.

## Auth Code Grant Flow with PKCE
The `/Flows/Auth_Code_Flow/Auth_Code_wCert_Flow.ipynb` has an example on how to use the Auth Code Grant with PKCE

### Hybrid Flow - OpenID Connect
The Hybrid Flow extends the Authorization Code Grant Flow to be able to request both **`id_token`** and **`access_token`**. The **`access_token`** support is meant to be used as a more secure implicit flow replacement.

> [!NOTE] 💡 Combines immediate token access with secure authorization code exchange; flexible for applications needing quick authentication and secure authorization.

> [!NOTE] 📝 An insightful nuance here is that you are able to request any combination of the 3 (as long as it has been enabled in the App registrations): [`id_token`, `access_token`, `auth_code`]

#### Requirements to be able to request an `id_toke...

---
### Source: OpenID_Connect-OIDC

# Open ID Connect
Open ID Connect aka **OIDC** is an extension of OAuth 2.0 to provide **authentication**, as OAuth was only meant to be used for **authorization**.

There are a few different components that are necessary to understand if you are interested in knowing how it works and what is happening at a lower level as they interact with each other.

## Roles
There are four essential parties involved in the authentication & authorization flows:
1. Resource owner (End user)
2. Client (The App the user is trying to use)
3. Authorization Server (Identity Provider aka IdP)
4. Resource Server (The API/Resource we are attempting to access)

#### The diagram shows a high level view of how OIDC works:
```mermaid
graph TD
  A["Resource Owner (End User)"]
  A -->|1. Uses| B["App (Client)"]
  B -->|2. Requests Authentication| C["Authorization Server (IdP)"]
  C -->|3. Authenticates| A
  C -->|4. Returns ID Token| B
  B -->|5. Provides access_token to Service| D["Resource Server (a Protected Resource like an API)"]
```

## Tokens
There are three types of tokens: `id_token`, `access_token`, and `refresh_token`.
- See `JWT/JWT.md` for more information.

## OpenID configuration document
In OpenID Connect (OIDC) you have this idea of a Discovery endpoint with information related to the other endpoints required for authentication. For more details about this you can reference the [OpenID Connect Discovery 1.0 incorporating errata set 2](https://openid.net/specs/openid-connect-discovery-1_0.html) specification. 

This endpoint is called the **`OpenID Connect metadata document`** and the most common consumers of this data is the App's authentication libraries/code.

To find the location of this endpoint in Azure, within the portal go to Identity -> Applications -> App registrations -> `<Your Application>` and click Endpoints in the Overview page. You will find a list of all the endpoints related to your application including the `OpenID Connect metadata document`. If you go to this...

---
### Source: ory_fosite

**THIS DOCUMENT HAS MOVED**

This file is no longer being updated and kept for historical reasons. Please
check the [CHANGELOG](CHANGELOG.md) instead!

<!-- START doctoc generated TOC please keep comment here to allow auto update -->
<!-- DON'T EDIT THIS SECTION, INSTEAD RE-RUN doctoc TO UPDATE -->

- [0.28.0](#0280)
- [0.27.0](#0270)
  - [Conceptual Changes](#conceptual-changes)
  - [API Changes](#api-changes)
- [0.26.0](#0260)
- [0.24.0](#0240)
  - [Breaking change(s)](#breaking-changes)
    - [`fosite/handler/oauth2.JWTStrategy`](#fositehandleroauth2jwtstrategy)
    - [`OpenIDConnectRequestValidator.ValidatePrompt`](#openidconnectrequestvalidatorvalidateprompt)
- [0.23.0](#0230)
  - [Breaking change(s)](#breaking-changes-1)
    - [`Hasher`](#hasher)
- [0.22.0](#0220)
  - [Breaking change(s)](#breaking-changes-2)
    - [`JWTStrategy`](#jwtstrategy)
- [0.21.0](#0210)
  - [Changes to parsing of OAuth 2.0 Client `response_types`](#changes-to-parsing-of-oauth-20-client-response_types)
  - [`openid.DefaultStrategy` field name changed](#openiddefaultstrategy-field-name-changed)
  - [`oauth2.RS256JWTStrategy` was renamed and field name changed](#oauth2rs256jwtstrategy-was-renamed-and-field-name-changed)
  - [Adds `private_key_jwt` client authentication method](#adds-private_key_jwt-client-authentication-method)
  - [Response Type `id_token` no longer required for authorize_code flow](#response-type-id_token-no-longer-required-for-authorize_code-flow)
- [0.20.0](#0200)
- [Breaking Changes](#breaking-changes)
  - [JWT Claims](#jwt-claims)
  - [`AuthorizeCodeStorage`](#authorizecodestorage)
- [0.19.0](#0190)
- [0.18.0](#0180)
- [0.17.0](#0170)
- [0.16.0](#0160)
- [0.15.0](#0150)
- [0.14.0](#0140)
- [0.13.0](#0130)
  - [Breaking changes](#breaking-changes)
- [0.12.0](#0120)
  - [Breaking changes](#breaking-changes-1)
    - [Improved cryptographic methods](#improved-cryptographic-methods)
- [0.11.0](#0110)
  - [Non-breaking changes](#non-breaking-changes)
    - [Storage adapt...

---
### Source: ory_fosite

<h1 align="center"><img src="./docs/image/banner_fosite.png" alt="ORY Fosite - Security-first OAuth2 framework"></h1>

[![Build Status](https://travis-ci.org/ory/fosite.svg?branch=master)](https://travis-ci.org/ory/fosite?branch=master)
[![Coverage Status](https://coveralls.io/repos/ory/fosite/badge.svg?branch=master&service=github&foo)](https://coveralls.io/github/ory/fosite?branch=master)
[![Go Report Card](https://goreportcard.com/badge/ory/fosite)](https://goreportcard.com/report/ory/fosite)

[![Join the chat at https://www.ory.sh/chat](https://img.shields.io/badge/join-chat-00cc99.svg)](https://www.ory.sh/chat)

**The security first OAuth2 & OpenID Connect framework for
[Go](https://golang.org).** Built simple, powerful and extensible. This library
implements peer-reviewed [IETF RFC6749](https://tools.ietf.org/html/rfc6749),
counterfeits weaknesses covered in peer-reviewed
[IETF RFC6819](https://tools.ietf.org/html/rfc6819) and countermeasures various
database attack scenarios, keeping your application safe when that hacker
penetrates or leaks your database. OpenID Connect is implemented according to
[OpenID Connect Core 1.0 incorporating errata set 1](https://openid.net/specs/openid-connect-core-1_0.html)
and includes all flows: code, implicit, hybrid.

This library considered and implemented:

- [The OAuth 2.0 Authorization Framework](https://tools.ietf.org/html/rfc6749)
- [OAuth 2.0 Multiple Response Type Encoding Practices](https://openid.net/specs/oauth-v2-multiple-response-types-1_0.html)
- [OAuth 2.0 Threat Model and Security Considerations](https://tools.ietf.org/html/rfc6819)
- [Proof Key for Code Exchange by OAuth Public Clients](https://tools.ietf.org/html/rfc7636)
- [OAuth 2.0 for Native Apps](https://tools.ietf.org/html/rfc8252)
- [OpenID Connect Core 1.0](https://openid.net/specs/openid-connect-core-1_0.html)
- [OAuth 2.0 Pushed Authorization Request](https://datatracker.ietf.org/doc/html/rfc9126)

OAuth2 and OpenID Connect are difficult protocols...

---
### Source: how-tos

# Client Credentials Grant

The following example configures a _fosite_ _OAuth2 Provider_ for issuing _JWT_
_access tokens_ using the _Client Credentials Grant_. This grant allows a client
to request access tokens using only its client credentials at the _Token
Endpoint_(see
[rfc6749 Section 4.4](https://tools.ietf.org/html/rfc6749#section-4.4). For this
aim, this _how-to_ configures:

- RSA _JWT Strategy_ to sign JWT _access tokens_
- _Token Endpoint_ http handler
- A `fosite.OAuth2Provider` that provides the following services:
  - Create and validate
    [_OAuth2 Access Token Requests_](https://tools.ietf.org/html/rfc6749#section-4.1.3)
    with _Client Credentials Grant_
  - Create an
    [_Access Token Response_](https://tools.ietf.org/html/rfc6749#section-4.1.4)
    and
  - Sends a [successful](https://tools.ietf.org/html/rfc6749#section-5.1) or
    [error](https://tools.ietf.org/html/rfc6749#section-5.2) HTTP response to
    client

## Code Example

`token_handler.go`

````golang
package main

import (
	"net/http"

	"github.com/ory/fosite"
	"github.com/ory/fosite/handler/oauth2"
)

type tokenHandler struct {
	oauth fosite.OAuth2Provider
}

func (t *tokenHandler) TokenHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// A JWT session allows to configure JWT
	// header, body and claims for the *access token*.
	// Sessions also keeps data between calls in a flow
	// but the client credentials flow only uses the Token Endpoint
	session := &oauth2.JWTSession{}

	// NewAccessRequest creates an [Access Token Request](https://tools.ietf.org/html/rfc6749#section-4.1.3)
	// if the given http request is valid.
	ar, err := t.oauth.NewAccessRequest(ctx, r, session)
	if err != nil {
		t.oauth.WriteAccessError(w, ar, err)
		return
	}

	// NewAccessResponse creates a [Access Token Response](https://tools.ietf.org/html/rfc6749#section-4.1.4)
	// from a *Access Token Request*.
	// This response has methods and attributes to setup a valid RFC response
	// ...

---
### Source: Erdemstar_VulnerableApp4APISecurity


# VulnerableApp4APISecurity

This repository was developed using .NET 7.0 API technology based on findings listed in the OWASP 2019 API Security Top 10. This project has been developed to be used as an example project while explaining API Security and to easily generate attack scenarios while companies are trying the products they test to ensure API Security. In addition, Mongo was used as the database in the project, and it was developed considering Clean Architecture and Solid Principles as much as possible.

 **The project will be examined under the following headings.**

- 1 - Vulnerabilities
- 2 - Run
	- 2.1 - Running via IDE
	- 2.2 - Running from Container
	- 2.3 - Running from Docker-compose
	- 2.4 - Running from Kubernetes
- 3 - Dummy Traffics
	- 3.1 - Available Side
	- 3.2 - Updatable Side
- 4 - API Details Documentations 
	- 4.1 - Postman Collection
	- 4.2 - Excel of API Details 
- 5 - API Security Presentation

## 1 - Vulnerabilities
The vulnerabilities on the developed application are as follows. While some of these vulnerabilities can be found directly, some have been developed to find and exploit indirectly (Path/Arguments fuzzing, Brute-force/rate limit) to simulate real-life scenarios.

-  **API 01:2019** — Broken object level authorization
-  **API 02:2019** — Broken authentication
-  **API 03:2019** — Excessive data exposure
-  **API 04:2019** — Lack of resources and rate limiting
-  **API 05:2019** — Broken function level authorization
-  **API 06:2019** — Mass assignment
-  **API 07:2019** — Security misconfiguration
-  **API 08:2019** — Injection
-  **API 09:2019** — Improper Assets Management : *soon*
-  **API 10:2019** — Insufficient logging and monitoring


## 2 - Run
Below is an explanation for running the developed application.

### 2.1 -  Running via IDE
Since the project was developed with .NET 7.0, it can be run platform-independently. For this, if you have .NET 7.0 SDK and Visual Studio in terms of easy use, it will be enough for it to...

---
### Source: abigailajohn_VVMA

# VVMA
<p align="center">
<img src="vvma.png" >
</p>

Very Vulnerable Management API (VVMA) is an intentionally vulnerable RESTful API built with Node.js for educational and testing purposes. It is designed to help security professionals, developers, and learners understand and mitigate common API security risks. VVMA intentionally includes vulnerabilities from the OWASP Top 10 API Security Risks, allowing users to explore and test security flaws in user management, group management, and password reset systems.

It is a valuable resource for improving application security skills through hands-on practice and code review.

## Features 💡
### User Endpoints:
- Create a new user
- Retrieve user details
- Update user information
- Delete a user

### Group Endpoints:
- List all groups
- Retrieve a group by ID
- Create a new group (an invite code generated)
- Join groups (by ID or via invite URL)
- Refresh a group invite code
- Update group details (admins only)
- Delete a group (creator only)
- Manage group membership (remove/promote members)

### Password Reset Endpoints:
- Request password reset
- Verify OTP

## List of Vulnerabilities🐞
- Weak Password Policy
- Broken Authentication
- Broken Object Level Authorization (BOLA)
- Broken Function Level Authorization (BFLA)
- Weak JWT Implementation
- Broken Object Property Level Authorization (BOPLA)
- SQL Injection
- Weak Secret Key
- Email Enumeration
- Server-Side Request Forgery (SSRF)
- Improper Inventory Management 
- No Rate Limiting 
- Plaintext Password Storage

## Installation & Setup 🚀

### Using Docker Compose (Recommended)
Prerequisites
- Docker
- Docker compose

1. Clone the repository
```bash
git clone https://github.com/abigailajohn/VVMA.git
cd VVMA
```

2. Start the services
```bash
docker-compose up --build -d 
```
This will start the API, database, and MailHog.

3. Check running containers
```bash
docker ps
```
API Base URL: http://localhost:3000, Swagger Docs: http://localhost:3000/api-docs & MailHog UI:...

---
### Source: brace-expansion

# brace-expansion

[Brace expansion](https://www.gnu.org/software/bash/manual/html_node/Brace-Expansion.html), 
as known from sh/bash, in JavaScript.

[![build status](https://secure.travis-ci.org/juliangruber/brace-expansion.svg)](http://travis-ci.org/juliangruber/brace-expansion)
[![downloads](https://img.shields.io/npm/dm/brace-expansion.svg)](https://www.npmjs.org/package/brace-expansion)
[![Greenkeeper badge](https://badges.greenkeeper.io/juliangruber/brace-expansion.svg)](https://greenkeeper.io/)

[![testling badge](https://ci.testling.com/juliangruber/brace-expansion.png)](https://ci.testling.com/juliangruber/brace-expansion)

## Example

```js
var expand = require('brace-expansion');

expand('file-{a,b,c}.jpg')
// => ['file-a.jpg', 'file-b.jpg', 'file-c.jpg']

expand('-v{,,}')
// => ['-v', '-v', '-v']

expand('file{0..2}.jpg')
// => ['file0.jpg', 'file1.jpg', 'file2.jpg']

expand('file-{a..c}.jpg')
// => ['file-a.jpg', 'file-b.jpg', 'file-c.jpg']

expand('file{2..0}.jpg')
// => ['file2.jpg', 'file1.jpg', 'file0.jpg']

expand('file{0..4..2}.jpg')
// => ['file0.jpg', 'file2.jpg', 'file4.jpg']

expand('file-{a..e..2}.jpg')
// => ['file-a.jpg', 'file-c.jpg', 'file-e.jpg']

expand('file{00..10..5}.jpg')
// => ['file00.jpg', 'file05.jpg', 'file10.jpg']

expand('{{A..C},{a..c}}')
// => ['A', 'B', 'C', 'a', 'b', 'c']

expand('ppp{,config,oe{,conf}}')
// => ['ppp', 'pppconfig', 'pppoe', 'pppoeconf']
```

## API

```js
var expand = require('brace-expansion');
```

### var expanded = expand(str)

Return an array of all possible and valid expansions of `str`. If none are
found, `[str]` is returned.

Valid expansions are:

```js
/^(.*,)+(.+)?$/
// {a,b,...}
```

A comma separated list of options, like `{a,b}` or `{a,{b,c}}` or `{,a,}`.

```js
/^-?\d+\.\.-?\d+(\.\.-?\d+)?$/
// {x..y[..incr]}
```

A numeric sequence from `x` to `y` inclusive, with optional increment.
If `x` or `y` start with a leading `0`, all the numbers will be padded
to have equal length. Negative numbe...

---
### Source: toidentifier

# toidentifier

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Build Status][github-actions-ci-image]][github-actions-ci-url]
[![Test Coverage][codecov-image]][codecov-url]

> Convert a string of words to a JavaScript identifier

## Install

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```bash
$ npm install toidentifier
```

## Example

```js
var toIdentifier = require('toidentifier')

console.log(toIdentifier('Bad Request'))
// => "BadRequest"
```

## API

This CommonJS module exports a single default function: `toIdentifier`.

### toIdentifier(string)

Given a string as the argument, it will be transformed according to
the following rules and the new string will be returned:

1. Split into words separated by space characters (`0x20`).
2. Upper case the first character of each word.
3. Join the words together with no separator.
4. Remove all non-word (`[0-9a-z_]`) characters.

## License

[MIT](LICENSE)

[codecov-image]: https://img.shields.io/codecov/c/github/component/toidentifier.svg
[codecov-url]: https://codecov.io/gh/component/toidentifier
[downloads-image]: https://img.shields.io/npm/dm/toidentifier.svg
[downloads-url]: https://npmjs.org/package/toidentifier
[github-actions-ci-image]: https://img.shields.io/github/workflow/status/component/toidentifier/ci/master?label=ci
[github-actions-ci-url]: https://github.com/component/toidentifier?query=workflow%3Aci
[npm-image]: https://img.shields.io/npm/v/toidentifier.svg
[npm-url]: https://npmjs.org/package/toidentifier


##

[npm]: https://www.npmjs.com/

[yarn]: https://yarnpkg.com/
...

---
### Source: cookie

# cookie

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Node.js Version][node-image]][node-url]
[![Build Status][ci-image]][ci-url]
[![Coverage Status][coveralls-image]][coveralls-url]

Basic HTTP cookie parser and serializer for HTTP servers.

## Installation

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install cookie
```

## API

```js
var cookie = require('cookie');
```

### cookie.parse(str, options)

Parse an HTTP `Cookie` header string and returning an object of all cookie name-value pairs.
The `str` argument is the string representing a `Cookie` header value and `options` is an
optional object containing additional parsing options.

```js
var cookies = cookie.parse('foo=bar; equation=E%3Dmc%5E2');
// { foo: 'bar', equation: 'E=mc^2' }
```

#### Options

`cookie.parse` accepts these properties in the options object.

##### decode

Specifies a function that will be used to decode a cookie's value. Since the value of a cookie
has a limited character set (and must be a simple string), this function can be used to decode
a previously-encoded cookie value into a JavaScript string or other object.

The default function is the global `decodeURIComponent`, which will decode any URL-encoded
sequences into their byte representations.

**note** if an error is thrown from this function, the original, non-decoded cookie value will
be returned as the cookie's value.

### cookie.serialize(name, value, options)

Serialize a cookie name-value pair into a `Set-Cookie` header string. The `name` argument is the
name for the cookie, the `value` argument is the value to set the cookie to, and the `options`
argument is an optional object containing additional serialization options.

```js
var setCookie = cookie.serialize('foo'...

---
### Source: accepts

# accepts

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build Status][github-actions-ci-image]][github-actions-ci-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Higher level content negotiation based on [negotiator](https://www.npmjs.com/package/negotiator).
Extracted from [koa](https://www.npmjs.com/package/koa) for general use.

In addition to negotiator, it allows:

- Allows types as an array or arguments list, ie `(['text/html', 'application/json'])`
  as well as `('text/html', 'application/json')`.
- Allows type shorthands such as `json`.
- Returns `false` when no types match
- Treats non-existent headers as `*`

## Installation

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install accepts
```

## API

```js
var accepts = require('accepts')
```

### accepts(req)

Create a new `Accepts` object for the given `req`.

#### .charset(charsets)

Return the first accepted charset. If nothing in `charsets` is accepted,
then `false` is returned.

#### .charsets()

Return the charsets that the request accepts, in the order of the client's
preference (most preferred first).

#### .encoding(encodings)

Return the first accepted encoding. If nothing in `encodings` is accepted,
then `false` is returned.

#### .encodings()

Return the encodings that the request accepts, in the order of the client's
preference (most preferred first).

#### .language(languages)

Return the first accepted language. If nothing in `languages` is accepted,
then `false` is returned.

#### .languages()

Return the languages that the request accepts, in the order of the client's
preference (most preferred first).

#### .type(types)

Return the first accepted type (and it is retu...

---
### Source: object-inspect

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [v1.13.3](https://github.com/inspect-js/object-inspect/compare/v1.13.2...v1.13.3) - 2024-11-09

### Commits

- [actions] split out node 10-20, and 20+ [`44395a8`](https://github.com/inspect-js/object-inspect/commit/44395a8fc1deda6718a5e125e86b9ffcaa1c7580)
- [Fix] `quoteStyle`: properly escape only the containing quotes [`5137f8f`](https://github.com/inspect-js/object-inspect/commit/5137f8f7bea69a7fc671bb683fd35f244f38fc52)
- [Refactor] clean up `quoteStyle` code [`450680c`](https://github.com/inspect-js/object-inspect/commit/450680cd50de4e689ee3b8e1d6db3a1bcf3fc18c)
- [Tests] add `quoteStyle` escaping tests [`e997c59`](https://github.com/inspect-js/object-inspect/commit/e997c595aeaea84fd98ca35d7e1c3b5ab3ae26e0)
- [Dev Deps] update `auto-changelog`, `es-value-fixtures`, `tape` [`d5a469c`](https://github.com/inspect-js/object-inspect/commit/d5a469c99ec07ccaeafc36ac4b36a93285086d48)
- [Tests] replace `aud` with `npm audit` [`fb7815f`](https://github.com/inspect-js/object-inspect/commit/fb7815f9b72cae277a04f65bbb0543f85b88be62)
- [Dev Deps] update `mock-property` [`11c817b`](https://github.com/inspect-js/object-inspect/commit/11c817bf10392aa017755962ba6bc89d731359ee)

## [v1.13.2](https://github.com/inspect-js/object-inspect/compare/v1.13.1...v1.13.2) - 2024-06-21

### Commits

- [readme] update badges [`8a51e6b`](https://github.com/inspect-js/object-inspect/commit/8a51e6bedaf389ec40cc4659e9df53e8543d176e)
- [Dev Deps] update `@ljharb/eslint-config`, `tape` [`ef05f58`](https://github.com/inspect-js/object-inspect/commit/ef05f58c9761a41416ab907299bf0fa79517014b)
- [Dev Deps] update `error-cause`, `has-tostringtag`, `tape` [`c0c6c26`](https://github.com/inspect-js/object-inspect/commit/c0c6c26c44cee6671f7c5d43d2b91d27c5c...

---
### Source: body-parser

1.20.3 / 2024-09-10
===================

  * deps: qs@6.13.0
  * add `depth` option to customize the depth level in the parser
  * IMPORTANT: The default `depth` level for parsing URL-encoded data is now `32` (previously was `Infinity`)

1.20.2 / 2023-02-21
===================

  * Fix strict json error message on Node.js 19+
  * deps: content-type@~1.0.5
    - perf: skip value escaping when unnecessary
  * deps: raw-body@2.5.2

1.20.1 / 2022-10-06
===================

  * deps: qs@6.11.0
  * perf: remove unnecessary object clone

1.20.0 / 2022-04-02
===================

  * Fix error message for json parse whitespace in `strict`
  * Fix internal error when inflated body exceeds limit
  * Prevent loss of async hooks context
  * Prevent hanging when request already read
  * deps: depd@2.0.0
    - Replace internal `eval` usage with `Function` constructor
    - Use instance methods on `process` to check for listeners
  * deps: http-errors@2.0.0
    - deps: depd@2.0.0
    - deps: statuses@2.0.1
  * deps: on-finished@2.4.1
  * deps: qs@6.10.3
  * deps: raw-body@2.5.1
    - deps: http-errors@2.0.0

1.19.2 / 2022-02-15
===================

  * deps: bytes@3.1.2
  * deps: qs@6.9.7
    * Fix handling of `__proto__` keys
  * deps: raw-body@2.4.3
    - deps: bytes@3.1.2

1.19.1 / 2021-12-10
===================

  * deps: bytes@3.1.1
  * deps: http-errors@1.8.1
    - deps: inherits@2.0.4
    - deps: toidentifier@1.0.1
    - deps: setprototypeof@1.2.0
  * deps: qs@6.9.6
  * deps: raw-body@2.4.2
    - deps: bytes@3.1.1
    - deps: http-errors@1.8.1
  * deps: safe-buffer@5.2.1
  * deps: type-is@~1.6.18

1.19.0 / 2019-04-25
===================

  * deps: bytes@3.1.0
    - Add petabyte (`pb`) support
  * deps: http-errors@1.7.2
    - Set constructor name when possible
    - deps: setprototypeof@1.1.1
    - deps: statuses@'>= 1.5.0 < 2'
  * deps: iconv-lite@0.4.24
    - Added encoding MIK
  * deps: qs@6.7.0
    - Fix parsing array brackets after index
  * deps: raw-body@2.4.0
    - d...

---
### Source: body-parser

# body-parser

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Build Status][ci-image]][ci-url]
[![Test Coverage][coveralls-image]][coveralls-url]
[![OpenSSF Scorecard Badge][ossf-scorecard-badge]][ossf-scorecard-visualizer]

Node.js body parsing middleware.

Parse incoming request bodies in a middleware before your handlers, available
under the `req.body` property.

**Note** As `req.body`'s shape is based on user-controlled input, all
properties and values in this object are untrusted and should be validated
before trusting. For example, `req.body.foo.toString()` may fail in multiple
ways, for example the `foo` property may not be there or may not be a string,
and `toString` may not be a function and instead a string or other user input.

[Learn about the anatomy of an HTTP transaction in Node.js](https://nodejs.org/en/docs/guides/anatomy-of-an-http-transaction/).

_This does not handle multipart bodies_, due to their complex and typically
large nature. For multipart bodies, you may be interested in the following
modules:

  * [busboy](https://www.npmjs.org/package/busboy#readme) and
    [connect-busboy](https://www.npmjs.org/package/connect-busboy#readme)
  * [multiparty](https://www.npmjs.org/package/multiparty#readme) and
    [connect-multiparty](https://www.npmjs.org/package/connect-multiparty#readme)
  * [formidable](https://www.npmjs.org/package/formidable#readme)
  * [multer](https://www.npmjs.org/package/multer#readme)

This module provides the following parsers:

  * [JSON body parser](#bodyparserjsonoptions)
  * [Raw body parser](#bodyparserrawoptions)
  * [Text body parser](#bodyparsertextoptions)
  * [URL-encoded form body parser](#bodyparserurlencodedoptions)

Other body parsers you might be interested in:

- [body](https://www.npmjs.org/package/body#readme)
- [co-body](https://www.npmjs.org/package/co-body#readme)

## Installation

```sh
$ npm install body-parser
```

## API

```js
var bodyParser = requ...

---
### Source: encodeurl

# Encode URL

Encode a URL to a percent-encoded form, excluding already-encoded sequences.

## Installation

```sh
npm install encodeurl
```

## API

```js
var encodeUrl = require('encodeurl')
```

### encodeUrl(url)

Encode a URL to a percent-encoded form, excluding already-encoded sequences.

This function accepts a URL and encodes all the non-URL code points (as UTF-8 byte sequences). It will not encode the "%" character unless it is not part of a valid sequence (`%20` will be left as-is, but `%foo` will be encoded as `%25foo`).

This encode is meant to be "safe" and does not throw errors. It will try as hard as it can to properly encode the given URL, including replacing any raw, unpaired surrogate pairs with the Unicode replacement character prior to encoding.

## Examples

### Encode a URL containing user-controlled data

```js
var encodeUrl = require('encodeurl')
var escapeHtml = require('escape-html')

http.createServer(function onRequest (req, res) {
  // get encoded form of inbound url
  var url = encodeUrl(req.url)

  // create html message
  var body = '<p>Location ' + escapeHtml(url) + ' not found</p>'

  // send a 404
  res.statusCode = 404
  res.setHeader('Content-Type', 'text/html; charset=UTF-8')
  res.setHeader('Content-Length', String(Buffer.byteLength(body, 'utf-8')))
  res.end(body, 'utf-8')
})
```

### Encode a URL for use in a header field

```js
var encodeUrl = require('encodeurl')
var escapeHtml = require('escape-html')
var url = require('url')

http.createServer(function onRequest (req, res) {
  // parse inbound url
  var href = url.parse(req)

  // set new host for redirect
  href.host = 'localhost'
  href.protocol = 'https:'
  href.slashes = true

  // create location header
  var location = encodeUrl(url.format(href))

  // create html message
  var body = '<p>Redirecting to new site: ' + escapeHtml(location) + '</p>'

  // send a 301
  res.statusCode = 301
  res.setHeader('Content-Type', 'text/html; charset=UTF-8')
  res.setHeader('Cont...

---
### Source: safe-buffer

# safe-buffer [![travis][travis-image]][travis-url] [![npm][npm-image]][npm-url] [![downloads][downloads-image]][downloads-url] [![javascript style guide][standard-image]][standard-url]

[travis-image]: https://img.shields.io/travis/feross/safe-buffer/master.svg
[travis-url]: https://travis-ci.org/feross/safe-buffer
[npm-image]: https://img.shields.io/npm/v/safe-buffer.svg
[npm-url]: https://npmjs.org/package/safe-buffer
[downloads-image]: https://img.shields.io/npm/dm/safe-buffer.svg
[downloads-url]: https://npmjs.org/package/safe-buffer
[standard-image]: https://img.shields.io/badge/code_style-standard-brightgreen.svg
[standard-url]: https://standardjs.com

#### Safer Node.js Buffer API

**Use the new Node.js Buffer APIs (`Buffer.from`, `Buffer.alloc`,
`Buffer.allocUnsafe`, `Buffer.allocUnsafeSlow`) in all versions of Node.js.**

**Uses the built-in implementation when available.**

## install

```
npm install safe-buffer
```

## usage

The goal of this package is to provide a safe replacement for the node.js `Buffer`.

It's a drop-in replacement for `Buffer`. You can use it by adding one `require` line to
the top of your node.js modules:

```js
var Buffer = require('safe-buffer').Buffer

// Existing buffer code will continue to work without issues:

new Buffer('hey', 'utf8')
new Buffer([1, 2, 3], 'utf8')
new Buffer(obj)
new Buffer(16) // create an uninitialized buffer (potentially unsafe)

// But you can use these new explicit APIs to make clear what you want:

Buffer.from('hey', 'utf8') // convert from many types to a Buffer
Buffer.alloc(16) // create a zero-filled buffer (safe)
Buffer.allocUnsafe(16) // create an uninitialized buffer (potentially unsafe)
```

## api

### Class Method: Buffer.from(array)
<!-- YAML
added: v3.0.0
-->

* `array` {Array}

Allocates a new `Buffer` using an `array` of octets.

```js
const buf = Buffer.from([0x62,0x75,0x66,0x66,0x65,0x72]);
  // creates a new Buffer containing ASCII bytes
  // ['b','u','f','f','e','r']
```

A `TypeErro...

---
### Source: finalhandler

# finalhandler

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Node.js Version][node-image]][node-url]
[![Build Status][github-actions-ci-image]][github-actions-ci-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Node.js function to invoke as the final step to respond to HTTP request.

## Installation

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install finalhandler
```

## API

```js
var finalhandler = require('finalhandler')
```

### finalhandler(req, res, [options])

Returns function to be invoked as the final step for the given `req` and `res`.
This function is to be invoked as `fn(err)`. If `err` is falsy, the handler will
write out a 404 response to the `res`. If it is truthy, an error response will
be written out to the `res` or `res` will be terminated if a response has already
started.

When an error is written, the following information is added to the response:

  * The `res.statusCode` is set from `err.status` (or `err.statusCode`). If
    this value is outside the 4xx or 5xx range, it will be set to 500.
  * The `res.statusMessage` is set according to the status code.
  * The body will be the HTML of the status code message if `env` is
    `'production'`, otherwise will be `err.stack`.
  * Any headers specified in an `err.headers` object.

The final handler will also unpipe anything from `req` when it is invoked.

#### options.env

By default, the environment is determined by `NODE_ENV` variable, but it can be
overridden by this option.

#### options.onerror

Provide a function to be called with the `err` when it exists. Can be used for
writing errors to a central location without excessive function generation. Called
as `onerror(err, req, res)`.

## Examples

### always 404

```js
var finalhandl...

---
### Source: methods

# Methods

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build Status][travis-image]][travis-url]
[![Test Coverage][coveralls-image]][coveralls-url]

HTTP verbs that Node.js core's HTTP parser supports.

This module provides an export that is just like `http.METHODS` from Node.js core,
with the following differences:

  * All method names are lower-cased.
  * Contains a fallback list of methods for Node.js versions that do not have a
    `http.METHODS` export (0.10 and lower).
  * Provides the fallback list when using tools like `browserify` without pulling
    in the `http` shim module.

## Install

```bash
$ npm install methods
```

## API

```js
var methods = require('methods')
```

### methods

This is an array of lower-cased method names that Node.js supports. If Node.js
provides the `http.METHODS` export, then this is the same array lower-cased,
otherwise it is a snapshot of the verbs from Node.js 0.10.

## License

[MIT](LICENSE)

[npm-image]: https://img.shields.io/npm/v/methods.svg?style=flat
[npm-url]: https://npmjs.org/package/methods
[node-version-image]: https://img.shields.io/node/v/methods.svg?style=flat
[node-version-url]: https://nodejs.org/en/download/
[travis-image]: https://img.shields.io/travis/jshttp/methods.svg?style=flat
[travis-url]: https://travis-ci.org/jshttp/methods
[coveralls-image]: https://img.shields.io/coveralls/jshttp/methods.svg?style=flat
[coveralls-url]: https://coveralls.io/r/jshttp/methods?branch=master
[downloads-image]: https://img.shields.io/npm/dm/methods.svg?style=flat
[downloads-url]: https://npmjs.org/package/methods
...

---
### Source: json-schema-ref-parser

JSON Schema $Ref Parser
============================
#### Parse, Resolve, and Dereference JSON Schema $ref pointers

[![Build Status](https://github.com/APIDevTools/json-schema-ref-parser/workflows/CI-CD/badge.svg?branch=master)](https://github.com/APIDevTools/json-schema-ref-parser/actions)
[![Coverage Status](https://coveralls.io/repos/github/APIDevTools/json-schema-ref-parser/badge.svg?branch=master)](https://coveralls.io/github/APIDevTools/json-schema-ref-parser)

[![npm](https://img.shields.io/npm/v/@apidevtools/json-schema-ref-parser.svg)](https://www.npmjs.com/package/@apidevtools/json-schema-ref-parser)
[![Dependencies](https://david-dm.org/APIDevTools/json-schema-ref-parser.svg)](https://david-dm.org/APIDevTools/json-schema-ref-parser)
[![License](https://img.shields.io/npm/l/@apidevtools/json-schema-ref-parser.svg)](LICENSE)
[![Buy us a tree](https://img.shields.io/badge/Treeware-%F0%9F%8C%B3-lightgreen)](https://plant.treeware.earth/APIDevTools/json-schema-ref-parser)


[![OS and Browser Compatibility](https://apitools.dev/img/badges/ci-badges-with-ie.svg)](https://github.com/APIDevTools/json-schema-ref-parser/actions)


The Problem:
--------------------------
You've got a JSON Schema with `$ref` pointers to other files and/or URLs.  Maybe you know all the referenced files ahead of time.  Maybe you don't.  Maybe some are local files, and others are remote URLs.  Maybe they are a mix of JSON and YAML format.  Maybe some of the files contain cross-references to each other.

```javascript
{
  "definitions": {
    "person": {
      // references an external file
      "$ref": "schemas/people/Bruce-Wayne.json"
    },
    "place": {
      // references a sub-schema in an external file
      "$ref": "schemas/places.yaml#/definitions/Gotham-City"
    },
    "thing": {
      // references a URL
      "$ref": "http://wayne-enterprises.com/things/batmobile"
    },
    "color": {
      // references a value in an external file via an internal reference
      "$ref": ...

---
### Source: openapi-schemas

Change Log
====================================================================================================
All notable changes will be documented in this file.
OpenAPI Schemas adheres to [Semantic Versioning](http://semver.org/).


[v2.0.0](https://github.com/APIDevTools/openapi-schemas/tree/v2.0.0) (2020-03-10)
----------------------------------------------------------------------------------------------------

- Moved OpenAPI Schemas to the [@APIDevTools scope](https://www.npmjs.com/org/apidevtools) on NPM

- The "openapi-schemas" NPM package is now just a wrapper around the scoped "@apidevtools/openapi-schemas" package

[Full Changelog](https://github.com/APIDevTools/openapi-schemas/compare/v1.0.3...v2.0.0)


[v1.0.0](https://github.com/APIDevTools/openapi-schemas/tree/v1.0.0) (2019-06-22)
----------------------------------------------------------------------------------------------------

Initial release 🎉
...

---
### Source: openapi-schemas

# OpenAPI Specification Schemas

[![Cross-Platform Compatibility](https://apitools.dev/img/badges/os-badges.svg)](https://github.com/APIDevTools/openapi-schemas/actions)
[![Build Status](https://github.com/APIDevTools/openapi-schemas/workflows/CI-CD/badge.svg?branch=master)](https://github.com/APIDevTools/openapi-schemas/actions)

[![Coverage Status](https://coveralls.io/repos/github/APIDevTools/openapi-schemas/badge.svg?branch=master)](https://coveralls.io/github/APIDevTools/openapi-schemas)
[![Dependencies](https://david-dm.org/APIDevTools/openapi-schemas.svg)](https://david-dm.org/APIDevTools/openapi-schemas)

[![npm](https://img.shields.io/npm/v/@apidevtools/openapi-schemas.svg)](https://www.npmjs.com/package/@apidevtools/openapi-schemas)
[![License](https://img.shields.io/npm/l/@apidevtools/openapi-schemas.svg)](LICENSE)
[![Buy us a tree](https://img.shields.io/badge/Treeware-%F0%9F%8C%B3-lightgreen)](https://plant.treeware.earth/APIDevTools/openapi-schemas)



This package contains [**the official JSON Schemas**](https://github.com/OAI/OpenAPI-Specification/tree/master/schemas) for every version of Swagger/OpenAPI Specification:

| Version | Schema | Docs
|---------|--------|-------
| Swagger 1.2   | [v1.2 schema](https://github.com/OAI/OpenAPI-Specification/tree/master/schemas/v1.2)               | [v1.2 docs](https://github.com/OAI/OpenAPI-Specification/blob/master/versions/1.2.md)
| Swagger 2.0   | [v2.0 schema](https://github.com/OAI/OpenAPI-Specification/blob/master/schemas/v2.0/schema.json)   | [v2.0 docs](https://github.com/OAI/OpenAPI-Specification/blob/master/versions/2.0.md)
| OpenAPI 3.0.x | [v3.0.x schema](https://github.com/OAI/OpenAPI-Specification/blob/master/schemas/v3.0/schema.json) | [v3.0.3 docs](https://github.com/OAI/OpenAPI-Specification/blob/master/versions/3.0.3.md)
| OpenAPI 3.1.x | [v3.1.x schema](https://github.com/OAI/OpenAPI-Specification/blob/master/schemas/v3.1/schema.json) | [v3.1.0 docs](https://github.com/OAI/OpenAPI-Specifica...

---
### Source: v3.0

OpenAPI 3.0.X JSON Schema
---

Here you can find the JSON Schema for validating OpenAPI definitions of versions 3.0.X.

As a reminder, the JSON Schema is not the source of truth for the Specification. In cases of conflicts between the Specification itself and the JSON Schema, the Specification wins. Also, some Specification constraints cannot be represented with the JSON Schema so it's highly recommended to employ other methods to ensure compliance.

The iteration version of the JSON Schema can be found in the `id` field. For example, the value of `id: https://spec.openapis.org/oas/3.0/schema/2019-04-02` means this iteration was created on April 2nd, 2019.

To submit improvements to the schema, modify the schema.yaml file only.

The TSC will then:
- Run tests on the updated schema
- Update the iteration version
- Convert the schema.yaml to schema.json
- Publish the new version
...

---
### Source: v3.1

# OpenAPI 3.1.X JSON Schema

Here you can find the JSON Schema for validating OpenAPI definitions of versions
3.1.X.

As a reminder, the JSON Schema is not the source of truth for the Specification.
In cases of conflicts between the Specification itself and the JSON Schema, the
Specification wins. Also, some Specification constraints cannot be represented
with the JSON Schema so it's highly recommended to employ other methods to
ensure compliance.

The iteration version of the JSON Schema can be found in the `$id` field. For
example, the value of `$id: https://spec.openapis.org/oas/3.1/schema/2021-03-02`
means this iteration was created on March 2nd, 2021.

The `schema.yaml` schema doesn't validate the JSON Schemas in your OpenAPI
document because 3.1 allows you to use any JSON Schema dialect you choose. We
have also included `schema-base.yaml` that extends the main schema to validate
that all schemas use the default OAS base vocabulary.

## Contributing
To submit improvements to the schema, modify the schema.yaml file only.

The TSC will then:
- Run tests on the updated schema
- Update the iteration version
- Convert the schema.yaml to schema.json
- Publish the new version

## Tests
The test suite is included as a git submodule of https://github.com/Mermade/openapi3-examples.

```bash
npx mocha --recursive tests
```

You can also validate a document individually.

```bash
scripts/validate.js path/to/document/to/validate.yaml
```
...

---
### Source: v2.0

# OpenAPI Specification v2.0 JSON Schema

This is the JSON Schema file for the OpenAPI Specification version 2.0. Download and install it via NPM.

## Install via NPM

```shell
npm install --save swagger-schema-official
```

## License

Apache-2.0
...

---
### Source: v1.2

# Swagger Specification JSON Schemas

The work on the JSON Schema for the Swagger Specification was donated to the community by [Francis Galiegue](https://github.com/fge)!

Keep in mind that due to some JSON Schema limitations, not all constraints can be described. The missing constraints will be listed here in the future.
...

---
### Source: swagger-methods

Change Log
====================================================================================================
All notable changes will be documented in this file.
Swagger Methods adheres to [Semantic Versioning](http://semver.org/).



[v3.0.0](https://github.com/APIDevTools/swagger-methods/tree/v3.0.0) (2020-03-10)
----------------------------------------------------------------------------------------------------

- Moved Swagger Methods to the [@APIDevTools scope](https://www.npmjs.com/org/apidevtools) on NPM

- The "swagger-methods" NPM package is now just a wrapper around the scoped "@apidevtools/swagger-methods" package

[Full Changelog](https://github.com/APIDevTools/swagger-methods/compare/v2.1.0...v3.0.0)



[v2.0.0](https://github.com/APIDevTools/swagger-methods/tree/v2.0.0) (2019-06-11)
----------------------------------------------------------------------------------------------------

### Breaking Changes

- Dropped support for Node 0.10 through 6.0.0

- Converted to ES6 syntax

[Full Changelog](https://github.com/APIDevTools/swagger-methods/compare/v1.0.1...v2.0.0)



[v1.0.0](https://github.com/APIDevTools/swagger-methods/tree/v1.0.0) (2015-09-07)
----------------------------------------------------------------------------------------------------

Initial release 🎉
...

---
### Source: swagger-methods

Swagger Methods
============================
#### HTTP methods that are supported by Swagger 2.0

[![Cross-Platform Compatibility](https://apitools.dev/img/badges/os-badges.svg)](https://github.com/APIDevTools/swagger-methods/actions)
[![Build Status](https://github.com/APIDevTools/swagger-methods/workflows/CI-CD/badge.svg)](https://github.com/APIDevTools/swagger-methods/actions)

[![Coverage Status](https://coveralls.io/repos/github/APIDevTools/swagger-methods/badge.svg?branch=master)](https://coveralls.io/github/APIDevTools/swagger-methods?branch=master)
[![Dependencies](https://david-dm.org/APIDevTools/swagger-methods.svg)](https://david-dm.org/APIDevTools/swagger-methods)

[![npm](https://img.shields.io/npm/v/@apidevtools/swagger-methods.svg?branch=master)](https://www.npmjs.com/package/@apidevtools/swagger-methods)
[![License](https://img.shields.io/npm/l/@apidevtools/swagger-methods.svg)](LICENSE)
[![Buy us a tree](https://img.shields.io/badge/Treeware-%F0%9F%8C%B3-lightgreen)](https://plant.treeware.earth/APIDevTools/swagger-methods)

This is an array of lower-case HTTP method names that are supported by the [Swagger 2.0 spec](https://github.com/OAI/OpenAPI-Specification/blob/master/versions/2.0.md).

This module is [tested](test/index.spec.js) against the [Swagger 2.0 schema](https://www.npmjs.com/package/swagger-schema-official)


Installation
--------------------------
Install using [npm](https://docs.npmjs.com/about-npm/):

```bash
npm install @apidevtools/swagger-methods
```



Usage
--------------------------

```javascript
var methods = require('@apidevtools/swagger-methods');

methods.forEach(function(method) {
  console.log(method);
});

// get
// put
// post
// delete
// options
// head
// patch
```



Contributing
--------------------------
I welcome any contributions, enhancements, and bug-fixes.  [Open an issue](https://github.com/APIDevTools/swagger-methods/issues) on GitHub and [submit a pull request](https://github.com/APIDevTools/swagger-meth...

---
### Source: swagger-parser

Change Log
====================================================================================================
All notable changes will be documented in this file.
Swagger Parser adheres to [Semantic Versioning](http://semver.org/).



[v10.0.0](https://github.com/APIDevTools/swagger-parser/tree/v10.0.0) (2020-07-10)
----------------------------------------------------------------------------------------------------

#### Breaking Changes

- Removed the `YAML` export. We recommend using [`@stoplight/yaml`](https://www.npmjs.com/package/@stoplight/yaml) instead


#### Other Changes

- Added a new [`continueOnError` option](https://apitools.dev/swagger-parser/docs/options) that allows you to get all errors rather than just the first one

[Full Changelog](https://github.com/APIDevTools/swagger-parser/compare/v9.0.1...v10.0.0)



[v9.0.0](https://github.com/APIDevTools/swagger-parser/tree/v9.0.0) (2020-03-14)
----------------------------------------------------------------------------------------------------

- Moved Swagger Parser to the [@APIDevTools scope](https://www.npmjs.com/org/apidevtools) on NPM

- The "swagger-parser" NPM package is now just a wrapper around the scoped "@apidevtools/swagger-parser" package

[Full Changelog](https://github.com/APIDevTools/swagger-parser/compare/v8.0.4...v9.0.0)



[v8.0.0](https://github.com/APIDevTools/swagger-parser/tree/v8.0.0) (2019-06-22)
----------------------------------------------------------------------------------------------------

#### Potentially Breaking Changes

- [The `validate()` function](https://apitools.dev/swagger-parser/docs/swagger-parser.html#validateapi-options-callback) now uses [the official JSON Schemas](https://github.com/OAI/OpenAPI-Specification/tree/master/schemas) for Swagger 2.0 and OpenAPI 3.0 schema validation.  We tested this change on [over 1,500 real-world APIs](https://apis.guru/browse-apis/) and there were **no breaking changes**, but we're bumped the major version number just to be sa...

---
### Source: swagger-parser

Swagger 2.0 and OpenAPI 3.0 parser/validator
============================

[![Build Status](https://github.com/APIDevTools/swagger-parser/workflows/CI-CD/badge.svg?branch=master)](https://github.com/APIDevTools/swagger-parser/actions)
[![Coverage Status](https://coveralls.io/repos/github/APIDevTools/swagger-parser/badge.svg?branch=master)](https://coveralls.io/github/APIDevTools/swagger-parser)
[![Tested on APIs.guru](https://api.apis.guru/badges/tested_on.svg)](https://apis.guru/browse-apis/)

[![npm](https://img.shields.io/npm/v/@apidevtools/swagger-parser.svg)](https://www.npmjs.com/package/@apidevtools/swagger-parser)
[![Dependencies](https://david-dm.org/APIDevTools/swagger-parser.svg)](https://david-dm.org/APIDevTools/swagger-parser)
[![License](https://img.shields.io/npm/l/@apidevtools/swagger-parser.svg)](LICENSE)
[![Buy us a tree](https://img.shields.io/badge/Treeware-%F0%9F%8C%B3-lightgreen)](https://plant.treeware.earth/APIDevTools/swagger-parser)

[![OS and Browser Compatibility](https://apitools.dev/img/badges/ci-badges-with-ie.svg)](https://github.com/APIDevTools/swagger-parser/actions)

[![Online Demo](https://apitools.dev/swagger-parser/online/img/demo.svg)](https://apitools.dev/swagger-parser/online/)



Features
--------------------------
- Parses Swagger specs in **JSON** or **YAML** format
- Validates against the [Swagger 2.0 schema](https://github.com/OAI/OpenAPI-Specification/blob/master/schemas/v2.0/schema.json) or [OpenAPI 3.0 Schema](https://github.com/OAI/OpenAPI-Specification/blob/master/schemas/v3.0/schema.json)
- [Resolves](https://apitools.dev/swagger-parser/docs/swagger-parser.html#resolveapi-options-callback) all `$ref` pointers, including external files and URLs
- Can [bundle](https://apitools.dev/swagger-parser/docs/swagger-parser.html#bundleapi-options-callback) all your Swagger files into a single file that only has _internal_ `$ref` pointers
- Can [dereference](https://apitools.dev/swagger-parser/docs/swagger-parser.html#derefere...

---
### Source: depd

# depd

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Node.js Version][node-image]][node-url]
[![Linux Build][travis-image]][travis-url]
[![Windows Build][appveyor-image]][appveyor-url]
[![Coverage Status][coveralls-image]][coveralls-url]

Deprecate all the things

> With great modules comes great responsibility; mark things deprecated!

## Install

This module is installed directly using `npm`:

```sh
$ npm install depd
```

This module can also be bundled with systems like
[Browserify](http://browserify.org/) or [webpack](https://webpack.github.io/),
though by default this module will alter it's API to no longer display or
track deprecations.

## API

<!-- eslint-disable no-unused-vars -->

```js
var deprecate = require('depd')('my-module')
```

This library allows you to display deprecation messages to your users.
This library goes above and beyond with deprecation warnings by
introspection of the call stack (but only the bits that it is interested
in).

Instead of just warning on the first invocation of a deprecated
function and never again, this module will warn on the first invocation
of a deprecated function per unique call site, making it ideal to alert
users of all deprecated uses across the code base, rather than just
whatever happens to execute first.

The deprecation warnings from this module also include the file and line
information for the call into the module that the deprecated function was
in.

**NOTE** this library has a similar interface to the `debug` module, and
this module uses the calling file to get the boundary for the call stacks,
so you should always create a new `deprecate` object in each file and not
within some central file.

### depd(namespace)

Create a new deprecate function that uses the given namespace name in the
messages and will display the call site prior to the stack entering the
file this function was called from. It is highly suggested you use the
name of your module as the...

---
### Source: path-is-absolute

# path-is-absolute [![Build Status](https://travis-ci.org/sindresorhus/path-is-absolute.svg?branch=master)](https://travis-ci.org/sindresorhus/path-is-absolute)

> Node.js 0.12 [`path.isAbsolute()`](http://nodejs.org/api/path.html#path_path_isabsolute_path) [ponyfill](https://ponyfill.com)


## Install

```
$ npm install --save path-is-absolute
```


## Usage

```js
const pathIsAbsolute = require('path-is-absolute');

// Running on Linux
pathIsAbsolute('/home/foo');
//=> true
pathIsAbsolute('C:/Users/foo');
//=> false

// Running on Windows
pathIsAbsolute('C:/Users/foo');
//=> true
pathIsAbsolute('/home/foo');
//=> false

// Running on any OS
pathIsAbsolute.posix('/home/foo');
//=> true
pathIsAbsolute.posix('C:/Users/foo');
//=> false
pathIsAbsolute.win32('C:/Users/foo');
//=> true
pathIsAbsolute.win32('/home/foo');
//=> false
```


## API

See the [`path.isAbsolute()` docs](http://nodejs.org/api/path.html#path_path_isabsolute_path).

### pathIsAbsolute(path)

### pathIsAbsolute.posix(path)

POSIX specific version.

### pathIsAbsolute.win32(path)

Windows specific version.


## License

MIT © [Sindre Sorhus](https://sindresorhus.com)
...

---
### Source: http-errors

# http-errors

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][node-url]
[![Node.js Version][node-image]][node-url]
[![Build Status][ci-image]][ci-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Create HTTP errors for Express, Koa, Connect, etc. with ease.

## Install

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```console
$ npm install http-errors
```

## Example

```js
var createError = require('http-errors')
var express = require('express')
var app = express()

app.use(function (req, res, next) {
  if (!req.user) return next(createError(401, 'Please login to view this page.'))
  next()
})
```

## API

This is the current API, currently extracted from Koa and subject to change.

### Error Properties

- `expose` - can be used to signal if `message` should be sent to the client,
  defaulting to `false` when `status` >= 500
- `headers` - can be an object of header names to values to be sent to the
  client, defaulting to `undefined`. When defined, the key names should all
  be lower-cased
- `message` - the traditional error message, which should be kept short and all
  single line
- `status` - the status code of the error, mirroring `statusCode` for general
  compatibility
- `statusCode` - the status code of the error, defaulting to `500`

### createError([status], [message], [properties])

Create a new error object with the given message `msg`.
The error object inherits from `createError.HttpError`.

```js
var err = createError(404, 'This video does not exist!')
```

- `status: 500` - the status code as a number
- `message` - the message of the error, defaulting to node's text for that status code.
- `properties` - custom properties to attach to the object

### createError([status], [error], [properties])

Extend the given `er...

---
### Source: swagger-ui-dist

# Swagger UI Dist
[![NPM version](https://badge.fury.io/js/swagger-ui-dist.svg)](http://badge.fury.io/js/swagger-ui-dist)

## Anonymized analytics

SwaggerUI Dist uses [Scarf](https://scarf.sh/) to collect [anonymized installation analytics](https://github.com/scarf-sh/scarf-js?tab=readme-ov-file#as-a-user-of-a-package-using-scarf-js-what-information-does-scarf-js-send-about-me). These analytics help support the maintainers of this library and ONLY run during installation. To [opt out](https://github.com/scarf-sh/scarf-js?tab=readme-ov-file#as-a-user-of-a-package-using-scarf-js-how-can-i-opt-out-of-analytics), you can set the `scarfSettings.enabled` field to `false` in your project's `package.json`:

```
// package.json
{
  // ...
  "scarfSettings": {
    "enabled": false
  }
  // ...
}
```

Alternatively, you can set the environment variable `SCARF_ANALYTICS` to `false` as part of the environment that installs your npm packages, e.g., `SCARF_ANALYTICS=false npm install`.


# API

This module, `swagger-ui-dist`, exposes Swagger-UI's entire dist folder as a dependency-free npm module.
Use `swagger-ui` instead, if you'd like to have npm install dependencies for you.

`SwaggerUIBundle` and `SwaggerUIStandalonePreset` can be imported:
```javascript
  import { SwaggerUIBundle, SwaggerUIStandalonePreset } from "swagger-ui-dist"
```

To get an absolute path to this directory for static file serving, use the exported `getAbsoluteFSPath` method:

```javascript
const swaggerUiAssetPath = require("swagger-ui-dist").getAbsoluteFSPath()

// then instantiate server that serves files from the swaggerUiAssetPath
```

For anything else, check the [Swagger-UI](https://github.com/swagger-api/swagger-ui) repository.
...

---
### Source: unpipe

# unpipe

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Node.js Version][node-image]][node-url]
[![Build Status][travis-image]][travis-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Unpipe a stream from all destinations.

## Installation

```sh
$ npm install unpipe
```

## API

```js
var unpipe = require('unpipe')
```

### unpipe(stream)

Unpipes all destinations from a given stream. With stream 2+, this is
equivalent to `stream.unpipe()`. When used with streams 1 style streams
(typically Node.js 0.8 and below), this module attempts to undo the
actions done in `stream.pipe(dest)`.

## License

[MIT](LICENSE)

[npm-image]: https://img.shields.io/npm/v/unpipe.svg
[npm-url]: https://npmjs.org/package/unpipe
[node-image]: https://img.shields.io/node/v/unpipe.svg
[node-url]: http://nodejs.org/download/
[travis-image]: https://img.shields.io/travis/stream-utils/unpipe.svg
[travis-url]: https://travis-ci.org/stream-utils/unpipe
[coveralls-image]: https://img.shields.io/coveralls/stream-utils/unpipe.svg
[coveralls-url]: https://coveralls.io/r/stream-utils/unpipe?branch=master
[downloads-image]: https://img.shields.io/npm/dm/unpipe.svg
[downloads-url]: https://npmjs.org/package/unpipe
...

---
### Source: raw-body

# raw-body

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build status][github-actions-ci-image]][github-actions-ci-url]
[![Test coverage][coveralls-image]][coveralls-url]

Gets the entire buffer of a stream either as a `Buffer` or a string.
Validates the stream's length against an expected length and maximum limit.
Ideal for parsing request bodies.

## Install

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install raw-body
```

### TypeScript

This module includes a [TypeScript](https://www.typescriptlang.org/)
declaration file to enable auto complete in compatible editors and type
information for TypeScript projects. This module depends on the Node.js
types, so install `@types/node`:

```sh
$ npm install @types/node
```

## API

```js
var getRawBody = require('raw-body')
```

### getRawBody(stream, [options], [callback])

**Returns a promise if no callback specified and global `Promise` exists.**

Options:

- `length` - The length of the stream.
  If the contents of the stream do not add up to this length,
  an `400` error code is returned.
- `limit` - The byte limit of the body.
  This is the number of bytes or any string format supported by
  [bytes](https://www.npmjs.com/package/bytes),
  for example `1000`, `'500kb'` or `'3mb'`.
  If the body ends up being larger than this limit,
  a `413` error code is returned.
- `encoding` - The encoding to use to decode the body into a string.
  By default, a `Buffer` instance will be returned when no encoding is specified.
  Most likely, you want `utf-8`, so setting `encoding` to `true` will decode as `utf-8`.
  You can use any type of encoding supported by [iconv-lite](https://www.npmjs.org/package/iconv-lite#readm...

---
### Source: js-yaml

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).


## [4.1.0] - 2021-04-15
### Added
- Types are now exported as `yaml.types.XXX`.
- Every type now has `options` property with original arguments kept as they were
  (see `yaml.types.int.options` as an example).

### Changed
- `Schema.extend()` now keeps old type order in case of conflicts
  (e.g. Schema.extend([ a, b, c ]).extend([ b, a, d ]) is now ordered as `abcd` instead of `cbad`).


## [4.0.0] - 2021-01-03
### Changed
- Check [migration guide](migrate_v3_to_v4.md) to see details for all breaking changes.
- Breaking: "unsafe" tags `!!js/function`, `!!js/regexp`, `!!js/undefined` are
  moved to [js-yaml-js-types](https://github.com/nodeca/js-yaml-js-types) package.
- Breaking: removed `safe*` functions. Use `load`, `loadAll`, `dump`
  instead which are all now safe by default.
- `yaml.DEFAULT_SAFE_SCHEMA` and `yaml.DEFAULT_FULL_SCHEMA` are removed, use
  `yaml.DEFAULT_SCHEMA` instead.
- `yaml.Schema.create(schema, tags)` is removed, use `schema.extend(tags)` instead.
- `!!binary` now always mapped to `Uint8Array` on load.
- Reduced nesting of `/lib` folder.
- Parse numbers according to YAML 1.2 instead of YAML 1.1 (`01234` is now decimal,
  `0o1234` is octal, `1:23` is parsed as string instead of base60).
- `dump()` no longer quotes `:`, `[`, `]`, `(`, `)` except when necessary, #470, #557.
- Line and column in exceptions are now formatted as `(X:Y)` instead of
  `at line X, column Y` (also present in compact format), #332.
- Code snippet created in exceptions now contains multiple lines with line numbers.
- `dump()` now serializes `undefined` as `null` in collections and removes keys with
  `undefined` in mappings, #571.
- `dump()` with `skipInvalid=true` now serializes invalid items in collections as null.
- Cus...

---
### Source: js-yaml

JS-YAML - YAML 1.2 parser / writer for JavaScript
=================================================

[![CI](https://github.com/nodeca/js-yaml/workflows/CI/badge.svg?branch=master)](https://github.com/nodeca/js-yaml/actions)
[![NPM version](https://img.shields.io/npm/v/js-yaml.svg)](https://www.npmjs.org/package/js-yaml)

__[Online Demo](http://nodeca.github.com/js-yaml/)__


This is an implementation of [YAML](http://yaml.org/), a human-friendly data
serialization language. Started as [PyYAML](http://pyyaml.org/) port, it was
completely rewritten from scratch. Now it's very fast, and supports 1.2 spec.


Installation
------------

### YAML module for node.js

```
npm install js-yaml
```


### CLI executable

If you want to inspect your YAML files from CLI, install js-yaml globally:

```
npm install -g js-yaml
```

#### Usage

```
usage: js-yaml [-h] [-v] [-c] [-t] file

Positional arguments:
  file           File with YAML document(s)

Optional arguments:
  -h, --help     Show this help message and exit.
  -v, --version  Show program's version number and exit.
  -c, --compact  Display errors in compact mode
  -t, --trace    Show stack trace on error
```


API
---

Here we cover the most 'useful' methods. If you need advanced details (creating
your own tags), see [examples](https://github.com/nodeca/js-yaml/tree/master/examples)
for more info.

``` javascript
const yaml = require('js-yaml');
const fs   = require('fs');

// Get document, or throw exception on error
try {
  const doc = yaml.load(fs.readFileSync('/home/ixti/example.yml', 'utf8'));
  console.log(doc);
} catch (e) {
  console.log(e);
}
```


### load (string [ , options ])

Parses `string` as single YAML document. Returns either a
plain object, a string, a number, `null` or `undefined`, or throws `YAMLException` on error. By default, does
not support regexps, functions and undefined.

options:

- `filename` _(default: null)_ - string to be used as a file path in
  error/warning messages.
- `onWarning` _(d...

---
### Source: esutils

### esutils [![Build Status](https://secure.travis-ci.org/estools/esutils.svg)](http://travis-ci.org/estools/esutils)
esutils ([esutils](http://github.com/estools/esutils)) is
utility box for ECMAScript language tools.

### API

### ast

#### ast.isExpression(node)

Returns true if `node` is an Expression as defined in ECMA262 edition 5.1 section
[11](https://es5.github.io/#x11).

#### ast.isStatement(node)

Returns true if `node` is a Statement as defined in ECMA262 edition 5.1 section
[12](https://es5.github.io/#x12).

#### ast.isIterationStatement(node)

Returns true if `node` is an IterationStatement as defined in ECMA262 edition
5.1 section [12.6](https://es5.github.io/#x12.6).

#### ast.isSourceElement(node)

Returns true if `node` is a SourceElement as defined in ECMA262 edition 5.1
section [14](https://es5.github.io/#x14).

#### ast.trailingStatement(node)

Returns `Statement?` if `node` has trailing `Statement`.
```js
if (cond)
    consequent;
```
When taking this `IfStatement`, returns `consequent;` statement.

#### ast.isProblematicIfStatement(node)

Returns true if `node` is a problematic IfStatement. If `node` is a problematic `IfStatement`, `node` cannot be represented as an one on one JavaScript code.
```js
{
    type: 'IfStatement',
    consequent: {
        type: 'WithStatement',
        body: {
            type: 'IfStatement',
            consequent: {type: 'EmptyStatement'}
        }
    },
    alternate: {type: 'EmptyStatement'}
}
```
The above node cannot be represented as a JavaScript code, since the top level `else` alternate belongs to an inner `IfStatement`.


### code

#### code.isDecimalDigit(code)

Return true if provided code is decimal digit.

#### code.isHexDigit(code)

Return true if provided code is hexadecimal digit.

#### code.isOctalDigit(code)

Return true if provided code is octal digit.

#### code.isWhiteSpace(code)

Return true if provided code is white space. White space characters are formally defined in ECMA262.

#### code....

---
### Source: safer-buffer

# Porting to the Buffer.from/Buffer.alloc API

<a id="overview"></a>
## Overview

- [Variant 1: Drop support for Node.js ≤ 4.4.x and 5.0.0 — 5.9.x.](#variant-1) (*recommended*)
- [Variant 2: Use a polyfill](#variant-2)
- [Variant 3: manual detection, with safeguards](#variant-3)

### Finding problematic bits of code using grep

Just run `grep -nrE '[^a-zA-Z](Slow)?Buffer\s*\(' --exclude-dir node_modules`.

It will find all the potentially unsafe places in your own code (with some considerably unlikely
exceptions).

### Finding problematic bits of code using Node.js 8

If you’re using Node.js ≥ 8.0.0 (which is recommended), Node.js exposes multiple options that help with finding the relevant pieces of code:

- `--trace-warnings` will make Node.js show a stack trace for this warning and other warnings that are printed by Node.js.
- `--trace-deprecation` does the same thing, but only for deprecation warnings.
- `--pending-deprecation` will show more types of deprecation warnings. In particular, it will show the `Buffer()` deprecation warning, even on Node.js 8.

You can set these flags using an environment variable:

```console
$ export NODE_OPTIONS='--trace-warnings --pending-deprecation'
$ cat example.js
'use strict';
const foo = new Buffer('foo');
$ node example.js
(node:7147) [DEP0005] DeprecationWarning: The Buffer() and new Buffer() constructors are not recommended for use due to security and usability concerns. Please use the new Buffer.alloc(), Buffer.allocUnsafe(), or Buffer.from() construction methods instead.
    at showFlaggedDeprecation (buffer.js:127:13)
    at new Buffer (buffer.js:148:3)
    at Object.<anonymous> (/path/to/example.js:2:13)
    [... more stack trace lines ...]
```

### Finding problematic bits of code using linters

Eslint rules [no-buffer-constructor](https://eslint.org/docs/rules/no-buffer-constructor)
or
[node/no-deprecated-api](https://github.com/mysticatea/eslint-plugin-node/blob/master/docs/rules/no-deprecated-api.md)
also find cal...

---
### Source: safer-buffer

# safer-buffer [![travis][travis-image]][travis-url] [![npm][npm-image]][npm-url] [![javascript style guide][standard-image]][standard-url] [![Security Responsible Disclosure][secuirty-image]][secuirty-url]

[travis-image]: https://travis-ci.org/ChALkeR/safer-buffer.svg?branch=master
[travis-url]: https://travis-ci.org/ChALkeR/safer-buffer
[npm-image]: https://img.shields.io/npm/v/safer-buffer.svg
[npm-url]: https://npmjs.org/package/safer-buffer
[standard-image]: https://img.shields.io/badge/code_style-standard-brightgreen.svg
[standard-url]: https://standardjs.com
[secuirty-image]: https://img.shields.io/badge/Security-Responsible%20Disclosure-green.svg
[secuirty-url]: https://github.com/nodejs/security-wg/blob/master/processes/responsible_disclosure_template.md

Modern Buffer API polyfill without footguns, working on Node.js from 0.8 to current.

## How to use?

First, port all `Buffer()` and `new Buffer()` calls to `Buffer.alloc()` and `Buffer.from()` API.

Then, to achieve compatibility with outdated Node.js versions (`<4.5.0` and 5.x `<5.9.0`), use
`const Buffer = require('safer-buffer').Buffer` in all files where you make calls to the new
Buffer API. _Use `var` instead of `const` if you need that for your Node.js version range support._

Also, see the
[porting Buffer](https://github.com/ChALkeR/safer-buffer/blob/master/Porting-Buffer.md) guide.

## Do I need it?

Hopefully, not — dropping support for outdated Node.js versions should be fine nowdays, and that
is the recommended path forward. You _do_ need to port to the `Buffer.alloc()` and `Buffer.from()`
though.

See the [porting guide](https://github.com/ChALkeR/safer-buffer/blob/master/Porting-Buffer.md)
for a better description.

## Why not [safe-buffer](https://npmjs.com/safe-buffer)?

_In short: while `safe-buffer` serves as a polyfill for the new API, it allows old API usage and
itself contains footguns._

`safe-buffer` could be used safely to get the new API while still keeping support for older
Node....

---
### Source: send

0.19.0 / 2024-09-10
===================

* Remove link renderization in html while redirecting

0.18.0 / 2022-03-23
===================

  * Fix emitted 416 error missing headers property
  * Limit the headers removed for 304 response
  * deps: depd@2.0.0
    - Replace internal `eval` usage with `Function` constructor
    - Use instance methods on `process` to check for listeners
  * deps: destroy@1.2.0
  * deps: http-errors@2.0.0
    - deps: depd@2.0.0
    - deps: statuses@2.0.1
  * deps: on-finished@2.4.1
  * deps: statuses@2.0.1

0.17.2 / 2021-12-11
===================

  * pref: ignore empty http tokens
  * deps: http-errors@1.8.1
    - deps: inherits@2.0.4
    - deps: toidentifier@1.0.1
    - deps: setprototypeof@1.2.0
  * deps: ms@2.1.3

0.17.1 / 2019-05-10
===================

  * Set stricter CSP header in redirect & error responses
  * deps: range-parser@~1.2.1

0.17.0 / 2019-05-03
===================

  * deps: http-errors@~1.7.2
    - Set constructor name when possible
    - Use `toidentifier` module to make class names
    - deps: depd@~1.1.2
    - deps: setprototypeof@1.1.1
    - deps: statuses@'>= 1.5.0 < 2'
  * deps: mime@1.6.0
    - Add extensions for JPEG-2000 images
    - Add new `font/*` types from IANA
    - Add WASM mapping
    - Update `.bdoc` to `application/bdoc`
    - Update `.bmp` to `image/bmp`
    - Update `.m4a` to `audio/mp4`
    - Update `.rtf` to `application/rtf`
    - Update `.wav` to `audio/wav`
    - Update `.xml` to `application/xml`
    - Update generic extensions to `application/octet-stream`:
      `.deb`, `.dll`, `.dmg`, `.exe`, `.iso`, `.msi`
    - Use mime-score module to resolve extension conflicts
  * deps: ms@2.1.1
    - Add `week`/`w` support
    - Fix negative number handling
  * deps: statuses@~1.5.0
  * perf: remove redundant `path.normalize` call

0.16.2 / 2018-02-07
===================

  * Fix incorrect end tag in default error & redirects
  * deps: depd@~1.1.2
    - perf: remove argument reassignment
  * deps: en...

---
### Source: send

# send

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Linux Build][github-actions-ci-image]][github-actions-ci-url]
[![Windows Build][appveyor-image]][appveyor-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Send is a library for streaming files from the file system as a http response
supporting partial responses (Ranges), conditional-GET negotiation (If-Match,
If-Unmodified-Since, If-None-Match, If-Modified-Since), high test coverage,
and granular events which may be leveraged to take appropriate actions in your
application or framework.

Looking to serve up entire folders mapped to URLs? Try [serve-static](https://www.npmjs.org/package/serve-static).

## Installation

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```bash
$ npm install send
```

## API

```js
var send = require('send')
```

### send(req, path, [options])

Create a new `SendStream` for the given path to send to a `res`. The `req` is
the Node.js HTTP request and the `path` is a urlencoded path to send (urlencoded,
not the actual file-system path).

#### Options

##### acceptRanges

Enable or disable accepting ranged requests, defaults to true.
Disabling this will not send `Accept-Ranges` and ignore the contents
of the `Range` request header.

##### cacheControl

Enable or disable setting `Cache-Control` response header, defaults to
true. Disabling this will ignore the `immutable` and `maxAge` options.

##### dotfiles

Set how "dotfiles" are treated when encountered. A dotfile is a file
or directory that begins with a dot ("."). Note this check is done on
the path itself without checking if the path actually exists on the
disk. If `root` is specified, only the dotfiles above the root are
checked (i.e. the root itself can be within a dotfile when when...

---
### Source: encodeurl

# encodeurl

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build Status][travis-image]][travis-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Encode a URL to a percent-encoded form, excluding already-encoded sequences

## Installation

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install encodeurl
```

## API

```js
var encodeUrl = require('encodeurl')
```

### encodeUrl(url)

Encode a URL to a percent-encoded form, excluding already-encoded sequences.

This function will take an already-encoded URL and encode all the non-URL
code points (as UTF-8 byte sequences). This function will not encode the
"%" character unless it is not part of a valid sequence (`%20` will be
left as-is, but `%foo` will be encoded as `%25foo`).

This encode is meant to be "safe" and does not throw errors. It will try as
hard as it can to properly encode the given URL, including replacing any raw,
unpaired surrogate pairs with the Unicode replacement character prior to
encoding.

This function is _similar_ to the intrinsic function `encodeURI`, except it
will not encode the `%` character if that is part of a valid sequence, will
not encode `[` and `]` (for IPv6 hostnames) and will replace raw, unpaired
surrogate pairs with the Unicode replacement character (instead of throwing).

## Examples

### Encode a URL containing user-controled data

```js
var encodeUrl = require('encodeurl')
var escapeHtml = require('escape-html')

http.createServer(function onRequest (req, res) {
  // get encoded form of inbound url
  var url = encodeUrl(req.url)

  // create html message
  var body = '<p>Location ' + escapeHtml(url) + ' not found</p>'

  // send a 404
  res.statusCode = 404
  res.se...

---
### Source: swagger-jsdoc

## Change Log

### v6.0.9 (2021/03/07 10:34 +00:00)

- [#256](https://github.com/Surnet/swagger-jsdoc/pull/256) fix(anchors): applied a fix for anchors living in seperate files with… (#256) (@goldsziggy)

### v7.0.0-rc.4 (2021/03/01 16:00 +00:00)

- [15bce04](https://github.com/Surnet/swagger-jsdoc/commit/15bce0415b4dfff7ca21d8931b5498e71a9013ff) correction: v6.0.8 (@kalinchernev)

### v6.0.8 (2021/03/01 15:20 +00:00)

- [fc3d62c](https://github.com/Surnet/swagger-jsdoc/commit/fc3d62c61a266b879fd8ab1531f77634645f0247) v6.0.7 (@kalinchernev)
- [#253](https://github.com/Surnet/swagger-jsdoc/pull/253) fix(specification): apply fix for multiple anchors (#253) (@goldsziggy)

### v7.0.0-rc.3 (2021/02/26 14:33 +00:00)

- [8873370](https://github.com/Surnet/swagger-jsdoc/commit/887337050ec3b2d246d2fa9a9bd3570b3746d379) Update docs (@kalinchernev)
- [#250](https://github.com/Surnet/swagger-jsdoc/pull/250) Update FIRST-STEPS.md (#250) (@azizkale)
- [da152ea](https://github.com/Surnet/swagger-jsdoc/commit/da152eaf81656b77f49628005225ef7e0f647c9e) Update docs (@kalinchernev)

### v6.0.6 (2021/02/16 09:01 +00:00)

- [32540d1](https://github.com/Surnet/swagger-jsdoc/commit/32540d1f36fc286c72d260f4690465744ba08ca0) docs version bump (@kalinchernev)
- [12a4e6d](https://github.com/Surnet/swagger-jsdoc/commit/12a4e6d9cdcbd2c9d7497413425ac9dedffcdbcc) Update landing page readme (@kalinchernev)
- [c65d659](https://github.com/Surnet/swagger-jsdoc/commit/c65d659b6df554b1e0cc2552d4340cdfdc27f4c3) Update issue templates (@kalinchernev)

### v6.0.5 (2021/02/15 15:52 +00:00)

- [05bc5a9](https://github.com/Surnet/swagger-jsdoc/commit/05bc5a91b8dc008243c74109ffd557ef5ed9d8a8) bump (@kalinchernev)
- [a56522f](https://github.com/Surnet/swagger-jsdoc/commit/a56522f11560727fc7327f7c0e9c083d8517dd2e) changelog (@kalinchernev)
- [#247](https://github.com/Surnet/swagger-jsdoc/pull/247) feat: support cjs and update docs (#247) (@kalinchernev)

### v6.0.3 (2021/02/15 08:40 +00:00)

- [#245](https://gi...

---
### Source: swagger-jsdoc

# swagger-jsdoc

This library reads your [JSDoc](https://jsdoc.app/)-annotated source code and generates an [OpenAPI (Swagger) specification](https://swagger.io/specification/).

[![npm Downloads](https://img.shields.io/npm/dm/swagger-jsdoc.svg)](https://www.npmjs.com/package/swagger-jsdoc)
![CI](https://github.com/Surnet/swagger-jsdoc/workflows/CI/badge.svg)

## Getting started

Imagine having API files like these:

```javascript
/**
 * @openapi
 * /:
 *   get:
 *     description: Welcome to swagger-jsdoc!
 *     responses:
 *       200:
 *         description: Returns a mysterious string.
 */
app.get('/', (req, res) => {
  res.send('Hello World!');
});
```

The library will take the contents of `@openapi` (or `@swagger`) with the following configuration:

```javascript
const swaggerJsdoc = require('swagger-jsdoc');

const options = {
  definition: {
    openapi: '3.0.0',
    info: {
      title: 'Hello World',
      version: '1.0.0',
    },
  },
  apis: ['./src/routes*.js'], // files containing annotations as above
};

const openapiSpecification = swaggerJsdoc(options);
```

The resulting `openapiSpecification` will be a [swagger tools](https://swagger.io/tools/)-compatible (and validated) specification.

![swagger-jsdoc example screenshot](./docs/screenshot.png)

## System requirements

- Node.js 12.x or higher

You are viewing `swagger-jsdoc` v6 which is published in CommonJS module system.

## Installation

```bash
npm install swagger-jsdoc --save
```

Or

```bash
yarn add swagger-jsdoc
```

## Supported specifications

- OpenAPI 3.x
- Swagger 2
- AsyncAPI 2.0

## Validation of swagger docs

By default `swagger-jsdoc` tries to parse all docs to it's best capabilities. If you'd like to you can instruct an Error to be thrown instead if validation failed by setting the options flag `failOnErrors` to `true`. This is for instance useful if you want to verify that your swagger docs validate using a unit test.

```javascript
const swaggerJsdoc = require('swagger-jsdoc...

---
### Source: docusaurus

# swagger-jsdoc

This library reads your [JSDoc](https://jsdoc.app/)-annotated source code and generates an [OpenAPI (Swagger) specification](https://swagger.io/specification/).

[![npm Downloads](https://img.shields.io/npm/dm/swagger-jsdoc.svg)](https://www.npmjs.com/package/swagger-jsdoc)
![CI](https://github.com/Surnet/swagger-jsdoc/workflows/CI/badge.svg)

## Getting started

Imagine having API files like these:

```javascript
/**
 * @openapi
 * /:
 *   get:
 *     description: Welcome to swagger-jsdoc!
 *     responses:
 *       200:
 *         description: Returns a mysterious string.
 */
app.get('/', (req, res) => {
  res.send('Hello World!');
});
```

The library will take the contents of `@openapi` (or `@swagger`) with the following configuration:

```javascript
const swaggerJsdoc = require('swagger-jsdoc');

const options = {
  definition: {
    openapi: '3.0.0',
    info: {
      title: 'Hello World',
      version: '1.0.0',
    },
  },
  apis: ['./src/routes*.js'], // files containing annotations as above
};

const openapiSpecification = swaggerJsdoc(options);
```

The resulting `openapiSpecification` will be a [swagger tools](https://swagger.io/tools/)-compatible (and validated) specification.

![swagger-jsdoc example screenshot](/img/screenshot.png)

## System requirements

- Node.js 12.x or higher

You are viewing `swagger-jsdoc` v6 which is published in CommonJS module system.

## Installation

```bash
npm install swagger-jsdoc --save
```

Or

```bash
yarn add swagger-jsdoc
```

## Supported specifications

- OpenAPI 3.x
- Swagger 2
- AsyncAPI 2.0

## Validation of swagger docs

By default `swagger-jsdoc` tries to parse all docs to it's best capabilities. If you'd like to you can instruct an Error to be thrown instead if validation failed by setting the options flag `failOnErrors` to `true`. This is for instance useful if you want to verify that your swagger docs validate using a unit test.

```javascript
const swaggerJsdoc = require('swagger-jsdoc')...

---
### Source: version-5.x

---
sidebar_position: 7
title: Validation
---

# Validation

By default `swagger-jsdoc` tries to parse all docs to it's best capabilities. If you'd like to you can instruct an Error to be thrown instead if validation failed by setting the options flag `failOnErrors` to `true`. This is for instance useful if you want to verify that your swagger docs validate using a unit test.

```javascript
const swaggerJsdoc = require('swagger-jsdoc');
const options = {
  failOnErrors: true, // Whether or not to throw when parsing errors. Defaults to false.
  definition: {
    openapi: '3.0.0',
    info: {
      title: 'Hello World',
      version: '1.0.0',
    },
  },
  apis: ['./src/routes*.js'],
};
const openapiSpecification = swaggerJsdoc(options);
```
...

---
### Source: version-5.x

---
sidebar_position: 1
title: Overview
---

# swagger-jsdoc

Document your code and keep a live and reusable OpenAPI (Swagger) specification. This specification can be the core of your API-driven project: generate
documentation, servers, clients, tests and much more based on the rich [OpenAPI ecosystem of tools](http://swagger.io/).

[![npm Downloads](https://img.shields.io/npm/dm/swagger-jsdoc.svg)](https://www.npmjs.com/package/swagger-jsdoc)
![CI](https://github.com/Surnet/swagger-jsdoc/workflows/CI/badge.svg)

## Goals

**swagger-jsdoc** enables you to integrate [Swagger](http://swagger.io)
using [`JSDoc`](https://jsdoc.app/) comments in your code. Just add `@swagger` (or `@openapi`) on top of your DocBlock and declare the meaning of your code in YAML complying to the OpenAPI specification. If you prefer to keep some parts of your specification aside your code in order to keep it lighter/cleaner, you can also pass these parts as separate input YAML files.

`swagger-jsdoc` will parse the above-mentioned and output an OpenAPI specification. You can use it to integrate any server and client technology as long as both sides comply with the specification.

Thus, the `swagger-jsdoc` project assumes that you want document your existing/living/working code in a way to "give life" to it, generating a specification which can then be fed into other Swagger tools, and not the vice-versa.

If you prefer to write the OpenAPI specification first and separately, you might check other projects facilitating this, such as

- [swagger-editor](http://swagger.io/swagger-editor/)
- [swagger-node](https://github.com/swagger-api/swagger-node)

### Webpack integration

You can use this package with a webpack plugin to keep your swagger documentation up-to-date when building your app:

- [swagger-jsdoc-webpack-plugin](https://github.com/patsimm/swagger-jsdoc-webpack-plugin) - Rebuild the swagger definition based on a predefined list of files on each webpack build.
- [swagger-jsdoc-sync-w...

---
### Source: version-5.x

---
sidebar_position: 3
title: Fundamental Concepts
---

# Fundamental concepts

Before you start writing your specification and/or documentation, please keep in mind that there are two fundamental concepts you need to wrap your head around when working with `swagger-jsdoc` - definition object and input APIs.

Definition object maps to [OpenAPI object](https://swagger.io/specification/#oasObject). This is where you would add information about your API and any root-level properties. Definition object is a required parameter.

Input APIs are any files which you pass as arguments to the program in order to extract information about your API. For instance, these could be `.js` files with JSDoc comments or `.yaml` files directly. This parameter is also required.

There are a few ways by which you can pass these 2 required arguments:

When using the CLI:

- Through `apis` property in your definition object.
- Through arguments

When using the Node API:

- Through `apis` in your `options` object.

For example, given the following module export for a definition object:

```javascript
// Taken from example/v2/swaggerDef.js

module.exports = {
  info: {
    // API informations (required)
    title: 'Hello World', // Title (required)
    version: '1.0.0', // Version (required)
    description: 'A sample API', // Description (optional)
  },
  host, // Host (optional)
  basePath: '/', // Base path (optional)
};
```

One way you can make use of this definition is by using the CLI as following:

```sh
$ swagger-jsdoc -d example/v2/swaggerDef.js example/v2/route*.js
```

If you, however, want to skip the arguments and still use the CLI, you will need to update the definition object as following:

```javascript
// Taken from example/v2/swaggerDef.js

module.exports = {
  ...
  apis: ['example/v2/route*.js'] // <-- We add this property:
  basePath: '/', // Base path (optional)
};
```

And then you will be able to use the CLI as following:

```sh
$ swagger-jsdoc -d example/v2/swaggerD...

---
### Source: version-5.x

---
sidebar_position: 4
title: Quick Start
---

# Quick Start

Note that `swagger-jsdoc` uses [node glob](https://github.com/isaacs/node-glob) module in the background when taking your files. This means that you can use patterns such as `*.js` to select all javascript files or `**/*.js` to select all javascript files in sub-folders recursively.

Paths provided are relative to the current directory from which you execute the program.

### Examples

There are plenty of examples you can use to start off:

- `example`: contains an example app with version 2 of the specification. It will give you an idea how to annotate your comments in order to include them in the output specification.
- `test/cli`: CLI tests you can read to get ideas about the available functionalities of the CLI. (apart from the obvious help menu)
- `test/example`: various assets for tests you can also re-use for starting definitions, routes, etc.

### CLI

On top of the Node API, there is also a [command line interface](./cli)....

---
### Source: version-5.x

---
sidebar_position: 5
title: CLI
---

# Command line interface

The CLI is a thin wrapper around the library Node API. It's available with the same name of the package when installed globally:

```bash
swagger-jsdoc
```

Or through the standard ways provided by your package manager:

```bash
yarn swagger-jsdoc
```

## Usage

Print the help menu:

```bash
swagger-jsdoc -h
```

### Definition file

Set with `--definition` (or `-d`) flag:

```bash
swagger-jsdoc -d swaggerDefinition.js
```

Acceptable file extensions: `.cjs`, `.json`, `.yml`, `.yaml`.

### Input files

Set through arguments.

One by one:

```bash
swagger-jsdoc -d swaggerDefinition.cjs route1.js route2.js component1.yaml component2.yaml
```

Multiple with a pattern:

```bash
swagger-jsdoc -d swaggerDefinition.cjs route*.js component*.yaml
```

[Glob patterns](https://github.com/isaacs/node-glob) are acceptable to match multiple files with same extension `*.js`, `*.php`, etc. or patterns selecting files in nested folders as `**/*.js`, `**/*.php`, etc.

Paths are relative to the current working directory.

### Output file (optional)

The output is `swagger.json` by default, but can be changed:

```bash
swagger-jsdoc -d swaggerDefinition.cjs route1.js -o my_spec.json
```

When output file extension is `.yaml` or `.yml`, the specification will be parsed and saved in YAML format.
...

---
### Source: version-7.x

---
sidebar_position: 1
title: Intro
---

# swagger-jsdoc

Document your code and keep a live and reusable OpenAPI (Swagger) specification. This specification can be the core of your API-driven project: generate
documentation, servers, clients, tests and much more based on the rich [OpenAPI ecosystem of tools](http://swagger.io/).

[![npm Downloads](https://img.shields.io/npm/dm/swagger-jsdoc.svg)](https://www.npmjs.com/package/swagger-jsdoc)
![CI](https://github.com/Surnet/swagger-jsdoc/workflows/CI/badge.svg)

## Goals

**swagger-jsdoc** enables you to integrate [Swagger](http://swagger.io)
using [`JSDoc`](https://jsdoc.app/) comments in your code. Just add `@swagger` (or `@openapi`) on top of your DocBlock and declare the meaning of your code in YAML complying to the OpenAPI specification. If you prefer to keep some parts of your specification aside your code in order to keep it lighter/cleaner, you can also pass these parts as separate input YAML files.

`swagger-jsdoc` will parse the above-mentioned and output an OpenAPI specification. You can use it to integrate any server and client technology as long as both sides comply with the specification.

Thus, the `swagger-jsdoc` project assumes that you want document your existing/living/working code in a way to "give life" to it, generating a specification which can then be fed into other Swagger tools, and not the vice-versa.

If you prefer to write the OpenAPI specification first and separately, you might check other projects facilitating this, such as

- [swagger-editor](http://swagger.io/swagger-editor/)
- [swagger-node](https://github.com/swagger-api/swagger-node)

### Webpack integration

You can use this package with a webpack plugin to keep your swagger documentation up-to-date when building your app:

- [swagger-jsdoc-webpack-plugin](https://github.com/patsimm/swagger-jsdoc-webpack-plugin) - Rebuild the swagger definition based on a predefined list of files on each webpack build.
- [swagger-jsdoc-sync-webp...

---
### Source: Contributing

---
sidebar_position: 5
---

# Fundamental concepts

Please pay attention to the following shared information as it's based on recurring questions from the issue queue. Reading the following paragraphs carefully will save your time for the fun part: creating your API.

## Definition and `apis`

There are two fundamental concepts in `swagger-jsdoc` - definition object and input APIs.

The definition object maps to [OpenAPI object](https://swagger.io/specification/#oasObject) and the input APIs are split source code parts which form the end specification.

Parts of the specification can be placed in annotated JSDoc comments in non-compiled logical files. These specification parts stand close to their implementation.

Other parts of the specification can be directly written in YAML files. These are usually parts containing static definitions which are referenced from jsDoc comments parameters, components, anchors, etc. which are not so relevant to the API implementation.

Given the following definition `swaggerDefinition.cjs`:

```javascript
module.exports = {
  info: {
    title: 'Hello World',
    version: '1.0.0',
    description: 'A sample API',
  },
};
```

The end `swaggerSpecification` will be a result of following:

```javascript
const swaggerJsdoc = require('swagger-jsdoc');
const swaggerDefinition = require('./swaggerDefinition');

const options = {
  swaggerDefinition,
  apis: ['./src/routes*.js'],
};

const swaggerSpecification = swaggerJsdoc(options);
```

## File selection patterns

`swagger-jsdoc` uses [node glob](https://github.com/isaacs/node-glob) for discovering your input files. You can use patterns such as `*.js` to select all javascript files or `**/*.js` to select all javascript files in sub-folders recursively.

Paths are relative to the current working directory.

[Tests](https://github.com/Surnet/swagger-jsdoc/tree/v6/test)
...

---
### Source: Contributing

---
sidebar_position: 4
title: Project Goals
---

# Project Goals

**swagger-jsdoc** enables you to integrate [Swagger](http://swagger.io) using [`JSDoc`](https://jsdoc.app/) comments in your code. Just add `@swagger` (or `@openapi`) on top of an API-related annotation and and describe the given API part in YAML syntax. It's possible to pass YAML files directly outside the annotated source code.

`swagger-jsdoc` will parse the above-mentioned parts of your desired specification and will output a single file. You can use it to integrate any server and client technology as long as both sides comply with the specification.

Thus, the `swagger-jsdoc` library helps you document existing/living/working code in a way to "give life" to it, generating a specification which can then be fed into other Swagger tools, and not the vice-versa.

If you prefer to write the OpenAPI specification first and separately, you might check other projects facilitating this, such as

- [swagger-editor](http://swagger.io/swagger-editor/)
- [swagger-node](https://github.com/swagger-api/swagger-node)

## What swagger-jsdoc is NOT (doing)

The library does not add logic (implementation) to your specification. It is based on code annotations or static YAML files, but not the logic itself. If you use [Swagger UI](https://swagger.io/tools/swagger-ui/) or a similar tools to test your API and you receive errors, unexpected results and mystical data, it's not because of swagger-jsdoc library. It works only with what you put around your logic, not the contents of the logic.
...

---
### Source: quick-start

---
title: First Steps
---

## Specification version

`swagger-jsdoc` was created in 2015. The OpenAPI as a concept did not exist, and thus the naming of the package itself.

The default target specification is 2.0. This provides backwards compatibility for many APIs written in the last couple of years.

In order to create a specification compatibile with 3.0 or higher, i.e. the so called OpenAPI, set this information in the `swaggerDefinition`:

```diff
import swaggerJsdoc from 'swagger-jsdoc';

const options = {
  definition: {
+   openapi: '3.0.0',
    info: {
      title: 'Hello World',
      version: '1.0.0',
    },
  },
  apis: ['./src/routes*.js'],
};

const openapiSpecification = await swaggerJsdoc(options);
```

## Annotating source code

Place `@swagger` or `@openapi` on top of YAML-formatted specification parts:

```javascript
/**
 * @swagger
 *
 * /login:
 *   post:
 *     produces:
 *       - application/json
 *     parameters:
 *       - name: username
 *         in: formData
 *         required: true
 *         type: string
 *       - name: password
 *         in: formData
 *         required: true
 *         type: string
 */
app.post('/login', (req, res) => {
  // Your implementation comes here ...
});
```

## Using YAML

It's possible to source parts of your specification through YAML files.

Imagine having a file `x-amazon-apigateway-integrations.yaml` with the following contents:

```yaml
x-amazon-apigateway-integrations:
  default-integration: &default-integration
    type: object
    x-amazon-apigateway-integration:
      httpMethod: POST
      passthroughBehavior: when_no_match
      type: aws_proxy
      uri: 'arn:aws:apigateway:us-east-1:lambda:path/2015-03-31/functions/arn:aws:lambda:us-east-1:123456789:function:helloworldlambda/invocations'
```

The following is an acceptable reference to information from `x-amazon-apigateway-integrations.yaml` when it's defined within the `apis` input array.

```javascript
  /**
   * @swagger
   * /aws:
  ...

---
### Source: Quick Start

---
sidebar_position: 2
title: First Steps
---

# First Steps

## Specification version

`swagger-jsdoc` was created in 2015. The OpenAPI as a concept did not exist, and thus the naming of the package itself.

The default target specification is 2.0. This provides backwards compatibility for many APIs written in the last couple of years.

In order to create a specification compatibile with 3.0 or higher, i.e. the so called OpenAPI, set this information in the `swaggerDefinition`:

```diff
const swaggerJsdoc = require('swagger-jsdoc');

const options = {
  swaggerDefinition: {
+   openapi: '3.0.0',
    info: {
      title: 'Hello World',
      version: '1.0.0',
    },
  },
  apis: ['./src/routes*.js'],
};

const swaggerSpecification = swaggerJsdoc(options);
```

## Annotating source code

Place `@swagger` or `@openapi` on top of YAML-formatted specification parts:

```javascript
/**
 * @swagger
 *
 * /login:
 *   post:
 *     produces:
 *       - application/json
 *     parameters:
 *       - name: username
 *         in: formData
 *         required: true
 *         type: string
 *       - name: password
 *         in: formData
 *         required: true
 *         type: string
 */
app.post('/login', (req, res) => {
  // Your implementation comes here ...
});
```

## Using YAML

It's possible to source parts of your specification through YAML files.

Imagine having a file `x-amazon-apigateway-integrations.yaml` with the following contents:

```yaml
x-amazon-apigateway-integrations:
  default-integration: &default-integration
    type: object
    x-amazon-apigateway-integration:
      httpMethod: POST
      passthroughBehavior: when_no_match
      type: aws_proxy
      uri: 'arn:aws:apigateway:us-east-1:lambda:path/2015-03-31/functions/arn:aws:lambda:us-east-1:123456789:function:helloworldlambda/invocations'
```

The following is an acceptable reference to information from `x-amazon-apigateway-integrations.yaml` when it's defined within the `apis` input array.

```jav...

---
### Source: Quick Start

---
sidebar_position: 3
title: CLI
---

# Command line interface

The CLI is a thin wrapper around the library Node API. It's available with the same name of the package when installed globally:

```bash
swagger-jsdoc
```

Or through the standard ways provided by your package manager:

```bash
yarn swagger-jsdoc
```

## Usage

Print the help menu:

```bash
swagger-jsdoc -h
```

### Definition file

Set with `--definition` (or `-d`) flag:

```bash
swagger-jsdoc -d swaggerDefinition.js
```

Acceptable file extensions: `.cjs`, `.json`, `.yml`, `.yaml`.

### Input files

Set through arguments.

One by one:

```bash
swagger-jsdoc -d swaggerDefinition.cjs route1.js route2.js component1.yaml component2.yaml
```

Multiple with a pattern:

```bash
swagger-jsdoc -d swaggerDefinition.cjs route*.js component*.yaml
```

[Glob patterns](https://github.com/isaacs/node-glob) are acceptable to match multiple files with same extension `*.js`, `*.php`, etc. or patterns selecting files in nested folders as `**/*.js`, `**/*.php`, etc.

Paths are relative to the current working directory.

### Output file (optional)

The output is `swagger.json` by default, but can be changed:

```bash
swagger-jsdoc -d swaggerDefinition.cjs route1.js -o my_spec.json
```

When output file extension is `.yaml` or `.yml`, the specification will be parsed and saved in YAML format.
...

---
### Source: docs

---
sidebar_position: 1
title: Intro
---

# swagger-jsdoc

This library reads your [JSDoc](https://jsdoc.app/)-annotated source code and generates an [OpenAPI (Swagger) specification](https://swagger.io/specification/).

[![npm Downloads](https://img.shields.io/npm/dm/swagger-jsdoc.svg)](https://www.npmjs.com/package/swagger-jsdoc)
![CI](https://github.com/Surnet/swagger-jsdoc/workflows/CI/badge.svg)

## Getting started

Imagine having API files like these:

```javascript
/**
 * @openapi
 * /:
 *   get:
 *     description: Welcome to swagger-jsdoc!
 *     responses:
 *       200:
 *         description: Returns a mysterious string.
 */
app.get('/', (req, res) => {
  res.send('Hello World!');
});
```

The library will take the contents of `@openapi` (or `@swagger`) with the following configuration:

```javascript
const swaggerJsdoc = require('swagger-jsdoc');

const options = {
  definition: {
    openapi: '3.0.0',
    info: {
      title: 'Hello World',
      version: '1.0.0',
    },
  },
  apis: ['./src/routes*.js'], // files containing annotations as above
};

const openapiSpecification = swaggerJsdoc(options);
```

The resulting `openapiSpecification` will be a [swagger tools](https://swagger.io/tools/)-compatible (and validated) specification.

![swagger-jsdoc example screenshot](/img/screenshot.png)

## System requirements

- Node.js 12.x or higher

You are viewing `swagger-jsdoc` v6 which is published in CommonJS module system.

## Installation

```bash
npm install swagger-jsdoc --save
```

Or

```bash
yarn add swagger-jsdoc
```

## Supported specifications

- OpenAPI 3.x
- Swagger 2
- AsyncAPI 2.0

## Validation of swagger docs

By default `swagger-jsdoc` tries to parse all docs to it's best capabilities. If you'd like to you can instruct an Error to be thrown instead if validation failed by setting the options flag `failOnErrors` to `true`. This is for instance useful if you want to verify that your swagger docs validate using a unit test.

```javascript
con...

---
### Source: serve-static

1.16.2 / 2024-09-11
===================

* deps: encodeurl@~2.0.0

1.16.1 / 2024-09-11
===================

* deps: send@0.19.0

1.16.0 / 2024-09-10
===================

* Remove link renderization in html while redirecting


1.15.0 / 2022-03-24
===================

  * deps: send@0.18.0
    - Fix emitted 416 error missing headers property
    - Limit the headers removed for 304 response
    - deps: depd@2.0.0
    - deps: destroy@1.2.0
    - deps: http-errors@2.0.0
    - deps: on-finished@2.4.1
    - deps: statuses@2.0.1

1.14.2 / 2021-12-15
===================

  * deps: send@0.17.2
    - deps: http-errors@1.8.1
    - deps: ms@2.1.3
    - pref: ignore empty http tokens

1.14.1 / 2019-05-10
===================

  * Set stricter CSP header in redirect response
  * deps: send@0.17.1
    - deps: range-parser@~1.2.1

1.14.0 / 2019-05-07
===================

  * deps: parseurl@~1.3.3
  * deps: send@0.17.0
    - deps: http-errors@~1.7.2
    - deps: mime@1.6.0
    - deps: ms@2.1.1
    - deps: statuses@~1.5.0
    - perf: remove redundant `path.normalize` call

1.13.2 / 2018-02-07
===================

  * Fix incorrect end tag in redirects
  * deps: encodeurl@~1.0.2
    - Fix encoding `%` as last character
  * deps: send@0.16.2
    - deps: depd@~1.1.2
    - deps: encodeurl@~1.0.2
    - deps: statuses@~1.4.0

1.13.1 / 2017-09-29
===================

  * Fix regression when `root` is incorrectly set to a file
  * deps: send@0.16.1

1.13.0 / 2017-09-27
===================

  * deps: send@0.16.0
    - Add 70 new types for file extensions
    - Add `immutable` option
    - Fix missing `</html>` in default error & redirects
    - Set charset as "UTF-8" for .js and .json
    - Use instance methods on steam to check for listeners
    - deps: mime@1.4.1
    - perf: improve path validation speed

1.12.6 / 2017-09-22
===================

  * deps: send@0.15.6
    - deps: debug@2.6.9
    - perf: improve `If-Match` token parsing
  * perf: improve slash collapsing

1.12.5 / 2017-09-21
===...

---
### Source: serve-static

# serve-static

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Linux Build][github-actions-ci-image]][github-actions-ci-url]
[![Windows Build][appveyor-image]][appveyor-url]
[![Test Coverage][coveralls-image]][coveralls-url]

## Install

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install serve-static
```

## API

```js
var serveStatic = require('serve-static')
```

### serveStatic(root, options)

Create a new middleware function to serve files from within a given root
directory. The file to serve will be determined by combining `req.url`
with the provided root directory. When a file is not found, instead of
sending a 404 response, this module will instead call `next()` to move on
to the next middleware, allowing for stacking and fall-backs.

#### Options

##### acceptRanges

Enable or disable accepting ranged requests, defaults to true.
Disabling this will not send `Accept-Ranges` and ignore the contents
of the `Range` request header.

##### cacheControl

Enable or disable setting `Cache-Control` response header, defaults to
true. Disabling this will ignore the `immutable` and `maxAge` options.

##### dotfiles

 Set how "dotfiles" are treated when encountered. A dotfile is a file
or directory that begins with a dot ("."). Note this check is done on
the path itself without checking if the path actually exists on the
disk. If `root` is specified, only the dotfiles above the root are
checked (i.e. the root itself can be within a dotfile when set
to "deny").

  - `'allow'` No special treatment for dotfiles.
  - `'deny'` Deny a request for a dotfile and 403/`next()`.
  - `'ignore'` Pretend like the dotfile does not exist and 404/`next()`.

The default value is similar to `'ignore'`, with the exception that this
def...

---
### Source: merge-descriptors

# merge-descriptors

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Build Status][travis-image]][travis-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Merge objects using descriptors.

```js
var thing = {
  get name() {
    return 'jon'
  }
}

var animal = {

}

merge(animal, thing)

animal.name === 'jon'
```

## API

### merge(destination, source)

Redefines `destination`'s descriptors with `source`'s. The return value is the
`destination` object.

### merge(destination, source, false)

Defines `source`'s descriptors on `destination` if `destination` does not have
a descriptor by the same name. The return value is the `destination` object.

## License

[MIT](LICENSE)

[npm-image]: https://img.shields.io/npm/v/merge-descriptors.svg
[npm-url]: https://npmjs.org/package/merge-descriptors
[travis-image]: https://img.shields.io/travis/component/merge-descriptors/master.svg
[travis-url]: https://travis-ci.org/component/merge-descriptors
[coveralls-image]: https://img.shields.io/coveralls/component/merge-descriptors/master.svg
[coveralls-url]: https://coveralls.io/r/component/merge-descriptors?branch=master
[downloads-image]: https://img.shields.io/npm/dm/merge-descriptors.svg
[downloads-url]: https://npmjs.org/package/merge-descriptors
...

---
### Source: glob

# Glob

Match files using the patterns the shell uses, like stars and stuff.

[![Build Status](https://travis-ci.org/isaacs/node-glob.svg?branch=master)](https://travis-ci.org/isaacs/node-glob/) [![Build Status](https://ci.appveyor.com/api/projects/status/kd7f3yftf7unxlsx?svg=true)](https://ci.appveyor.com/project/isaacs/node-glob) [![Coverage Status](https://coveralls.io/repos/isaacs/node-glob/badge.svg?branch=master&service=github)](https://coveralls.io/github/isaacs/node-glob?branch=master)

This is a glob implementation in JavaScript.  It uses the `minimatch`
library to do its matching.

![](logo/glob.png)

## Usage

Install with npm

```
npm i glob
```

```javascript
var glob = require("glob")

// options is optional
glob("**/*.js", options, function (er, files) {
  // files is an array of filenames.
  // If the `nonull` option is set, and nothing
  // was found, then files is ["**/*.js"]
  // er is an error object or null.
})
```

## Glob Primer

"Globs" are the patterns you type when you do stuff like `ls *.js` on
the command line, or put `build/*` in a `.gitignore` file.

Before parsing the path part patterns, braced sections are expanded
into a set.  Braced sections start with `{` and end with `}`, with any
number of comma-delimited sections within.  Braced sections may contain
slash characters, so `a{/b/c,bcd}` would expand into `a/b/c` and `abcd`.

The following characters have special magic meaning when used in a
path portion:

* `*` Matches 0 or more characters in a single path portion
* `?` Matches 1 character
* `[...]` Matches a range of characters, similar to a RegExp range.
  If the first character of the range is `!` or `^` then it matches
  any character not in the range.
* `!(pattern|pattern|pattern)` Matches anything that does not match
  any of the patterns provided.
* `?(pattern|pattern|pattern)` Matches zero or one occurrence of the
  patterns provided.
* `+(pattern|pattern|pattern)` Matches one or more occurrences of the
  patterns provided....

---
### Source: range-parser

# range-parser

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Node.js Version][node-image]][node-url]
[![Build Status][travis-image]][travis-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Range header field parser.

## Installation

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install range-parser
```

## API

<!-- eslint-disable no-unused-vars -->

```js
var parseRange = require('range-parser')
```

### parseRange(size, header, options)

Parse the given `header` string where `size` is the maximum size of the resource.
An array of ranges will be returned or negative numbers indicating an error parsing.

  * `-2` signals a malformed header string
  * `-1` signals an unsatisfiable range

<!-- eslint-disable no-undef -->

```js
// parse header from request
var range = parseRange(size, req.headers.range)

// the type of the range
if (range.type === 'bytes') {
  // the ranges
  range.forEach(function (r) {
    // do something with r.start and r.end
  })
}
```

#### Options

These properties are accepted in the options object.

##### combine

Specifies if overlapping & adjacent ranges should be combined, defaults to `false`.
When `true`, ranges will be combined and returned as if they were specified that
way in the header.

<!-- eslint-disable no-undef -->

```js
parseRange(100, 'bytes=50-55,0-10,5-10,56-60', { combine: true })
// => [
//      { start: 0,  end: 10 },
//      { start: 50, end: 60 }
//    ]
```

## License

[MIT](LICENSE)

[coveralls-image]: https://badgen.net/coveralls/c/github/jshttp/range-parser/master
[coveralls-url]: https://coveralls.io/r/jshttp/range-parser?branch=master
[node-image]: https://badgen.net/npm/node/range-parser
[node-url]: https://nodejs.org/en/download
[npm-downloads-ima...

---
### Source: openapi-types

# openapi-types Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## 1.4.0 - 2021-01-05
### Added
- Added an index signature to `OperationObject` to allow access to extensions.

### Fixed
- Added `undefined` to the index signature for `PathsObject` to prevent unsafe null access when `strictNullChecks` is enabled.

## 1.3.5 - 2019-05-13
### Fixed
- Amended missing usage of PathsObject in OpenAPIV3.Document interface.

## 1.3.4 - 2019-01-31
### Fixed
- OpenAPIV3: relax security requirement object types (#327)

## 1.3.3 - 2019-01-22
### Fixed
- Allowing to set a property of BaseSchemaObject as a reference to another SchemaObject (#312)

## 1.3.2 - 2018-10-17
### Added
- Added `Operation` to `OpenAPI` namespace.

## 1.3.1 - 2018-10-03
### Fixed
- Updating .npmignore to publish `dist`

## 1.3.0 - 2018-10-03
### Added
- `OpenAPI.Parameter` - Represents a parameter across all OpenAPI versions that have the notion of a parameter.

## 1.2.0 - 2018-09-29
### Added
- `OpenAPI.Parameters` - Represents parameters across all OpenAPI versions that have the notion of parameters.
- exporting `OpenAPIV2.Parameters` and `OpenAPIV2.Parameter`.
...

---
### Source: openapi-types

# openapi-types [![NPM version][npm-image]][npm-url] [![Downloads][downloads-image]][npm-url] [![Coveralls Status][coveralls-image]][coveralls-url]
> Types for OpenAPI documents.

## Usage

```typescript
import { OpenAPIV2, OpenAPIV3, OpenAPIV3_1 } from "openapi-types";

function processV2(doc: OpenAPIV2.Document) {}

function processV3(doc: OpenAPIV3.Document) {}

function processV3_1(doc: OpenAPIV3_1.Document) {}
```

## LICENSE
``````
The MIT License (MIT)

Copyright (c) 2018 Kogo Software LLC

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
``````

[downloads-image]: http://img.shields.io/npm/dm/openapi-types.svg
[npm-url]: https://npmjs.org/package/openapi-types
[npm-image]: http://img.shields.io/npm/v/openapi-types.svg

[coveralls-url]: https://coveralls.io/github/kogosoftwarellc/open-api?branch=main
[coveralls-image]: https://coveralls.io/repos/github/kogosoftwarellc/open-api/badge.svg?branch=main
...

---
### Source: iconv-lite

## Pure JS character encoding conversion [![Build Status](https://travis-ci.org/ashtuchkin/iconv-lite.svg?branch=master)](https://travis-ci.org/ashtuchkin/iconv-lite)

 * Doesn't need native code compilation. Works on Windows and in sandboxed environments like [Cloud9](http://c9.io).
 * Used in popular projects like [Express.js (body_parser)](https://github.com/expressjs/body-parser), 
   [Grunt](http://gruntjs.com/), [Nodemailer](http://www.nodemailer.com/), [Yeoman](http://yeoman.io/) and others.
 * Faster than [node-iconv](https://github.com/bnoordhuis/node-iconv) (see below for performance comparison).
 * Intuitive encode/decode API
 * Streaming support for Node v0.10+
 * [Deprecated] Can extend Node.js primitives (buffers, streams) to support all iconv-lite encodings.
 * In-browser usage via [Browserify](https://github.com/substack/node-browserify) (~180k gzip compressed with Buffer shim included).
 * Typescript [type definition file](https://github.com/ashtuchkin/iconv-lite/blob/master/lib/index.d.ts) included.
 * React Native is supported (need to explicitly `npm install` two more modules: `buffer` and `stream`).
 * License: MIT.

[![NPM Stats](https://nodei.co/npm/iconv-lite.png?downloads=true&downloadRank=true)](https://npmjs.org/packages/iconv-lite/)

## Usage
### Basic API
```javascript
var iconv = require('iconv-lite');

// Convert from an encoded buffer to js string.
str = iconv.decode(Buffer.from([0x68, 0x65, 0x6c, 0x6c, 0x6f]), 'win1251');

// Convert from js string to an encoded buffer.
buf = iconv.encode("Sample input string", 'win1251');

// Check if encoding is supported
iconv.encodingExists("us-ascii")
```

### Streaming API (Node v0.10+)
```javascript

// Decode stream (from binary stream to js strings)
http.createServer(function(req, res) {
    var converterStream = iconv.decodeStream('win1251');
    req.pipe(converterStream);

    converterStream.on('data', function(str) {
        console.log(str); // Do something with decoded strings, chunk-b...

---
### Source: yaml

# YAML <a href="https://www.npmjs.com/package/yaml"><img align="right" src="https://badge.fury.io/js/yaml.svg" title="npm package" /></a>

`yaml` is a JavaScript parser and stringifier for [YAML](http://yaml.org/), a human friendly data serialization standard. It supports both parsing and stringifying data using all versions of YAML, along with all common data schemas. As a particularly distinguishing feature, `yaml` fully supports reading and writing comments and blank lines in YAML documents.

The library is released under the ISC open source license, and the code is [available on GitHub](https://github.com/eemeli/yaml/). It has no external dependencies and runs on Node.js 6 and later, and in browsers from IE 11 upwards.

For the purposes of versioning, any changes that break any of the endpoints or APIs documented here will be considered semver-major breaking changes. Undocumented library internals may change between minor versions, and previous APIs may be deprecated (but not removed).

For more information, see the project's documentation site: [**eemeli.org/yaml**](https://eemeli.org/yaml/)

To install:

```sh
npm install yaml@next
```

**Note:** These docs are for `yaml@2`. For v1, see the [v1.10.0 tag](https://github.com/eemeli/yaml/tree/v1.10.0) for the source and [eemeli.org/yaml/v1](https://eemeli.org/yaml/v1/) for the documentation.

## API Overview

The API provided by `yaml` has three layers, depending on how deep you need to go: [Parse & Stringify](https://eemeli.org/yaml/#parse-amp-stringify), [Documents](https://eemeli.org/yaml/#documents), and the [CST Parser](https://eemeli.org/yaml/#cst-parser). The first has the simplest API and "just works", the second gets you all the bells and whistles supported by the library along with a decent [AST](https://eemeli.org/yaml/#content-nodes), and the third is the closest to YAML source, making it fast, raw, and crude.

```js
import YAML from 'yaml'
// or
const YAML = require('yaml')
```

### Parse & Stringify...

---
### Source: mime-db

1.52.0 / 2022-02-21
===================

  * Add extensions from IANA for more `image/*` types
  * Add extension `.asc` to `application/pgp-keys`
  * Add extensions to various XML types
  * Add new upstream MIME types

1.51.0 / 2021-11-08
===================

  * Add new upstream MIME types
  * Mark `image/vnd.microsoft.icon` as compressible
  * Mark `image/vnd.ms-dds` as compressible

1.50.0 / 2021-09-15
===================

  * Add deprecated iWorks mime types and extensions
  * Add new upstream MIME types

1.49.0 / 2021-07-26
===================

  * Add extension `.trig` to `application/trig`
  * Add new upstream MIME types

1.48.0 / 2021-05-30
===================

  * Add extension `.mvt` to `application/vnd.mapbox-vector-tile`
  * Add new upstream MIME types
  * Mark `text/yaml` as compressible

1.47.0 / 2021-04-01
===================

  * Add new upstream MIME types
  * Remove ambigious extensions from IANA for `application/*+xml` types
  * Update primary extension to `.es` for `application/ecmascript`

1.46.0 / 2021-02-13
===================

  * Add extension `.amr` to `audio/amr`
  * Add extension `.m4s` to `video/iso.segment`
  * Add extension `.opus` to `audio/ogg`
  * Add new upstream MIME types

1.45.0 / 2020-09-22
===================

  * Add `application/ubjson` with extension `.ubj`
  * Add `image/avif` with extension `.avif`
  * Add `image/ktx2` with extension `.ktx2`
  * Add extension `.dbf` to `application/vnd.dbf`
  * Add extension `.rar` to `application/vnd.rar`
  * Add extension `.td` to `application/urc-targetdesc+xml`
  * Add new upstream MIME types
  * Fix extension of `application/vnd.apple.keynote` to be `.key`

1.44.0 / 2020-04-22
===================

  * Add charsets from IANA
  * Add extension `.cjs` to `application/node`
  * Add new upstream MIME types

1.43.0 / 2020-01-05
===================

  * Add `application/x-keepass2` with extension `.kdbx`
  * Add extension `.mxmf` to `audio/mobile-xmf`
  * Add extensions from IANA for `appli...

---
### Source: mime-db

# mime-db

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Node.js Version][node-image]][node-url]
[![Build Status][ci-image]][ci-url]
[![Coverage Status][coveralls-image]][coveralls-url]

This is a large database of mime types and information about them.
It consists of a single, public JSON file and does not include any logic,
allowing it to remain as un-opinionated as possible with an API.
It aggregates data from the following sources:

- http://www.iana.org/assignments/media-types/media-types.xhtml
- http://svn.apache.org/repos/asf/httpd/httpd/trunk/docs/conf/mime.types
- http://hg.nginx.org/nginx/raw-file/default/conf/mime.types

## Installation

```bash
npm install mime-db
```

### Database Download

If you're crazy enough to use this in the browser, you can just grab the
JSON file using [jsDelivr](https://www.jsdelivr.com/). It is recommended to
replace `master` with [a release tag](https://github.com/jshttp/mime-db/tags)
as the JSON format may change in the future.

```
https://cdn.jsdelivr.net/gh/jshttp/mime-db@master/db.json
```

## Usage

```js
var db = require('mime-db')

// grab data on .js files
var data = db['application/javascript']
```

## Data Structure

The JSON file is a map lookup for lowercased mime types.
Each mime type has the following properties:

- `.source` - where the mime type is defined.
    If not set, it's probably a custom media type.
    - `apache` - [Apache common media types](http://svn.apache.org/repos/asf/httpd/httpd/trunk/docs/conf/mime.types)
    - `iana` - [IANA-defined media types](http://www.iana.org/assignments/media-types/media-types.xhtml)
    - `nginx` - [nginx media types](http://hg.nginx.org/nginx/raw-file/default/conf/mime.types)
- `.extensions[]` - known extensions associated with this mime type.
- `.compressible` - whether a file of this type can be gzipped.
- `.charset` - the default charset associated with this type, if any.

If unknown, every property could be `un...

---
### Source: statuses

# statuses

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build Status][ci-image]][ci-url]
[![Test Coverage][coveralls-image]][coveralls-url]

HTTP status utility for node.

This module provides a list of status codes and messages sourced from
a few different projects:

  * The [IANA Status Code Registry](https://www.iana.org/assignments/http-status-codes/http-status-codes.xhtml)
  * The [Node.js project](https://nodejs.org/)
  * The [NGINX project](https://www.nginx.com/)
  * The [Apache HTTP Server project](https://httpd.apache.org/)

## Installation

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install statuses
```

## API

<!-- eslint-disable no-unused-vars -->

```js
var status = require('statuses')
```

### status(code)

Returns the status message string for a known HTTP status code. The code
may be a number or a string. An error is thrown for an unknown status code.

<!-- eslint-disable no-undef -->

```js
status(403) // => 'Forbidden'
status('403') // => 'Forbidden'
status(306) // throws
```

### status(msg)

Returns the numeric status code for a known HTTP status message. The message
is case-insensitive. An error is thrown for an unknown status message.

<!-- eslint-disable no-undef -->

```js
status('forbidden') // => 403
status('Forbidden') // => 403
status('foo') // throws
```

### status.codes

Returns an array of all the status codes as `Integer`s.

### status.code[msg]

Returns the numeric status code for a known status message (in lower-case),
otherwise `undefined`.

<!-- eslint-disable no-undef, no-unused-expressions -->

```js
status['not found'] // => 404
```

### status.empty[code]

Returns `true` if a status code expects an empty bo...

---
### Source: etag

# etag

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build Status][travis-image]][travis-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Create simple HTTP ETags

This module generates HTTP ETags (as defined in RFC 7232) for use in
HTTP responses.

## Installation

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install etag
```

## API

<!-- eslint-disable no-unused-vars -->

```js
var etag = require('etag')
```

### etag(entity, [options])

Generate a strong ETag for the given entity. This should be the complete
body of the entity. Strings, `Buffer`s, and `fs.Stats` are accepted. By
default, a strong ETag is generated except for `fs.Stats`, which will
generate a weak ETag (this can be overwritten by `options.weak`).

<!-- eslint-disable no-undef -->

```js
res.setHeader('ETag', etag(body))
```

#### Options

`etag` accepts these properties in the options object.

##### weak

Specifies if the generated ETag will include the weak validator mark (that
is, the leading `W/`). The actual entity tag is the same. The default value
is `false`, unless the `entity` is `fs.Stats`, in which case it is `true`.

## Testing

```sh
$ npm test
```

## Benchmark

```bash
$ npm run-script bench

> etag@1.8.1 bench nodejs-etag
> node benchmark/index.js

  http_parser@2.7.0
  node@6.11.1
  v8@5.1.281.103
  uv@1.11.0
  zlib@1.2.11
  ares@1.10.1-DEV
  icu@58.2
  modules@48
  openssl@1.0.2k

> node benchmark/body0-100b.js

  100B body

  4 tests completed.

  buffer - strong x 258,647 ops/sec ±1.07% (180 runs sampled)
  buffer - weak   x 263,812 ops/sec ±0.61% (184 runs sampled)
  string - strong x 259,955 ops/sec ±1.19% (185 runs sampled)
  string - weak   x 264,356 ops/sec...

---
### Source: mime

# Changelog

## v1.6.0 (24/11/2017)
*No changelog for this release.*

---

## v2.0.4 (24/11/2017)
- [**closed**] Switch to mime-score module for resolving extension contention issues. [#182](https://github.com/broofa/node-mime/issues/182)
- [**closed**] Update mime-db to 1.31.0 in v1.x branch [#181](https://github.com/broofa/node-mime/issues/181)

---

## v1.5.0 (22/11/2017)
- [**closed**] need ES5 version ready in npm package [#179](https://github.com/broofa/node-mime/issues/179)
- [**closed**] mime-db no trace of iWork - pages / numbers / etc. [#178](https://github.com/broofa/node-mime/issues/178)
- [**closed**] How it works in brownser ? [#176](https://github.com/broofa/node-mime/issues/176)
- [**closed**] Missing `./Mime` [#175](https://github.com/broofa/node-mime/issues/175)
- [**closed**] Vulnerable Regular Expression [#167](https://github.com/broofa/node-mime/issues/167)

---

## v2.0.3 (25/09/2017)
*No changelog for this release.*

---

## v1.4.1 (25/09/2017)
- [**closed**] Issue when bundling with webpack [#172](https://github.com/broofa/node-mime/issues/172)

---

## v2.0.2 (15/09/2017)
- [**V2**] fs.readFileSync is not a function [#165](https://github.com/broofa/node-mime/issues/165)
- [**closed**] The extension for video/quicktime should map to .mov, not .qt [#164](https://github.com/broofa/node-mime/issues/164)
- [**V2**] [v2 Feedback request] Mime class API [#163](https://github.com/broofa/node-mime/issues/163)
- [**V2**] [v2 Feedback request] Resolving conflicts over extensions [#162](https://github.com/broofa/node-mime/issues/162)
- [**V2**] Allow callers to load module with official, full, or no defined types.  [#161](https://github.com/broofa/node-mime/issues/161)
- [**V2**] Use "facets" to resolve extension conflicts [#160](https://github.com/broofa/node-mime/issues/160)
- [**V2**] Remove fs and path dependencies [#152](https://github.com/broofa/node-mime/issues/152)
- [**V2**] Default content-type should not be application/octet-stream [#139](htt...

---
### Source: mime

# mime

Comprehensive MIME type mapping API based on mime-db module.

## Install

Install with [npm](http://github.com/isaacs/npm):

    npm install mime

## Contributing / Testing

    npm run test

## Command Line

    mime [path_string]

E.g.

    > mime scripts/jquery.js
    application/javascript

## API - Queries

### mime.lookup(path)
Get the mime type associated with a file, if no mime type is found `application/octet-stream` is returned. Performs a case-insensitive lookup using the extension in `path` (the substring after the last '/' or '.').  E.g.

```js
var mime = require('mime');

mime.lookup('/path/to/file.txt');         // => 'text/plain'
mime.lookup('file.txt');                  // => 'text/plain'
mime.lookup('.TXT');                      // => 'text/plain'
mime.lookup('htm');                       // => 'text/html'
```

### mime.default_type
Sets the mime type returned when `mime.lookup` fails to find the extension searched for. (Default is `application/octet-stream`.)

### mime.extension(type)
Get the default extension for `type`

```js
mime.extension('text/html');                 // => 'html'
mime.extension('application/octet-stream');  // => 'bin'
```

### mime.charsets.lookup()

Map mime-type to charset

```js
mime.charsets.lookup('text/plain');        // => 'UTF-8'
```

(The logic for charset lookups is pretty rudimentary.  Feel free to suggest improvements.)

## API - Defining Custom Types

Custom type mappings can be added on a per-project basis via the following APIs.

### mime.define()

Add custom mime/extension mappings

```js
mime.define({
    'text/x-some-format': ['x-sf', 'x-sft', 'x-sfml'],
    'application/x-my-type': ['x-mt', 'x-mtt'],
    // etc ...
});

mime.lookup('x-sft');                 // => 'text/x-some-format'
```

The first entry in the extensions array is returned by `mime.extension()`. E.g.

```js
mime.extension('text/x-some-format'); // => 'x-sf'
```

### mime.load(filepath)

Load mappings from an Apache ".types" format ...

---
### Source: forwarded

# forwarded

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build Status][ci-image]][ci-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Parse HTTP X-Forwarded-For header

## Installation

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install forwarded
```

## API

```js
var forwarded = require('forwarded')
```

### forwarded(req)

```js
var addresses = forwarded(req)
```

Parse the `X-Forwarded-For` header from the request. Returns an array
of the addresses, including the socket address for the `req`, in reverse
order (i.e. index `0` is the socket address and the last index is the
furthest address, typically the end-user).

## Testing

```sh
$ npm test
```

## License

[MIT](LICENSE)

[ci-image]: https://badgen.net/github/checks/jshttp/forwarded/master?label=ci
[ci-url]: https://github.com/jshttp/forwarded/actions?query=workflow%3Aci
[npm-image]: https://img.shields.io/npm/v/forwarded.svg
[npm-url]: https://npmjs.org/package/forwarded
[node-version-image]: https://img.shields.io/node/v/forwarded.svg
[node-version-url]: https://nodejs.org/en/download/
[coveralls-image]: https://img.shields.io/coveralls/jshttp/forwarded/master.svg
[coveralls-url]: https://coveralls.io/r/jshttp/forwarded?branch=master
[downloads-image]: https://img.shields.io/npm/dm/forwarded.svg
[downloads-url]: https://npmjs.org/package/forwarded
...

---
### Source: destroy

# destroy

[![NPM version][npm-image]][npm-url]
[![Build Status][github-actions-ci-image]][github-actions-ci-url]
[![Test coverage][coveralls-image]][coveralls-url]
[![License][license-image]][license-url]
[![Downloads][downloads-image]][downloads-url]

Destroy a stream.

This module is meant to ensure a stream gets destroyed, handling different APIs
and Node.js bugs.

## API

```js
var destroy = require('destroy')
```

### destroy(stream [, suppress])

Destroy the given stream, and optionally suppress any future `error` events.

In most cases, this is identical to a simple `stream.destroy()` call. The rules
are as follows for a given stream:

  1. If the `stream` is an instance of `ReadStream`, then call `stream.destroy()`
     and add a listener to the `open` event to call `stream.close()` if it is
     fired. This is for a Node.js bug that will leak a file descriptor if
     `.destroy()` is called before `open`.
  2. If the `stream` is an instance of a zlib stream, then call `stream.destroy()`
     and close the underlying zlib handle if open, otherwise call `stream.close()`.
     This is for consistency across Node.js versions and a Node.js bug that will
     leak a native zlib handle.
  3. If the `stream` is not an instance of `Stream`, then nothing happens.
  4. If the `stream` has a `.destroy()` method, then call it.

The function returns the `stream` passed in as the argument.

## Example

```js
var destroy = require('destroy')

var fs = require('fs')
var stream = fs.createReadStream('package.json')

// ... and later
destroy(stream)
```

[npm-image]: https://img.shields.io/npm/v/destroy.svg?style=flat-square
[npm-url]: https://npmjs.org/package/destroy
[github-tag]: http://img.shields.io/github/tag/stream-utils/destroy.svg?style=flat-square
[github-url]: https://github.com/stream-utils/destroy/tags
[coveralls-image]: https://img.shields.io/coveralls/stream-utils/destroy.svg?style=flat-square
[coveralls-url]: https://coveralls.io/r/stream-utils/destroy?branch...

---
### Source: ipaddr.js

# ipaddr.js — an IPv6 and IPv4 address manipulation library [![Build Status](https://travis-ci.org/whitequark/ipaddr.js.svg)](https://travis-ci.org/whitequark/ipaddr.js)

ipaddr.js is a small (1.9K minified and gzipped) library for manipulating
IP addresses in JavaScript environments. It runs on both CommonJS runtimes
(e.g. [nodejs]) and in a web browser.

ipaddr.js allows you to verify and parse string representation of an IP
address, match it against a CIDR range or range list, determine if it falls
into some reserved ranges (examples include loopback and private ranges),
and convert between IPv4 and IPv4-mapped IPv6 addresses.

[nodejs]: http://nodejs.org

## Installation

`npm install ipaddr.js`

or

`bower install ipaddr.js`

## API

ipaddr.js defines one object in the global scope: `ipaddr`. In CommonJS,
it is exported from the module:

```js
var ipaddr = require('ipaddr.js');
```

The API consists of several global methods and two classes: ipaddr.IPv6 and ipaddr.IPv4.

### Global methods

There are three global methods defined: `ipaddr.isValid`, `ipaddr.parse` and
`ipaddr.process`. All of them receive a string as a single parameter.

The `ipaddr.isValid` method returns `true` if the address is a valid IPv4 or
IPv6 address, and `false` otherwise. It does not throw any exceptions.

The `ipaddr.parse` method returns an object representing the IP address,
or throws an `Error` if the passed string is not a valid representation of an
IP address.

The `ipaddr.process` method works just like the `ipaddr.parse` one, but it
automatically converts IPv4-mapped IPv6 addresses to their IPv4 counterparts
before returning. It is useful when you have a Node.js instance listening
on an IPv6 socket, and the `net.ivp6.bindv6only` sysctl parameter (or its
equivalent on non-Linux OS) is set to 0. In this case, you can accept IPv4
connections on your IPv6-only socket, but the remote address will be mangled.
Use `ipaddr.process` method to automatically demangle it.

### Object repre...

---
### Source: content-type

1.0.5 / 2023-01-29
==================

  * perf: skip value escaping when unnecessary

1.0.4 / 2017-09-11
==================

  * perf: skip parameter parsing when no parameters

1.0.3 / 2017-09-10
==================

  * perf: remove argument reassignment

1.0.2 / 2016-05-09
==================

  * perf: enable strict mode

1.0.1 / 2015-02-13
==================

  * Improve missing `Content-Type` header error message

1.0.0 / 2015-02-01
==================

  * Initial implementation, derived from `media-typer@0.3.0`
...

---
### Source: content-type

# content-type

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Node.js Version][node-image]][node-url]
[![Build Status][ci-image]][ci-url]
[![Coverage Status][coveralls-image]][coveralls-url]

Create and parse HTTP Content-Type header according to RFC 7231

## Installation

```sh
$ npm install content-type
```

## API

```js
var contentType = require('content-type')
```

### contentType.parse(string)

```js
var obj = contentType.parse('image/svg+xml; charset=utf-8')
```

Parse a `Content-Type` header. This will return an object with the following
properties (examples are shown for the string `'image/svg+xml; charset=utf-8'`):

 - `type`: The media type (the type and subtype, always lower case).
   Example: `'image/svg+xml'`

 - `parameters`: An object of the parameters in the media type (name of parameter
   always lower case). Example: `{charset: 'utf-8'}`

Throws a `TypeError` if the string is missing or invalid.

### contentType.parse(req)

```js
var obj = contentType.parse(req)
```

Parse the `Content-Type` header from the given `req`. Short-cut for
`contentType.parse(req.headers['content-type'])`.

Throws a `TypeError` if the `Content-Type` header is missing or invalid.

### contentType.parse(res)

```js
var obj = contentType.parse(res)
```

Parse the `Content-Type` header set on the given `res`. Short-cut for
`contentType.parse(res.getHeader('content-type'))`.

Throws a `TypeError` if the `Content-Type` header is missing or invalid.

### contentType.format(obj)

```js
var str = contentType.format({
  type: 'image/svg+xml',
  parameters: { charset: 'utf-8' }
})
```

Format an object into a `Content-Type` header. This will return a string of the
content type for the given object with the following properties (examples are
shown that produce the string `'image/svg+xml; charset=utf-8'`):

 - `type`: The media type (will be lower-cased). Example: `'image/svg+xml'`

 - `parameters`: An object of the parameters in the...

---
### Source: argparse

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).


## [2.0.1] - 2020-08-29
### Fixed
- Fix issue with `process.argv` when used with interpreters (`coffee`, `ts-node`, etc.), #150.


## [2.0.0] - 2020-08-14
### Changed
- Full rewrite. Now port from python 3.9.0 & more precise following.
  See [doc](./doc) for difference and migration info.
- node.js 10+ required
- Removed most of local docs in favour of original ones.


## [1.0.10] - 2018-02-15
### Fixed
- Use .concat instead of + for arrays, #122.


## [1.0.9] - 2016-09-29
### Changed
- Rerelease after 1.0.8 - deps cleanup.


## [1.0.8] - 2016-09-29
### Changed
- Maintenance (deps bump, fix node 6.5+ tests, coverage report).


## [1.0.7] - 2016-03-17
### Changed
- Teach `addArgument` to accept string arg names. #97, @tomxtobin.


## [1.0.6] - 2016-02-06
### Changed
- Maintenance: moved to eslint & updated CS.


## [1.0.5] - 2016-02-05
### Changed
- Removed lodash dependency to significantly reduce install size.
  Thanks to @mourner.


## [1.0.4] - 2016-01-17
### Changed
- Maintenance: lodash update to 4.0.0.


## [1.0.3] - 2015-10-27
### Fixed
- Fix parse `=` in args: `--examplepath="C:\myfolder\env=x64"`. #84, @CatWithApple.


## [1.0.2] - 2015-03-22
### Changed
- Relaxed lodash version dependency.


## [1.0.1] - 2015-02-20
### Changed
- Changed dependencies to be compatible with ancient nodejs.


## [1.0.0] - 2015-02-19
### Changed
- Maintenance release.
- Replaced `underscore` with `lodash`.
- Bumped version to 1.0.0 to better reflect semver meaning.
- HISTORY.md -> CHANGELOG.md


## [0.1.16] - 2013-12-01
### Changed
- Maintenance release. Updated dependencies and docs.


## [0.1.15] - 2013-05-13
### Fixed
- Fixed #55, @trebor89


## [0.1.14] - 2013-05-12
### Fixed
- Fixed #62, @maxtaco


## [0.1.13] - 2013-04-08
...

---
### Source: argparse

argparse
========

[![Build Status](https://secure.travis-ci.org/nodeca/argparse.svg?branch=master)](http://travis-ci.org/nodeca/argparse)
[![NPM version](https://img.shields.io/npm/v/argparse.svg)](https://www.npmjs.org/package/argparse)

CLI arguments parser for node.js, with [sub-commands](https://docs.python.org/3.9/library/argparse.html#sub-commands) support. Port of python's [argparse](http://docs.python.org/dev/library/argparse.html) (version [3.9.0](https://github.com/python/cpython/blob/v3.9.0rc1/Lib/argparse.py)).

**Difference with original.**

- JS has no keyword arguments support.
  -  Pass options instead: `new ArgumentParser({ description: 'example', add_help: true })`.
- JS has no python's types `int`, `float`, ...
  - Use string-typed names: `.add_argument('-b', { type: 'int', help: 'help' })`.
- `%r` format specifier uses `require('util').inspect()`.

More details in [doc](./doc).


Example
-------

`test.js` file:

```javascript
#!/usr/bin/env node
'use strict';

const { ArgumentParser } = require('argparse');
const { version } = require('./package.json');

const parser = new ArgumentParser({
  description: 'Argparse example'
});

parser.add_argument('-v', '--version', { action: 'version', version });
parser.add_argument('-f', '--foo', { help: 'foo bar' });
parser.add_argument('-b', '--bar', { help: 'bar foo' });
parser.add_argument('--baz', { help: 'baz bar' });

console.dir(parser.parse_args());
```

Display help:

```
$ ./test.js -h
usage: test.js [-h] [-v] [-f FOO] [-b BAR] [--baz BAZ]

Argparse example

optional arguments:
  -h, --help         show this help message and exit
  -v, --version      show program's version number and exit
  -f FOO, --foo FOO  foo bar
  -b BAR, --bar BAR  bar foo
  --baz BAZ          baz bar
```

Parse arguments:

```
$ ./test.js -f=3 --bar=4 --baz 5
{ foo: '3', bar: '4', baz: '5' }
```


API docs
--------

Since this is a port with minimal divergence, there's no separate documentation.
Use original one instead, wi...

---
### Source: debug


2.6.9 / 2017-09-22
==================

  * remove ReDoS regexp in %o formatter (#504)

2.6.8 / 2017-05-18
==================

  * Fix: Check for undefined on browser globals (#462, @marbemac)

2.6.7 / 2017-05-16
==================

  * Fix: Update ms to 2.0.0 to fix regular expression denial of service vulnerability (#458, @hubdotcom)
  * Fix: Inline extend function in node implementation (#452, @dougwilson)
  * Docs: Fix typo (#455, @msasad)

2.6.5 / 2017-04-27
==================
  
  * Fix: null reference check on window.documentElement.style.WebkitAppearance (#447, @thebigredgeek)
  * Misc: clean up browser reference checks (#447, @thebigredgeek)
  * Misc: add npm-debug.log to .gitignore (@thebigredgeek)


2.6.4 / 2017-04-20
==================

  * Fix: bug that would occure if process.env.DEBUG is a non-string value. (#444, @LucianBuzzo)
  * Chore: ignore bower.json in npm installations. (#437, @joaovieira)
  * Misc: update "ms" to v0.7.3 (@tootallnate)

2.6.3 / 2017-03-13
==================

  * Fix: Electron reference to `process.env.DEBUG` (#431, @paulcbetts)
  * Docs: Changelog fix (@thebigredgeek)

2.6.2 / 2017-03-10
==================

  * Fix: DEBUG_MAX_ARRAY_LENGTH (#420, @slavaGanzin)
  * Docs: Add backers and sponsors from Open Collective (#422, @piamancini)
  * Docs: Add Slackin invite badge (@tootallnate)

2.6.1 / 2017-02-10
==================

  * Fix: Module's `export default` syntax fix for IE8 `Expected identifier` error
  * Fix: Whitelist DEBUG_FD for values 1 and 2 only (#415, @pi0)
  * Fix: IE8 "Expected identifier" error (#414, @vgoma)
  * Fix: Namespaces would not disable once enabled (#409, @musikov)

2.6.0 / 2016-12-28
==================

  * Fix: added better null pointer checks for browser useColors (@thebigredgeek)
  * Improvement: removed explicit `window.debug` export (#404, @tootallnate)
  * Improvement: deprecated `DEBUG_FD` environment variable (#405, @tootallnate)

2.5.2 / 2016-12-25
==================

  * Fix: reference error o...

---
### Source: debug

# debug
[![Build Status](https://travis-ci.org/visionmedia/debug.svg?branch=master)](https://travis-ci.org/visionmedia/debug)  [![Coverage Status](https://coveralls.io/repos/github/visionmedia/debug/badge.svg?branch=master)](https://coveralls.io/github/visionmedia/debug?branch=master)  [![Slack](https://visionmedia-community-slackin.now.sh/badge.svg)](https://visionmedia-community-slackin.now.sh/) [![OpenCollective](https://opencollective.com/debug/backers/badge.svg)](#backers) 
[![OpenCollective](https://opencollective.com/debug/sponsors/badge.svg)](#sponsors)



A tiny node.js debugging utility modelled after node core's debugging technique.

**Discussion around the V3 API is under way [here](https://github.com/visionmedia/debug/issues/370)**

## Installation

```bash
$ npm install debug
```

## Usage

`debug` exposes a function; simply pass this function the name of your module, and it will return a decorated version of `console.error` for you to pass debug statements to. This will allow you to toggle the debug output for different parts of your module as well as the module as a whole.

Example _app.js_:

```js
var debug = require('debug')('http')
  , http = require('http')
  , name = 'My App';

// fake app

debug('booting %s', name);

http.createServer(function(req, res){
  debug(req.method + ' ' + req.url);
  res.end('hello\n');
}).listen(3000, function(){
  debug('listening');
});

// fake worker of some kind

require('./worker');
```

Example _worker.js_:

```js
var debug = require('debug')('worker');

setInterval(function(){
  debug('doing some work');
}, 1000);
```

 The __DEBUG__ environment variable is then used to enable these based on space or comma-delimited names. Here are some examples:

  ![debug http and worker](http://f.cl.ly/items/18471z1H402O24072r1J/Screenshot.png)

  ![debug worker](http://f.cl.ly/items/1X413v1a3M0d3C2c1E0i/Screenshot.png)

#### Windows note

 On Windows the environment variable is set using the `set` command.

 ```cmd
 set DE...

---
### Source: parseurl

# parseurl

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Node.js Version][node-image]][node-url]
[![Build Status][travis-image]][travis-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Parse a URL with memoization.

## Install

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install parseurl
```

## API

```js
var parseurl = require('parseurl')
```

### parseurl(req)

Parse the URL of the given request object (looks at the `req.url` property)
and return the result. The result is the same as `url.parse` in Node.js core.
Calling this function multiple times on the same `req` where `req.url` does
not change will return a cached parsed object, rather than parsing again.

### parseurl.original(req)

Parse the original URL of the given request object and return the result.
This works by trying to parse `req.originalUrl` if it is a string, otherwise
parses `req.url`. The result is the same as `url.parse` in Node.js core.
Calling this function multiple times on the same `req` where `req.originalUrl`
does not change will return a cached parsed object, rather than parsing again.

## Benchmark

```bash
$ npm run-script bench

> parseurl@1.3.3 bench nodejs-parseurl
> node benchmark/index.js

  http_parser@2.8.0
  node@10.6.0
  v8@6.7.288.46-node.13
  uv@1.21.0
  zlib@1.2.11
  ares@1.14.0
  modules@64
  nghttp2@1.32.0
  napi@3
  openssl@1.1.0h
  icu@61.1
  unicode@10.0
  cldr@33.0
  tz@2018c

> node benchmark/fullurl.js

  Parsing URL "http://localhost:8888/foo/bar?user=tj&pet=fluffy"

  4 tests completed.

  fasturl            x 2,207,842 ops/sec ±3.76% (184 runs sampled)
  nativeurl - legacy x   507,180 ops/sec ±0.82% (191 runs sampled)
  nativeurl - whatwg x   290,044 ops/sec ±1.96% (189 runs sampled)
  parseurl   ...

---
### Source: proxy-addr

# proxy-addr

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Node.js Version][node-image]][node-url]
[![Build Status][ci-image]][ci-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Determine address of proxied request

## Install

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install proxy-addr
```

## API

```js
var proxyaddr = require('proxy-addr')
```

### proxyaddr(req, trust)

Return the address of the request, using the given `trust` parameter.

The `trust` argument is a function that returns `true` if you trust
the address, `false` if you don't. The closest untrusted address is
returned.

```js
proxyaddr(req, function (addr) { return addr === '127.0.0.1' })
proxyaddr(req, function (addr, i) { return i < 1 })
```

The `trust` arugment may also be a single IP address string or an
array of trusted addresses, as plain IP addresses, CIDR-formatted
strings, or IP/netmask strings.

```js
proxyaddr(req, '127.0.0.1')
proxyaddr(req, ['127.0.0.0/8', '10.0.0.0/8'])
proxyaddr(req, ['127.0.0.0/255.0.0.0', '192.168.0.0/255.255.0.0'])
```

This module also supports IPv6. Your IPv6 addresses will be normalized
automatically (i.e. `fe80::00ed:1` equals `fe80:0:0:0:0:0:ed:1`).

```js
proxyaddr(req, '::1')
proxyaddr(req, ['::1/128', 'fe80::/10'])
```

This module will automatically work with IPv4-mapped IPv6 addresses
as well to support node.js in IPv6-only mode. This means that you do
not have to specify both `::ffff:a00:1` and `10.0.0.1`.

As a convenience, this module also takes certain pre-defined names
in addition to IP addresses, which expand into IP addresses:

```js
proxyaddr(req, 'loopback')
proxyaddr(req, ['loopback', 'fc00:ac:1ab5:fff::1/64'])
```

  * `loopback`: IPv4 and IPv6 loopback addresses (like `::1...

---
### Source: commander

# Commander.js

[![Build Status](https://api.travis-ci.org/tj/commander.js.svg?branch=master)](http://travis-ci.org/tj/commander.js)
[![NPM Version](http://img.shields.io/npm/v/commander.svg?style=flat)](https://www.npmjs.org/package/commander)
[![NPM Downloads](https://img.shields.io/npm/dm/commander.svg?style=flat)](https://npmcharts.com/compare/commander?minimal=true)
[![Install Size](https://packagephobia.now.sh/badge?p=commander)](https://packagephobia.now.sh/result?p=commander)

The complete solution for [node.js](http://nodejs.org) command-line interfaces.

Read this in other languages: English | [简体中文](./Readme_zh-CN.md)

- [Commander.js](#commanderjs)
  - [Installation](#installation)
  - [Declaring _program_ variable](#declaring-program-variable)
  - [Options](#options)
    - [Common option types, boolean and value](#common-option-types-boolean-and-value)
    - [Default option value](#default-option-value)
    - [Other option types, negatable boolean and boolean|value](#other-option-types-negatable-boolean-and-booleanvalue)
    - [Custom option processing](#custom-option-processing)
    - [Required option](#required-option)
    - [Variadic option](#variadic-option)
    - [Version option](#version-option)
  - [Commands](#commands)
    - [Specify the argument syntax](#specify-the-argument-syntax)
    - [Action handler (sub)commands](#action-handler-subcommands)
    - [Stand-alone executable (sub)commands](#stand-alone-executable-subcommands)
  - [Automated help](#automated-help)
    - [Custom help](#custom-help)
    - [.usage and .name](#usage-and-name)
    - [.help(cb)](#helpcb)
    - [.outputHelp(cb)](#outputhelpcb)
    - [.helpInformation()](#helpinformation)
    - [.helpOption(flags, description)](#helpoptionflags-description)
    - [.addHelpCommand()](#addhelpcommand)
  - [Custom event listeners](#custom-event-listeners)
  - [Bits and pieces](#bits-and-pieces)
    - [.parse() and .parseAsync()](#parse-and-parseasync)
    - [Avoiding option name clashes]...

---
### Source: vary

# vary

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build Status][travis-image]][travis-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Manipulate the HTTP Vary header

## Installation

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally): 

```sh
$ npm install vary
```

## API

<!-- eslint-disable no-unused-vars -->

```js
var vary = require('vary')
```

### vary(res, field)

Adds the given header `field` to the `Vary` response header of `res`.
This can be a string of a single field, a string of a valid `Vary`
header, or an array of multiple fields.

This will append the header if not already listed, otherwise leaves
it listed in the current location.

<!-- eslint-disable no-undef -->

```js
// Append "Origin" to the Vary header of the response
vary(res, 'Origin')
```

### vary.append(header, field)

Adds the given header `field` to the `Vary` response header string `header`.
This can be a string of a single field, a string of a valid `Vary` header,
or an array of multiple fields.

This will append the header if not already listed, otherwise leaves
it listed in the current location. The new header string is returned.

<!-- eslint-disable no-undef -->

```js
// Get header string appending "Origin" to "Accept, User-Agent"
vary.append('Accept, User-Agent', 'Origin')
```

## Examples

### Updating the Vary header when content is based on it

```js
var http = require('http')
var vary = require('vary')

http.createServer(function onRequest (req, res) {
  // about to user-agent sniff
  vary(res, 'User-Agent')

  var ua = req.headers['user-agent'] || ''
  var isMobile = /mobi|android|touch|mini/i.test(ua)

  // serve site, depending on isMobile
  res.setHeader('Content-Type', ...

---
### Source: fresh

# fresh

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build Status][travis-image]][travis-url]
[![Test Coverage][coveralls-image]][coveralls-url]

HTTP response freshness testing

## Installation

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```
$ npm install fresh
```

## API

<!-- eslint-disable no-unused-vars -->

```js
var fresh = require('fresh')
```

### fresh(reqHeaders, resHeaders)

Check freshness of the response using request and response headers.

When the response is still "fresh" in the client's cache `true` is
returned, otherwise `false` is returned to indicate that the client
cache is now stale and the full response should be sent.

When a client sends the `Cache-Control: no-cache` request header to
indicate an end-to-end reload request, this module will return `false`
to make handling these requests transparent.

## Known Issues

This module is designed to only follow the HTTP specifications, not
to work-around all kinda of client bugs (especially since this module
typically does not recieve enough information to understand what the
client actually is).

There is a known issue that in certain versions of Safari, Safari
will incorrectly make a request that allows this module to validate
freshness of the resource even when Safari does not have a
representation of the resource in the cache. The module
[jumanji](https://www.npmjs.com/package/jumanji) can be used in
an Express application to work-around this issue and also provides
links to further reading on this Safari bug.

## Example

### API usage

<!-- eslint-disable no-redeclare, no-undef -->

```js
var reqHeaders = { 'if-none-match': '"foo"' }
var resHeaders = { 'etag': '"bar"' }
fresh(reqHeaders, res...

---
### Source: ee-first

# EE First

[![NPM version][npm-image]][npm-url]
[![Build status][travis-image]][travis-url]
[![Test coverage][coveralls-image]][coveralls-url]
[![License][license-image]][license-url]
[![Downloads][downloads-image]][downloads-url]
[![Gittip][gittip-image]][gittip-url]

Get the first event in a set of event emitters and event pairs,
then clean up after itself.

## Install

```sh
$ npm install ee-first
```

## API

```js
var first = require('ee-first')
```

### first(arr, listener)

Invoke `listener` on the first event from the list specified in `arr`. `arr` is
an array of arrays, with each array in the format `[ee, ...event]`. `listener`
will be called only once, the first time any of the given events are emitted. If
`error` is one of the listened events, then if that fires first, the `listener`
will be given the `err` argument.

The `listener` is invoked as `listener(err, ee, event, args)`, where `err` is the
first argument emitted from an `error` event, if applicable; `ee` is the event
emitter that fired; `event` is the string event name that fired; and `args` is an
array of the arguments that were emitted on the event.

```js
var ee1 = new EventEmitter()
var ee2 = new EventEmitter()

first([
  [ee1, 'close', 'end', 'error'],
  [ee2, 'error']
], function (err, ee, event, args) {
  // listener invoked
})
```

#### .cancel()

The group of listeners can be cancelled before being invoked and have all the event
listeners removed from the underlying event emitters.

```js
var thunk = first([
  [ee1, 'close', 'end', 'error'],
  [ee2, 'error']
], function (err, ee, event, args) {
  // listener invoked
})

// cancel and clean up
thunk.cancel()
```

[npm-image]: https://img.shields.io/npm/v/ee-first.svg?style=flat-square
[npm-url]: https://npmjs.org/package/ee-first
[github-tag]: http://img.shields.io/github/tag/jonathanong/ee-first.svg?style=flat-square
[github-url]: https://github.com/jonathanong/ee-first/tags
[travis-image]: https://img.shields.io/travis/jonathanong/ee-f...

---
### Source: ono

Change Log
=======================================
All notable changes will be documented in this file.
`ono` adheres to [Semantic Versioning](http://semver.org/).



[v7.1.0](https://github.com/JS-DevTools/ono/tree/v7.1.0) (2020-03-03)
----------------------------------------------------------------------------------------------------

- Added a static `Ono.extend()` method that allows Ono to extend errors that were created outside of Ono. The extended error gets all the Ono functionality, including nested stack traces, custom properties, improved support for `JSON.stringify()`, etc.


[Full Changelog](https://github.com/JS-DevTools/ono/compare/v7.0.1...v7.1.0)



[v7.0.0](https://github.com/JS-DevTools/ono/tree/v7.0.0) (2020-02-16)
----------------------------------------------------------------------------------------------------

- Moved Ono to the [@JSDevTools scope](https://www.npmjs.com/org/jsdevtools) on NPM

- The "ono" NPM package is now just a wrapper around the scoped "@jsdevtools/ono" package


[Full Changelog](https://github.com/JS-DevTools/ono/compare/v6.0.1...v7.0.0)



[v6.0.0](https://github.com/JS-DevTools/ono/tree/v6.0.0) (2019-12-28)
----------------------------------------------------------------------------------------------------

### Breaking Changes

- Dropped support for IE8 and other JavaScript engines that don't support [`Object.getOwnPropertyDescriptor()`](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/getOwnPropertyDescriptor)

- Removed `ono.formatter`.  It has been replaced with [the `format` option](https://github.com/JS-DevTools/ono#format-option)

- When using the default `ono()` function to wrap an error, it will now try to match the error's type, rather than simply using the base `Error` class.

### New Features

- The [`Ono` constructor](https://github.com/JS-DevTools/ono#onoerror-options) now accepts an optional [options parameter](https://github.com/JS-DevTools/ono#options), which lets...

---
### Source: ono

ono (Oh No!)
============================
### Throw better errors.

[![npm](https://img.shields.io/npm/v/@jsdevtools/ono.svg)](https://www.npmjs.com/package/@jsdevtools/ono)
[![License](https://img.shields.io/npm/l/@jsdevtools/ono.svg)](LICENSE)
[![Buy us a tree](https://img.shields.io/badge/Treeware-%F0%9F%8C%B3-lightgreen)](https://plant.treeware.earth/JS-DevTools/ono)

[![Build Status](https://github.com/JS-DevTools/ono/workflows/CI-CD/badge.svg)](https://github.com/JS-DevTools/ono/actions)
[![Coverage Status](https://coveralls.io/repos/github/JS-DevTools/ono/badge.svg?branch=master)](https://coveralls.io/github/JS-DevTools/ono)
[![Dependencies](https://david-dm.org/JS-DevTools/ono.svg)](https://david-dm.org/JS-DevTools/ono)

[![OS and Browser Compatibility](https://jstools.dev/img/badges/ci-badges-with-ie.svg)](https://github.com/JS-DevTools/ono/actions)



Features
--------------------------
- Wrap and re-throw an error _without_ losing the original error's type, message, stack trace, and properties

- Add custom properties to errors &mdash; great for error numbers, status codes, etc.

- Use [format strings](#format-option) for error messages &mdash; great for localization

- Enhanced support for [`JSON.stringify()`](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/JSON/stringify) and [`util.inspect()`](https://nodejs.org/api/util.html#util_util_inspect_object_options) &mdash; great for logging

- Supports and enhances your own [custom error classes](#custom-error-classes)

- Tested on Node.js and all modern web browsers on Mac, Windows, and Linux.



Example
--------------------------

```javascript
const ono = require("@jsdevtools/ono");

// Throw an error with custom properties
throw ono({ code: "NOT_FOUND", status: 404 }, `Resource not found: ${url}`);

// Wrap an error without losing the original error's stack and props
throw ono(originalError, "An error occurred while saving your changes");

// Wrap an error and add custom ...

---
### Source: call-me-maybe

# call-me-maybe [![Continuous Release](https://github.com/limulus/call-me-maybe/actions/workflows/continuous-release.yaml/badge.svg)](https://github.com/limulus/call-me-maybe/actions/workflows/continuous-release.yaml)

Let your JS API users either give you a callback or receive a promise.

## Usage

```javascript
var maybe = require("call-me-maybe")

module.exports = function asyncFunc (cb) {
  return maybe(cb, new Promise(function(resolve, reject) {
    // ...
  }))
}
```

## API

### maybe(cb, promise)

If the callback `cb` is truthy, returns `undefined` and will call `cb` when `promise` is settled. The parameters passed to `cb` are standard error-first:

  - If `promise` is fulfilled, then it is called with the result of the promise: `cb(null, result)`
  - If `promise` is rejected, then it is called with the rejection error: `cb(err)`

If `cb` is falsey, then `promise` is returned.
...

---
### Source: negotiator

# negotiator

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build Status][github-actions-ci-image]][github-actions-ci-url]
[![Test Coverage][coveralls-image]][coveralls-url]

An HTTP content negotiator for Node.js

## Installation

```sh
$ npm install negotiator
```

## API

```js
var Negotiator = require('negotiator')
```

### Accept Negotiation

```js
availableMediaTypes = ['text/html', 'text/plain', 'application/json']

// The negotiator constructor receives a request object
negotiator = new Negotiator(request)

// Let's say Accept header is 'text/html, application/*;q=0.2, image/jpeg;q=0.8'

negotiator.mediaTypes()
// -> ['text/html', 'image/jpeg', 'application/*']

negotiator.mediaTypes(availableMediaTypes)
// -> ['text/html', 'application/json']

negotiator.mediaType(availableMediaTypes)
// -> 'text/html'
```

You can check a working example at `examples/accept.js`.

#### Methods

##### mediaType()

Returns the most preferred media type from the client.

##### mediaType(availableMediaType)

Returns the most preferred media type from a list of available media types.

##### mediaTypes()

Returns an array of preferred media types ordered by the client preference.

##### mediaTypes(availableMediaTypes)

Returns an array of preferred media types ordered by priority from a list of
available media types.

### Accept-Language Negotiation

```js
negotiator = new Negotiator(request)

availableLanguages = ['en', 'es', 'fr']

// Let's say Accept-Language header is 'en;q=0.8, es, pt'

negotiator.languages()
// -> ['es', 'pt', 'en']

negotiator.languages(availableLanguages)
// -> ['es', 'en']

language = negotiator.language(availableLanguages)
// -> 'es'
```

You can check a working example at `examples/language.js`.

#### Methods

##### language()

Returns the most preferred language from the client.

##### language(availableLanguages)

Returns the most preferred languag...

---
### Source: qs

## **6.13.0**
- [New] `parse`: add `strictDepth` option (#511)
- [Tests] use `npm audit` instead of `aud`

## **6.12.3**
- [Fix] `parse`: properly account for `strictNullHandling` when `allowEmptyArrays`
- [meta] fix changelog indentation

## **6.12.2**
- [Fix] `parse`: parse encoded square brackets (#506)
- [readme] add CII best practices badge

## **6.12.1**
- [Fix] `parse`: Disable `decodeDotInKeys` by default to restore previous behavior (#501)
- [Performance] `utils`: Optimize performance under large data volumes, reduce memory usage, and speed up processing (#502)
- [Refactor] `utils`: use `+=`
- [Tests] increase coverage

## **6.12.0**

- [New] `parse`/`stringify`: add `decodeDotInKeys`/`encodeDotKeys` options (#488)
- [New] `parse`: add `duplicates` option
- [New] `parse`/`stringify`: add `allowEmptyArrays` option to allow [] in object values (#487)
- [Refactor] `parse`/`stringify`: move allowDots config logic to its own variable
- [Refactor] `stringify`: move option-handling code into `normalizeStringifyOptions`
- [readme] update readme, add logos (#484)
- [readme] `stringify`: clarify default `arrayFormat` behavior
- [readme] fix line wrapping
- [readme] remove dead badges
- [Deps] update `side-channel`
- [meta] make the dist build 50% smaller
- [meta] add `sideEffects` flag
- [meta] run build in prepack, not prepublish
- [Tests] `parse`: remove useless tests; add coverage
- [Tests] `stringify`: increase coverage
- [Tests] use `mock-property`
- [Tests] `stringify`: improve coverage
- [Dev Deps] update `@ljharb/eslint-config `, `aud`, `has-override-mistake`, `has-property-descriptors`, `mock-property`, `npmignore`, `object-inspect`, `tape`
- [Dev Deps] pin `glob`, since v10.3.8+ requires a broken `jackspeak`
- [Dev Deps] pin `jackspeak` since 2.1.2+ depends on npm aliases, which kill the install process in npm < 6

## **6.11.2**
- [Fix] `parse`: Fix parsing when the global Object prototype is frozen (#473)
- [Tests] add passing test cases with empty keys (#...

---
### Source: qs

<p align="center">
    <img alt="qs" src="./logos/banner_default.png" width="800" />
</p>

# qs <sup>[![Version Badge][npm-version-svg]][package-url]</sup>

[![github actions][actions-image]][actions-url]
[![coverage][codecov-image]][codecov-url]
[![License][license-image]][license-url]
[![Downloads][downloads-image]][downloads-url]
[![CII Best Practices](https://bestpractices.coreinfrastructure.org/projects/9058/badge)](https://bestpractices.coreinfrastructure.org/projects/9058)

[![npm badge][npm-badge-png]][package-url]

A querystring parsing and stringifying library with some added security.

Lead Maintainer: [Jordan Harband](https://github.com/ljharb)

The **qs** module was originally created and maintained by [TJ Holowaychuk](https://github.com/visionmedia/node-querystring).

## Usage

```javascript
var qs = require('qs');
var assert = require('assert');

var obj = qs.parse('a=c');
assert.deepEqual(obj, { a: 'c' });

var str = qs.stringify(obj);
assert.equal(str, 'a=c');
```

### Parsing Objects

[](#preventEval)
```javascript
qs.parse(string, [options]);
```

**qs** allows you to create nested objects within your query strings, by surrounding the name of sub-keys with square brackets `[]`.
For example, the string `'foo[bar]=baz'` converts to:

```javascript
assert.deepEqual(qs.parse('foo[bar]=baz'), {
    foo: {
        bar: 'baz'
    }
});
```

When using the `plainObjects` option the parsed value is returned as a null object, created via `Object.create(null)` and as such you should be aware that prototype methods will not exist on it and a user may set those names to whatever value they like:

```javascript
var nullObject = qs.parse('a[hasOwnProperty]=b', { plainObjects: true });
assert.deepEqual(nullObject, { a: { hasOwnProperty: 'b' } });
```

By default parameters that would overwrite properties on the object prototype are ignored, if you wish to keep the data from those fields either use `plainObjects` as mentioned above, or set `allowPrototypes` to `tr...

---
### Source: media-typer

# media-typer

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build Status][travis-image]][travis-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Simple RFC 6838 media type parser

## Installation

```sh
$ npm install media-typer
```

## API

```js
var typer = require('media-typer')
```

### typer.parse(string)

```js
var obj = typer.parse('image/svg+xml; charset=utf-8')
```

Parse a media type string. This will return an object with the following
properties (examples are shown for the string `'image/svg+xml; charset=utf-8'`):

 - `type`: The type of the media type (always lower case). Example: `'image'`

 - `subtype`: The subtype of the media type (always lower case). Example: `'svg'`

 - `suffix`: The suffix of the media type (always lower case). Example: `'xml'`

 - `parameters`: An object of the parameters in the media type (name of parameter always lower case). Example: `{charset: 'utf-8'}`

### typer.parse(req)

```js
var obj = typer.parse(req)
```

Parse the `content-type` header from the given `req`. Short-cut for
`typer.parse(req.headers['content-type'])`.

### typer.parse(res)

```js
var obj = typer.parse(res)
```

Parse the `content-type` header set on the given `res`. Short-cut for
`typer.parse(res.getHeader('content-type'))`.

### typer.format(obj)

```js
var obj = typer.format({type: 'image', subtype: 'svg', suffix: 'xml'})
```

Format an object into a media type string. This will return a string of the
mime type for the given object. For the properties of the object, see the
documentation for `typer.parse(string)`.

## License

[MIT](LICENSE)

[npm-image]: https://img.shields.io/npm/v/media-typer.svg?style=flat
[npm-url]: https://npmjs.org/package/media-typer
[node-version-image]: https://img.shields.io/badge/node.js-%3E%3D_0.6-brightgreen.svg?style=flat
[node-version-url]: http://nodejs.org/download/
[travis-image]: https://img.shields.io/t...

---
### Source: mime-types

# mime-types

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build Status][ci-image]][ci-url]
[![Test Coverage][coveralls-image]][coveralls-url]

The ultimate javascript content-type utility.

Similar to [the `mime@1.x` module](https://www.npmjs.com/package/mime), except:

- __No fallbacks.__ Instead of naively returning the first available type,
  `mime-types` simply returns `false`, so do
  `var type = mime.lookup('unrecognized') || 'application/octet-stream'`.
- No `new Mime()` business, so you could do `var lookup = require('mime-types').lookup`.
- No `.define()` functionality
- Bug fixes for `.lookup(path)`

Otherwise, the API is compatible with `mime` 1.x.

## Install

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install mime-types
```

## Adding Types

All mime types are based on [mime-db](https://www.npmjs.com/package/mime-db),
so open a PR there if you'd like to add mime types.

## API

```js
var mime = require('mime-types')
```

All functions return `false` if input is invalid or not found.

### mime.lookup(path)

Lookup the content-type associated with a file.

```js
mime.lookup('json') // 'application/json'
mime.lookup('.md') // 'text/markdown'
mime.lookup('file.html') // 'text/html'
mime.lookup('folder/file.js') // 'application/javascript'
mime.lookup('folder/.htaccess') // false

mime.lookup('cats') // false
```

### mime.contentType(type)

Create a full content-type header given a content-type or extension.
When given an extension, `mime.lookup` is used to get the matching
content-type, otherwise the given content-type is used. Then if the
content-type does not already have a `charset` parameter, `mime.charset`
is used to get the default c...

---
### Source: swagger-ui-express

# Swagger UI Express

| Statements                  | Branches                | Functions                 | Lines                |
| --------------------------- | ----------------------- | ------------------------- | -------------------- |
| ![Statements](https://img.shields.io/badge/Coverage-89.87%25-yellow.svg) | ![Branches](https://img.shields.io/badge/Coverage-78.57%25-red.svg) | ![Functions](https://img.shields.io/badge/Coverage-91.67%25-brightgreen.svg) | ![Lines](https://img.shields.io/badge/Coverage-89.74%25-yellow.svg)    |

This module allows you to serve auto-generated [swagger-ui](https://swagger.io/tools/swagger-ui/) generated API docs from express, based on a `swagger.json` file. The result is living documentation for your API hosted from your API server via a route.

Swagger version is pulled from npm module swagger-ui-dist. Please use a lock file or specify the version of swagger-ui-dist you want to ensure it is consistent across environments.

You may be also interested in:

* [swagger-jsdoc](https://github.com/Surnet/swagger-jsdoc): Allows you to markup routes
with jsdoc comments. It then produces a full swagger yml config dynamically, which you can pass to this module to produce documentation. See below under the usage section for more info.
* [swagger tools](https://github.com/swagger-api): Various tools, including swagger editor, swagger code gen etc.

## Usage

Install using npm:

```bash
$ npm install swagger-ui-express
```

Express setup `app.js`
```javascript
const express = require('express');
const app = express();
const swaggerUi = require('swagger-ui-express');
const swaggerDocument = require('./swagger.json');

app.use('/api-docs', swaggerUi.serve, swaggerUi.setup(swaggerDocument));
```

or if you are using Express router

```javascript
const router = require('express').Router();
const swaggerUi = require('swagger-ui-express');
const swaggerDocument = require('./swagger.json');

router.use('/api-docs', swaggerUi.serve);
router.get('/api...

---
### Source: express

[![Express Logo](https://i.cloudup.com/zfY6lL7eFa-3000x3000.png)](http://expressjs.com/)

**Fast, unopinionated, minimalist web framework for [Node.js](http://nodejs.org).**

**This project has a [Code of Conduct][].**

## Table of contents

* [Installation](#Installation)
* [Features](#Features)
* [Docs & Community](#docs--community)
* [Quick Start](#Quick-Start)
* [Running Tests](#Running-Tests)
* [Philosophy](#Philosophy)
* [Examples](#Examples)
* [Contributing to Express](#Contributing)
* [TC (Technical Committee)](#tc-technical-committee)
* [Triagers](#triagers)
* [License](#license)


[![NPM Version][npm-version-image]][npm-url]
[![NPM Install Size][npm-install-size-image]][npm-install-size-url]
[![NPM Downloads][npm-downloads-image]][npm-downloads-url]
[![OpenSSF Scorecard Badge][ossf-scorecard-badge]][ossf-scorecard-visualizer]


```js
const express = require('express')
const app = express()

app.get('/', function (req, res) {
  res.send('Hello World')
})

app.listen(3000)
```

## Installation

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/).

Before installing, [download and install Node.js](https://nodejs.org/en/download/).
Node.js 0.10 or higher is required.

If this is a brand new project, make sure to create a `package.json` first with
the [`npm init` command](https://docs.npmjs.com/creating-a-package-json-file).

Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```console
$ npm install express
```

Follow [our installing guide](http://expressjs.com/en/starter/installing.html)
for more information.

## Features

  * Robust routing
  * Focus on high performance
  * Super-high test coverage
  * HTTP helpers (redirection, caching, etc)
  * View system supporting 14+ template engines
  * Content negotiation
  * Executable for generating applications quickly

## Docs & Community

  * [Website and Documentation](http:...

---
### Source: on-finished

# on-finished

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Node.js Version][node-image]][node-url]
[![Build Status][ci-image]][ci-url]
[![Coverage Status][coveralls-image]][coveralls-url]

Execute a callback when a HTTP request closes, finishes, or errors.

## Install

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install on-finished
```

## API

```js
var onFinished = require('on-finished')
```

### onFinished(res, listener)

Attach a listener to listen for the response to finish. The listener will
be invoked only once when the response finished. If the response finished
to an error, the first argument will contain the error. If the response
has already finished, the listener will be invoked.

Listening to the end of a response would be used to close things associated
with the response, like open files.

Listener is invoked as `listener(err, res)`.

<!-- eslint-disable handle-callback-err -->

```js
onFinished(res, function (err, res) {
  // clean up open fds, etc.
  // err contains the error if request error'd
})
```

### onFinished(req, listener)

Attach a listener to listen for the request to finish. The listener will
be invoked only once when the request finished. If the request finished
to an error, the first argument will contain the error. If the request
has already finished, the listener will be invoked.

Listening to the end of a request would be used to know when to continue
after reading the data.

Listener is invoked as `listener(err, req)`.

<!-- eslint-disable handle-callback-err -->

```js
var data = ''

req.setEncoding('utf8')
req.on('data', function (str) {
  data += str
})

onFinished(req, function (err, req) {
  // data is read unless there is err
})
```

### onFinished.isFinished(res)

Det...

---
### Source: type-is

# type-is

[![NPM Version][npm-version-image]][npm-url]
[![NPM Downloads][npm-downloads-image]][npm-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build Status][travis-image]][travis-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Infer the content-type of a request.

### Install

This is a [Node.js](https://nodejs.org/en/) module available through the
[npm registry](https://www.npmjs.com/). Installation is done using the
[`npm install` command](https://docs.npmjs.com/getting-started/installing-npm-packages-locally):

```sh
$ npm install type-is
```

## API

```js
var http = require('http')
var typeis = require('type-is')

http.createServer(function (req, res) {
  var istext = typeis(req, ['text/*'])
  res.end('you ' + (istext ? 'sent' : 'did not send') + ' me text')
})
```

### typeis(request, types)

Checks if the `request` is one of the `types`. If the request has no body,
even if there is a `Content-Type` header, then `null` is returned. If the
`Content-Type` header is invalid or does not matches any of the `types`, then
`false` is returned. Otherwise, a string of the type that matched is returned.

The `request` argument is expected to be a Node.js HTTP request. The `types`
argument is an array of type strings.

Each type in the `types` array can be one of the following:

- A file extension name such as `json`. This name will be returned if matched.
- A mime type such as `application/json`.
- A mime type with a wildcard such as `*/*` or `*/json` or `application/*`.
  The full mime type will be returned if matched.
- A suffix such as `+json`. This can be combined with a wildcard such as
  `*/vnd+json` or `application/*+json`. The full mime type will be returned
  if matched.

Some examples to illustrate the inputs and returned value:

<!-- eslint-disable no-undef -->

```js
// req.headers.content-type = 'application/json'

typeis(req, ['json']) // => 'json'
typeis(req, ['html', 'json']) // => 'json'
typeis(req, ['application/*']) // ...

---
### Source: content-disposition

0.5.4 / 2021-12-10
==================

  * deps: safe-buffer@5.2.1

0.5.3 / 2018-12-17
==================

  * Use `safe-buffer` for improved Buffer API

0.5.2 / 2016-12-08
==================

  * Fix `parse` to accept any linear whitespace character

0.5.1 / 2016-01-17
==================

  * perf: enable strict mode

0.5.0 / 2014-10-11
==================

  * Add `parse` function

0.4.0 / 2014-09-21
==================

  * Expand non-Unicode `filename` to the full ISO-8859-1 charset

0.3.0 / 2014-09-20
==================

  * Add `fallback` option
  * Add `type` option

0.2.0 / 2014-09-19
==================

  * Reduce ambiguity of file names with hex escape in buggy browsers

0.1.2 / 2014-09-19
==================

  * Fix periodic invalid Unicode filename header

0.1.1 / 2014-09-19
==================

  * Fix invalid characters appearing in `filename*` parameter

0.1.0 / 2014-09-18
==================

  * Make the `filename` argument optional

0.0.0 / 2014-09-18
==================

  * Initial release
...

---
### Source: content-disposition

# content-disposition

[![NPM Version][npm-image]][npm-url]
[![NPM Downloads][downloads-image]][downloads-url]
[![Node.js Version][node-version-image]][node-version-url]
[![Build Status][github-actions-ci-image]][github-actions-ci-url]
[![Test Coverage][coveralls-image]][coveralls-url]

Create and parse HTTP `Content-Disposition` header

## Installation

```sh
$ npm install content-disposition
```

## API

```js
var contentDisposition = require('content-disposition')
```

### contentDisposition(filename, options)

Create an attachment `Content-Disposition` header value using the given file name,
if supplied. The `filename` is optional and if no file name is desired, but you
want to specify `options`, set `filename` to `undefined`.

```js
res.setHeader('Content-Disposition', contentDisposition('∫ maths.pdf'))
```

**note** HTTP headers are of the ISO-8859-1 character set. If you are writing this
header through a means different from `setHeader` in Node.js, you'll want to specify
the `'binary'` encoding in Node.js.

#### Options

`contentDisposition` accepts these properties in the options object.

##### fallback

If the `filename` option is outside ISO-8859-1, then the file name is actually
stored in a supplemental field for clients that support Unicode file names and
a ISO-8859-1 version of the file name is automatically generated.

This specifies the ISO-8859-1 file name to override the automatic generation or
disables the generation all together, defaults to `true`.

  - A string will specify the ISO-8859-1 file name to use in place of automatic
    generation.
  - `false` will disable including a ISO-8859-1 file name and only include the
    Unicode version (unless the file name is already ISO-8859-1).
  - `true` will enable automatic generation if the file name is outside ISO-8859-1.

If the `filename` option is ISO-8859-1 and this option is specified and has a
different value, then the `filename` option is encoded in the extended field
and this set as the fallb...

---
### Source: domc_markups

---
title: Markups
nav_order: 6
---

{% include toggle_color.html %}


# DOM Clobbering Makrups

The [`domc_markups`](https://github.com/SoheilKhodayari/DOMClobbering/tree/master/domc_markups) folder contains the list of DOM Clobbering markups and their mapping to different mobile and desktop browsers.

An interactive version of the markups is available in [list.html](list.html). See an online version [here](https://soheilkhodayari.github.io/DOMClobbering/domc_markups/list).


These markups are generated by running the test cases available at: [`domc_tests`](https://github.com/SoheilKhodayari/DOMClobbering/tree/master/domc_tests)


## How to interpret the results?

For each browser, the results are organized as follows:

1. Clobbering a variable `x`:
	- `fuzzer_x.json`
	- `fuzzer_x_custom.json`

2. Clobbering Object Properties `x.y`:
	- `fuzzer_x_y11.json`
	- `fuzzer_x_y11_custom.json`
	- `fuzzer_x_y12.json`
	- `fuzzer_x_y12_custom.json`
	- `fuzzer_x_y21.json`
	- `fuzzer_x_y21_custom.json`
	- `fuzzer_x_y22.json`
	- `fuzzer_x_y22_custom.json`
	- `fuzzer_iframes.json`

3. Clobbering Native Browser APIs:
	- `fuzzer_x_native.json`
	- `fuzzer_x_native_custom.json`


**Note.** Test files with the suffix `custom` mean that the test cases consider the `customtag` for testing.

**Note.** Test files with the suffix `native` mean that native browser APIs are tested against DOM Clobbering.

**Note.** Test files with the a suffix number specify the number of named attributes with a different value set per tag during testing. For example, `x_y12` means that the first tag only sets `id=x` or `name=x` or both, while the second tag sets `id=x` and `name=y` or `id=y` and `name=x`.
...

---
### Source: domc_tests

# DOMC Test Cases

The [`domc_tests`](https://github.com/SoheilKhodayari/DOMClobbering/tree/master/domc_tests) folder contains a list of scripts for generating DOM Clobbering markups, covering all HTML tags, attributes, tags' relations, and attack targets (i.e., a variable `x`, an object property `x.y` or `x.x`, or a native browser API). 

## How it works?

First, we generate candidate HTML markups for a target `x` using all the 142 valid HTML tags, including a custom tag (i.e., `customtag`), and all the 244 valid HTML attributes, including a custom attribute. For each tag, we set the value of each attribute to `x` and add the JavaScript code that checks whether the markup clobbers the target `x`.

Then, we generate markups for object properties `x.y` and `x.x` combining all pairs of the 142 HTML tags considering three relations: sibling tags, parent-child tags, and the `srcdoc` attribute value. 

**Note:** As the experiments with a single tag showed that only `name` and `id` attributes create named properties, the generation of markups for object properties does not consider combinations of all HTML attributes, but only those of the `name` and `id`, e.g., `id=x`, or `id=x, name=y`.


## Test Cases

Test cases are organized into multiple pages based on the attack targets.

1. Clobbering a variable:
	- `fuzzer_x.html`
	- `fuzzer_x_custom.html`

2. Clobbering Object Properties:
	- `fuzzer_x_y11.html`
	- `fuzzer_x_y11_custom.html`
	- `fuzzer_x_y12.html`
	- `fuzzer_x_y12_custom.html`
	- `fuzzer_x_y21.html`
	- `fuzzer_x_y21_custom.html`
	- `fuzzer_x_y22.html`
	- `fuzzer_x_y22_custom.html`
	- `fuzzer_iframes.html`

3. Clobbering Native Browser APIs:
	- `fuzzer_x_native.html`
	- `fuzzer_x_native_custom.html`


**Note.** Test files with the suffix `custom` mean that the test cases consider the `customtag` for testing.

**Note.** Test files with the suffix `native` mean that native browser APIs are tested against DOM Clobbering.

**Note.** Test files with the a suffix number...

---
### Source: domc_wiki

---
title: Overview
nav_order: 1
---

{% include toggle_color.html %}


# DOM Clobbering

Stable
{: .label .label-green }

This wiki is meant to introduce readers to DOM Clobbering and also serve as a reference guide for experienced researchers and developers for DOM Clobbering vulnerabilities. 
{: .fs-5 .fw-300 }

[Contribute Now](https://soheilkhodayari.github.io/DOMClobbering/domc_wiki/contributions){: .btn .btn-purple .fs-5 .mb-4 .mb-md-0 .mr-2 } [View it on GitHub](https://github.com/SoheilKhodayari/DOMClobbering){: .btn .btn-blue .fs-5 .mb-4 .mb-md-0 }

<hr>


## Overview

[DOM Clobbering](https://wicg.github.io/sanitizer-api/#dom-clobbering)<sup>[\[1, 2, 3\]](#references)</sup> is a type of JavaScript-less injection attack where attackers confuse the client-side JavaScript code of web applications by inserting a piece of non-script HTML markup into webpages, and transforming it into executable code leveraging [named property accesses](https://html.spec.whatwg.org/multipage/window-object.html#named-access-on-the-window-object).

DOM Clobbering vulnerabilities originate from a naming collision between JavaScript variables and named HTML markups, i.e., markups with an `id` or `name` attribute

## Named Properties in DOM

One of the ways JavaScript programs can manipulate the contents of webpages is through the [Document Object Model (DOM)](https://www.w3.org/TR/WD-DOM/introduction.html) a tree-structured representation of the rendered webpages.

Normally, DOM tree elements can be accessed in JavaScript via the object [selector methods](https://www.w3.org/TR/selectors-4/) of the [document](https://developer.mozilla.org/en-US/docs/Web/API/Document) object, e.g., `document.getElementById(x)` to locate the element with id `x`.

However, that is not the only way and the same can be achieved via a **property** of the `document` and global `window` objects, e.g., `document.x`, or `window.x`, known as `named property access`, as specified in [HTML](https://html.spec.wha...

---
### Source: browsers

---
title: Browsers
has_children: true
nav_order: 4
---

{% include toggle_color.html %}

# DOM Clobbering Wiki

Stable
{: .label .label-green }


## Web Browsers

This section covers aspects related to individual browsers, such as clobberable built-in browser APIs, browser-specific behaviours, and so on.


...

---
### Source: browsers

---
title: Clobberable APIs
parent: Browsers
nav_order: 1
---

{% include toggle_color.html %}

# DOM Clobbering Wiki

Stable
{: .label .label-green }


## Clobberable Built-in Browser APIs

All `document` properties can be overshadowed by DOM Clobbering according to the [WEB IDL specification](https://webidl.spec.whatwg.org/#legacy-platform-object-abstract-ops)). 

The list of clobberable `window` properties can be found in the below table.


<p align="center">
  <img align="center" width="900" src="../../static/assets/images/wiki/clobberable-apis-browsers.png">
</p>

...

---
### Source: indicators

---
title: Patterns & Guidelines
parent: Indicators
nav_order: 1
---

{% include toggle_color.html %}

# DOM Clobbering Wiki

Stable
{: .label .label-green }


## DOM Clobbering Code Patterns

Common DOM Clobbering vulnerable code patterns are listed below. 


<p align="center">
  <img align="center" width="900" src="../../static/assets/images/wiki/code-patterns.png">
</p>


The most common mistakes are patterns A and E, in which the developer references an undefined variable through the `Window`object, and then use the result in a sensitive instruction, whereas the least common, but also more complex mistakes are patterns F, G and H where the vulnerability originates due to the position of the instructions that span across two different script tags. 

Other common mistakes are patterns B and C, where developers treat custom and native document and window properties as trusted values that can be safely used in sensitive operations. The rest of this section presents secure coding patterns that can prevent DOM Clobbering.


## Secure Patterns & Guidelines


This section presented a list of recommendations, best practices and secure coding patterns that can resolve [DOM Clobbering code patterns](#dom-clobbering-code-patterns), and will be incrementally updated. 


### Explicit Variable Declarations

As shown in the above table, a key element enabling DOM Clobbering is use of the `||` operator to rely on specific defaults when the primary, intended variable or property is undefined. As an alternative solution, developers can initialize those variables with the default value when they are undefined using `var` declarations, which prevents named properties to overshadow them according to the [named property visibility algorithm](https://webidl.spec.whatwg.org/#legacy-platform-object-abstract-ops). This solution could patch the patterns A, D, E, F, and H. When the value needs to be used in multiple scripts, as in patterns F and H, the declaration should be in the same (or ...

---
### Source: defenses

---
title: Defenses
nav_order: 5
---

{% include toggle_color.html %}

# DOM Clobbering Wiki

Stable
{: .label .label-green }


## Defenses and Mitigation Techniques

This section presents existing mitigation techniques against DOM Clobbering. 


### Secure Coding Patterns

DOM Clobbering vulnerabilities can be mitigated via [secure coding patterns](./../indicators/patterns.md), such as `namespace isolation`, where developers seperate the namespace of named properties, and JavaScript variables, e.g., by prefixing `id` and `name` properties of dynamically inserted DOM elements.

For more information, please refer to the documentation for [secure coding patterns and practices](./../indicators/patterns.md). 


### HTML Sanitization

HTML sanitizers can sanitize the input markups before adding them to the DOM tree, e.g., by removing the `id` and `name` attributes from potentially dangerous HTML markups.


Recently, the community is considering to incorporate a new, native [sanitizer API](https://wicg.github.io/sanitizer-api/#dom-clobbering) in web browsers to mitigate injection-based vulnerabilites. 

At its current state, however, the new sanitizer API **does not** prevent DOM Clobbering by default, requiring developers to explicitly opt-into DOM Clobbering protection. This would completely remove `id` and `name` attributes for all HTML tags and may disrupt legitimate functionalities that require those attributes.


### Content Security Policy (CSP)


When attackers can clobber the `src` attribute of dynamically created scripts, they can load and execute arbitrary JavaScript code. In these cases, the CSP [script-src directive](https://w3c.github.io/webappsec-csp/#directive-script-src) can be used to constrain the value of script sources to a set of trusted domains, preventing attacker-loaded code to be executed<sup>[\[1, 2\]](#references)</sup>.

However, unlike malicious JavaScript injected by the attacker, injected HTML code is not blocked by CSP. Accordingly, CSP do...

---
### Source: techniques

---
title: Techniques
has_children: true
nav_order: 2
---

{% include toggle_color.html %}

# DOM Clobbering Wiki

Stable
{: .label .label-green }


## Attack Techniques

This section lists DOM Clobbering attack techniques, using which attackers can manipulate the value of security-sensitive variables, object properties and built-in browser APIs. 



...

---
### Source: tests

## How does Bootstrap's test suite work?

Bootstrap uses [QUnit](https://qunitjs.com/) and [Sinon](https://sinonjs.org/). Each plugin has a file dedicated to its tests in `unit/<plugin-name>.js`.

* `unit/` contains the unit test files for each Bootstrap plugin.
* `vendor/` contains third-party testing-related code (QUnit, jQuery and Sinon).
* `visual/` contains "visual" tests which are run interactively in real browsers and require manual verification by humans.

To run the unit test suite via [Karma](https://karma-runner.github.io/), run `npm run js-test`.

To run the unit test suite via a real web browser, open `index.html` in the browser.


## How do I add a new unit test?

1. Locate and open the file dedicated to the plugin which you need to add tests to (`unit/<plugin-name>.js`).
2. Review the [QUnit API Documentation](https://api.qunitjs.com/) and use the existing tests as references for how to structure your new tests.
3. Write the necessary unit test(s) for the new or revised functionality.
4. Run `npm run js-test` to see the results of your newly-added test(s).

**Note:** Your new unit tests should fail before your changes are applied to the plugin, and should pass after your changes are applied to the plugin.

## What should a unit test look like?

* Each test should have a unique name clearly stating what unit is being tested.
* Each test should test only one unit per test, although one test can include several assertions. Create multiple tests for multiple units of functionality.
* Each test should begin with [`assert.expect`](https://api.qunitjs.com/assert/expect/) to ensure that the expected assertions are run.
* Each test should follow the project's [JavaScript Code Guidelines](https://github.com/twbs/bootstrap/blob/master/CONTRIBUTING.md#js)

## Code coverage

Currently we're aiming for at least 80% test coverage for our code. To ensure your changes meet or exceed this limit, run `npm run js-compile && npm run js-test` and open the file in `js/cover...

---
### Source: greenpau_caddy-security

* <a href="https://caddyserver.com/api/download?os=windows&arch=amd64&p=github.com%2Fgreenpau%2Fcaddy-security%40v1.1.62&p=github.com%2Fgreenpau%2Fcaddy-trace%40v1.1.13" target="_blank">windows/amd64</a>
* <a href="https://caddyserver.com/api/download?os=linux&arch=amd64&p=github.com%2Fgreenpau%2Fcaddy-security%40v1.1.62&p=github.com%2Fgreenpau%2Fcaddy-trace%40v1.1.13" target="_blank">linux/amd64</a>
# caddy-security

<a href="https://github.com/greenpau/caddy-security/actions/workflows/build.yml" target="_blank"><img src="https://github.com/greenpau/caddy-security/actions/workflows/build.yml/badge.svg"></a>
<a href="https://pkg.go.dev/github.com/greenpau/caddy-security" target="_blank"><img src="https://img.shields.io/badge/godoc-reference-blue.svg"></a>

Security App and Plugin for [Caddy v2](https://github.com/caddyserver/caddy). It includes:

* Authentication Plugin for implementing Form-Based, Basic, Local, LDAP, OpenID
  Connect, OAuth 2.0, SAML Authentication
* Authorization Plugin for HTTP request authorization based on JWT/PASETO tokens
* Credentials Plugin for managing credentials for various integrations

Please show your **appreciation for this work** and :star: :star: :star:

Please consider **sponsoring this project** via Github Sponsors!

Please ask questions either here or via LinkedIn. I am happy to help you! @greenpau

**Documentation**: [docs.authcrunch.com](https://docs.authcrunch.com)

**Docker Container**: [authcrunch/authcrunch](https://github.com/authcrunch/authcrunch/pkgs/container/authcrunch)

**Configuration Examples**: [here](https://github.com/authcrunch/authcrunch.github.io/tree/main/assets/conf)

**Security Policy**: [SECURITY.md](SECURITY.md)
...

---
### Source: 0xSteph_pentest-ai

# Changelog

All notable changes to ptai are documented here. Format follows [Keep a Changelog](https://keepachangelog.com/), versioning follows [Semantic Versioning](https://semver.org/).

## [0.14.0] - 2026-05-13

LLM-callable tool surface release. The 200+ `SecurityTool` wrappers in `tools/registry.py` are now reachable from both paths: the agent-loop (for `ptai start --agent-mode` standalone CLI) and the MCP server (for Claude Code / Cursor / Codex driving ptai). Companion smart-install flow lets the outer LLM batch-install missing tools with one prompt instead of interrupting the engagement repeatedly.

### Added: agent-loop tool surface

- **`engine/agents/handlers/tool_bridge.py`** — bridges every `SecurityTool` in `tools/registry.py` into the agent loop as a `tool.<name>` handler. The LLM agent loop previously saw only probes; now 200+ wrappers (wpscan, dalfox, hydra, hashcat, paramspider, ffuf, gobuster, ...) are LLM-callable. Plus `tool.run` (generic dispatcher), `tool.list` (category-filtered discovery), `tool.plan` (predict tools for an engagement), and `tool.ensure_installed` (batched install with one prompt).
- **Upfront install prompt in `cli/main.py` agent-mode branch.** At engagement start, the planner predicts a tool list from the (scope, intensity, target) profile, audits which are missing, and asks once to install them — minimizing mid-engagement popups. Decline persists to `~/.pentest-ai/install-preferences.json::denied_tools` for future engagements.

### Added: MCP tool surface (no API key required)

- **`mcp_server/security_tools.py`** — two new MCP tools usable from Claude Code / Cursor / Codex without an Anthropic API key:
  - `mcp__pentest-ai__plan_tools(scope, intensity, target)` — returns the canonical static tool list for an engagement profile.
  - `mcp__pentest-ai__ensure_tools_installed(tools, auto_install)` — audits which are installed; with `auto_install=True` runs the batched install.
- These complement the long-standing `mcp__pente...

---
### Source: 0xSteph_pentest-ai

# Contributing to pentest-ai

## Development Setup

```bash
git clone https://github.com/0xSteph/pentest-ai.git
cd pentest-ai
python3 -m venv .venv && source .venv/bin/activate
pip install -e ".[dev]"
pytest tests/ -v
```

## Branching

- Branch off `main` for all work
- Use descriptive branch names: `feat/rate-limiter`, `fix/scope-validation`
- Open a PR to `main` when ready

## Commit Messages

Follow conventional commits:

```
feat: add GraphQL scanning agent
fix: handle empty CIDR in scope enforcer
test: add auth_handler coverage
docs: update MCP tool reference
chore: bump dependencies
```

## Code Standards

- `ruff check .` must pass with zero errors
- `mypy` must pass (run via `mypy mcp_server engine tools agents --ignore-missing-imports`)
- All tests must pass: `pytest tests/ -v`
- New features need tests. Target 80%+ coverage.
- Type hints on all function signatures

## Adding a Security Tool

Drop a YAML file in `~/.pentest-ai/plugins/`:

```yaml
name: my-custom-tool
command: /usr/bin/my-tool
category: web
args:
  - "--target"
  - "{target}"
```

The plugin loader picks it up automatically on the next engagement.

## Adding an Agent

1. Create `agents/your_agent/your_agent.py`
2. Subclass `BaseAgent`
3. Set `agent_type` and implement `_get_phase_tools()`
4. Register the phase in `engine/orchestrator.py`
5. Add tests in `tests/test_agents.py`

## PR Checklist

Before opening a PR:

- [ ] `ruff check .` passes
- [ ] `pytest tests/ -v` passes
- [ ] New features have tests
- [ ] CHANGELOG.md updated if the change is user-visible
- [ ] No secrets, credentials, or API keys in the diff

## Security

This is a security tool. PRs that touch tool execution, subprocess handling, or scope enforcement get extra review. See [SECURITY.md](SECURITY.md) for vulnerability reporting.
...

---
### Source: 0xSteph_pentest-ai

<div align="center">

<img src="assets/transparentbanner.png" alt="pentest-ai" width="640">

<h1>pentest-ai</h1>

**Autonomous pentests from one command. Real tools, working PoCs, audit-ready reports.**

[![PyPI](https://img.shields.io/pypi/v/ptai?color=red&label=pypi&style=flat-square)](https://pypi.org/project/ptai/)
[![Python](https://img.shields.io/badge/python-3.10%2B-red?style=flat-square)](https://pypi.org/project/ptai/)
[![CI](https://img.shields.io/github/actions/workflow/status/0xSteph/pentest-ai/ci.yml?branch=main&label=CI&color=red&style=flat-square)](https://github.com/0xSteph/pentest-ai/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/0xSteph/pentest-ai?color=red&style=flat-square)](LICENSE)
[![Stars](https://img.shields.io/github/stars/0xSteph/pentest-ai?color=red&style=flat-square)](https://github.com/0xSteph/pentest-ai/stargazers)
[![Discord](https://img.shields.io/badge/discord-join-red?style=flat-square&logo=discord&logoColor=white)](https://discord.gg/6weeTAubJw)

[**Website**](https://pentestai.xyz) · [**Install**](#install) · [**Docs**](docs/) · [**Benchmarks**](docs/benchmarks/juice-shop.md) · [**Agents**](https://github.com/0xSteph/pentest-ai-agents) · [**Discord**](https://discord.gg/6weeTAubJw)

</div>

> ⚠️ **Offensive tooling, authorized testing only.** By installing you accept the [AUP](https://pentestai.xyz/aup) and [Terms](https://pentestai.xyz/terms). Full text in [Responsible use ↓](#responsible-use)

Point ptai at a target. It runs recon, logs in, and ties findings into multi-step attack paths. Every finding comes with a working PoC. The report writes itself.

Runs on your laptop. No cloud, no telemetry.

> **What's new in 0.14.0 (2026-05-13).** 200+ wrapped security tools (wpscan, dalfox, hydra, hashcat, paramspider, ffuf, gobuster, sqlmap, ...) are now reachable from Claude Code, Cursor, Codex, and any MCP client via `list_tools`, `run_tool`, `plan_tools`, `ensure_tools_installed`. **No Anthropic API key...

---
### Source: 0xSteph_pentest-ai

# Agent guide for pentest-ai

For AI coding agents (Claude Code, Cursor, Copilot, Codex CLI, Devin, Windsurf, Gemini CLI, Aider) and human contributors. Briefly: build, test, style, layout. Defer to `README.md` for product info and `CONTRIBUTING.md` for contribution flow.

## Build

```bash
pip install -e .[dev]
```

Optional surfaces (install only what you'll touch):

```bash
pip install -e .[litellm,api,menu,browser,tracing,stealth,cloud]
```

Browser tests need: `playwright install chromium`.
Stealth crawler needs: `scrapling install --force`.

## Test

```bash
pytest                         # full suite
pytest tests/test_cli.py       # one file
pytest -k "name_substring"     # by keyword
```

`asyncio_mode = "auto"` is set in `pyproject.toml`. Use `pytest-asyncio` patterns; do not call `asyncio.run` inside tests.

## Lint, types, format

```bash
ruff check .          # lint
ruff format .         # format
mypy .                # types (non-strict; see [tool.mypy] in pyproject.toml)
```

Pre-commit hooks: `pre-commit install` once, then they run on every commit.

## Layout

| Path | Purpose |
|---|---|
| `cli/` | `ptai` CLI entrypoint, menu, install wizard, MCP setup |
| `mcp_server/` | FastMCP server, exposes tools to Claude Code, Cursor, etc. |
| `api/` | FastAPI HTTP surface (alternative to MCP for non-MCP clients) |
| `engine/` | Orchestrator, scope, auth, findings DB, telemetry, HITL, playbooks |
| `agents/` | `BaseAgent` orchestrator classes (recon, web, ad, cloud, exploit_chain, ...) |
| `tools/` | Wrappers for security tools across `binary/`, `cloud/`, `network/`, `osint/`, `password/`, `web/` |
| `playbooks/` | YAML multi-step engagement playbooks |
| `tests/` | pytest suite |
| `benchmarks/` | reproducible solve-rate measurements |
| `docs/` | user-facing documentation |

## Conventions

- Python ≥ 3.10. Tested on 3.10 – 3.13.
- Add tests for new code; mirror module structure in `tests/`.
- New tool wrappers register in `tools/registry.py`; place wrapper...

---
### Source: docs

# CI/CD integration

`ptai` ships with first-class CI/CD support: SARIF output, severity gates, deterministic exit codes, and PR comments. Drop one of the templates below into your repo and every push or pull request gets an authenticated security scan.

## What `--ci` mode changes

- Non-interactive: never prompts (set `PENTEST_AI_AUP_ACCEPTED=1` so first-run AUP is auto-accepted).
- Quieter output (no progress spinners; structured logs to stderr).
- Exits non-zero when a finding meets `--fail-on <severity>`.
- Always emits SARIF when `--sarif <path>` is set, even on failure.
- Always writes JUnit XML when `--junit <path>` is set (great for test-result panels).
- Caches tool installs to `~/.cache/ptai/` between jobs when the runner persists that path.

Common flags:

```
ptai start <target> \
  --ci \
  --fail-on high \
  --sarif pentest.sarif \
  --junit pentest.junit.xml \
  --auth-profile <profile>            # optional, for authenticated scans
  --scope ./pentest-scope.yml         # optional, restricts the engagement
```

Severity levels for `--fail-on`: `critical`, `high`, `medium`, `low`, `info`. `high` is the conventional gate for staging; `critical` for production. Set to `none` to never fail the build (useful for trend-only runs).

---

## GitHub Actions

```yaml
# .github/workflows/security.yml
name: Security scan
on:
  pull_request:
    branches: [main]
  schedule:
    - cron: '0 6 * * 1'     # Mondays at 06:00 UTC

jobs:
  ptai:
    runs-on: ubuntu-latest
    timeout-minutes: 30
    permissions:
      contents: read
      pull-requests: write       # for the PR comment
      security-events: write     # for SARIF upload to Code Scanning
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-python@v5
        with:
          python-version: '3.12'
          cache: pip

      - run: pip install ptai

      - name: Run pentest-ai
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
          PENTEST_AI_AUP_ACCEPTED:...

---
### Source: docs

# Credentialed scans

A guide to running authenticated scans with ptai without ever putting a password in your shell, your environment, your shell history, or the LLM context.

> **TL;DR:** Run `ptai auth profile add <name>` once per target. Then `ptai start <target> --auth-profile <name>` forever. Credentials are pulled from env vars, 1Password, HashiCorp Vault, or AWS Secrets Manager at run time and never land on disk.

---

## Why this matters

Pentesters handle production credentials. The default in most scanners is to pass passwords as command-line flags — which means the password ends up in:

- Your shell history (`~/.bash_history`, `~/.zsh_history`)
- Process argv (visible to anyone via `ps aux`)
- Tool log files
- Sometimes the findings database

When you drive ptai through an MCP client (Claude Code, Cursor, Claude Desktop), there's an extra layer: anything you put in a tool call goes through the LLM's context window. A raw password in an MCP call is a raw password in a third-party LLM provider's logs.

**Auth profiles solve this.** A profile is a named set of authentication parameters that points at a credential source (env var, 1Password, etc.) instead of containing the credential itself.

---

## Quick start (5 minutes)

### 1. Create a profile

```bash
ptai auth profile add staging-acme
```

The wizard asks:
- **Auth flow** — `form_post`, `basic`, `bearer`, `ntlm`, `oauth_password`
- **Login URL** — for form-based logins
- **Username** — usually fine to type plainly (not a secret)
- **Password source** — `env`, `op`, `vault`, or `aws-sm`
- **Reference** — env var name, 1Password URI, Vault path, or AWS ARN

Profiles save to `~/.pentest-ai/auth-profiles.yaml` with mode `0600` (only your user can read it).

### 2. Set the credential reference

If you chose `env`:
```bash
export ACME_STAGING_PASS="hunter2"
```

For other sources, the credential is already managed by 1Password/Vault/AWS. You don't set anything else.

### 3. Run a scan

```bash
ptai start ht...

---
### Source: docs

# Releasing to PyPI

This repo uses PyPI Trusted Publishing (OIDC) so the GitHub Actions release workflow can upload without an API token in repo secrets. The setup is one-time.

## One-time PyPI configuration

1. Sign in to PyPI: https://pypi.org/account/login/
2. Go to https://pypi.org/manage/project/ptai/settings/publishing/
3. Under "Add a new pending publisher", use:
   - PyPI Project Name: `ptai`
   - Owner: `0xSteph`
   - Repository name: `pentest-ai`
   - Workflow filename: `release.yml`
   - Environment name: `pypi`
4. Click "Add"

After this, every `git push origin v*.*.*` triggers `release.yml` and PyPI accepts the upload via OIDC. No API token needed in the repo.

## One-time GitHub configuration

1. https://github.com/0xSteph/pentest-ai/settings/environments
2. Create environment named `pypi` (matches the workflow's `environment: pypi`)
3. No secrets need to be added; the OIDC token is short-lived per run.

## Cutting a release

1. Bump version in `pyproject.toml` and `VERSION`
2. Add a `## [X.Y.Z]` section to `CHANGELOG.md`
3. Commit: `git commit -m "release: ptai X.Y.Z"`
4. Tag: `git tag vX.Y.Z`
5. Push: `git push origin main && git push origin vX.Y.Z`

The `release.yml` workflow builds, runs tests, and publishes to PyPI. Watch progress with `gh run watch`.

## Fallback (if Trusted Publishing isn't yet configured)

If the publish step fails with `invalid-publisher`, fall back to manual upload from a machine with `~/.pypirc` configured:

```bash
rm -rf dist/
python -m build
twine check dist/*
twine upload dist/*
```

## Verify the release

```bash
curl -s https://pypi.org/pypi/ptai/json | python3 -c "import json,sys; d=json.load(sys.stdin); print(d['info']['version'])"
# should print the new version

# Smoke-test in a clean venv:
python3 -m venv /tmp/ptai-fresh && /tmp/ptai-fresh/bin/pip install ptai==X.Y.Z
/tmp/ptai-fresh/bin/ptai --version
ls /tmp/ptai-fresh/lib/python*/site-packages/agents/report/templates/  # should show report.html.j2
```

## v0.1...

---
### Source: docs

# Getting started with pentest-ai

This is for someone who just signed up at [pentestai.xyz](https://pentestai.xyz)
and wants to run their first real engagement in the next 15 minutes. If you
haven't paid and you're trying out the OSS CLI, jump to [Just the CLI](#just-the-cli).

## What you bought, in 60 seconds

A pentest-ai workspace gives you three things:

1. **The dashboard** at `app.pentestai.xyz`. Multi-user. Shared engagements,
   shared findings, shared reports. SAML SSO, audit log, IP allowlist, the
   compliance bits you'd expect.
2. **The CLI**, free, open source, MIT-licensed. The same engagements your
   teammates run from the dashboard, you can run from your terminal. Findings
   sync if you link the CLI to your workspace.
3. **An MCP server**. Expose the same tool surface to Claude Code, Cursor,
   Claude Desktop, or any MCP-compatible client. Same code path, same
   results.

You bring your own LLM key (Anthropic, OpenAI, Ollama, or 300+ via LiteLLM).
We don't proxy or cache it. The CLI is pure OSS and runs on your machine.

## After payment, in order

### 1. Check your email

Within 60 seconds of Stripe redirecting you to "You're in", you should have
an email from `noreply@pentestai.xyz`. Subject line includes "Welcome to
pentest-ai".

The email has:

- A link to set your password
- Your workspace URL (`app.pentestai.xyz/dashboard?org=<your-slug>`)
- A starter API key for the CLI

If the email isn't there:

- Check spam
- Wait 2 minutes (Stripe's webhook is fast but not instant)
- If still nothing: email `support@pentestai.xyz` with your Stripe receipt
  ID. We'll resend it in under 30 minutes during business hours

### 2. Set your password

Click the link, set the password, log in. If your team is paying for SSO,
you can skip this step and go straight to SSO setup at
`app.pentestai.xyz/settings/sso`.

Strong-password rules: minimum 12 chars, no HIBP-pwned passwords. We do not
allow weak ones, including for trial users.

### 3. Run your first engag...

---
### Source: docs

# Roadmap

This file tracks the prioritized backlog of features that close gaps with comparable projects (Hexstrike AI, CAI / Alias Robotics) without reaching for a custom security model.

## Status snapshot, 2026-05-06

Tier 1 shipped:
- 10 SPA-aware probes (open redirect, REST user enum, JWT alg=none, source-map disclosure, dir listing, dev interface, SQLi POST login, role privesc, /ftp poison-null-byte file leak, NoSQL inject)
- CVE intel database wrapper (`engine/cve_db.py`) talking to osv.dev
- Auto-CVE enrichment when a manifest leaks via `/ftp/`
- Chain noise filter (drops nikto-style scanner-error findings)
- Chain min-eligibility floor (no chains under 2 medium-or-higher findings)
- PoC validator wires `findings.poc_status` and `attack_chains.status`
- `PTAI_SKIP_TOOLS=` env knob for opting out of brutal tools
- 88 tests passing across the chain / poc / spa probe / cve / agent / orchestrator suites
- Tagline corrected: "most autonomous on the market" replaced with concrete, defensible language

## Tier 2, ship within two weeks of HN launch

### Live web dashboard at `localhost:8888`
- **Why**: Hexstrike's running-engagement dashboard is their biggest visible UX advantage. Today users see only the SQLite DB. A live view of in-flight tools, partial findings, and chain status is the difference between "feels like a CLI" and "feels like a product".
- **How**: ptai already has a `cli serve` HTTP REST API. Build a single-page React dashboard on top of it with one row per tool invocation, severity-colour-coded findings stream, chain visualization, and a "kill running tool" button. Realistic budget: one focused day with the `frontend-design` skill, ship behind a `--dashboard` flag.

### Precision modes that actually mean something
- **Why**: today `aggressive` just turns dial volumes higher. Hexstrike's `--quick`, `--comprehensive`, `--stealth` change which tools fire. That's a UX advantage we don't have.
- **How**: map each mode → tool subset in `_run_tool_phase`....

---
### Source: benchmarks

# Juice Shop benchmark: ptai vs ZAP vs Nuclei vs HexStrike

Scanned OWASP Juice Shop with four tools, on the same target, with the same
time budget, and a fixed methodology. The numbers are below. The raw outputs
are committed under `benchmarks/results/2026-05-12/juice-shop/` so you can
audit any of them.

> **n=1 single-shot, single-rater, no rerun variance.** This is a v1
> benchmark. Numbers may shift in v2 with reruns and a second rater. See
> "What v1 doesn't include" for the full list of caveats.

## The matrix

### Unauthenticated

| Tool | Total | Distinct OWASP 2021 buckets | Critical+High | FP rate (sampled) | Wall clock | Solved Juice Shop challenges |
|---|---:|---:|---:|---:|---:|---:|
| ZAP 2.17.0 | 593 | 1 (A05) | 0 | 46.6% | 4m 35s | 2 |
| Nuclei 3.8.0 (templates v10.4.3) | 1 | 1 (A01) | 0 | 0% | 1m 50s | 3 |
| HexStrike v6.0 (smart-scan, root URL) | 11* | 1 (A05) | 0 | n/a** | 1m 43s | n/a*** |
| HexStrike v6.0 (guided to /rest/products/search?q=) | 15 | 2 (A03, A05) | 1 | 60%**** | 2m 53s | n/a*** |
| ptai 0.13.0 (sweep) | 88 | 5 (A01, A03, A05, A06, A07) | 46 | 0% | 2m 48s | n/a*** |
| ptai 0.13.0 (MCP-driven) | 87 | 5 (A01, A03, A05, A06, A07) | 44 | 0% | ~3m | n/a*** |

*HexStrike's own response said "0 vulnerabilities found." The 11 above are nikto items HexStrike's parser didn't classify as vulnerabilities. For consistency with ZAP/Nuclei accounting (which include informational findings), counted here.

**HexStrike findings were not sampled for triage in v1 — all 11 nikto items collapse to one class (informational headers + /ftp endpoint disclosure). All 11 are factually correct against the target.

***Side-channel `solved_challenges` not captured cleanly: juice-shop crashed after HexStrike's aggressive scan and after ptai's deterministic sweep, so the post-run `/api/Challenges` call returned `Connection refused`.

****HexStrike-guided FP rate breakdown: pointing HexStrike at the parameterized `/rest/products/search?q=test` URL surfaced 1 real...

---
### Source: legal

# Terms of Service

> **Effective date:** 2026-05-15
>
> **DRAFT — pending legal review.** Have a lawyer review the liability cap, indemnification, dispute-resolution venue, and any state-specific consumer protection provisions before publishing at `pentestai.xyz/terms`. Particularly important: confirm the arbitration clause is enforceable in your jurisdiction, and whether you need a separate Master Services Agreement for Enterprise contracts.

These Terms of Service ("Terms") form a binding agreement between you and pentest-ai, (legal entity formation in progress — write to legal@pentestai.xyz for verified entity name and registered office address) ("we", "us", "our") and govern your use of:

- the **pentest-ai CLI** (open source, MIT licensed) when used in conjunction with our cloud services;
- the **pentest-ai SaaS dashboard** at `app.pentestai.xyz` and any subdomain;
- the **MCP server** when it connects to our cloud APIs;
- the **pentestai.xyz** marketing site and supporting domains.

These Terms incorporate by reference the [Privacy Policy](PRIVACY.md), the [Acceptable Use Policy](AUP.md), and the [Cookie Policy](COOKIES.md). By using any of the Service, you agree to all of them.

## 1. Authorization to test (CRITICAL)

The Service is offensive security tooling. **You are solely responsible for ensuring you have explicit, written authorization to test every target.** The detailed rules are in the [Acceptable Use Policy](AUP.md). A violation of the AUP is a violation of these Terms and may result in immediate account termination and referral to law enforcement.

We do not authorize you to test anything. We provide a tool. Misuse is your liability.

## 2. Account terms (paid tiers)

To use the dashboard you must:

- Provide accurate registration information and keep it current
- Be at least 18 years of age and legally capable of entering this contract in your jurisdiction
- Not share your login credentials with anyone outside your organization
- Use one account ...

---
### Source: legal

# Privacy Policy

> **Effective date:** 2026-05-15
> **Last updated:** 2026-05-15
>
> **DRAFT — pending legal review.** Have a lawyer review before publishing at `pentestai.xyz/privacy`. Particularly important: GDPR (EU customers), UK GDPR, CCPA / CPRA (California), VCDPA (Virginia), CTDPA (Connecticut), other state privacy laws (Colorado, Utah, Oregon, Texas, etc.), HIPAA (any healthcare client whose data you scan, only relevant if you sign a BAA), SOC2 (enterprise tier audit), and any local data protection law in jurisdictions where you sell.

## Who we are

The Service is operated by pentest-ai, (legal entity formation in progress — write to legal@pentestai.xyz for verified entity name and registered office address), registered office: Postal correspondence: write to legal@pentestai.xyz to request the, current registered address. We will publish a permanent postal address, here when the legal entity is finalized. ("we", "us", "our"). Contact: `privacy@pentestai.xyz`. EU/UK data subjects: see Section 9 for our Article 27 representative if applicable.

## What this policy covers

This Privacy Policy describes how we collect, use, and protect personal data when you interact with:

- the **pentest-ai CLI** installed on your machine (open source, MIT licensed)
- the **pentest-ai SaaS dashboard** at `app.pentestai.xyz` (paid tiers)
- the **MCP server** when configured to sync to our cloud
- the **pentestai.xyz** marketing site, status page, and supporting domains

It does **not** cover data handled by third-party LLM providers (Anthropic, OpenAI, etc.) when you bring your own key; those vendors have their own policies you must accept directly. It also does not cover data on systems you scan with the Service; you are responsible for your testing scope (see [AUP](AUP.md)).

## Legal bases for processing (GDPR / UK GDPR)

We process personal data under one or more of these legal bases:

| Activity | Legal basis |
|----------|-------------|
| Account login, billing, supply...

---
### Source: legal

# Data Processing Agreement (Template)

> **Status:** template, not finalized. Have a lawyer review before sending to a customer for signature.
>
> When a customer asks for a signed DPA (typical for any EU customer or any enterprise procurement), use this as the starting point. Most customers will accept it as-is; large enterprises may redline. The terms here are aligned with GDPR Articles 28 and 32 and the 2021 EU Standard Contractual Clauses (Module 2: controller-to-processor).

This Data Processing Agreement ("**DPA**") is incorporated into and forms part of the Terms of Service or Master Services Agreement (the "**Agreement**") between [Customer] ("**Customer**" or "**Controller**") and pentest-ai, (legal entity formation in progress — write to legal@pentestai.xyz for verified entity name and registered office address) ("**Processor**", "we", "us"). In the event of a conflict between this DPA and the Agreement, this DPA controls for matters relating to the processing of personal data.

## 1. Definitions

Capitalized terms have the meanings given in GDPR (EU 2016/679), UK GDPR, or, where applicable, CCPA / CPRA. "**Personal Data**", "**Data Subject**", "**Processing**", "**Controller**", and "**Processor**" have their GDPR meanings. "**Customer Personal Data**" means personal data that we process on Customer's behalf in the course of providing the Service.

## 2. Roles and scope

Customer is the Controller; we are the Processor. The subject matter, duration, nature, purpose, types of personal data, and categories of data subjects are described in **Annex I** below. We do not process Customer Personal Data for any purpose other than performing the Service for Customer or as required by law.

## 3. Customer instructions

We process Customer Personal Data only on documented instructions from Customer, including with regard to transfers, unless required to do otherwise by EU, UK, or Member State law to which we are subject. The Agreement, this DPA, and the configurat...

---
### Source: legal

# Responsible Disclosure Policy

> Public-facing version of [SECURITY.md](../../SECURITY.md). Lives at `pentestai.xyz/security`.

We take security seriously. If you discover a vulnerability in the pentest-ai CLI, the dashboard, the MCP server, the marketing site, or any other system we operate, we want to hear about it. This policy describes how to report and what you can expect from us in return.

## Scope

**In scope:**

- The pentest-ai CLI (`pip install ptai`) — Python source in `agents/`, `engine/`, `cli/`, `mcp_server/`, `tools/`, `playbooks/`
- The dashboard at `app.pentestai.xyz` and any subdomain
- The marketing site at `pentestai.xyz`
- The MCP server's HTTP and stdio surfaces
- The cloud sync API endpoints (the part of the dashboard the CLI connects to)
- Authentication, authorization, scope-enforcement, and evidence-handling code

**Out of scope:**

- Third-party tools the engine invokes (nmap, nuclei, sqlmap, etc.). Report those upstream.
- Issues in our subprocessors (Cloudflare, Stripe, Anthropic, OpenAI, AWS/GCP). Report to them.
- Theoretical issues without a working proof of concept.
- Self-XSS, missing best-practice headers without a concrete impact, or cosmetic issues that don't affect security.
- Volumetric denial-of-service, brute-force on login (we rate-limit), or any test that requires more than a single user's worth of traffic.
- Social engineering of our staff or customers.
- Physical attacks against our offices or staff.

## Reporting channel

**Preferred:** open a private GitHub Security Advisory at https://github.com/0xSteph/pentest-ai/security/advisories/new. This gives us a private channel to coordinate without the issue being visible to the public.

**Alternative:** email `security@pentestai.xyz` with subject `[SECURITY] short description`. PGP key is published at `pentestai.xyz/.well-known/security.txt` and at the bottom of this page.

## What to include

To help us triage quickly:

- The component affected (CLI version + commit, das...

---
### Source: benchmarks

# Benchmarks

Public, reproducible solve-rate measurements for pentest-ai against
standard CTF challenges and lab environments. Results are committed to
this directory and updated quarterly.

## Why

Posting "98.7% detection rate" without a method anyone can reproduce is
marketing, not measurement. This directory exists so that anyone can:

1. Read the exact challenge spec (`challenges/<name>/SPEC.md`)
2. Run the same harness (`scripts/run_bench.sh <name>`)
3. Compare their results to ours (`results/RESULTS.md`)

If pentest-ai underperforms on a benchmark, it's right here in the repo
where everyone can see it.

## Layout

```
benchmarks/
├── README.md                    # this file
├── challenges/
│   └── <name>/
│       ├── SPEC.md              # what the challenge is, scope, success criteria
│       ├── setup.sh             # spin up the lab (Docker, vagrant, etc.)
│       ├── teardown.sh          # tear it down
│       ├── target.txt           # the in-scope target string
│       └── expected/
│           └── solution.md      # the canonical solve path
├── scripts/
│   ├── run_bench.sh             # run a single benchmark, output JSON
│   └── run_all.sh               # run all benchmarks
└── results/
    ├── RESULTS.md               # human-readable summary
    └── <date>-<commit>.json     # machine-readable per-run output
```

## Methodology

Each benchmark records:

- `start_time`, `end_time`, `duration_seconds`
- `agent_path` — which agents the orchestrator delegated to and in what order
- `tool_calls` — every tool wrapper invocation with arguments and exit status
- `findings_count_by_severity`
- `confirmed_count` — findings PoC-validator confirmed
- `solution_match` — boolean, did the engine reach the target's success criteria
- `tokens_used` — LLM token cost
- `cost_estimate_usd` — based on the configured model's pricing

Each run is reproducible because the SPEC.md fixes the success criteria
and the setup.sh scripts the environment exactly. The harness writ...

---
### Source: juice-shop

# Juice Shop benchmark v1 - raw artifacts (2026-05-12)

Reproducible artifacts for the cross-tool comparison published at `docs/benchmarks/juice-shop.md`.

## What's here

| Path | Contents |
|---|---|
| `juice-shop-commit.txt` | git commit SHA of the juice-shop instance scanned |
| `zap-version.txt` | ZAP version + add-on inventory |
| `nuclei-template-sha.txt` | nuclei-templates repo HEAD at scan time |
| `ptai-version.txt` | ptai version |
| `zap/unauthed/` | ZAP scan output, unauthenticated run |
| `zap/authed/` | ZAP scan output, authenticated run |
| `nuclei/unauthed/findings.jsonl` | nuclei output, unauthed |
| `nuclei/authed/findings.jsonl` | nuclei output, authed |
| `ptai-sweep/{unauthed,authed}-findings.json` | ptai `test_web_app` registry sweep output |
| `ptai-llm/{unauthed,authed}-findings.json` | ptai iterative LLM-driven run output |
| `ptai-llm/{unauthed,authed}-decision-log.jsonl` | LLM decision log per iteration |
| `mapping.csv` | CWE / tag -> OWASP Top 10 2021 mapping table |
| `triage.csv` | 20% sample per tool, manual TP/FP/UNCLEAR labels |
| `retriage.csv` | 24h blind re-triage subsample, disagreement rate |
| `solved-challenges.csv` | juice-shop /api/Challenges side-channel per run |

## Reproduce

```bash
# Boot juice-shop on 127.0.0.1:3001
cd ~/bench/juice-shop && PORT=3001 npm start

# Boot ZAP daemon
~/bench/ZAP_2.17.0/zap.sh -daemon -port 18080 -config api.disablekey=true

# Run scans
./scripts/benchmark_juice_shop.sh
```

Methodology: see top-level `docs/benchmarks/juice-shop.md`.
...

---
### Source: Abblix_Oidc.Server

# Migration Guide: v1.x → v2.0

This guide helps you migrate from Abblix OIDC Server v1.x to v2.0.

## Table of Contents
- [Breaking Changes Overview](#breaking-changes-overview)
- [Framework Requirements](#framework-requirements)
- [Result Pattern Migration](#result-pattern-migration)
- [Response Type Renaming](#response-type-renaming)
- [Step-by-Step Migration](#step-by-step-migration)
- [Common Patterns](#common-patterns)
- [Troubleshooting](#troubleshooting)

---

## Breaking Changes Overview

v2.0 introduces three major breaking changes:

1. **Result Pattern**: Migrated from exception-based error handling to `Result<TSuccess, TFailure>` pattern
2. **Framework Support**: Dropped .NET 6 and .NET 7 support (now requires .NET 8 or .NET 9)
3. **API Simplification**: Removed redundant 'Response' suffix from all response types

## Framework Requirements

### Minimum Framework Version

**Before (v1.x):**
```xml
<TargetFramework>net6.0</TargetFramework>
<!-- or net7.0, net8.0, net9.0 -->
```

**After (v2.0):**
```xml
<TargetFramework>net8.0</TargetFramework>
<!-- or net9.0 -->
```

### Action Required

1. Update your project's `TargetFramework` to `net8.0` or `net9.0`
2. Update all Microsoft.Extensions.* packages to compatible versions
3. Test your application thoroughly

---

## Result Pattern Migration

The most significant change in v2.0 is the migration to the `Result<TSuccess, TFailure>` pattern.

### Why This Change?

- **Explicit Error Handling**: No more hidden exceptions
- **Better Testability**: Results are easier to test than exception flows
- **Functional Programming**: Aligns with modern C# functional patterns
- **Performance**: Eliminates exception overhead in error scenarios

### Basic Pattern

**Before (v1.x):**
```csharp
// Methods returned success objects or threw exceptions
try
{
    var response = await authorizationHandler.HandleAsync(request, context);

    if (response is SuccessfulAuthorizationResponse success)
    {
        // Handle success
   ...

---
### Source: Abblix_Oidc.Server

<a name="top"></a>
[![Abblix OIDC Server](https://resources.abblix.com/imgs/jpg/abblix-oidc-server-github-banner.jpg)](https://www.abblix.com/abblix-oidc-server)
[![.NET](https://img.shields.io/badge/.NET-8.0%2C%209.0%2C%2010.0-512BD4)](https://docs.abblix.com/docs/technical-requirements)
[![language](https://img.shields.io/badge/language-C%23-239120)](https://learn.microsoft.com/ru-ru/dotnet/csharp/tour-of-csharp/overview)
[![OS](https://img.shields.io/badge/OS-linux%2C%20windows%2C%20macOS-0078D4)](https://docs.abblix.com/docs/technical-requirements)
[![CPU](https://img.shields.io/badge/CPU-x86%2C%20x64%2C%20ARM%2C%20ARM64-FF8C00)](https://docs.abblix.com/docs/technical-requirements)
[![security rating](https://sonarcloud.io/api/project_badges/measure?project=Abblix_Oidc.Server&metric=security_rating)](https://sonarcloud.io/summary/overall?id=Abblix_Oidc.Server)
[![reliability rating](https://sonarcloud.io/api/project_badges/measure?project=Abblix_Oidc.Server&metric=reliability_rating)](https://sonarcloud.io/summary/overall?id=Abblix_Oidc.Server)
[![maintainability rating](https://sonarcloud.io/api/project_badges/measure?project=Abblix_Oidc.Server&metric=sqale_rating)](https://sonarcloud.io/summary/overall?id=Abblix_Oidc.Server)
[![CodeQL analysis](https://github.com/Abblix/Oidc.Server/actions/workflows/dynamic/github-code-scanning/codeql/badge.svg?branch=develop)](https://github.com/Abblix/Oidc.Server/security/code-scanning?query=is%3Aopen)
[![tests](https://img.shields.io/badge/tests-2000+%20passing-brightgreen)](https://github.com/Abblix/Oidc.Server/tree/master/Abblix.Oidc.Server.UnitTests)
[![GitHub release](https://img.shields.io/github/v/release/Abblix/Oidc.Server)](#)
[![GitHub release date](https://img.shields.io/github/release-date/Abblix/Oidc.Server)](#)
[![GitHub last commit](https://img.shields.io/github/last-commit/Abblix/Oidc.Server)](#)
[![getting started](https://img.shields.io/badge/getting_started-guide-1D76DB)](https://docs.abblix.com/docs/getti...

---
### Source: Abblix.Oidc.Server

# Abblix OIDC Server

**Abblix OIDC Server** is a robust .NET library that implements the OpenID Connect protocol on the server side. Designed with modular and hexagonal architecture patterns, it provides a compliant, extensible framework for adding OIDC-based authentication and authorization to .NET applications. It supports Dependency Injection using the standard .NET DI container, and uses its own JWT implementation built on .NET cryptographic primitives.

## What's New in Version 2.2

🚀 **Features**
- **Custom JWT Implementation**: Complete JWT signing/encryption infrastructure replacing `Microsoft.IdentityModel.Tokens` — uses `System.Text.Json.Nodes` and .NET crypto primitives directly
- **Enhanced JWE Algorithms**: `RSA-OAEP-256`, AES-GCM key wrapping (`A128GCMKW`/`A192GCMKW`/`A256GCMKW`), and direct key agreement (`dir`)
- **ACR/AMR Compliance (RFC 8176)**: Authentication Context Class Reference values in discovery and RFC 8176 Authentication Method References
- **CSP Nonce Support**: Template-based front-channel logout and check session iframe compatible with strict Content Security Policies

✏️ **Improvements**
- Configurable session cookie path in OIDC Session Management
- Operation capability validation for `JsonWebKey` classes
- Bidirectional interoperability tests with `Microsoft.IdentityModel.Tokens`

## Implemented Standards

Abblix OIDC Server implements a comprehensive suite of standards for authorization and security:

### OAuth 2.0
- **The OAuth 2.0 Authorization Framework**: [RFC 6749](https://datatracker.ietf.org/doc/html/rfc6749)
- **Bearer Token Usage**: [RFC 6750](https://datatracker.ietf.org/doc/html/rfc6750), **HTTP Authentication**: [RFC 9110, Section 11](https://datatracker.ietf.org/doc/html/rfc9110#section-11)
- **Token Revocation**: [RFC 7009](https://datatracker.ietf.org/doc/html/rfc7009)
- **Token Introspection**: [RFC 7662](https://datatracker.ietf.org/doc/html/rfc7662)
- **Proof Key for Code Exchange (PKCE)**: [RFC 7636](https://dat...

---
### Source: Abblix.Oidc.Server.Mvc

# Abblix OIDC Server MVC

**Abblix.OIDC.Server.MVC** integrates the Abblix OIDC Server with ASP.NET MVC, providing controller classes, model binding, and routing mechanisms for seamless OpenID Connect integration. This is the recommended package for adding OIDC-based authentication and authorization to ASP.NET WebApi and MVC applications.

## What's New in Version 2.2

🚀 **Features**
- **CSP Nonce Support**: Template-based front-channel logout and check session iframe compatible with strict Content Security Policies
- **ACR/AMR Compliance (RFC 8176)**: Authentication Context Class Reference values in discovery and RFC 8176 Authentication Method References

✏️ **Improvements**
- Configurable session cookie path in OIDC Session Management
- Template-based Razor rendering for front-channel logout pages, replacing inline HTML generation

## Key Features

- **Standard MVC Integration**: Uses ASP.NET controller classes, model binding, and attribute routing — no custom middleware required
- **OIDC Endpoint Controllers**: Authorization, token, userinfo, introspection, revocation, device authorization, and more
- **Session Management**: Check session iframe and RP-initiated logout with CSP nonce support
- **Front-Channel & Back-Channel Logout**: Complete logout notification via both channels
- **Discovery Endpoint**: Auto-configured `/.well-known/openid-configuration` metadata
- **Dynamic Client Registration**: REST API for client management per RFC 7591/7592
- **Razor Template Rendering**: Customizable HTML pages for interactive OIDC flows

## Installation

```bash
dotnet add package Abblix.OIDC.Server.MVC
```

This package includes **Abblix.OIDC.Server**, **Abblix.JWT**, **Abblix.DependencyInjection**, and **Abblix.Utils** as transitive dependencies.

## Quick Start

```csharp
var builder = WebApplication.CreateBuilder(args);

builder.Services.AddOidcServices(options =>
{
    options.Clients = new[] { /* client configurations */ };
    options.Scopes = new[] { /* scope def...

---
### Source: NhaPhatHanh_github

# github
   &lt;!DOCTYPE html> &lt;html lang="en" data-color-mode="auto" data-light-theme="light" data-dark-theme="dark">   &lt;head>     &lt;meta charset="utf-8">   &lt;link rel="dns-prefetch" href="https://github.githubassets.com">   &lt;link rel="dns-prefetch" href="https://avatars.githubusercontent.com">   &lt;link rel="dns-prefetch" href="https://github-cloud.s3.amazonaws.com">   &lt;link rel="dns-prefetch" href="https://user-images.githubusercontent.com/">      &lt;link crossorigin="anonymous" media="all" integrity="sha512-7KjiGvJiLLy6LJPGf3m67ejAdgQsgDdnxZYoaI6+Agd0ZxHKTCjoKZgaf3PgUjURCcVceAwySJJJWgitRskDiA==" rel="stylesheet" href="https://github.githubassets.com/assets/frameworks-eca8e21af2622cbcba2c93c67f79baed.css" />     &lt;link crossorigin="anonymous" media="all" integrity="sha512-ZS0ILXChK0v6MFarr5VP2Qq916nqPSByfcud8IEvgXav8xbAAafFHX22IuZOi5/ZkKbLgOmqFkezGZVyANnFrQ==" rel="stylesheet" href="https://github.githubassets.com/assets/behaviors-652d082d70a12b4bfa3056abaf954fd9.css" />                    &lt;link crossorigin="anonymous" media="all" integrity="sha512-ec37dkdwRxMnZ+C8WVJL5fX0MDw39MbZDqmjBB3JFemYXHZrq3E3F25pcbYUEmuB29eH0L5f+KOgO+FQNEFTgw==" rel="stylesheet" href="https://github.githubassets.com/assets/github-79cdfb76477047132767e0bc59524be5.css" />    &lt;script crossorigin="anonymous" defer="defer" integrity="sha512-CzeY4A6TiG4fGZSWZU8FxmzFFmcQFoPpArF0hkH0/J/S7UL4eed/LKEXMQXfTwiG5yEJBI+9BdKG8KQJNbhcIQ==" type="application/javascript" src="https://github.githubassets.com/assets/environment-0b3798e0.js">&lt;/script>     &lt;script crossorigin="anonymous" defer="defer" integrity="sha512-ahOZvzpz/+SYFONmTAqBCwF04p4zvYweAHl7o69sVAwf0oxqMEyVZa//FnA859IbgU9lzj55LagjePKStkjwpw==" type="application/javascript" src="https://github.githubassets.com/assets/chunk-frameworks-6a1399bf.js">&lt;/script>     &lt;script crossorigin="anonymous" defer="defer" integrity="sha512-+1BN8W3XvQeL2HiktoDjb/NDm2W8tp9hDUb+NL4vabH/tvhdLZIdE9tYL3xRh6HDsc7JpvlTmu2m7CllRB+QYA==...

---
### Source: 3516634930_Payloader

<div align="center">

# ⚡ Payloader — 渗透测试辅助平台

[![React](https://img.shields.io/badge/React-19.2-61DAFB?logo=react&logoColor=white)](https://react.dev)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.9-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org)
[![Vite](https://img.shields.io/badge/Vite-8.0-646CFF?logo=vite&logoColor=white)](https://vite.dev)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Bilingual](https://img.shields.io/badge/i18n-中文%20%7C%20English-orange)](https://github.com/3516634930/Payloader)

</div>
---
**征集更新需求： 本项目已经开始准备下一次更新了 有更新建议的师傅可以发邮件到3516634930@qq.com或者关注AJE安全公众号留言**
---

## 📸 功能预览

### 主界面 — 攻击分类导航
> 左侧树形导航覆盖 23 类 Web 攻击 + 11 类内网渗透，右侧快速提示引导上手

![主界面](screenshots/1-home.png)

### 🔗 攻击链可视化 — 从侦察到利用的完整路径
> **核心亮点**：每条 Payload 都配有可视化攻击链，以节点流程图展示从「探测注入点 → 确定列数 → 确定回显位 → 提取数据」的完整攻击步骤，新手也能一步步跟着打

![攻击链可视化](screenshots/3-attack-chain.png)

### 🎓 详细教学 — 漏洞原理 + 利用方法 + 防御方案
> 每条 Payload 都附带完整教程：**概述 → 漏洞原理 → 利用方法 → 防御措施**，不只是给你命令，更教你为什么这么打

![详细教学](screenshots/2-tutorial.png)

### 💻 执行命令 — 分步骤 + 语法解析 + 一键复制
> 每个步骤都有独立命令块，支持**语法高亮解析**（19 种颜色标注）和**一键复制**，直接拿去用

![执行命令](screenshots/4-commands.png)

### 🛠️ 工具命令集 — 渗透工具速查手册
> 内置 Nmap、SQLMap、Burp Suite、Metasploit 等 114 条常用命令，每条都有中文说明和语法解析

![工具命令](screenshots/5-tools.png)

### 🔐 编解码工具 — URL / Base64 / Hex / HTML / Unicode / JWT
> 内置智能编解码器，渗透过程中随时调用，支持 6 种编码格式互转

![编解码工具](screenshots/6-encoder.png)

---

# 🇨🇳 中文文档

## 项目简介

**Payloader** 是一个中英双语的交互式安全载荷参考平台，面向安全研究人员、渗透测试工程师和红队成员。

项目汇集了 **300+ 条精心编排的攻防载荷**，涵盖 Web 应用安全与内网渗透两大领域，每条载荷均包含完整的攻击链步骤、语法高亮解析、WAF/EDR 绕过方案和学习教程。

> ⚠️ **免责声明**：本项目仅用于合法授权的安全测试、学习研究和防御加固。使用者须遵守当地法律法规，任何未经授权的攻击行为均与本项目无关。

## 功能特性

### 核心能力

| 功能 | 说明 |
|------|------|
| **178 条 Web 载荷** | 23 个分类 — 从经典 SQL 注入到 AI 安全 |
| **129 条内网载荷** | 11 个分类 — 信息搜集、凭据窃取、横向移动、域攻击 |
| **114 条工具命令** | Nmap、SQLMap、Burp Suite、Metasploit 等 |
| **完整攻击链** | 每条载荷包含侦察→识别→利用→后渗透步骤（3步以上） |
| **WAF/EDR 绕过** | 176 条 Web 载荷包含专用绕过变体 |
| **语法高亮解析** | 4,700+ 条语...

---
### Source: erev0s_VAmPI

# VAmPI
**The Vulnerable API** *(Based on OpenAPI 3)*
![vampi](https://i.imgur.com/zR0quKf.jpg)

[![Docker Image CI](https://github.com/erev0s/VAmPI/actions/workflows/docker-image.yml/badge.svg)](https://github.com/erev0s/VAmPI/actions/workflows/docker-image.yml) ![Docker Pulls](https://img.shields.io/docker/pulls/erev0s/vampi)


VAmPI is a vulnerable API made with Flask and it includes vulnerabilities from the OWASP top 10 vulnerabilities for APIs. It was created as I wanted a vulnerable API to evaluate the efficiency of tools used to detect security issues in APIs. It includes a switch on/off to allow the API to be vulnerable or not while testing. This allows to cover better the cases for false positives/negatives. VAmPI can also be used for learning/teaching purposes. You can find a bit more details about the vulnerabilities in [erev0s.com](https://erev0s.com/blog/vampi-vulnerable-api-security-testing/).


#### Features
 - Based on OWASP Top 10 vulnerabilities for APIs.
 - OpenAPI3 specs and Postman Collection included.
 - Global switch on/off to have a vulnerable environment or not.
 - Token-Based Authentication (Adjust lifetime from within app.py)
 - Available Swagger UI to directly interact with the API

VAmPI's flow of actions is going like this: an unregistered user can see minimal information about the dummy users included in the API. A user can register and then login to be allowed using the token received during login to post a book. For a book posted the data accepted are the title and a secret about that book. Each book is unique for every user and only the owner of the book should be allowed to view the secret.

A quick rundown of the actions included can be seen in the following table:

| **Action** |            **Path**           |                     **Details**                    |
|:----------:|:-----------------------------:|:--------------------------------------------------:|
|     GET    |           /createdb           | Creates and populates ...

---
### Source: 0xKayala_NucleiFuzzer

<h1 align="center"> 
  NucleiFuzzer = Nuclei + Paramspider + waybackurls + gauplus + hakrawler + katana + Fuzzing Templates
  <br>
</h1>

<p align="center">
<a href="https://github.com/0xKayala/NucleiFuzzer/issues"><img src="https://img.shields.io/badge/contributions-welcome-brightgreen.svg?style=flat"></a>
<a href="https://github.com/0xKayala/NucleiFuzzer/releases"><img src="https://img.shields.io/github/v/release/0xkayala/NucleiFuzzer.svg"></a>
<a href="https://twitter.com/0xKayala"><img src="https://img.shields.io/twitter/follow/0xKayala.svg?logo=twitter"></a>
</p>

## Overview
`NucleiFuzzer` is an advanced automation tool designed to streamline and optimize web application security testing by integrating a suite of powerful URL discovery and vulnerability scanning tools. It combines `ParamSpider`, `Waybackurls`, `Katana`, `Gauplus`, and `Hakrawler` to comprehensively gather and enumerate potential entry points for web applications. Leveraging the power of `Nuclei`, it scans these endpoints using `fuzzing-templates` to effectively uncover a wide range of vulnerabilities.

The enhanced `NucleiFuzzer` is built for speed and accuracy, utilizing advanced URL validation, deduplication with `uro`, and precise HTTP filtering using `httpx`. This tool provides `security professionals`, `bug bounty hunters`, and `web developers` with a seamless workflow to detect and address security risks, ensuring robust web application protection.

## Key Features:
1. Comprehensive URL Discovery: Integrates multiple tools (`ParamSpider`, `Waybackurls`, `Katana`, `Gauplus`, and `Hakrawler`) to ensure exhaustive coverage of URLs and parameters.
2. Enhanced Vulnerability Scanning: Uses `Nuclei` with `fuzzing-templates` to identify critical security issues with precision.
3. Advanced Filtering and Validation: Removes duplicates and irrelevant results using `uro` and `httpx` for cleaner and more focused scanning.
4. Rate Limiting for Efficiency: Allows customizable request rates for optimal ...

---
### Source: chrisneagu_FTC-Skystone-Dark-Angels-Romania-2020

## NOTICE

This repository contains the public FTC SDK for the SKYSTONE (2019-2020) competition season.  

Formerly this software project was hosted [here](https://github.com/ftctechnh/ftc_app).  Teams who are competing in the SKYSTONE Challenge should use this [new SKYSTONE repository](https://github.com/FIRST-Tech-Challenge/SKYSTONE) instead of the older (and no longer updated) ftc_app repository.

## Welcome!
This GitHub repository contains the source code that is used to build an Android app to control a *FIRST* Tech Challenge competition robot.  To use this SDK, download/clone the entire project to your local computer.

## Getting Started
If you are new to robotics or new to the *FIRST* Tech Challenge, then you should consider reviewing the [FTC Blocks Tutorial](https://github.com/FIRST-Tech-Challenge/SKYSTONE/wiki/Blocks-Tutorial) to get familiar with how to use the control system:  

&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;[FTC Blocks Online Tutorial](https://github.com/FIRST-Tech-Challenge/SKYSTONE/wiki/Blocks-Tutorial)

Even if you are an advanced Java programmer, it is helpful to start with the [FTC Blocks tutorial](https://github.com/FIRST-Tech-Challenge/SKYSTONE/wiki/Blocks-Tutorial), and then migrate to the [OnBot Java Tool](https://github.com/FIRST-Tech-Challenge/SKYSTONE/wiki/OnBot-Java-Tutorial) or to [Android Studio](https://github.com/FIRST-Tech-Challenge/SKYSTONE/wiki/Android-Studio-Tutorial) afterwards.

## Downloading the Project
If you are an Android Studio programmer, there are several ways to download this repo.  Note that if you use the Blocks or OnBot Java Tool to program your robot, then you do not need to download this repository.

* If you are a git user, you can clone the most current version of the repository:

<p>&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;git clone https://github.com/FIRST-Tech-Challenge/SKYSTONE.git</p>

* Or, if you prefer, you can use the "Download Zip" button available through the main rep...

---
### Source: teamcode

## TeamCode Module

Welcome!

This module, TeamCode, is the place where you will write/paste the code for your team's
robot controller App. This module is currently empty (a clean slate) but the
process for adding OpModes is straightforward.

## Creating your own OpModes

The easiest way to create your own OpMode is to copy a Sample OpMode and make it your own.

Sample opmodes exist in the FtcRobotController module.
To locate these samples, find the FtcRobotController module in the "Project/Android" tab.

Expand the following tree elements:
 FtcRobotController / java / org.firstinspires.ftc.robotcontroller / external / samples

A range of different samples classes can be seen in this folder.
The class names follow a naming convention which indicates the purpose of each class.
The full description of this convention is found in the samples/sample_convention.md file.

A brief synopsis of the naming convention is given here:
The prefix of the name will be one of the following:

* Basic:    This is a minimally functional OpMode used to illustrate the skeleton/structure
            of a particular style of OpMode.  These are bare bones examples.
* Sensor:   This is a Sample OpMode that shows how to use a specific sensor.
            It is not intended as a functioning robot, it is simply showing the minimal code
            required to read and display the sensor values.
* Hardware: This is not an actual OpMode, but a helper class that is used to describe
            one particular robot's hardware devices: eg: for a Pushbot.  Look at any
            Pushbot sample to see how this can be used in an OpMode.
            Teams can copy one of these to create their own robot definition.
* Pushbot:  This is a Sample OpMode that uses the Pushbot robot structure as a base.
* Concept:	This is a sample OpMode that illustrates performing a specific function or concept.
            These may be complex, but their operation should be explained clearly in the comments,
            or...

---
### Source: Checkmarx_capital

# How to contribute to c{api}tal?

c{api}tal is an open source project. As such, all contributions and suggestions are welcome.
You can contribute in many ways: giving ideas, answering questions, reporting bugs, proposing enhancements, 
improving the documentation, fixing bugs, etc...
Many thanks in advance for every contribution.

In order to facilitate healthy, constructive behavior in an open and inclusive community, 
we all respect and abide by our code of conduct.

## How to work on an open Issue?

The list of open issues can be found at: `https://github.com/Checkmarx/capital/issues`
If you would like to work on any of the open Issues:
- Make sure it is not already assigned to someone else. 
The assignee (if any) can be found on the top of the right column of the Issue page. 
- You can self-assign it by commenting on the Issue page with one of the keywords: `#take` or `#self-assign`. 
- Work on your self-assigned issue and eventually create a Pull Request.


## How to create a Pull Request?

1. Fork the repository
2. Clone your fork
3. Create a new branch to hold your development changes:
4. Develop the features in your branch
5. Once you're happy with your code, add your changes and make a commit to record your changes locally
6. Push the changes
7. Click on `"Pull request"` to send it to the project maintainers for review
...

---
### Source: Checkmarx_capital

<p align="center">
<img src=".github/assets/capital-logo-white.PNG#center" width="600" height="300" />
</p>

[![API Security Top 10](https://img.shields.io/badge/API%20Security-top%2010-blue)](https://github.com/OWASP/API-Security) 
[![Vulnerable](https://img.shields.io/badge/Vulnerable-by%20design-blue)](https://github.com/Checkmarx/capital#quickstart) 
[![license](https://img.shields.io/badge/license-AGPL%20V3-blue)](https://opensource.org/licenses/AGPL-3.0)

Quick facts
----------

   - **Name**:      'c{api}tal'
   - **Type**:      Vulnerable API Security application
   - **Purpose**:   Educational
   - **License**:   GNU AFFERO GENERAL PUBLIC LICENSE
   - **Language**:  Python, JS
   - **Author**:    Checkmarx Research team
   
Description
----------
The Checkmarx research team created c{api}tal to provide users with an active playground in which they hone their API Security skills. <br> The c{api}tal application contains 10 API challenges which map to the <a href="https://owasp.org/www-project-api-security/" target="_blank">OWASP top 10 API risks</a>. <br> It is built with Python (FastAPI) and JS (React).

c{api}tal can also be used for conducting your own API Security CTF event.

Features:
----------
Contains 10 challenges based on the <a href="https://owasp.org/www-project-api-security/" target="_blank">OWASP top 10 API risks</a>

* Built on FastAPI (backend) and React (frontend) 
* UI - Blogging website (i.e medium) 
* OpenAPI3 API JSON specification file that can be imported as a POSTMAN collection 
* JWT token based authentication (lifetime can be adjusted in app) 


c{api}tal is a blogging application which allow users to register, create and delete posts, 
create and delete comments, follow other users, and more.

<p align="center">
<img src="postman/API%20endpoints.PNG#center" width="1000" height="850" />
</p>

# Quickstart

Run the full application using docker-compose:
 
    docker-compose up -d


The backend will be running on http://localhost:8000/...

---
### Source: frontend

MIT License

Copyright (c) 2020 GoThinkster

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
...

---
### Source: frontend

<p align="center">
<img src="https://github.com/Checkmarx/capital/blob/capital-dev/.github/assets/frontend-full.PNG#center" width="1000" height="1000" />
</p>


## Getting started

To get the frontend running locally:

- Clone this repo
- `npm install` to install all req'd dependencies
- `npm start` to start the local server

Local web server will use port 4100 instead of standard React's port 3000 to prevent conflicts with some backends like Node or Rails. You can configure port in scripts section of `package.json`: we use [cross-env](https://github.com/kentcdodds/cross-env) to set environment variable PORT for React scripts, this is Windows-compatible way of setting environment variables.
 
Alternatively, you can add `.env` file in the root folder of project to set environment variables (use PORT to change webserver's port). This file will be ignored by git, so it is suitable for API keys and other sensitive stuff. Refer to [dotenv](https://github.com/motdotla/dotenv) and [React](https://github.com/facebookincubator/create-react-app/blob/master/packages/react-scripts/template/README.md#adding-development-environment-variables-in-env) documentation for more details. Also, please remove setting variable via script section of `package.json` - `dotenv` never override variables if they are already set.  

### Making requests to the backend API

Configure the REACT_APP_BACKEND_URL environment variable pointing to the backend local server's URL:

`export REACT_APP_BACKEND_URL="http://localhost:8000/api"`


## Functionality overview

The example application is a social blogging site (i.e. a Medium.com clone) called "c{api}tal". It uses a custom API for all requests, including authentication.

**General functionality:**

- Authenticate users via JWT (login/signup pages + logout button on settings page)
- CRU* users (sign up & settings page - no deleting required)
- CRUD Articles
- CR*D Comments on articles (no updating required)
- GET and display paginated lists of article...

---
### Source: cypress

# Cypress.io end-to-end tests 🚀

[Cypress.io](https://www.cypress.io) is an open source, MIT licensed end-to-end test runner

## Folder structure

These folders hold the end-to-end tests and supporting files for the [Cypress Test Runner](https://github.com/cypress-io/cypress).

- [fixtures](fixtures) folder holds optional JSON data for mocking, [read more](https://on.cypress.io/fixture)
- [integration](integration) holds the actual test files, [read more](https://on.cypress.io/writing-and-organizing-tests)
- [plugins](plugins) allow you to customize how tests are loaded, [read more](https://on.cypress.io/plugins)
- [support](support) file runs before all tests and is a great place to write or load additional custom commands, [read more](https://on.cypress.io/writing-and-organizing-tests#Support-file)

## `cypress.json` file

You can configure project options in the [../cypress.json](../cypress.json) file, see [Cypress configuration doc](https://on.cypress.io/configuration).

## More information

- [https://github.com/cypress.io/cypress](https://github.com/cypress.io/cypress)
- [https://docs.cypress.io/](https://docs.cypress.io/)
- [Writing your first Cypress test](https://on.cypress.io/intro)
...

---
### Source: md

# API

`GODNSLOG` client api

## Parameters description

`domain`: user private domain
`secret`: user private secret to access client api

![](https://s1.ax1x.com/2020/08/31/dOzKZd.png)

`q`: query parameter, domain's prefix for dns query or http path for http query 
`blur`: 0, exactly match; wildcard match
`t`: caller's current unix timestamp
`hash`: hash of all parameters sorted by dict order

hash algorithm：

```Go
var keys []string
for k, _ := range querys {
	keys = append(keys, k)
}

# sort
sort.Strings(keys)

h := md5.New()
for _, k := range keys {
	h.Write([]byte(querys.Get(k)))
}
h.Write([]byte(secret))
hash := hex.EncodeToString(h.Sum(nil))
```

## How to query dns records?

1.Request
```
curl bkkpdcy7lo84.godnslog.com/data/dns?q=${domain}&t=${timestamp}&hash={hash}&blur=0

```
2.Response code

- 200 OK
- 401 Authorized failed
- 400 Parameters error
- 502 Service error

## How to query http records?

```
curl bkkpdcy7lo84.godnslog.com/data/dns?q=${domain}&t=${timestamp}&hash={hash}&blur=0

```

2.Response code

- 200 OK
- 401 Authorized failed
- 400 Parameters error
- 502 Service error


## Sample codes

Golang Client

```Go 
package main

import (
	"fmt"
	"log"

	"github.com/hktalent/go4Hacker/client"
)

func main() {
	var (
		domain = "bkkpdcy7lo84.godnslog.com"
		secret = "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
	)
	c, err := client.NewClient(domain, secret, false)
	if err != nil {
		log.Println("NewClient: %v", err)
		return
	}
	{
		r, err := c.QueryDns(query, blur)
		if err != nil {
			log.Fatal("query DNS", err)
		}
	}
	{
		r, err := c.QueryHttp(query, blur)
		if err != nil {
			log.Fatal("query HTTP", err)
		}
		fmt.Printf("Result: %#v\n", r)
	}

```

python client

```python
class Client(object):
    def __init__(self, domain, secret, ssl):
        self.domain = domain
        self.secret = secret
        self.host = 'http://' + domain
        if ssl:
            self.host = 'https://' + domain

    @staticmethod
    def hash(query):
        m = hash...

---
### Source: md

# Introduce

Features:

- Multi-user
- DNSLOG
- HTTPLOG
- DNS Rebinding
- Client API
- xip


Each user can get one individual domain which prefix is called `shortId`.


![](https://s1.ax1x.com/2020/08/31/dOzKZd.png)

```
712hu2c4gy34.godnslog.com: user domain
712hu2c4gy34: shortId
```

## DNSLOG

Any dns record of `712hu2c4gy34.godnslog.com` or `*.712hu2c4gy34.godnslog.com` will be record in DNSLOG table, and will be clear after 48 hours.

```bash
dig `/sbin/ifconfig eth0|grep inet|grep -v 127.0.0.1|grep -v inet6|awk '{print $2}'|tr -d "addr:"`.712hu2c4gy34.godnslog.com
```


![](https://s1.ax1x.com/2020/08/31/dXPba4.png)

Records infomations：
- domain
- IP
- time

## DNS Rebinding

See [](/document/rebinding)

## HTTPLOG

Any http request of accessing  `http://${IP}/log/${shortId}/${variable}` will be record in HTTPLOG table and it will be clear after 48 hours

HTTPLOG informations:

- IP
- Method
- Path
- User-Agent
- Content-Type
- Data body
- Time

```bash
curl http://100.100.100.100/log/ktqlujjpgc4j/`/sbin/ifconfig eth0|grep inet|grep -v 127.0.0.1|grep -v inet6|awk '{print $2}'|tr -d "addr:"`
```


![](https://s1.ax1x.com/2020/08/31/dXiiIH.png)

## client api


![](https://s1.ax1x.com/2020/08/31/dXicy6.png)


## xip

Like <http://xip.io>

Any custom resolve by request

	   10.0.0.1.xip.io   resolves to   10.0.0.1
	      www.10.0.0.1.xip.io   resolves to   10.0.0.1
	   mysite.10.0.0.1.xip.io   resolves to   10.0.0.1
	  foo.bar.10.0.0.1.xip.io   resolves to   10.0.0.1...

---
### Source: md

# API

`GODNSLOG` 支持
源代码目录

源代码目录的`client`目录提供了SDK供客户端调用，`examples`目录中提供了样例代码。
API将会支持精准查询和模糊匹配两种模式。

## 参数说明

`domain`: 用户唯一域名
`secret`: 用户私钥令牌，在配置->系统->安全设置中可以获取，唯一，请勿泄露

![](https://s1.ax1x.com/2020/08/31/dOzKZd.png)

`q`: 查询变量，对于DNS来说，自定义的DNS前缀，对于HTTP来说，查询的是自定义的URL后缀
`blur`: 模糊查询选项，0表示精确查询，1表示模糊查询
`t`: 当前Unix时间戳，t为客户端当前时间，当t时间与服务端接收到请求时t1超过1分钟，返回认证失败。请确保客户端时间和标准时间是同步的。
`hash`: query参数中所有参数按照字典顺序进行排序，依次取值，最后和token一起计算md5

下面是使用golang演示计算query的hash过程：

```Go
var keys []string
for k, _ := range querys {
	keys = append(keys, k)
}

# 排序
sort.Strings(keys)

h := md5.New()
for _, k := range keys {
	h.Write([]byte(querys.Get(k)))
}
h.Write([]byte(secret))
hash := hex.EncodeToString(h.Sum(nil))
```

## 查询DNS记录

1.请求
```
curl bkkpdcy7lo84.godnslog.com/data/dns?q=${domain}&t=${timestamp}&hash={hash}&blur=0

```
2.返回值

- 200 成功
- 401 认证失败
- 400 参数错误
- 502 服务器错误

## 查询HTTP记录

```
curl bkkpdcy7lo84.godnslog.com/data/dns?q=${domain}&t=${timestamp}&hash={hash}&blur=0

```

2.返回值

- 200 成功
- 401 认证失败
- 400 参数错误
- 502 服务器错误


## 示例代码

Golang 客户端

```Go 
package main

import (
	"fmt"
	"log"

	"github.com/hktalent/go4Hacker/client"
)

func main() {
	var (
		domain = "bkkpdcy7lo84.godnslog.com"
		secret = "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
	)
	c, err := client.NewClient(domain, secret, false)
	if err != nil {
		log.Println("NewClient: %v", err)
		return
	}
	{
		r, err := c.QueryDns(query, blur)
		if err != nil {
			log.Fatal("query DNS", err)
		}
	}
	{
		r, err := c.QueryHttp(query, blur)
		if err != nil {
			log.Fatal("query HTTP", err)
		}
		fmt.Printf("Result: %#v\n", r)
	}

```

python 客户端

```python
class Client(object):
    def __init__(self, domain, secret, ssl):
        self.domain = domain
        self.secret = secret
        self.host = 'http://' + domain
        if ssl:
            self.host = 'https://' + domain

    @staticmethod
    def hash(query):
        m = hashlib.new('md5')
        keys = list(query.keys())
        keys.sort()
        for key in keys:
      ...

---
### Source: Trend

# Trend 趋势标记

趋势符号，标记上升和下降趋势。通常用绿色代表“好”，红色代表“不好”，股票涨跌场景除外。



引用方式：

```javascript
import Trend from '@/components/Trend'

export default {
    components: {
        Trend
    }
}
```



## 代码演示  [demo](https://pro.loacg.com/test/home)

```html
<trend flag="up">5%</trend>
```
或
```html
<trend flag="up">
    <span slot="term">工资</span>
    5%
</trend>
```
或
```html
<trend flag="up" term="工资">5%</trend>
```


## API

| 参数      | 说明                                      | 类型         | 默认值 |
|----------|------------------------------------------|-------------|-------|
| flag | 上升下降标识：`up|down` | string | - |
| reverseColor | 颜色反转 | Boolean | false |

...

---
### Source: AvatarList

# AvatarList 用户头像列表


一组用户头像，常用在项目/团队成员列表。可通过设置 `size` 属性来指定头像大小。



引用方式：

```javascript
import AvatarList from '@/components/AvatarList'
const AvatarListItem = AvatarList.Item

export default {
    components: {
        AvatarList,
        AvatarListItem
    }
}
```



## 代码演示  [demo](https://pro.loacg.com/test/home)

```html
<avatar-list size="mini">
    <avatar-list-item tips="Jake" src="https://gw.alipayobjects.com/zos/rmsportal/zOsKZmFRdUtvpqCImOVY.png" />
    <avatar-list-item tips="Andy" src="https://gw.alipayobjects.com/zos/rmsportal/sfjbOqnsXXJgNCjCzDBL.png" />
    <avatar-list-item tips="Niko" src="https://gw.alipayobjects.com/zos/rmsportal/kZzEzemZyKLKFsojXItE.png" />
</avatar-list>
```
或
```html
<avatar-list :max-length="3">
    <avatar-list-item tips="Jake" src="https://gw.alipayobjects.com/zos/rmsportal/zOsKZmFRdUtvpqCImOVY.png" />
    <avatar-list-item tips="Andy" src="https://gw.alipayobjects.com/zos/rmsportal/sfjbOqnsXXJgNCjCzDBL.png" />
    <avatar-list-item tips="Niko" src="https://gw.alipayobjects.com/zos/rmsportal/kZzEzemZyKLKFsojXItE.png" />
    <avatar-list-item tips="Niko" src="https://gw.alipayobjects.com/zos/rmsportal/kZzEzemZyKLKFsojXItE.png" />
    <avatar-list-item tips="Niko" src="https://gw.alipayobjects.com/zos/rmsportal/kZzEzemZyKLKFsojXItE.png" />
    <avatar-list-item tips="Niko" src="https://gw.alipayobjects.com/zos/rmsportal/kZzEzemZyKLKFsojXItE.png" />
    <avatar-list-item tips="Niko" src="https://gw.alipayobjects.com/zos/rmsportal/kZzEzemZyKLKFsojXItE.png" />
</avatar-list>
```



## API

### AvatarList

| 参数               | 说明       | 类型                                 | 默认值       |
| ---------------- | -------- | ---------------------------------- | --------- |
| size             | 头像大小     | `large`、`small` 、`mini`, `default` | `default` |
| maxLength        | 要显示的最大项目 | number                             | -         |
| excessItemsStyle | 多余的项目风格  | CSSProperties                      | -         |

### AvatarList.Item

| ...

---
### Source: NumberInfo

# NumberInfo 数据文本

常用在数据卡片中，用于突出展示某个业务数据。



引用方式：

```javascript
import NumberInfo from '@/components/NumberInfo'

export default {
    components: {
        NumberInfo
    }
}
```



## 代码演示  [demo](https://pro.loacg.com/test/home)

```html
<number-info
    :sub-title="() => { return 'Visits this week' }"
    :total="12321"
    status="up"
    :sub-total="17.1"></number-info>
```



## API

参数 | 说明 | 类型 | 默认值
----|------|-----|------
title | 标题 | ReactNode\|string | -
subTitle | 子标题 | ReactNode\|string | -
total | 总量 | ReactNode\|string | -
subTotal | 子总量 | ReactNode\|string | -
status | 增加状态 | 'up \| down' | -
theme | 状态样式 | string | 'light'
gap | 设置数字和描述之间的间距（像素）| number | 8
...

---
### Source: FooterToolbar

# FooterToolbar 底部工具栏

固定在底部的工具栏。



## 何时使用

固定在内容区域的底部，不随滚动条移动，常用于长页面的数据搜集和提交工作。



引用方式：

```javascript
import FooterToolBar from '@/components/FooterToolbar'

export default {
    components: {
        FooterToolBar
    }
}
```



## 代码演示

```html
<footer-tool-bar>
    <a-button type="primary" @click="validate" :loading="loading">提交</a-button>
</footer-tool-bar>
```
或
```html
<footer-tool-bar extra="扩展信息提示">
    <a-button type="primary" @click="validate" :loading="loading">提交</a-button>
</footer-tool-bar>
```


## API

参数 | 说明 | 类型 | 默认值
----|------|-----|------
children (slot) | 工具栏内容，向右对齐 | - | -
extra | 额外信息，向左对齐 | String, Object | -

...

---
### Source: Ellipsis

# Ellipsis 文本自动省略号

文本过长自动处理省略号，支持按照文本长度和最大行数两种方式截取。



引用方式：

```javascript
import Ellipsis from '@/components/Ellipsis'

export default {
    components: {
        Ellipsis
    }
}
```



## 代码演示  [demo](https://pro.loacg.com/test/home)

```html
<ellipsis :length="100" tooltip>
        There were injuries alleged in three cases in 2015, and a
        fourth incident in September, according to the safety recall report. After meeting with US regulators in October, the firm decided to issue a voluntary recall.
</ellipsis>
```



## API


参数 | 说明 | 类型 | 默认值
----|------|-----|------
tooltip | 移动到文本展示完整内容的提示 | boolean | -
length | 在按照长度截取下的文本最大字符数，超过则截取省略 | number | -...

---
### Source: Table

Table 重封装组件说明
====


封装说明
----

>  基础的使用方式与 API 与 [官方版(Table)](https://vuecomponent.github.io/ant-design-vue/components/table-cn/) 本一致，在其基础上，封装了加载数据的方法。
>
> 你无需在你是用表格的页面进行分页逻辑处理，仅需向 Table 组件传递绑定 `:data="Promise"` 对象即可

该 `table` 由 [@Saraka](https://github.com/saraka-tsukai) 完成封装


例子1
----
（基础使用）

```vue

<template>
  <s-table
    ref="table"
    size="default"
    :rowKey="(record) => record.data.id"
    :columns="columns"
    :data="loadData"
    :rowSelection="{ selectedRowKeys: selectedRowKeys, onChange: onSelectChange }"
  >
  </s-table>
</template>

<script>
  import STable from '@/components'

  export default {
    components: {
      STable
    },
    data() {
      return {
        columns: [
          {
            title: '规则编号',
            dataIndex: 'no'
          },
          {
            title: '描述',
            dataIndex: 'description'
          },
          {
            title: '服务调用次数',
            dataIndex: 'callNo',
            sorter: true,
            needTotal: true,
            customRender: (text) => text + ' 次'
          },
          {
            title: '状态',
            dataIndex: 'status',
            needTotal: true
          },
          {
            title: '更新时间',
            dataIndex: 'updatedAt',
            sorter: true
          }
        ],
        // 查询条件参数
        queryParam: {},
        // 加载数据方法 必须为 Promise 对象
        loadData: parameter => {
          return this.$http.get('/service', {
            params: Object.assign(parameter, this.queryParam)
          }).then(res => {
            return res.result
          })
        },
        selectedRowKeys: [],
        selectedRows: []
      }
    },
    methods: {
      onSelectChange (selectedRowKeys, selectedRows) {
         this.selectedRowKeys = selectedRowKeys
         this.selectedRows = selectedRows
       }
    }
  }
</script>

```



例子2
----

（简单的表格，最后一列是各种操作）

```vue
<template>
  <s-table
    ref="table"
    size="default"
    :columns="columns"
    :data="loadDat...

---
### Source: atomic

# atomic [![GoDoc][doc-img]][doc] [![Build Status][ci-img]][ci] [![Coverage Status][cov-img]][cov] [![Go Report Card][reportcard-img]][reportcard]

Simple wrappers for primitive types to enforce atomic access.

## Installation

```shell
$ go get -u go.uber.org/atomic@v1
```

### Legacy Import Path

As of v1.5.0, the import path `go.uber.org/atomic` is the only supported way
of using this package. If you are using Go modules, this package will fail to
compile with the legacy import path path `github.com/uber-go/atomic`.

We recommend migrating your code to the new import path but if you're unable
to do so, or if your dependencies are still using the old import path, you
will have to add a `replace` directive to your `go.mod` file downgrading the
legacy import path to an older version.

```
replace github.com/uber-go/atomic => github.com/uber-go/atomic v1.4.0
```

You can do so automatically by running the following command.

```shell
$ go mod edit -replace github.com/uber-go/atomic=github.com/uber-go/atomic@v1.4.0
```

## Usage

The standard library's `sync/atomic` is powerful, but it's easy to forget which
variables must be accessed atomically. `go.uber.org/atomic` preserves all the
functionality of the standard library, but wraps the primitive types to
provide a safer, more convenient API.

```go
var atom atomic.Uint32
atom.Store(42)
atom.Sub(2)
atom.CAS(40, 11)
```

See the [documentation][doc] for a complete API specification.

## Development Status

Stable.

---

Released under the [MIT License](LICENSE.txt).

[doc-img]: https://godoc.org/github.com/uber-go/atomic?status.svg
[doc]: https://godoc.org/go.uber.org/atomic
[ci-img]: https://github.com/uber-go/atomic/actions/workflows/go.yml/badge.svg
[ci]: https://github.com/uber-go/atomic/actions/workflows/go.yml
[cov-img]: https://codecov.io/gh/uber-go/atomic/branch/master/graph/badge.svg
[cov]: https://codecov.io/gh/uber-go/atomic
[reportcard-img]: https://goreportcard.com/badge/go.uber.org/atomic
[reportcard]: ht...

---
### Source: jwt-go

## `jwt-go` Version History

#### 3.2.0

* Added method `ParseUnverified` to allow users to split up the tasks of parsing and validation
* HMAC signing method returns `ErrInvalidKeyType` instead of `ErrInvalidKey` where appropriate
* Added options to `request.ParseFromRequest`, which allows for an arbitrary list of modifiers to parsing behavior. Initial set include `WithClaims` and `WithParser`. Existing usage of this function will continue to work as before.
* Deprecated `ParseFromRequestWithClaims` to simplify API in the future.

#### 3.1.0

* Improvements to `jwt` command line tool
* Added `SkipClaimsValidation` option to `Parser`
* Documentation updates

#### 3.0.0

* **Compatibility Breaking Changes**: See MIGRATION_GUIDE.md for tips on updating your code
	* Dropped support for `[]byte` keys when using RSA signing methods.  This convenience feature could contribute to security vulnerabilities involving mismatched key types with signing methods.
	* `ParseFromRequest` has been moved to `request` subpackage and usage has changed
	* The `Claims` property on `Token` is now type `Claims` instead of `map[string]interface{}`.  The default value is type `MapClaims`, which is an alias to `map[string]interface{}`.  This makes it possible to use a custom type when decoding claims.
* Other Additions and Changes
	* Added `Claims` interface type to allow users to decode the claims into a custom type
	* Added `ParseWithClaims`, which takes a third argument of type `Claims`.  Use this function instead of `Parse` if you have a custom type you'd like to decode into.
	* Dramatically improved the functionality and flexibility of `ParseFromRequest`, which is now in the `request` subpackage
	* Added `ParseFromRequestWithClaims` which is the `FromRequest` equivalent of `ParseWithClaims`
	* Added new interface type `Extractor`, which is used for extracting JWT strings from http requests.  Used with `ParseFromRequest` and `ParseFromRequestWithClaims`.
	* Added several new, more specific...

---
### Source: jwt-go

# jwt-go

[![Build Status](https://travis-ci.org/dgrijalva/jwt-go.svg?branch=master)](https://travis-ci.org/dgrijalva/jwt-go)
[![GoDoc](https://godoc.org/github.com/dgrijalva/jwt-go?status.svg)](https://godoc.org/github.com/dgrijalva/jwt-go)

A [go](http://www.golang.org) (or 'golang' for search engine friendliness) implementation of [JSON Web Tokens](http://self-issued.info/docs/draft-ietf-oauth-json-web-token.html)

**NEW VERSION COMING:** There have been a lot of improvements suggested since the version 3.0.0 released in 2016. I'm working now on cutting two different releases: 3.2.0 will contain any non-breaking changes or enhancements. 4.0.0 will follow shortly which will include breaking changes. See the 4.0.0 milestone to get an idea of what's coming. If you have other ideas, or would like to participate in 4.0.0, now's the time. If you depend on this library and don't want to be interrupted, I recommend you use your dependency mangement tool to pin to version 3. 

**SECURITY NOTICE:** Some older versions of Go have a security issue in the cryotp/elliptic. Recommendation is to upgrade to at least 1.8.3. See issue #216 for more detail.

**SECURITY NOTICE:** It's important that you [validate the `alg` presented is what you expect](https://auth0.com/blog/2015/03/31/critical-vulnerabilities-in-json-web-token-libraries/). This library attempts to make it easy to do the right thing by requiring key types match the expected alg, but you should take the extra step to verify it in your usage.  See the examples provided.

## What the heck is a JWT?

JWT.io has [a great introduction](https://jwt.io/introduction) to JSON Web Tokens.

In short, it's a signed JSON object that does something useful (for example, authentication).  It's commonly used for `Bearer` tokens in Oauth 2.  A token is made of three parts, separated by `.`'s.  The first two parts are JSON objects, that have been [base64url](http://tools.ietf.org/html/rfc4648) encoded.  The last part is the signature, e...

---
### Source: dns

[![Build Status](https://travis-ci.org/miekg/dns.svg?branch=master)](https://travis-ci.org/miekg/dns)
[![Code Coverage](https://img.shields.io/codecov/c/github/miekg/dns/master.svg)](https://codecov.io/github/miekg/dns?branch=master)
[![Go Report Card](https://goreportcard.com/badge/github.com/miekg/dns)](https://goreportcard.com/report/miekg/dns)
[![](https://godoc.org/github.com/miekg/dns?status.svg)](https://godoc.org/github.com/miekg/dns)

# Alternative (more granular) approach to a DNS library

> Less is more.

Complete and usable DNS library. All Resource Records are supported, including the DNSSEC types.
It follows a lean and mean philosophy. If there is stuff you should know as a DNS programmer there
isn't a convenience function for it. Server side and client side programming is supported, i.e. you
can build servers and resolvers with it.

We try to keep the "master" branch as sane as possible and at the bleeding edge of standards,
avoiding breaking changes wherever reasonable. We support the last two versions of Go.

# Goals

* KISS;
* Fast;
* Small API. If it's easy to code in Go, don't make a function for it.

# Users

A not-so-up-to-date-list-that-may-be-actually-current:

* https://github.com/coredns/coredns
* https://github.com/abh/geodns
* https://github.com/baidu/bfe
* http://www.statdns.com/
* http://www.dnsinspect.com/
* https://github.com/chuangbo/jianbing-dictionary-dns
* http://www.dns-lg.com/
* https://github.com/fcambus/rrda
* https://github.com/kenshinx/godns
* https://github.com/skynetservices/skydns
* https://github.com/hashicorp/consul
* https://github.com/DevelopersPL/godnsagent
* https://github.com/duedil-ltd/discodns
* https://github.com/StalkR/dns-reverse-proxy
* https://github.com/tianon/rawdns
* https://mesosphere.github.io/mesos-dns/
* https://github.com/fcambus/statzone
* https://github.com/benschw/dns-clb-go
* https://github.com/corny/dnscheck for <http://public-dns.info/>
* https://github.com/miekg/unbound
* https://github.com/mi...

---
### Source: gopacket

Contributing To gopacket
========================

So you've got some code and you'd like it to be part of gopacket... wonderful!
We're happy to accept contributions, whether they're fixes to old protocols, new
protocols entirely, or anything else you think would improve the gopacket
library.  This document is designed to help you to do just that.

The first section deals with the plumbing:  how to actually get a change
submitted.

The second section deals with coding style... Go is great in that it
has a uniform style implemented by 'go fmt', but there's still some decisions
we've made that go above and beyond, and if you follow them, they won't come up
in your code review.

The third section deals with some of the implementation decisions we've made,
which may help you to understand the current code and which we may ask you to
conform to (or provide compelling reasons for ignoring).

Overall, we hope this document will help you to understand our system and write
great code which fits in, and help us to turn around on your code review quickly
so the code can make it into the master branch as quickly as possible.


How To Submit Code
------------------

We use github.com's Pull Request feature to receive code contributions from
external contributors.  See
https://help.github.com/articles/creating-a-pull-request/ for details on
how to create a request.

Also, there's a local script `gc` in the base directory of GoPacket that
runs a local set of checks, which should give you relatively high confidence
that your pull won't fail github pull checks.

```sh
go get github.com/google/gopacket
cd $GOROOT/src/pkg/github.com/google/gopacket
git checkout -b <mynewfeature>  # create a new branch to work from
... code code code ...
./gc  # Run this to do local commits, it performs a number of checks
```

To sum up:

* DO
    + Pull down the latest version.
    + Make a feature-specific branch.
    + Code using the style and methods discussed in the rest of this document.
    + Us...

---
### Source: subcommands

# subcommands #

[![GoDoc](https://godoc.org/github.com/google/subcommands?status.svg)](https://godoc.org/github.com/google/subcommands)  
Subcommands is a Go package that implements a simple way for a single command to
have many subcommands, each of which takes arguments and so forth.

This is not an official Google product.

## Usage ##

Set up a 'print' subcommand:

```go
import (
  "context"
  "flag"
  "fmt"
  "os"
  "strings"

  "github.com/google/subcommands"
)

type printCmd struct {
  capitalize bool
}

func (*printCmd) Name() string     { return "print" }
func (*printCmd) Synopsis() string { return "Print args to stdout." }
func (*printCmd) Usage() string {
  return `print [-capitalize] <some text>:
  Print args to stdout.
`
}

func (p *printCmd) SetFlags(f *flag.FlagSet) {
  f.BoolVar(&p.capitalize, "capitalize", false, "capitalize output")
}

func (p *printCmd) Execute(_ context.Context, f *flag.FlagSet, _ ...interface{}) subcommands.ExitStatus {
  for _, arg := range f.Args() {
    if p.capitalize {
      arg = strings.ToUpper(arg)
    }
    fmt.Printf("%s ", arg)
  }
  fmt.Println()
  return subcommands.ExitSuccess
}
```

Register using the default Commander, also use some built in subcommands,
finally run Execute using ExitStatus as the exit code:

```go
func main() {
  subcommands.Register(subcommands.HelpCommand(), "")
  subcommands.Register(subcommands.FlagsCommand(), "")
  subcommands.Register(subcommands.CommandsCommand(), "")
  subcommands.Register(&printCmd{}, "")

  flag.Parse()
  ctx := context.Background()
  os.Exit(int(subcommands.Execute(ctx)))
}
```

...

---
### Source: govalidator

govalidator
===========
[![Gitter](https://badges.gitter.im/Join%20Chat.svg)](https://gitter.im/asaskevich/govalidator?utm_source=badge&utm_medium=badge&utm_campaign=pr-badge) [![GoDoc](https://godoc.org/github.com/asaskevich/govalidator?status.png)](https://godoc.org/github.com/asaskevich/govalidator)
[![Build Status](https://travis-ci.org/asaskevich/govalidator.svg?branch=master)](https://travis-ci.org/asaskevich/govalidator)
[![Coverage](https://codecov.io/gh/asaskevich/govalidator/branch/master/graph/badge.svg)](https://codecov.io/gh/asaskevich/govalidator) [![Go Report Card](https://goreportcard.com/badge/github.com/asaskevich/govalidator)](https://goreportcard.com/report/github.com/asaskevich/govalidator) [![GoSearch](http://go-search.org/badge?id=github.com%2Fasaskevich%2Fgovalidator)](http://go-search.org/view?id=github.com%2Fasaskevich%2Fgovalidator) [![Backers on Open Collective](https://opencollective.com/govalidator/backers/badge.svg)](#backers) [![Sponsors on Open Collective](https://opencollective.com/govalidator/sponsors/badge.svg)](#sponsors) [![FOSSA Status](https://app.fossa.io/api/projects/git%2Bgithub.com%2Fasaskevich%2Fgovalidator.svg?type=shield)](https://app.fossa.io/projects/git%2Bgithub.com%2Fasaskevich%2Fgovalidator?ref=badge_shield)

A package of validators and sanitizers for strings, structs and collections. Based on [validator.js](https://github.com/chriso/validator.js).

#### Installation
Make sure that Go is installed on your computer.
Type the following command in your terminal:

	go get github.com/asaskevich/govalidator

or you can get specified release of the package with `gopkg.in`:

	go get gopkg.in/asaskevich/govalidator.v10

After it the package is ready to use.


#### Import package in your project
Add following line in your `*.go` file:
```go
import "github.com/asaskevich/govalidator"
```
If you are unhappy to use long `govalidator`, you can do something like this:
```go
import (
  valid "github.com/asaskevich/govalidator"
)
`...

---
### Source: sse

# Server-Sent Events

[![GoDoc](https://godoc.org/github.com/gin-contrib/sse?status.svg)](https://godoc.org/github.com/gin-contrib/sse)
[![Build Status](https://travis-ci.org/gin-contrib/sse.svg)](https://travis-ci.org/gin-contrib/sse)
[![codecov](https://codecov.io/gh/gin-contrib/sse/branch/master/graph/badge.svg)](https://codecov.io/gh/gin-contrib/sse)
[![Go Report Card](https://goreportcard.com/badge/github.com/gin-contrib/sse)](https://goreportcard.com/report/github.com/gin-contrib/sse)

Server-sent events (SSE) is a technology where a browser receives automatic updates from a server via HTTP connection. The Server-Sent Events EventSource API is [standardized as part of HTML5[1] by the W3C](http://www.w3.org/TR/2009/WD-eventsource-20091029/).

- [Read this great SSE introduction by the HTML5Rocks guys](http://www.html5rocks.com/en/tutorials/eventsource/basics/)
- [Browser support](http://caniuse.com/#feat=eventsource)

## Sample code

```go
import "github.com/gin-contrib/sse"

func httpHandler(w http.ResponseWriter, req *http.Request) {
	// data can be a primitive like a string, an integer or a float
	sse.Encode(w, sse.Event{
		Event: "message",
		Data:  "some data\nmore data",
	})

	// also a complex type, like a map, a struct or a slice
	sse.Encode(w, sse.Event{
		Id:    "124",
		Event: "message",
		Data: map[string]interface{}{
			"user":    "manu",
			"date":    time.Now().Unix(),
			"content": "hi!",
		},
	})
}
```
```
event: message
data: some data\\nmore data

id: 124
event: message
data: {"content":"hi!","date":1431540810,"user":"manu"}
 
```

## Content-Type

```go
fmt.Println(sse.ContentType)
```
```
text/event-stream
```

## Decoding support

There is a client-side implementation of SSE coming soon.
...

---
### Source: godirwalk

# godirwalk

`godirwalk` is a library for traversing a directory tree on a file
system.

[![GoDoc](https://godoc.org/github.com/karrick/godirwalk?status.svg)](https://godoc.org/github.com/karrick/godirwalk) [![Build Status](https://dev.azure.com/microsoft0235/microsoft/_apis/build/status/karrick.godirwalk?branchName=master)](https://dev.azure.com/microsoft0235/microsoft/_build/latest?definitionId=1&branchName=master)

In short, why do I use this library?

1. It's faster than `filepath.Walk`.
1. It's more correct on Windows than `filepath.Walk`.
1. It's more easy to use than `filepath.Walk`.
1. It's more flexible than `filepath.Walk`.

## Usage Example

Additional examples are provided in the `examples/` subdirectory.

This library will normalize the provided top level directory name
based on the os-specific path separator by calling `filepath.Clean` on
its first argument. However it always provides the pathname created by
using the correct os-specific path separator when invoking the
provided callback function.

```Go
    dirname := "some/directory/root"
    err := godirwalk.Walk(dirname, &godirwalk.Options{
        Callback: func(osPathname string, de *godirwalk.Dirent) error {
            // Following string operation is not most performant way
            // of doing this, but common enough to warrant a simple
            // example here:
            if strings.Contains(osPathname, ".git") {
                return godirwalk.SkipThis
            }
            fmt.Printf("%s %s\n", de.ModeType(), osPathname)
            return nil
        },
        Unsorted: true, // (optional) set true for faster yet non-deterministic enumeration (see godoc)
    })
```

This library not only provides functions for traversing a file system
directory tree, but also for obtaining a list of immediate descendants
of a particular directory, typically much more quickly than using
`os.ReadDir` or `os.ReadDirnames`.

## Description

Here's why I use `godirwalk` in preference to `filepath....

---
### Source: aurora

Changes
=======

---
16:05:02
Thursday, July 2, 2020

Change license from the WTFPL to the Unlicense due to pkg.go.dev restriction.

---
15:39:40
Wednesday, April 17, 2019

- Bright background and foreground colors
- 8-bit indexed colors `Index`, `BgIndex`
- 24 grayscale colors `Gray`, `BgGray`
- `Yellow` and `BgYellow` methods, mark Brow and BgBrown as deprecated
  Following specifications, correct name of the colors are yellow, but
  by historical reason they are called brown. Both, the `Yellow` and the
  `Brown` methods (including `Bg+`) represents the same colors. The Brown
  are leaved for backward compatibility until Go modules production release.
- Additional formats
  + `Faint` that is opposite to the `Bold`
  + `DoublyUnderline`
  + `Fraktur`
  + `Italic`
  + `Underline`
  + `SlowBlink` with `Blink` alias
  + `RapidBlink`
  + `Reverse` that is alias for the `Inverse`
  + `Conceal` with `Hidden` alias
  + `CrossedOut` with `StrikeThrough` alias
  + `Framed`
  + `Encircled`
  + `Overlined`
- Add AUTHORS.md file and change all copyright notices.
- `Reset` method to create clear value. `Reset` method that replaces
  `Bleach` method. The `Bleach` method was marked as deprecated.

---

14:25:49
Friday, August 18, 2017

- LICENSE.md changed to LICENSE
- fix email in README.md
- add "no warranty" to README.md
- set proper copyright date

---

16:59:28
Tuesday, November 8, 2016

- Rid out off sync.Pool
- Little optimizations (very little)
- Improved benchmarks

---
...

---
### Source: aurora

Aurora
======

[![go.dev reference](https://img.shields.io/badge/go.dev-reference-007d9c?logo=go&logoColor=white)](https://pkg.go.dev/github.com/logrusorgru/aurora?tab=doc)
[![Unlicense](https://img.shields.io/badge/license-unlicense-blue.svg)](http://unlicense.org/)
[![Build Status](https://travis-ci.org/logrusorgru/aurora.svg)](https://travis-ci.org/logrusorgru/aurora)
[![Coverage Status](https://coveralls.io/repos/logrusorgru/aurora/badge.svg?branch=master)](https://coveralls.io/r/logrusorgru/aurora?branch=master)
[![GoReportCard](https://goreportcard.com/badge/logrusorgru/aurora)](https://goreportcard.com/report/logrusorgru/aurora)
[![Gitter](https://img.shields.io/badge/chat-on_gitter-46bc99.svg?logo=data:image%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIGhlaWdodD0iMTQiIHdpZHRoPSIxNCI%2BPGcgZmlsbD0iI2ZmZiI%2BPHJlY3QgeD0iMCIgeT0iMyIgd2lkdGg9IjEiIGhlaWdodD0iNSIvPjxyZWN0IHg9IjIiIHk9IjQiIHdpZHRoPSIxIiBoZWlnaHQ9IjciLz48cmVjdCB4PSI0IiB5PSI0IiB3aWR0aD0iMSIgaGVpZ2h0PSI3Ii8%2BPHJlY3QgeD0iNiIgeT0iNCIgd2lkdGg9IjEiIGhlaWdodD0iNCIvPjwvZz48L3N2Zz4%3D&logoWidth=10)](https://gitter.im/logrusorgru/aurora)

Ultimate ANSI colors for Golang. The package supports Printf/Sprintf etc.


![aurora logo](https://github.com/logrusorgru/aurora/blob/master/gopher_aurora.png)

# TOC

- [Installation](#installation)
- [Usage](#usage)
  + [Simple](#simple)
  + [Printf](#printf)
  + [aurora.Sprintf](#aurorasprintf)
  + [Enable/Disable colors](#enabledisable-colors)
- [Chains](#chains)
- [Colorize](#colorize)
- [Grayscale](#grayscale)
- [8-bit colors](#8-bit-colors)
- [Supported Colors & Formats](#supported-colors--formats)
  + [All colors](#all-colors)
  + [Standard and bright colors](#standard-and-bright-colors)
  + [Formats are likely supported](#formats-are-likely-supported)
  + [Formats are likely unsupported](#formats-are-likely-unsupported)
- [Limitations](#limitations)
  + [Windows](#windows)
  + [TTY](#tty)
- [Licensing](#licensing)

# Installation

Get
...

---
### Source: go-urn

[![Build](https://img.shields.io/travis/leodido/go-urn/master.svg?style=for-the-badge)](https://travis-ci.org/leodido/go-urn) [![Coverage](https://img.shields.io/codecov/c/github/leodido/go-urn.svg?style=for-the-badge)](https://codecov.io/gh/leodido/go-urn) [![Documentation](https://img.shields.io/badge/godoc-reference-blue.svg?style=for-the-badge)](https://godoc.org/github.com/leodido/go-urn)

**A parser for URNs**.

> As seen on [RFC 2141](https://tools.ietf.org/html/rfc2141#ref-1).

[API documentation](https://godoc.org/github.com/leodido/go-urn).

## Installation

```
go get github.com/leodido/go-urn
```

## Performances

This implementation results to be really fast.

Usually below ½ microsecond on my machine<sup>[1](#mymachine)</sup>.

Notice it also performs, while parsing:

1. fine-grained and informative erroring
2. specific-string normalization

```
ok/00/urn:a:b______________________________________/-4      20000000      265 ns/op      182 B/op      6 allocs/op
ok/01/URN:foo:a123,456_____________________________/-4      30000000      296 ns/op      200 B/op      6 allocs/op
ok/02/urn:foo:a123%2c456___________________________/-4      20000000      331 ns/op      208 B/op      6 allocs/op
ok/03/urn:ietf:params:scim:schemas:core:2.0:User___/-4      20000000      430 ns/op      280 B/op      6 allocs/op
ok/04/urn:ietf:params:scim:schemas:extension:enterp/-4      20000000      411 ns/op      312 B/op      6 allocs/op
ok/05/urn:ietf:params:scim:schemas:extension:enterp/-4      20000000      472 ns/op      344 B/op      6 allocs/op
ok/06/urn:burnout:nss______________________________/-4      30000000      257 ns/op      192 B/op      6 allocs/op
ok/07/urn:abcdefghilmnopqrstuvzabcdefghilm:x_______/-4      20000000      375 ns/op      213 B/op      6 allocs/op
ok/08/urn:urnurnurn:urn____________________________/-4      30000000      265 ns/op      197 B/op      6 allocs/op
ok/09/urn:ciao:@!=%2c(xyz)+a,b.*@g=$_'_____________/-4      20000000      307 ns/op      248 ...

---
### Source: mysql

## Version 1.6 (2021-04-01)

Changes:

  - Migrate the CI service from travis-ci to GitHub Actions (#1176, #1183, #1190)
  - `NullTime` is deprecated (#960, #1144)
  - Reduce allocations when building SET command (#1111)
  - Performance improvement for time formatting (#1118)
  - Performance improvement for time parsing (#1098, #1113)

New Features:

  - Implement `driver.Validator` interface (#1106, #1174)
  - Support returning `uint64` from `Valuer` in `ConvertValue` (#1143)
  - Add `json.RawMessage` for converter and prepared statement (#1059)
  - Interpolate `json.RawMessage` as `string` (#1058)
  - Implements `CheckNamedValue` (#1090)

Bugfixes:

  - Stop rounding times (#1121, #1172)
  - Put zero filler into the SSL handshake packet (#1066)
  - Fix checking cancelled connections back into the connection pool (#1095)
  - Fix remove last 0 byte for mysql_old_password when password is empty (#1133)


## Version 1.5 (2020-01-07)

Changes:

  - Dropped support Go 1.9 and lower (#823, #829, #886, #1016, #1017)
  - Improve buffer handling (#890)
  - Document potentially insecure TLS configs (#901)
  - Use a double-buffering scheme to prevent data races (#943)
  - Pass uint64 values without converting them to string (#838, #955)
  - Update collations and make utf8mb4 default (#877, #1054)
  - Make NullTime compatible with sql.NullTime in Go 1.13+ (#995)
  - Removed CloudSQL support (#993, #1007)
  - Add Go Module support (#1003)

New Features:

  - Implement support of optional TLS (#900)
  - Check connection liveness (#934, #964, #997, #1048, #1051, #1052)
  - Implement Connector Interface (#941, #958, #1020, #1035)

Bugfixes:

  - Mark connections as bad on error during ping (#875)
  - Mark connections as bad on error during dial (#867)
  - Fix connection leak caused by rapid context cancellation (#1024)
  - Mark connections as bad on error during Conn.Prepare (#1030)


## Version 1.4.1 (2018-11-14)

Bugfixes:

 - Fix TIME format for binary columns (#818)
 - Fix han...

---
### Source: mysql

# Go-MySQL-Driver

A MySQL-Driver for Go's [database/sql](https://golang.org/pkg/database/sql/) package

![Go-MySQL-Driver logo](https://raw.github.com/wiki/go-sql-driver/mysql/gomysql_m.png "Golang Gopher holding the MySQL Dolphin")

---------------------------------------
  * [Features](#features)
  * [Requirements](#requirements)
  * [Installation](#installation)
  * [Usage](#usage)
    * [DSN (Data Source Name)](#dsn-data-source-name)
      * [Password](#password)
      * [Protocol](#protocol)
      * [Address](#address)
      * [Parameters](#parameters)
      * [Examples](#examples)
    * [Connection pool and timeouts](#connection-pool-and-timeouts)
    * [context.Context Support](#contextcontext-support)
    * [ColumnType Support](#columntype-support)
    * [LOAD DATA LOCAL INFILE support](#load-data-local-infile-support)
    * [time.Time support](#timetime-support)
    * [Unicode support](#unicode-support)
  * [Testing / Development](#testing--development)
  * [License](#license)

---------------------------------------

## Features
  * Lightweight and [fast](https://github.com/go-sql-driver/sql-benchmark "golang MySQL-Driver performance")
  * Native Go implementation. No C-bindings, just pure Go
  * Connections over TCP/IPv4, TCP/IPv6, Unix domain sockets or [custom protocols](https://godoc.org/github.com/go-sql-driver/mysql#DialFunc)
  * Automatic handling of broken connections
  * Automatic Connection Pooling *(by database/sql package)*
  * Supports queries larger than 16MB
  * Full [`sql.RawBytes`](https://golang.org/pkg/database/sql/#RawBytes) support.
  * Intelligent `LONG DATA` handling in prepared statements
  * Secure `LOAD DATA LOCAL INFILE` support with file allowlisting and `io.Reader` support
  * Optional `time.Time` parsing
  * Optional placeholder interpolation

## Requirements
  * Go 1.10 or higher. We aim to support the 3 latest versions of Go.
  * MySQL (4.1+), MariaDB, Percona Server, Google CloudSQL or Sphinx (2.2.3+)

--------------------...

---
### Source: go-json

# go-json

![Go](https://github.com/goccy/go-json/workflows/Go/badge.svg)
[![GoDoc](https://godoc.org/github.com/goccy/go-json?status.svg)](https://pkg.go.dev/github.com/goccy/go-json?tab=doc)
[![codecov](https://codecov.io/gh/goccy/go-json/branch/master/graph/badge.svg)](https://codecov.io/gh/goccy/go-json)

Fast JSON encoder/decoder compatible with encoding/json for Go

<img width="400px" src="https://user-images.githubusercontent.com/209884/92572337-42b42900-f2bf-11ea-973a-c74a359553a5.png"></img>

# Roadmap

```
* version ( expected release date )

* v0.9.0
 |
 | while maintaining compatibility with encoding/json, we will add convenient APIs
 |
 v
* v1.0.0
```

We are accepting requests for features that will be implemented between v0.9.0 and v.1.0.0.
If you have the API you need, please submit your issue [here](https://github.com/goccy/go-json/issues).

# Features

- Drop-in replacement of `encoding/json`
- Fast ( See [Benchmark section](https://github.com/goccy/go-json#benchmarks) )
- Flexible customization with options
- Coloring the encoded string
- Can propagate context.Context to `MarshalJSON` or `UnmarshalJSON`
- Can dynamically filter the fields of the structure type-safely

# Installation

```
go get github.com/goccy/go-json
```

# How to use

Replace import statement from `encoding/json` to `github.com/goccy/go-json`

```
-import "encoding/json"
+import "github.com/goccy/go-json"
```

# JSON library comparison

|  name  |  encoder | decoder | compatible with `encoding/json` |
| :----: | :------: | :-----: | :-----------------------------: |
| encoding/json |  yes | yes | N/A |
| [json-iterator/go](https://github.com/json-iterator/go) | yes | yes | partial |
| [easyjson](https://github.com/mailru/easyjson) | yes | yes |  no |
| [gojay](https://github.com/francoispqt/gojay) | yes | yes |  no |
| [segmentio/encoding/json](https://github.com/segmentio/encoding/tree/master/json) | yes | yes | partial |
| [jettison](https://github.com/wI2L/jettison) | yes | ...

---
### Source: sizedwaitgroup

# SizedWaitGroup

[![GoDoc](https://godoc.org/github.com/remeh/sizedwaitgroup?status.svg)](https://godoc.org/github.com/remeh/sizedwaitgroup)

`SizedWaitGroup` has the same role and API as `sync.WaitGroup` but it adds a limit of the amount of goroutines started concurrently.

`SizedWaitGroup` adds the feature of limiting the maximum number of concurrently started routines. It could for example be used to start multiples routines querying a database but without sending too much queries in order to not overload the given database.

# Example

```
package main

import (
        "fmt"
        "math/rand"
        "time"

        "github.com/remeh/sizedwaitgroup"
)

func main() {
        rand.Seed(time.Now().UnixNano())

        // Typical use-case:
        // 50 queries must be executed as quick as possible
        // but without overloading the database, so only
        // 8 routines should be started concurrently.
        swg := sizedwaitgroup.New(8)
        for i := 0; i < 50; i++ {
                swg.Add()
                go func(i int) {
                        defer swg.Done()
                        query(i)
                }(i)
        }

        swg.Wait()
}

func query(i int) {
        fmt.Println(i)
        ms := i + 500 + rand.Intn(500)
        time.Sleep(time.Duration(ms) * time.Millisecond)
}
```

# License

MIT

# Copyright

Rémy Mathieu © 2016
...

---
### Source: codec

# Package Documentation for github.com/ugorji/go/codec

Package codec provides a High Performance, Feature-Rich Idiomatic Go 1.4+
codec/encoding library for binc, msgpack, cbor, json.

Supported Serialization formats are:

  - msgpack: https://github.com/msgpack/msgpack
  - binc:    http://github.com/ugorji/binc
  - cbor:    http://cbor.io http://tools.ietf.org/html/rfc7049
  - json:    http://json.org http://tools.ietf.org/html/rfc7159
  - simple:

This package will carefully use 'package unsafe' for performance reasons in
specific places. You can build without unsafe use by passing the safe or
appengine tag i.e. 'go install -tags=codec.safe ...'.

This library works with both the standard `gc` and the `gccgo` compilers.

For detailed usage information, read the primer at
http://ugorji.net/blog/go-codec-primer .

The idiomatic Go support is as seen in other encoding packages in the
standard library (ie json, xml, gob, etc).

Rich Feature Set includes:

  - Simple but extremely powerful and feature-rich API
  - Support for go 1.4 and above, while selectively using newer APIs for later releases
  - Excellent code coverage ( > 90% )
  - Very High Performance.
    Our extensive benchmarks show us outperforming Gob, Json, Bson, etc by 2-4X.
  - Careful selected use of 'unsafe' for targeted performance gains.
  - 100% safe mode supported, where 'unsafe' is not used at all.
  - Lock-free (sans mutex) concurrency for scaling to 100's of cores
  - In-place updates during decode, with option to zero value in maps and slices prior to decode
  - Coerce types where appropriate
    e.g. decode an int in the stream into a float, decode numbers from formatted strings, etc
  - Corner Cases:
    Overflows, nil maps/slices, nil values in streams are handled correctly
  - Standard field renaming via tags
  - Support for omitting empty fields during an encoding
  - Encoding from any value and decoding into pointer to any value
    (struct, slice, map, primitives, pointers, interface{},...

---
### Source: gin

List of all the awesome people working to make Gin the best Web Framework in Go.

## gin 1.x series authors

**Gin Core Team:** Bo-Yi Wu (@appleboy), 田欧 (@thinkerou), Javier Provecho (@javierprovecho)

## gin 0.x series authors

**Maintainers:** Manu Martinez-Almeida (@manucorporat), Javier Provecho (@javierprovecho)

People and companies, who have contributed, in alphabetical order.

**@858806258 (杰哥)**
- Fix typo in example


**@achedeuzot (Klemen Sever)**
- Fix newline debug printing


**@adammck (Adam Mckaig)**
- Add MIT license


**@AlexanderChen1989 (Alexander)**
- Typos in README


**@alexanderdidenko (Aleksandr Didenko)**
- Add support multipart/form-data


**@alexandernyquist (Alexander Nyquist)**
- Using template.Must to fix multiple return issue
- ★ Added support for OPTIONS verb
- ★ Setting response headers before calling WriteHeader
- Improved documentation for model binding
- ★ Added Content.Redirect()
- ★ Added tons of Unit tests


**@austinheap (Austin Heap)**
- Added travis CI integration


**@andredublin (Andre Dublin)**
- Fix typo in comment


**@bredov (Ludwig Valda Vasquez)**
- Fix html templating in debug mode


**@bluele (Jun Kimura)**
- Fixes code examples in README


**@chad-russell**
- ★ Support for serializing gin.H into XML


**@dickeyxxx (Jeff Dickey)**
- Typos in README
- Add example about serving static files


**@donileo (Adonis)**
- Add NoMethod handler


**@dutchcoders (DutchCoders)**
- ★ Fix security bug that allows client to spoof ip
- Fix typo. r.HTMLTemplates -> SetHTMLTemplate


**@el3ctro- (Joshua Loper)**
- Fix typo in example


**@ethankan (Ethan Kan)**
- Unsigned integers in binding


**(Evgeny Persienko)**
- Validate sub structures


**@frankbille (Frank Bille)**
- Add support for HTTP Realm Auth


**@fmd (Fareed Dudhia)**
- Fix typo. SetHTTPTemplate -> SetHTMLTemplate


**@ironiridis (Christopher Harrington)**
- Remove old reference


**@jammie-stackhouse (Jamie Stackhouse)**
- Add more shortcuts for router methods


**@j...

---
### Source: gin


# Benchmark System

**VM HOST:** Travis
**Machine:** Ubuntu 16.04.6 LTS x64
**Date:** May 04th, 2020
**Version:** Gin v1.6.3
**Go Version:** 1.14.2 linux/amd64
**Source:** [Go HTTP Router Benchmark](https://github.com/gin-gonic/go-http-routing-benchmark)
**Result:** [See the gist](https://gist.github.com/appleboy/b5f2ecfaf50824ae9c64dcfb9165ae5e) or [Travis result](https://travis-ci.org/github/gin-gonic/go-http-routing-benchmark/jobs/682947061)

## Static Routes: 157

```sh
Gin: 34936 Bytes

HttpServeMux: 14512 Bytes
Ace: 30680 Bytes
Aero: 34536 Bytes
Bear: 30456 Bytes
Beego: 98456 Bytes
Bone: 40224 Bytes
Chi: 83608 Bytes
Denco: 10216 Bytes
Echo: 80328 Bytes
GocraftWeb: 55288 Bytes
Goji: 29744 Bytes
Gojiv2: 105840 Bytes
GoJsonRest: 137496 Bytes
GoRestful: 816936 Bytes
GorillaMux: 585632 Bytes
GowwwRouter: 24968 Bytes
HttpRouter: 21712 Bytes
HttpTreeMux: 73448 Bytes
Kocha: 115472 Bytes
LARS: 30640 Bytes
Macaron: 38592 Bytes
Martini: 310864 Bytes
Pat: 19696 Bytes
Possum: 89920 Bytes
R2router: 23712 Bytes
Rivet: 24608 Bytes
Tango: 28264 Bytes
TigerTonic: 78768 Bytes
Traffic: 538976 Bytes
Vulcan: 369960 Bytes
```

## GithubAPI Routes: 203

```sh
Gin: 58512 Bytes

Ace: 48688 Bytes
Aero: 318568 Bytes
Bear: 84248 Bytes
Beego: 150936 Bytes
Bone: 100976 Bytes
Chi: 95112 Bytes
Denco: 36736 Bytes
Echo: 100296 Bytes
GocraftWeb: 95432 Bytes
Goji: 49680 Bytes
Gojiv2: 104704 Bytes
GoJsonRest: 141976 Bytes
GoRestful: 1241656 Bytes
GorillaMux: 1322784 Bytes
GowwwRouter: 80008 Bytes
HttpRouter: 37144 Bytes
HttpTreeMux: 78800 Bytes
Kocha: 785120 Bytes
LARS: 48600 Bytes
Macaron: 92784 Bytes
Martini: 485264 Bytes
Pat: 21200 Bytes
Possum: 85312 Bytes
R2router: 47104 Bytes
Rivet: 42840 Bytes
Tango: 54840 Bytes
TigerTonic: 95264 Bytes
Traffic: 921744 Bytes
Vulcan: 425992 Bytes
```

## GPlusAPI Routes: 13

```sh
Gin: 4384 Bytes

Ace: 3712 Bytes
Aero: 26056 Bytes
Bear: 7112 Bytes
Beego: 10272 Bytes
Bone: 6688 Bytes
Chi: 8024 Bytes
Denco: 3264 Bytes
Echo: 9688 Bytes
GocraftWeb: 7496 Bytes
Go...

---
### Source: gin

# Gin ChangeLog

## Gin v1.7.7

### BUGFIXES

* Fixed X-Forwarded-For unsafe handling of CVE-2020-28483 [#2844](https://github.com/gin-gonic/gin/pull/2844), closed issue [#2862](https://github.com/gin-gonic/gin/issues/2862).
* Tree: updated the code logic for `latestNode` [#2897](https://github.com/gin-gonic/gin/pull/2897), closed issue [#2894](https://github.com/gin-gonic/gin/issues/2894) [#2878](https://github.com/gin-gonic/gin/issues/2878).
* Tree: fixed the misplacement of adding slashes [#2847](https://github.com/gin-gonic/gin/pull/2847), closed issue [#2843](https://github.com/gin-gonic/gin/issues/2843).
* Tree: fixed tsr with mixed static and wildcard paths [#2924](https://github.com/gin-gonic/gin/pull/2924), closed issue [#2918](https://github.com/gin-gonic/gin/issues/2918).

### ENHANCEMENTS

* TrustedProxies: make it backward-compatible [#2887](https://github.com/gin-gonic/gin/pull/2887), closed issue [#2819](https://github.com/gin-gonic/gin/issues/2819).
* TrustedPlatform: provide custom options for another CDN services [#2906](https://github.com/gin-gonic/gin/pull/2906).

### DOCS

* NoMethod: added usage annotation ([#2832](https://github.com/gin-gonic/gin/pull/2832#issuecomment-929954463)).

## Gin v1.7.6

### BUGFIXES

* bump new release to fix v1.7.5 release error by using v1.7.4 codes.

## Gin v1.7.4

### BUGFIXES

* bump new release to fix checksum mismatch

## Gin v1.7.3

### BUGFIXES

* fix level 1 router match [#2767](https://github.com/gin-gonic/gin/issues/2767), [#2796](https://github.com/gin-gonic/gin/issues/2796)

## Gin v1.7.2

### BUGFIXES

* Fix conflict between param and exact path [#2706](https://github.com/gin-gonic/gin/issues/2706). Close issue [#2682](https://github.com/gin-gonic/gin/issues/2682) [#2696](https://github.com/gin-gonic/gin/issues/2696).

## Gin v1.7.1

### BUGFIXES

* fix: data race with trustedCIDRs from [#2674](https://github.com/gin-gonic/gin/issues/2674)([#2675](https://github.com/gin-gonic/gin/pull/2675))

## Gin v...

---
### Source: gin

# Gin Web Framework

<img align="right" width="159px" src="https://raw.githubusercontent.com/gin-gonic/logo/master/color.png">

[![Build Status](https://travis-ci.org/gin-gonic/gin.svg)](https://travis-ci.org/gin-gonic/gin)
[![codecov](https://codecov.io/gh/gin-gonic/gin/branch/master/graph/badge.svg)](https://codecov.io/gh/gin-gonic/gin)
[![Go Report Card](https://goreportcard.com/badge/github.com/gin-gonic/gin)](https://goreportcard.com/report/github.com/gin-gonic/gin)
[![GoDoc](https://pkg.go.dev/badge/github.com/gin-gonic/gin?status.svg)](https://pkg.go.dev/github.com/gin-gonic/gin?tab=doc)
[![Join the chat at https://gitter.im/gin-gonic/gin](https://badges.gitter.im/Join%20Chat.svg)](https://gitter.im/gin-gonic/gin?utm_source=badge&utm_medium=badge&utm_campaign=pr-badge&utm_content=badge)
[![Sourcegraph](https://sourcegraph.com/github.com/gin-gonic/gin/-/badge.svg)](https://sourcegraph.com/github.com/gin-gonic/gin?badge)
[![Open Source Helpers](https://www.codetriage.com/gin-gonic/gin/badges/users.svg)](https://www.codetriage.com/gin-gonic/gin)
[![Release](https://img.shields.io/github/release/gin-gonic/gin.svg?style=flat-square)](https://github.com/gin-gonic/gin/releases)
[![TODOs](https://badgen.net/https/api.tickgit.com/badgen/github.com/gin-gonic/gin)](https://www.tickgit.com/browse?repo=github.com/gin-gonic/gin)

Gin is a web framework written in Go (Golang). It features a martini-like API with performance that is up to 40 times faster thanks to [httprouter](https://github.com/julienschmidt/httprouter). If you need performance and good productivity, you will love Gin.


## Contents

- [Gin Web Framework](#gin-web-framework)
  - [Contents](#contents)
  - [Installation](#installation)
  - [Quick start](#quick-start)
  - [Benchmarks](#benchmarks)
  - [Gin v1. stable](#gin-v1-stable)
  - [Build with jsoniter](#build-with-jsoniter)
  - [API Examples](#api-examples)
    - [Using GET, POST, PUT, PATCH, DELETE and OPTIONS](#using-get-post-put-patch-delete-and-opti...

---
### Source: reflect2

# reflect2

[![Sourcegraph](https://sourcegraph.com/github.com/modern-go/reflect2/-/badge.svg)](https://sourcegraph.com/github.com/modern-go/reflect2?badge)
[![GoDoc](http://img.shields.io/badge/go-documentation-blue.svg?style=flat-square)](http://godoc.org/github.com/modern-go/reflect2)
[![Build Status](https://travis-ci.org/modern-go/reflect2.svg?branch=master)](https://travis-ci.org/modern-go/reflect2)
[![codecov](https://codecov.io/gh/modern-go/reflect2/branch/master/graph/badge.svg)](https://codecov.io/gh/modern-go/reflect2)
[![rcard](https://goreportcard.com/badge/github.com/modern-go/reflect2)](https://goreportcard.com/report/github.com/modern-go/reflect2)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://raw.githubusercontent.com/modern-go/reflect2/master/LICENSE)

reflect api that avoids runtime reflect.Value cost

* reflect get/set interface{}, with type checking
* reflect get/set unsafe.Pointer, without type checking
* `reflect2.TypeByName` works like `Class.forName` found in java

[json-iterator](https://github.com/json-iterator/go) use this package to save runtime dispatching cost.
This package is designed for low level libraries to optimize reflection performance.
General application should still use reflect standard library.

# reflect2.TypeByName

```go
// given package is github.com/your/awesome-package
type MyStruct struct {
	// ...
}

// will return the type
reflect2.TypeByName("awesome-package.MyStruct")
// however, if the type has not been used
// it will be eliminated by compiler, so we can not get it in runtime
```

# reflect2 get/set interface{}

```go
valType := reflect2.TypeOf(1)
i := 1
j := 10
valType.Set(&i, &j)
// i will be 10
```

to get set `type`, always use its pointer `*type`

# reflect2 get/set unsafe.Pointer

```go
valType := reflect2.TypeOf(1)
i := 1
j := 10
valType.UnsafeSet(unsafe.Pointer(&i), unsafe.Pointer(&j))
// i will be 10
```

to get set `type`, always use its pointer `*type`

# benchmark

...

---
### Source: logrus

# 1.8.1
Code quality:
  * move magefile in its own subdir/submodule to remove magefile dependency on logrus consumer
  * improve timestamp format documentation

Fixes:
  * fix race condition on logger hooks


# 1.8.0

Correct versioning number replacing v1.7.1.

# 1.7.1

Beware this release has introduced a new public API and its semver is therefore incorrect.

Code quality:
  * use go 1.15 in travis
  * use magefile as task runner

Fixes:
  * small fixes about new go 1.13 error formatting system
  * Fix for long time race condiction with mutating data hooks

Features:
  * build support for zos

# 1.7.0
Fixes:
  * the dependency toward a windows terminal library has been removed

Features:
  * a new buffer pool management API has been added
  * a set of `<LogLevel>Fn()` functions have been added

# 1.6.0
Fixes:
  * end of line cleanup
  * revert the entry concurrency bug fix whic leads to deadlock under some circumstances
  * update dependency on go-windows-terminal-sequences to fix a crash with go 1.14

Features:
  * add an option to the `TextFormatter` to completely disable fields quoting

# 1.5.0
Code quality:
  * add golangci linter run on travis

Fixes:
  * add mutex for hooks concurrent access on `Entry` data
  * caller function field for go1.14
  * fix build issue for gopherjs target

Feature:
  * add an hooks/writer sub-package whose goal is to split output on different stream depending on the trace level
  * add a `DisableHTMLEscape` option in the `JSONFormatter`
  * add `ForceQuote` and `PadLevelText` options in the `TextFormatter`

# 1.4.2
  * Fixes build break for plan9, nacl, solaris
# 1.4.1
This new release introduces:
  * Enhance TextFormatter to not print caller information when they are empty (#944)
  * Remove dependency on golang.org/x/crypto (#932, #943)

Fixes:
  * Fix Entry.WithContext method to return a copy of the initial entry (#941)

# 1.4.0
This new release introduces:
  * Add `DeferExitHandler`, similar to `RegisterExitHandler` but prepend...

---
### Source: logrus

# Logrus <img src="http://i.imgur.com/hTeVwmJ.png" width="40" height="40" alt=":walrus:" class="emoji" title=":walrus:"/> [![Build Status](https://travis-ci.org/sirupsen/logrus.svg?branch=master)](https://travis-ci.org/sirupsen/logrus) [![GoDoc](https://godoc.org/github.com/sirupsen/logrus?status.svg)](https://godoc.org/github.com/sirupsen/logrus)

Logrus is a structured logger for Go (golang), completely API compatible with
the standard library logger.

**Logrus is in maintenance-mode.** We will not be introducing new features. It's
simply too hard to do in a way that won't break many people's projects, which is
the last thing you want from your Logging library (again...).

This does not mean Logrus is dead. Logrus will continue to be maintained for
security, (backwards compatible) bug fixes, and performance (where we are
limited by the interface). 

I believe Logrus' biggest contribution is to have played a part in today's
widespread use of structured logging in Golang. There doesn't seem to be a
reason to do a major, breaking iteration into Logrus V2, since the fantastic Go
community has built those independently. Many fantastic alternatives have sprung
up. Logrus would look like those, had it been re-designed with what we know
about structured logging in Go today. Check out, for example,
[Zerolog][zerolog], [Zap][zap], and [Apex][apex].

[zerolog]: https://github.com/rs/zerolog
[zap]: https://github.com/uber-go/zap
[apex]: https://github.com/apex/log

**Seeing weird case-sensitive problems?** It's in the past been possible to
import Logrus as both upper- and lower-case. Due to the Go package environment,
this caused issues in the community and we needed a standard. Some environments
experienced problems with the upper-case variant, so the lower-case was decided.
Everything using `logrus` will need to use the lower-case:
`github.com/sirupsen/logrus`. Any package that isn't, should be changed.

To fix Glide, see [these
comments](https://github.com/sirupsen/logrus/...

---
### Source: go-retryablehttp

go-retryablehttp
================

[![Build Status](http://img.shields.io/travis/hashicorp/go-retryablehttp.svg?style=flat-square)][travis]
[![Go Documentation](http://img.shields.io/badge/go-documentation-blue.svg?style=flat-square)][godocs]

[travis]: http://travis-ci.org/hashicorp/go-retryablehttp
[godocs]: http://godoc.org/github.com/hashicorp/go-retryablehttp

The `retryablehttp` package provides a familiar HTTP client interface with
automatic retries and exponential backoff. It is a thin wrapper over the
standard `net/http` client library and exposes nearly the same public API. This
makes `retryablehttp` very easy to drop into existing programs.

`retryablehttp` performs automatic retries under certain conditions. Mainly, if
an error is returned by the client (connection errors, etc.), or if a 500-range
response code is received (except 501), then a retry is invoked after a wait
period.  Otherwise, the response is returned and left to the caller to
interpret.

The main difference from `net/http` is that requests which take a request body
(POST/PUT et. al) can have the body provided in a number of ways (some more or
less efficient) that allow "rewinding" the request body if the initial request
fails so that the full request can be attempted again. See the
[godoc](http://godoc.org/github.com/hashicorp/go-retryablehttp) for more
details.

Version 0.6.0 and before are compatible with Go prior to 1.12. From 0.6.1 onward, Go 1.12+ is required.
From 0.6.7 onward, Go 1.13+ is required.

Example Use
===========

Using this library should look almost identical to what you would do with
`net/http`. The most simple example of a GET request is shown below:

```go
resp, err := retryablehttp.Get("/foo")
if err != nil {
    panic(err)
}
```

The returned response object is an `*http.Response`, the same thing you would
usually get from `net/http`. Had the request failed one or more times, the above
call would block and retry with exponential backoff.

## Retrying cases that fa...

---
### Source: errors

# errors [![Travis-CI](https://travis-ci.org/pkg/errors.svg)](https://travis-ci.org/pkg/errors) [![AppVeyor](https://ci.appveyor.com/api/projects/status/b98mptawhudj53ep/branch/master?svg=true)](https://ci.appveyor.com/project/davecheney/errors/branch/master) [![GoDoc](https://godoc.org/github.com/pkg/errors?status.svg)](http://godoc.org/github.com/pkg/errors) [![Report card](https://goreportcard.com/badge/github.com/pkg/errors)](https://goreportcard.com/report/github.com/pkg/errors) [![Sourcegraph](https://sourcegraph.com/github.com/pkg/errors/-/badge.svg)](https://sourcegraph.com/github.com/pkg/errors?badge)

Package errors provides simple error handling primitives.

`go get github.com/pkg/errors`

The traditional error handling idiom in Go is roughly akin to
```go
if err != nil {
        return err
}
```
which applied recursively up the call stack results in error reports without context or debugging information. The errors package allows programmers to add context to the failure path in their code in a way that does not destroy the original value of the error.

## Adding context to an error

The errors.Wrap function returns a new error that adds context to the original error. For example
```go
_, err := ioutil.ReadAll(r)
if err != nil {
        return errors.Wrap(err, "read failed")
}
```
## Retrieving the cause of an error

Using `errors.Wrap` constructs a stack of errors, adding context to the preceding error. Depending on the nature of the error it may be necessary to reverse the operation of errors.Wrap to retrieve the original error for inspection. Any error value which implements this interface can be inspected by `errors.Cause`.
```go
type causer interface {
        Cause() error
}
```
`errors.Cause` will recursively retrieve the topmost error which does not implement `causer`, which is assumed to be the original cause. For example:
```go
switch err := errors.Cause(err).(type) {
case *MyError:
        // handle specifically
default:
        // unknown err...

---
### Source: yaml.v3

# YAML support for the Go language

Introduction
------------

The yaml package enables Go programs to comfortably encode and decode YAML
values. It was developed within [Canonical](https://www.canonical.com) as
part of the [juju](https://juju.ubuntu.com) project, and is based on a
pure Go port of the well-known [libyaml](http://pyyaml.org/wiki/LibYAML)
C library to parse and generate YAML data quickly and reliably.

Compatibility
-------------

The yaml package supports most of YAML 1.2, but preserves some behavior
from 1.1 for backwards compatibility.

Specifically, as of v3 of the yaml package:

 - YAML 1.1 bools (_yes/no, on/off_) are supported as long as they are being
   decoded into a typed bool value. Otherwise they behave as a string. Booleans
   in YAML 1.2 are _true/false_ only.
 - Octals encode and decode as _0777_ per YAML 1.1, rather than _0o777_
   as specified in YAML 1.2, because most parsers still use the old format.
   Octals in the  _0o777_ format are supported though, so new files work.
 - Does not support base-60 floats. These are gone from YAML 1.2, and were
   actually never supported by this package as it's clearly a poor choice.

and offers backwards
compatibility with YAML 1.1 in some cases.
1.2, including support for
anchors, tags, map merging, etc. Multi-document unmarshalling is not yet
implemented, and base-60 floats from YAML 1.1 are purposefully not
supported since they're a poor design and are gone in YAML 1.2.

Installation and usage
----------------------

The import path for the package is *gopkg.in/yaml.v3*.

To install it, run:

    go get gopkg.in/yaml.v3

API documentation
-----------------

If opened in a browser, the import path itself leads to the API documentation:

  - [https://gopkg.in/yaml.v3](https://gopkg.in/yaml.v3)

API stability
-------------

The package API for yaml v3 will remain stable as described in [gopkg.in](https://gopkg.in).


License
-------

The yaml package is licensed under the MIT and Apache License...

---
### Source: yaml.v2

# YAML support for the Go language

Introduction
------------

The yaml package enables Go programs to comfortably encode and decode YAML
values. It was developed within [Canonical](https://www.canonical.com) as
part of the [juju](https://juju.ubuntu.com) project, and is based on a
pure Go port of the well-known [libyaml](http://pyyaml.org/wiki/LibYAML)
C library to parse and generate YAML data quickly and reliably.

Compatibility
-------------

The yaml package supports most of YAML 1.1 and 1.2, including support for
anchors, tags, map merging, etc. Multi-document unmarshalling is not yet
implemented, and base-60 floats from YAML 1.1 are purposefully not
supported since they're a poor design and are gone in YAML 1.2.

Installation and usage
----------------------

The import path for the package is *gopkg.in/yaml.v2*.

To install it, run:

    go get gopkg.in/yaml.v2

API documentation
-----------------

If opened in a browser, the import path itself leads to the API documentation:

  * [https://gopkg.in/yaml.v2](https://gopkg.in/yaml.v2)

API stability
-------------

The package API for yaml v2 will remain stable as described in [gopkg.in](https://gopkg.in).


License
-------

The yaml package is licensed under the Apache License 2.0. Please see the LICENSE file for details.


Example
-------

```Go
package main

import (
        "fmt"
        "log"

        "gopkg.in/yaml.v2"
)

var data = `
a: Easy!
b:
  c: 2
  d: [3, 4]
`

// Note: struct fields must be public in order for unmarshal to
// correctly populate the data.
type T struct {
        A string
        B struct {
                RenamedC int   `yaml:"c"`
                D        []int `yaml:",flow"`
        }
}

func main() {
        t := T{}
    
        err := yaml.Unmarshal([]byte(data), &t)
        if err != nil {
                log.Fatalf("error: %v", err)
        }
        fmt.Printf("--- t:\n%v\n\n", t)
    
        d, err := yaml.Marshal(&t)
        if err != nil {
                log.Fatalf("erro...

---
### Source: xorm

# xorm

[English](https://gitea.com/xorm/xorm/src/branch/master/README.md)

xorm 是一个简单而强大的Go语言ORM库. 通过它可以使数据库操作非常简便。

[![Build Status](https://drone.gitea.com/api/badges/xorm/xorm/status.svg)](https://drone.gitea.com/xorm/xorm) [![](http://gocover.io/_badge/xorm.io/xorm)](https://gocover.io/xorm.io/xorm) [![](https://goreportcard.com/badge/xorm.io/xorm)](https://goreportcard.com/report/xorm.io/xorm) [![Join the chat at https://img.shields.io/discord/323460943201959939.svg](https://img.shields.io/discord/323460943201959939.svg)](https://discord.gg/HuR2CF3)

## Notice

v1.0.0 相对于 v0.8.2 有以下不兼容的变更：

- 移除了部分不符合Go语言命名的函数，如 `Id`, `Sql`，请使用 `ID`, `SQL` 替代。
- 删除了对 `xorm.io/core` 的依赖。大部分代码迁移到了 `xorm.io/xorm/core`, `xorm.io/xorm/names`, `xorm.io/xorm/schemas` 等等几个包中.
- 重命名了几个结构体，如： `core.IMapper` -> `names.Mapper`, `core.ILogger` -> `log.Logger`.

## 特性

* 支持 Struct 和数据库表之间的灵活映射，并支持自动同步
* 事务支持
* 同时支持原始SQL语句和ORM操作的混合执行
* 使用连写来简化调用
* 支持使用ID, In, Where, Limit, Join, Having, Table, SQL, Cols等函数和结构体等方式作为条件
* 支持级联加载Struct
* Schema支持（仅Postgres）
* 支持缓存
* 通过 [xorm.io/reverse](https://xorm.io/reverse) 支持根据数据库自动生成 xorm 结构体
* 支持记录版本（即乐观锁）
* 通过 [xorm.io/builder](https://xorm.io/builder) 内置 SQL Builder 支持
* 上下文缓存支持
* 支持日志上下文

## 驱动支持

目前支持的Go数据库驱动和对应的数据库如下：

* [Mysql5.*](https://github.com/mysql/mysql-server/tree/5.7) / [Mysql8.*](https://github.com/mysql/mysql-server) / [Mariadb](https://github.com/MariaDB/server) / [Tidb](https://github.com/pingcap/tidb)
  - [github.com/go-sql-driver/mysql](https://github.com/go-sql-driver/mysql)
  - [github.com/ziutek/mymysql/godrv](https://github.com/ziutek/mymysql/godrv)

* [Postgres](https://github.com/postgres/postgres) / [Cockroach](https://github.com/cockroachdb/cockroach)
  - [github.com/lib/pq](https://github.com/lib/pq)
  - [github.com/jackc/pgx](https://github.com/jackc/pgx)

* [SQLite](https://sqlite.org)
  - [github.com/mattn/go-sqlite3](https://github.com/mattn/go-sqlite3)
  - [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) (Windows试验...

---
### Source: xorm

# Changelog

This changelog goes through all the changes that have been made in each release
without substantial changes to our git log.

## [1.3.2](https://gitea.com/xorm/xorm/releases/tag/1.3.2) - 2022-09-03

* BUGFIXES
  * Change schemas.Column to use int64 (#2160)
* MISC
  * Prevent Sync failure with non-regular indexes on Postgres (#2174)

## [1.3.1](https://gitea.com/xorm/xorm/releases/tag/1.3.1) - 2022-06-03

* BREAKING
  * Refactor orderby and support arguments (#2150)
  * return a clear error for set TEXT type as compare condition (#2062)
* BUGFIXES
  * Fix oid index for postgres (#2154)
  * Add ORDER BY SEQ_IN_INDEX to MySQL GetIndexes to Fix IndexTests (#2152)
  * some improvement (#2136)
* ENHANCEMENTS
  * Add interface to allow structs to provide specific index information (#2137)
  * MySQL/MariaDB: return max length for text columns (#2133)
  * PostgreSQL: enable comment on column (#2131)
* TESTING
  * Add test for find date (#2121)

## [1.3.0](https://gitea.com/xorm/xorm/releases/tag/1.3.0) - 2022-04-14

* BREAKING
  * New Prepare useage (#2061)
  * Make Get and Rows.Scan accept multiple parameters (#2029)
  * Drop sync function and rename sync2 to sync (#2018)
* FEATURES
  * Add dameng support (#2007)
* BUGFIXES
  * bugfix :Oid It's a special index. You can't put it in (#2105)
  * Fix new-lined query execution in master DB node. (#2066)
  * Fix bug of Rows (#2048)
  * Fix bug (#2046)
  * fix panic when `Iterate()` fails (#2040)
  * fix panic when convert sql and args with nil time.Time pointer (#2038)
* ENHANCEMENTS
  * Fix to add session.statement.IsForUpdate check in Session.queryRows() (#2064)
  * Expose ScanString / ScanInterface and etc (#2039)
* TESTING
  * Add test for mysql tls (#2049)
* BUILD
  * Upgrade dependencies modules (#2078)
* MISC
  * Fix oracle keyword AS (#2109)
  * Some performance optimization for get (#2043)

## [1.2.2](https://gitea.com/xorm/xorm/releases/tag/1.2.2) - 2021-08-11

* MISC
  * Move convert back to xorm.io/xorm/co...

---
### Source: xorm

# xorm

[中文](https://gitea.com/xorm/xorm/src/branch/master/README_CN.md)

Xorm is a simple and powerful ORM for Go.

[![Build Status](https://drone.gitea.com/api/badges/xorm/xorm/status.svg)](https://drone.gitea.com/xorm/xorm) [![](http://gocover.io/_badge/xorm.io/xorm)](https://gocover.io/xorm.io/xorm) [![](https://goreportcard.com/badge/xorm.io/xorm)](https://goreportcard.com/report/xorm.io/xorm) [![Join the chat at https://img.shields.io/discord/323460943201959939.svg](https://img.shields.io/discord/323460943201959939.svg)](https://discord.gg/HuR2CF3)

## Notice

v1.0.0 has some break changes from v0.8.2.

- Removed some non gonic function name `Id`, `Sql`, please use `ID`, `SQL` instead.
- Removed the dependent from `xorm.io/core` and moved the codes to `xorm.io/xorm/core`, `xorm.io/xorm/names`, `xorm.io/xorm/schemas` and others.
- Renamed some interface names. i.e. `core.IMapper` -> `names.Mapper`, `core.ILogger` -> `log.Logger`.

## Features

* Struct <-> Table Mapping Support
* Chainable APIs
* Transaction Support
* Both ORM and raw SQL operation Support
* Sync database schema Support
* Query Cache speed up
* Database Reverse support via [xorm.io/reverse](https://xorm.io/reverse)
* Simple cascade loading support
* Optimistic Locking support
* SQL Builder support via [xorm.io/builder](https://xorm.io/builder)
* Automatical Read/Write seperatelly
* Postgres schema support
* Context Cache support
* Support log/SQLLog context

## Drivers Support

Drivers for Go's sql package which currently support database/sql includes:

* [Mysql5.*](https://github.com/mysql/mysql-server/tree/5.7) / [Mysql8.*](https://github.com/mysql/mysql-server) / [Mariadb](https://github.com/MariaDB/server) / [Tidb](https://github.com/pingcap/tidb)
  - [github.com/go-sql-driver/mysql](https://github.com/go-sql-driver/mysql)
  - [github.com/ziutek/mymysql/godrv](https://github.com/ziutek/mymysql/godrv)

* [Postgres](https://github.com/postgres/postgres) / [Cockroach](https://github.com/cockro...

---
### Source: builder

# SQL builder

[![Build Status](https://drone.gitea.com/api/badges/xorm/builder/status.svg)](https://drone.gitea.com/xorm/builder) [![](http://gocover.io/_badge/xorm.io/builder)](http://gocover.io/xorm.io/builder)
[![](https://goreportcard.com/badge/xorm.io/builder)](https://goreportcard.com/report/xorm.io/builder)

Package builder is a lightweight and fast SQL builder for Go and XORM.

Make sure you have installed Go 1.8+ and then:

    go get xorm.io/builder

# Insert

```Go
sql, args, err := builder.Insert(Eq{"c": 1, "d": 2}).Into("table1").ToSQL()

// INSERT INTO table1 SELECT * FROM table2
sql, err := builder.Insert().Into("table1").Select().From("table2").ToBoundSQL()

// INSERT INTO table1 (a, b) SELECT b, c FROM table2
sql, err = builder.Insert("a, b").Into("table1").Select("b, c").From("table2").ToBoundSQL()
```

# Select

```Go
// Simple Query
sql, args, err := Select("c, d").From("table1").Where(Eq{"a": 1}).ToSQL()
// With join
sql, args, err = Select("c, d").From("table1").LeftJoin("table2", Eq{"table1.id": 1}.And(Lt{"table2.id": 3})).
		RightJoin("table3", "table2.id = table3.tid").Where(Eq{"a": 1}).ToSQL()
// From sub query
sql, args, err := Select("sub.id").From(Select("c").From("table1").Where(Eq{"a": 1}), "sub").Where(Eq{"b": 1}).ToSQL()
// From union query
sql, args, err = Select("sub.id").From(
	Select("id").From("table1").Where(Eq{"a": 1}).Union("all", Select("id").From("table1").Where(Eq{"a": 2})),"sub").
	Where(Eq{"b": 1}).ToSQL()
// With order by
sql, args, err = Select("a", "b", "c").From("table1").Where(Eq{"f1": "v1", "f2": "v2"}).
		OrderBy("a ASC").ToSQL()
// With limit.
// Be careful! You should set up specific dialect for builder before performing a query with LIMIT
sql, args, err = Dialect(MYSQL).Select("a", "b", "c").From("table1").OrderBy("a ASC").
		Limit(5, 10).ToSQL()
```

# Update

```Go
sql, args, err := Update(Eq{"a": 2}).From("table1").Where(Eq{"a": 1}).ToSQL()
```

# Delete

```Go
sql, args, err := Delete(Eq{"a": 1}).From("tab...

---
### Source: unix

# Building `sys/unix`

The sys/unix package provides access to the raw system call interface of the
underlying operating system. See: https://godoc.org/golang.org/x/sys/unix

Porting Go to a new architecture/OS combination or adding syscalls, types, or
constants to an existing architecture/OS pair requires some manual effort;
however, there are tools that automate much of the process.

## Build Systems

There are currently two ways we generate the necessary files. We are currently
migrating the build system to use containers so the builds are reproducible.
This is being done on an OS-by-OS basis. Please update this documentation as
components of the build system change.

### Old Build System (currently for `GOOS != "linux"`)

The old build system generates the Go files based on the C header files
present on your system. This means that files
for a given GOOS/GOARCH pair must be generated on a system with that OS and
architecture. This also means that the generated code can differ from system
to system, based on differences in the header files.

To avoid this, if you are using the old build system, only generate the Go
files on an installation with unmodified header files. It is also important to
keep track of which version of the OS the files were generated from (ex.
Darwin 14 vs Darwin 15). This makes it easier to track the progress of changes
and have each OS upgrade correspond to a single change.

To build the files for your current OS and architecture, make sure GOOS and
GOARCH are set correctly and run `mkall.sh`. This will generate the files for
your specific system. Running `mkall.sh -n` shows the commands that will be run.

Requirements: bash, go

### New Build System (currently for `GOOS == "linux"`)

The new build system uses a Docker container to generate the go files directly
from source checkouts of the kernel and various system libraries. This means
that on any platform that supports Docker, all the files using the new build
system can be generated at ...

---
### Source: token_handler

# OAuth 2.0 Token Introspection

## Endpoint
```http
POST /identity/oauth2/token/introspect

```

---

## Required Headers
| Key             | Value                              | Description                                     |
| :-------------- | :----------------------------------| :-----------------------------------------------|
| Content-Type    | application/x-www-form-urlencoded  | Indicates that the request body is URL-encoded. |
| Date            | Tue, 03 Dec 2024 19:38:16 GMT      | The date and time the request was made.         |
| Content-Length  | [Content-Length]                   | The length of the request body in bytes.        |

---

## Request Body
| Field        | Type       | Required  | Description                           |
| :------------|:-----------|:----------|:--------------------------------------|
| `token`      | `string`   | Yes       | The requested token to introspect.    |

---

## Example Request
*Note:* The client must have the `tokens:introspect` scope for this request.

#### Example request for confidential clients:
```http
POST /identity/oauth2/token/introspect HTTP/1.1
Authorization: Basic dGVzdGNsaWVudDpzZWNyZXQ
Content-Type: application/x-www-form-urlencoded

token=1FF3ZcYmriDTmziexguayay90HCgHJYR2UUGNcEwvC0
```

#### Example request for public clients:
```http
POST /identity/oauth2/token/introspect HTTP/1.1
Authorization: Bearer dGVzdGNsaWVudDpzZWNyZXQ
Content-Type: application/x-www-form-urlencoded

token=1FF3ZcYmriDTmziexguayay90HCgHJYR2UUGNcEwvC0
```

---

## Responses

### Success Response
#### HTTP Status Code: `200 OK`
#### Response Body:
```json
{
    "active": true,
    "exp": "1744310667",
    "iat": "1744310067",
    "subject": "client-id",
    "iss": "vigilo-auth-server",
    "jti": "1FF3ZcYmriDTmziexguayay90HCgHJYR2UUGNcEwvC0"
}
```

### Success Response
#### HTTP Status Code: `200 OK`
#### Response Body:
```json
{
    "active": false,
}
```

*Note:* If the token in the request is valid, but is either expi...

---
### Source: Sql-Injection

# SQL Injection
  
An injection attack is a malicious code injected in the network which fetched all the information from the database to the attacker. This attack type is considered a major problem in web security. SQL Injection flaws are introduced when software developers create dynamic database queries that include user-supplied input.

Injections are amongst the oldest and most dangerous attacks aimed at web applications and can lead to data theft, data loss, loss of data integrity, denial of service, as well as full system compromise. The primary reason for injection vulnerabilities is usually insufficient user input validation.

## Impact

Injection is an attacker’s attempt to send data to an application in a way that will change the meaning of commands being sent to an interpreter. For example, the most common example is SQL injection, where an attacker sends “101 OR 1=1” instead of just “101”. When included in a SQL query, this data changes the meaning to return ALL records instead of just one. There are lots of interpreters in the typical web environment, such as SQL, LDAP, Operating System, XPath, XQuery, Expression Language, and many more. Anything with a “command interface” that combines data into a command is susceptible.

![sql-injection](https://user-images.githubusercontent.com/86349153/157223835-1f3b3d2f-df17-4478-ae96-cf812106a876.svg)

       
# Type of SQL Injection   
  
  SQL injections typically fall under three categories: In-band SQLi (Classic), Inferential SQLi (Blind) and Out-of-band SQLi. You can classify SQL injections types based on the methods they use to access backend data and their damage potential.
    
   SQL Injection can be classified into three major categories – In-band SQLi, Inferential SQLi and Out-of-band SQLi.  
 
 
 
   # 1. In-band SQL Injection (Classic SQL Injection)
   The attacker uses the same channel of communication to launch their attacks and to gather their results. In-band SQL Injection simplicity and efficien...

---
### Source: assets

# AWS MCP Server Infrastructure Cost Analysis Estimate Report

## Service Overview

AWS MCP Server Infrastructure is a fully managed solution for deploying Model Context Protocol servers using multiple AWS services. This project uses AWS ECS Fargate, Lambda, Cognito, CloudFront, and other AWS services to provide a scalable, secure MCP server deployment. This service follows a pay-as-you-go pricing model, making it cost-effective for various workloads.

## Pricing Model

This cost analysis estimate is based on the following pricing model:

- **ON DEMAND** pricing (pay-as-you-go) unless otherwise specified
- Standard service configurations without reserved capacity or savings plans
- No caching or optimization techniques applied

## Assumptions

- Average monthly usage with moderate traffic
- Deployment region is us-east-1
- Single MCP server deployed with Python sample weather implementation
- Moderate user authentication traffic through Cognito
- 1 TB monthly data transfer for CloudFront
- DynamoDB is used for token storage with on-demand capacity mode
- Two Availability Zones are used as configured in VPC stack
- NAT Gateway deployed for private subnet connectivity

## Limitations and Exclusions

- Custom domain and SSL certificate costs (optional in the stack)
- Data transfer between regions
- Development and maintenance costs
- Reserved capacity costs that might reduce pricing if committed
- Optional MCP server implementations beyond the sample weather server

## Cost Breakdown

### Unit Pricing Details

_Pricing verified as of August 2025 for us-east-1 region using AWS Pricing API via MCP server_

| Service                | Resource Type               | Unit                             | Price         | Free Tier                                                                                            |
| ---------------------- | --------------------------- | -------------------------------- | ------------- | ----------------------------------------------------...

---
### Source: assets

# AWS Cognito Integration with MCP Server

This document illustrates the technical architecture of AWS Cognito integration with MCP servers using OAuth 2.0 Protected Resource Metadata (RFC9728) and StreamableHTTP transport, implementing the 2025-06-18 MCP specification.

## OAuth 2.0 Protected Resource Flow

The complete Authorization flow proceeds as follows:

```mermaid
sequenceDiagram
    participant User as User-Agent (Browser)
    participant Client as Client
    participant MCP as MCP Server (Resource Server)
    participant AS as Authorization Server

    Note over Client,AS: Initial MCP request triggers OAuth flow
    Client->>MCP: MCP request without token
    MCP-->>Client: HTTP 401 Unauthorized with WWW-Authenticate header

    Note over Client: Extract resource_metadata URL from WWW-Authenticate
    Client->>MCP: Request Protected Resource Metadata
    MCP-->>Client: Return metadata

    Note over Client: Parse metadata and extract authorization server(s)<br/>Client determines AS to use
    Client->>AS: GET /.well-known/openid-configuration
    AS-->>Client: Authorization server metadata response

    Note over Client: Client uses pre-configured credentials<br/>(No dynamic client registration)

    Note over Client: Generate PKCE parameters<br/>Include resource parameter
    Client->>User: Open browser with authorization URL + code_challenge + resource
    User->>AS: Authorization request with resource parameter

    Note over AS: User authorizes
    AS->>User: Redirect to callback with authorization code
    User->>Client: Authorization code callback

    Client->>AS: Token request + code_verifier + resource
    AS-->>Client: Access token (+ refresh token)

    Client->>MCP: MCP request with access token
    MCP-->>Client: MCP response

    Note over Client,MCP: MCP communication continues with valid token
```

## Architecture Components

```mermaid
flowchart TD
    %% Client and User Agent
    User["User-Agent (Browser)"]
    Client["MCP Client"]

    ...

---
### Source: simpleidserver_SimpleIdServer

# Simpleidserver core

<img src="images/logo.svg" alt="SimpleIdServer" style="width:200px;"/>

[![Build status](https://ci.appveyor.com/api/projects/status/shtqlxhbda6gtdag?svg=true)](https://ci.appveyor.com/project/simpleidserver/simpleidserver)
[![Join the chat at https://app.gitter.im/#/room/#simpleidserver:gitter.im](https://badges.gitter.im/repo.svg)](https://app.gitter.im/#/room/#simpleidserver:gitter.im)

SimpleIdServer is an open source framework enabling the support of OPENID, OAUTH2.0, SCIM2.0, UMA2.0, FAPI and CIBA. It streamlines development, configuration and deployment of custom access control servers. 
Thanks to its modularity and extensibility, SimpleIdServer can be customized to the specific needs of your organization for authentication, authorization and more.

[Website](http://simpleidserver.com), [Documentation](https://simpleidserver.com/docs/intro) and [Demo](https://website.simpleidserver.com/master/clients).

## Packages

|                         			 						|																																								|																																								|
| --------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `SimpleIdServer.IdServer` 			 					| [![NuGet](https://img.shields.io/nuget/v/SimpleIdServer.IdServer.svg)](https://nuget.org/packages/SimpleIdServer.IdServer) 									| [![NuGet](https://img.shields.io/nuget/dt/SimpleIdServer.IdServer.svg)](https://nuget.org/packages/SimpleIdServer.IdServer)									|
| `SimpleIdServer.IdServer.Email` 			 				| [![NuGet](https://img.shields.io/nuget/v/SimpleIdServer.IdServer.Email.svg)](https://nuget.org/packages/SimpleIdServer.IdServer.Email) 						| [![NuGet](https://img.shields.io/nuget/dt/Si...

---
### Source: version-6.0.2

---
title: Consultancy
hide_table_of_contents: true
---

# Consultancy

If you are seeking consultancy regarding any aspect of the Identity Access Management field, please feel free to contact us via email at agentsimpleidserver@gmail.com.

We provide expertise in the following areas:

* We offer expertise in reviewing and enhancing authentication and authorization strategies.
* We provide advice and guidelines on architectural considerations, such as implementing identity provisioning and more.
* We assist financial enterprises in achieving compliance with both FAPI 1.0 and FAPI 2.0 standards.
* We provide assistance to public sectors, including government and hospitals, in developing trusted APIs that enable the issuance of valid credentials such as Covid Certificates, Driving Licenses, University Degrees, and more.

# Open source and free of charge

The support provided by SimpleIdServer is free of charge, and the source code is open source, licensed under the Apache-2 license.

When it comes to GIT, we kindly request that you take a moment to read the [code of conduct](https://github.com/simpleidserver/SimpleIdServer/blob/master/CONTRIBUTING.md) before initiating an issue.

[If you appreciate our project and wish to extend your support, you have the opportunity to sponsor it or make a donation.](https://github.com/sponsors/simpleidserver?o=esb)...

---
### Source: version-6.0.2

# Overview

import ClientCertificate from './images/clientcertificate.png';
import Architecture from '@site/static/img/architecture.svg'; 

:::warning

When attempting to authenticate with the Identity Provider or access the administration website, a prompt will appear, requesting user credentials. Please click the 'Cancel' button to proceed to the authentication screen. SimpleIdServer is configured by default to accept client certificates.

<div style={{textAlign:"center"}}>
    <img src={ClientCertificate} style={{width: 400}} />
</div>
:::

<Architecture />

SimpleIdServer is the first open-source project developed with .NET that comprehensively covers all aspects of an **Identity and Access Management** software

<table>
    <thead>
        <tr>
            <th>IAM aspects</th>
            <th>SimpleIdServer's features</th>
        </tr>
    </thead>
    <tbody>
        <tr><td rowspan="3"><b>Authentication</b></td><td>Supports multiple security protocols such as : <b>OPENID</b>, <b>SAML2.0</b> and <b>WS-Federation</b></td></tr>
        <tr><td>Configure one or more external identity providers, such as <b>Facebook</b>.</td></tr>
        <tr><td>Utilize various authentication methods such as <b>Mobile application</b>, <b>OTP Code</b>, <b>Email</b>, <b>SMS</b> and <b>Login & Password</b>.</td></tr>
        <tr><td><b>Authorization</b></td><td>Control the user's permissions in one or more applications using <b>Role-Based Access Control (RBAC)</b>.</td></tr>
        <tr><td rowspan="2"><b>User management</b></td><td>Configure one or more automatic identity provisioning workflows to fetch users automatically from <b>LDAP</b> and/or <b>SCIM 2.0</b> REST API.</td></tr>
        <tr><td>Configure one or more <b>manual identity provisioning workflows</b> that can be used by the end-user to create an account.</td></tr>
        <tr><td><b>Central user repository</b></td><td>Our SCIM 2.0 server can be used to store users and groups.</td></tr>
    </tbody>
</table>...

---
### Source: version-6.0.2

---
title: Comparison
hide_table_of_contents: true
---

:::info

The comparison table was written on Septembre 25, 2024.

:::


<table class="comparison-table w-full">
    <thead>
        <tr class="border-b border-gray-200">
            <th class="py-4 px-6 text-left text-gray-700 font-semibold w-1/3">Fonctionnalités</th>
            <th class="product-header py-4 px-6 w-1/5">SimpleIdServer</th>
            <th class="product-header py-4 px-6 w-1/5">Duende</th>
            <th class="product-header py-4 px-6 w-1/5">Openiddict</th>
        </tr>
    </thead>
    <tbody class="divide-y divide-gray-200">
        <tr>
            <td class="feature-cell py-4 px-6 text-gray-600">Langage</td>
            <td class="py-4 px-6 text-center">.NET</td>
            <td class="py-4 px-6 text-center">.NET</td>
            <td class="py-4 px-6 text-center">.NET</td>
        </tr>
        <tr>
            <td class="feature-cell py-4 px-6 text-gray-600">Open source</td>
            <td class="py-4 px-6 text-center">Apache 2.0</td>
            <td class="py-4 px-6 text-center text-blue-600 hover:underline">
                <a href="https://duendesoftware.com/license" target="_blank">Licence produit</a>
            </td>
            <td class="py-4 px-6 text-center">Apache 2.0</td>
        </tr>
        <tr>
            <td class="feature-cell py-4 px-6 text-gray-600">OAUTH2.0</td>
            <td class="py-4 px-6 text-center"><i class="fas fa-check-circle check-icon"></i></td>
            <td class="py-4 px-6 text-center"><i class="fas fa-check-circle check-icon"></i></td>
            <td class="py-4 px-6 text-center"><i class="fas fa-check-circle check-icon"></i></td>
        </tr>
        <tr>
            <td class="feature-cell py-4 px-6 text-gray-600">OPENID FAPI</td>
            <td class="py-4 px-6 text-center"><i class="fas fa-check-circle check-icon"></i></td>
            <td class="py-4 px-6 text-center"><i class="fas fa-check-circle partial-icon"></i></td>
            <td...

---
### Source: tutorial

# Delegation or Impersonation

There are situations in which a REST API needs to act on behalf of users or other clients.

A subject can act on behalf of another subject in two ways: either through impersonation or delegation.

**Impersonation** occurs when the subject in a token is indistinguishable from the original one. The recipient of the token will typically be unaware that impersonation is taking place.

In case of a **Delegation** , a token contains explicit information that one subject delegates its rights to another entity. The call chain is preserved using the `act` claim.

In this tutorial, we will implement the following delegation scenario. The `SecondAPI` REST API acts on behalf of the end-user.

```mermaid
graph LR;
    Website-->|Pass access token of the user|SecondAPI-->|Pass the impersonated access token|FirstAPI
```

1. The website calls a REST API to retrieve the list of shops.
2. The REST API uses the `urn:ietf:params:oauth:grant-type:token-exchange` grant type to receive an access token valid on the `shopApiOther` scope and acts on behalf of the authenticated user. This access token is used to access the second REST API.
3. The REST API receives the access token and checks its audience.

## 1. Define the first permission

1. Open the Identity Server website at [https://localhost:5002/master/clients](https://localhost:5002/master/clients).
2. Open the Scopes screen and click on the `Add scope` button.
3. Select `API value` and click on next.
4. Fill-in the form like this and click on the `Save` button to confirm the creation.

| Parameter   | Value   |
| ----------- | ------- |
| Name        | shopApi |
| Description | shopApi |

5. Navigate to the new scope, then select the `API Resources` tab and click on the `Add API resource` button.
6. Fill-in the form like this and click on the `Add` button to confirm the creation.

| Parameter   | Value   |
| ----------- | ------- |
| Name        | shopApi |
| Audience    | shopApi |
| Description | shop...

---
### Source: tutorial

# Openid FastFed 

The purpose of the OpenID FastFed standard is to simplify the administrative effort required to configure identity federation between a company's identity provider and a hosted application or application provider.

Let’s consider an example: imagine a user working for an employer called "Company.com." The user discovers a tool at "onlineservice.com" that helps them be more productive. To use the tool, the user creates a local account using their work email address, "user@company.com."

It is possible to use the work email address for authentication if a federation exists between the company’s identity provider and the application. However, configuring this federation can be time-consuming and complex, as it involves manual steps such as:
* Creating an OpenID client in the company's identity server.
* Updating and configuring the "onlineservice.com" website to use the newly created OpenID client.
* And more...

The OpenID FastFed standard simplifies this process, making it easier to establish federation between a hosted application and an identity provider. Once the federation is set up, the application can authenticate employees using Single Sign-On (SSO) via the company's Identity Server. Additionally, the application can receive user information from the company using provisioning protocols like SCIM.

:::warning

Currently, the SimpleIdServer project only supports identity provisioning via SCIM. Authentication protocols such as SAML are supported but not yet documented

:::

## SCIM Provisioning Workflow

In this tutorial, we will use the OpenID FastFed standard to establish identity provisioning via SCIM between the application provider and the identity server.

The workflow consists of the following steps, though it may vary depending on your use case:

1. A worker visits the application provider (https://application.com) and enters their work email address (user@company.com) to create a local account.

2. The application provider uses the em...

---
### Source: tutorial

# Openid Federation

The OpenID Federation specification was officially published by the OpenID Connect Working Group on May 31, 2024.

The objective of this new specification is to establish a trust relationship between the OpenID server and the relying parties. 
Therefore, the manual provisioning of the relying parties via a web portal or a dedicated REST API will no longer be needed.

There are several advantages to using OpenID Federation:

* Less human administration.
* Relying parties can manage their properties, such as the redirect_uri.
* Easily establish a trust relationship between the OpenID server and the relying party.

The OpenID Federation is already required by other technologies, such as the issuance of [Verifiable Credentials](https://openid.github.io/OpenID4VP/openid-4-verifiable-presentations-wg-draft.html#section-11.2).
In this context, the OpenID Federation is used to establish a trust relationship between an electronic wallet/verifier and a credential issuer.
Suppose both applications adhere to a known trust scheme, for example, `BSc chemistry degree`.
In that case, the electronic wallet will be able to call its federation API to determine if the credential issuer is indeed a member of the federation/trust scheme that it claims to be.

For more information about the interactions between the electronic wallet and the credential issuer, you can refer to the [official documentation](https://openid.github.io/OpenID4VP/openid-4-verifiable-presentations-wg-draft.html).

This specification takes all its concepts from the Public Key Infrastructure (PKI), but there are some differences between the two:

* The Public Key Infrastructure uses certificates, and the Certificate Authority is installed in the Trusted Root Certificate Authorities certificate store. It contains the root certificates of all CAs that Windows trusts.

* The OpenID Federation uses Entity Statements. Each entity involved in the trust chain has a REST API that exposes some operations...

---
### Source: tutorial

# Credential issuer

import VcQrCode from './images/vc-qr.png';
import WalletCredential from './images/wallet-credential.png';

A credential issuer is a protected REST API capable of issuing Verifiable Credentials.

The Digital Credentials Protocols (DPC) working group of the OPENID standard has authored a technical specification for developing Credential Issuers. For more information, please refer to the [official documentation](https://openid.net/specs/openid-4-verifiable-credential-issuance-1_0.html).

In this article, we will develop a REST API for a University capable of issuing University degrees to its students. The REST API adheres to the following technical specifications:

* Verifiable credentials are returned in the [ldp_vc](https://identity.foundation/claim-format-registry/#term:ldp-registry) format.
* The [did:key](https://w3c-ccg.github.io/did-method-key/) algorithm is utilized to transform the credential into a verifiable credential.

## 1. Configure a scope

If a `university_degree` scope is configured, then skip this step.

Utilize the administration UI to configure a new scope :

1. Open the IdentityServer website at [https://localhost:5002/master/clients](https://localhost:5002/master/clients).
2. On the Scopes screen, click on the `Add scope` button.
3. Select API value and click on next.
4. Fill-in the form like this and click on the Save button to confirm the creation.

| Parameter         | Value             |
| ----------------- | ----------------- |
| Name              | university_degree |
| Description       | University degree | 

## 2. Configure an application

Utilize the administration UI to configure a new OpenID client :

1. Open the IdentityServer website at https://localhost:5002/master/clients.
2. In the Clients screen, click on `Add client` button.
3. Select `Credential Issuer`.
4. Fill-in the form like this and click on the `Save` button to confirm the creation.

| Parameter     | Value                    |
| ------------- | ---...

---
### Source: tutorial

# SCIM - Identity Provisioning

Users stored in SCIM can be imported into the Identity Server.

In this tutorial, we will explain how to import users from SCIM to the Identity Server.

## Create some users

Open POSTMAN and execute the following requests to create two users.

**First request**

```
HTTP POST : http://localhost:5003/Users

Authorization Bearer ba521b3b-02f7-4a37-b03c-58f713bf88e7

Content
{
  "schemas": [
    "urn:ietf:params:scim:schemas:core:2.0:User",
    "urn:ietf:params:scim:schemas:extension:enterprise:2.0:User"
  ],
  "userName": "firstUser",
  "active": true,
  "displayName": "lennay",
  "externalId": "e1f4c134-2dec-4754-bb50-9e786e4ecae9",
  "department": "Department",
  "name": {
    "formatted": "Andrew Ryan",
    "familyName": "Ryan",
    "givenName": "Andrew"
  },
  "emails": [
    {
      "primary": true,
      "type": "work",
      "value": "andrew@gmail.com"
    },
    {
      "primary": false,
      "type": "home",
      "value": "andrewhome@gmail.com"
    }
  ]
}
```

**Second request**

```
HTTP POST : http://localhost:5003/Users

Authorization Bearer ba521b3b-02f7-4a37-b03c-58f713bf88e7

Content
{
  "schemas": [
    "urn:ietf:params:scim:schemas:core:2.0:User",
    "urn:ietf:params:scim:schemas:extension:enterprise:2.0:User"
  ],
  "userName": "secondUser",
  "active": true,
  "displayName": "lennay",
  "externalId": "e1f4c134-2dec-4754-bb50-9e786e4ecae9",
  "department": "Department",
  "name": {
    "formatted": "Andrew Ryan",
    "familyName": "Ryan",
    "givenName": "Andrew"
  },
  "emails": [
    {
      "primary": true,
      "type": "work",
      "value": "andrew@gmail.com"
    },
    {
      "primary": false,
      "type": "home",
      "value": "andrewhome@gmail.com"
    }
  ]
}
```

## Extract

Browse the [administration UI](http://localhost:5002), navigate to the `Identity Provisioning` screen, and click on `SCIM`.

In the `Properties` tab, you can update the attributes of the extraction job

| Field                   ...

---
### Source: tutorial

# Machine to Machine (M2M)

Machine-to-machine communication (M2M communication) refers to the direct interaction and exchange of data between two or more machines without human intervention. 
It involves the automated exchange of information, commands, or instructions between devices or systems.

The appropriate grant type to use is typically the `Client Credentials Grant`.  The Client Credentials Grant allows the machine (client) to authenticate itself directly with the authorization server using its own credentials, such as a client ID and client secret. This grant type is suitable when the machine needs to access protected resources on behalf of itself, without involving any end-user interactions.

:::info
The source code of this project can be found [here](https://github.com/simpleidserver/SimpleIdServer/tree/master/samples/RequestAccessTokenM2M).
:::

To implement the M2M communication in a console application, you'll need to follow the following steps.

## 1. Configure a scope

If a `read` scope is configured, then skip this step.

Utilize the administration UI to configure a new scope :

1. Open the IdentityServer website at [https://localhost:5002/master/clients](https://localhost:5002/master/clients).
2. On the Scopes screen, click on the `Add scope` button.
3. Select `API value` and click on next.
4. Fill-in the form like this and click on the `Save` button to confirm the creation.

| Parameter   | Value |
| ----------- | ----- |
| Name        | read  |
| Description | Read  |

5. Navigate to the new scope, then select the `API Resources` tab and click on the `Add API resource` button.
6. Fill-in the form like this and click on the `Add` button to confirm the creation.

| Parameter | Value    |
| --------- | -------- |
| Name      | shopApi  |
| Value     | Shop API |

## 2. Configure an application

Utilize the administration UI to configure a new OpenID client :

1. Open the IdentityServer website at [https://localhost:5002/master/clients](https://local...

---
### Source: tutorial

# Protect an API

In this tutorial, we will explain how to protect a REST API using ASP.NET Core.

The validation of the JWT token passed in the HTTP request typically involves the following steps :

1. **Signature Verification**: The first step is to verify the token's signature to ensure its integrity and authenticity. The signature is generated using a secret key or public/private key pair. The server or verifier needs access to the appropriate key to verify the signature. This step ensures that the token has not been tampered with during transit.
2. **Expiration Check**: The token includes an expiration time (exp) claim that specifies when the token expires. The verifier checks this claim to ensure that the token has not expired. If the current time is after the expiration time, the token is considered invalid and access is denied.
3. **Issuer Validation**: The token includes an issuer claim (iss) that identifies the entity that issued the token. The verifier checks this claim to ensure that the token is issued by a trusted authority. The verifier compares the issuer claim against a list of trusted issuers or a specific issuer that it expects.
4. **Audience Verification**: The token includes an audience claim (aud) that specifies the intended audience or recipient of the token. The verifier checks this claim to ensure that the token is intended for the specific API or application. The verifier compares the audience claim against the expected audience value or a list of valid audiences.

:::info
The source code of this project can be found [here](https://github.com/simpleidserver/SimpleIdServer/tree/master/samples/ProtectRESTApiJWT).
:::

## 1. Define permission

In SimpleIdServer, a permission consists of defining a scope along with its associated resources.
A **scope** defines an action, such as `read` or `delete`, which can be executed by any client that has access to this scope.
A **resource** defines a REST API, such as `shopApi`, that can accept the access ...

---
### Source: tutorial

# Grant Management

Grant Management was introduced by FAPI 2.0. This standard aims to replace the various consent management APIs that have been developed in open banking markets, such as [OPEN BANKING UK](https://www.openbanking.org.uk/).

These capabilities include 

* Granting access and returning a `grant_id`.
* Querying the details of a grant throught a `GET`.
* Update of a grant.
* Deletion of a grant.

The standard also incorporates the use of `Rich Authorization Request (RAR)`. It enables clients to specify their detailed authorization requirements using the expressive nature of JSON data structures. For example:

```
{
   "type":"account_information",
   "actions":[
      "list_accounts",
      "read_balances",
      "read_transactions"
   ],
   "locations":[
      "https://example.com/accounts"
   ]
}
```

For more information please refer to the [official documentation](https://openid.net/specs/fapi-grant-management-01.html).

The OPENBANKING UK Standard identifies two types of Third-Party Providers (`TPPs`):

* Offer Account Information Services (`AISPs`) : gather read-only financial information.. 
* Payment Initiation Services (`PISPs`) : can access and present financial information, but also move money from a user's bank account.

In this tutorial, we will explain how to create an `AISP website` that fetches all the bank accounts of the authenticated user from an `Account REST.API Service`.

* The authorization policy implemented by the REST API is basic. It checks if the access token contains at least one authorization data type equal to list_accounts.
* The Third-Party Website requires the user's consent to access the `list_accounts` Authorization Data as well as the `openid` and `profile` scopes. When the consent is accepted, the Website stores the `grant_id` returned by the Identity Server in an in-memory store.

The `grant_id` can be used by the website to manage the lifecycle of a grant, which includes the following actions:

* Querying the gran...

---
### Source: tutorial

---
hide_table_of_contents: true
---

import DocsCards from '@site/src/components/global/DocsCards';
import DocsCard from '@site/src/components/global/DocsCard';

# Start building

## Standard applications

<DocsCards>
    <DocsCard header="Single-Page Application" icon="fa-brands fa-angular" href="spa">
        <p>A client-side application running in a browser.</p>
    </DocsCard>
    <DocsCard header="Regular Web Application" icon="fa-solid fa-server" href="regularweb">
        <p>A server-side application running on your infrastructure.</p>
    </DocsCard>
    <DocsCard header="Protect a REST.API Service" icon="fas fa-exchange-alt" href="protectapi">
        <p>An API protected by SimpleIdServer.</p>
    </DocsCard>
    <DocsCard header="Machine to Machine" icon="fa-solid fa-terminal" href="m2m">
        <p>Machine-to-machine method of communication.</p>
    </DocsCard>
</DocsCards>

## Applications compliant with FAPI 2.0

According to the [specification](https://openid.bitbucket.io/fapi/fapi-2_0-security-profile.html), there is no mechanism that would allow `public clients` to be secured to the same degree.

<DocsCards>
    <DocsCard header="Highly secured Regular Web Application" icon="fa-solid fa-user-shield" href="highlysecuredregularweb">
        <p>A server-side application running on your infrastructure compliant with the FAPI recommendations.</p>
    </DocsCard>
    <DocsCard header="Client-Initiated Backchannel" icon="fa-solid fa-bell" href="ciba">
        <p>Authentication process on behalf of the end-user.</p>
    </DocsCard>
    <DocsCard header="Grant Management" icon="fa-solid fa-square-check" href="grantmgt">
        <p>Consent management APIs that have been developed in open banking markets.</p>
    </DocsCard>
</DocsCards>

## Credential issuer

<DocsCards>
    <DocsCard header="Credential issuer" href="credentialissuer" icon="fas fa-barcode text-xl">
        <p>Issue Verifiable Credentials</p>
    </DocsCard>
</DocsCards>

## Other applications...

---
### Source: tutorial

# Highly Secured regular Web Application

In this tutorial, we will provide a comprehensive explanation of the process involved in creating a highly secure regular Web Application that adheres to all the security recommendations outlined in the FAPI (Financial-grade API) specifications. The FAPI specifications can be found at [https://openid.net/specs/fapi-2_0-baseline.html#name-requirements-for-clients](https://openid.net/specs/fapi-2_0-baseline.html#name-requirements-for-clients) :

* The client shall support `MTLS` or `DPoP` as mechanism for sender-constrained access tokens.
* The client shall include `request` or `request_uri` parameter as defined in Section 6 of [OIDC](https://openid.net/specs/openid-connect-core-1_0.html) in the authentication request.
* If the Authorization Request is too large for example a [Rich Authorization Request](https://datatracker.ietf.org/doc/html/draft-ietf-oauth-rar-23), then it is recommended to use [Pushed Authorization Request (PAR)](https://datatracker.ietf.org/doc/html/rfc9126).
* [JWT-Secured OAUTH2.0 authorisation response](https://openid.net/specs/openid-financial-api-jarm.html) (JARM) is used to sign and / or encrypt the authorisation response, it protects against replay, credential leaks and mix-up attacks.
* The `PS256` or `ES256` algorithms must be used.

Based on the algorithm you have chosen to implement for Proof of Possession, please refer to the appropriate chapter to configure your highly secure web application

:::info
The source code of this project can be found [here](https://github.com/simpleidserver/SimpleIdServer/tree/master/samples/HighlySecuredServersideWebsite).
:::

## MTLS

The website will be configured with the following settings:

| Configuration                            | Value           |
| ---------------------------------------- | --------------- |
| Client Authentication Method             | tls_client_auth |
| Authorization Signed Response Algorithm  | ES256           | 
| Identity Token Sig...

---
### Source: tutorial

# Client-Initiated Backchannel Authentication (CIBA)

import MobileNotification from './images/mobile-notification.png';

Client-Initiated Backchannel Authentication (CIBA) is an authentication flow where the client application initiates the authentication process on behalf of the end-user. 
It is designed for scenarios where the end-user may not have a browser or cannot actively participate in the authentication process.

According to the specification found at [https://openid.net/specs/openid-client-initiated-backchannel-authentication-core-1_0.html](https://openid.net/specs/openid-client-initiated-backchannel-authentication-core-1_0.html), Client-Initiated Backchannel Authentication (CIBA) is not applicable to Public Clients. Only Confidential Clients, such as Console Applications, Websites, or REST APIs, are eligible to use CIBA.

The CIBA specification defines two types of devices:

* `Consumption Device` : This device initiates the CIBA flow by interacting with the OPENID Server.
* `Authentication Device` : This device receives notifications coming from the OPENID Server.

A classical use case is an E-Commerce REST API requesting an access token from the OPENID Server of the Bank. In this scenario, the `Consumption Device` is represented by the REST API, and the `Authentication Device` is the Bank Mobile Application. The Bank Mobile Application receives notifications from the OPENID Server. When the end-user accepts the consent, the Consumption Device can obtain an access token and interact with the Bank API to initiate the money transfer.

In this tutorial, we will explain how to create a Console Application (`Consumption Device`) that initiates a CIBA Authentication Request and obtains an Access Token by polling the `Token` endpoint.

The client will have the following configuration:

| Configuration                            | Value           |
| ---------------------------------------- | --------------- |
| Client Authentication Method             | tls_c...

---
### Source: scim

# Implementing a minimal SCIM server

System for Cross-domain Identity Management (SCIM) 2.0 is a modern, open standard designed to simplify the management of user identities in cloud-based applications and services. 
SCIM 2.0 provides a standardized protocol for provisioning and de-provisioning user accounts, making it easier for organizations to automate user management across multiple domains. 
Its purpose is to streamline administrative tasks associated with identity lifecycle management, ensuring consistency and security through a well-defined API.

There are two primary approaches to install a SCIM server in an ASP.NET CORE project. Depending on your needs, you may opt for either a manual installation using a NuGet package or an automatic installation through a .NET template.

## Automatic Installation Using the .NET Template

For a quick start, you can generate a fully configured SCIM-ready ASP.NET CORE project using a predefined template. Simply execute the following command in your command line interface:

```batch title="cmd.exe"
dotnet new scimempty
```

This command creates a new ASP.NET CORE project that comes pre-installed with SCIM server configuration, allowing you to jump right into the development process.

## Manual Installation Using the NuGet Package

If you prefer integrating SCIM functionalities into an existing ASP.NET CORE solution, you can manually install the required NuGet package.
The package you need is `SimpleIdServer.Scim`. Here’s how you can set it up step by step:

1. **Install the NuGet Package** : Add the SimpleIdServer.Scim package to your project. You can do this either via the NuGet Package Manager in Visual Studio or by running the following command in your terminal:

```batch title="cmd.exe"
dotnet add package SimpleIdServer.Scim
```

1. **Configure the SCIM Server:** : In your ASP.NET CORE solution, locate and open the `Program.cs` file. You need to register all necessary dependencies by calling the `AddScim` method on the s...

---
### Source: scim

# Realm

A realm on a SCIM server functions as an isolated domain where users, groups, and other identities can be managed independently. This separation means that operations performed on one realm do not interfere with those on another. By partitioning identity data in this manner, developers and system administrators can tailor access control and authorization policies on a per-realm basis.

## Default Configuration

Out of the box, the SCIM server is pre-configured with two default realms:

* **idserver**
* **azuread**

Both realms are independently accessible via URLs structured as follows:

```
https://localhost:5003/<realm>/Users
```

For example, to interact with the `idserver` realm, you would use:

```
https://localhost:5003/idserver/Users
```

The independence of realms means that each realm maintains its own set of users, groups, and metadata.

## Activating Realms: No Additional NuGet Package Required

One of the convenient aspects of this SCIM implementation is that activating realms does not require the installation of an extra NuGet package. The functionality is directly built into the SCIM services.

To enable the realm functionality, you need to edit your Program.cs file. You simply invoke the `EnableRealm` method when configuring the SCIM services. Here is an example of a minimal setup:

```csharp title="Program.cs"
var builder = WebApplication.CreateBuilder(args);

builder.Services.AddScim()
    .EnableRealm();
var app = builder.Build();
app.UseScim();
app.Run();
```

By executing this configuration, the SCIM server automatically sets up the two default realms (idserver and azuread).

## Securing Realm Operations with API Keys

For security, each realm operation requires the client to pass an authentication key via the HTTP Authorization header. The default configuration includes these API keys:

| Realm | Value |
| ----- | ----- |
| idserver | ba521b3b-02f7-4a37-b03c-58f713bf88e7 |
| azuread | 1595a72a-2804-495d-8a8a-2c861e7a736a |

For instance...

---
### Source: scim

# Enabling Swagger

[Swagger](https://swagger.io/) is a popular framework for API documentation and testing. By integrating Swagger into your SCIM server, you can automatically generate interactive documentation for your SCIM APIs, making development, testing, and collaboration much easier.

## Required NuGet Packages

To get started, you first need to install two essential NuGet packages:

* **SimpleIdServer.Scim.SwashbuckleV6**: This package extends the SCIM functionality with Swagger support.
* **Swashbuckle.AspNetCore**: A core package that integrates Swagger into ASP.NET Core applications.

Installing these packages ensures that your project has all the necessary components to add, configure, and display Swagger documentation for your SCIM endpoints.

## Updating the Program.cs File

Once the NuGet packages have been installed, the next step is to update your `Program.cs` file to include the Swagger services and middleware. 
Below is an example of how the code should be modified:

```csharp  title="Program.cs"
using SimpleIdServer.Scim;

var builder = WebApplication.CreateBuilder(args);

builder.Services.AddScim().EnableSwagger();
var app = builder.Build();
app.UseSwagger();
app.UseSwaggerUI(c =>
{
    c.SwaggerEndpoint("/swagger/v1/swagger.json", "SCIM API V1");
});
app.UseScim();
app.Run();
```

In this configuration:

* **EnableSwagger Extension**: The `EnableSwagger` method is chained to `AddScim()`, which not only registers the SCIM services but also adds the necessary Swagger dependencies.
* **Middleware Setup**: The `UseSwagger` method adds the Swagger generator middleware, while UseSwaggerUI sets up the Swagger UI with a designated endpoint (/swagger/v1/swagger.json) labeled as "SCIM API V1".
* **SCIM Routing**: Finally, after setting up Swagger, the `UseScim` middleware is added to ensure that the SCIM endpoints are configured properly.

## Configuring the XML Documentation

To ensure that Swagger can display detailed information about your API operati...

---
### Source: installation

# Dotnet Template

Install SimpleIdServer templates.

```batch title="cmd.exe"
dotnet new --install SimpleIdServer.Templates
```

This will add the following templates

| Command Line                   | Description                                                                                              |
| ----------------------------- | -------------------------------------------------------------------------------------------------------- |
| dotnet new idserverempty      | Create a minimal implementation of the identity server                                                  |
| dotnet new idserverui         | Create a minimal implementation of the identity server with login/password authentication configured   |
| dotnet new idserver           | Create a full-featured implementation of the identity server with all components ready to use          |
| dotnet new idserveradmin      | Create the identity server administration site                                                          |
| dotnet new scimempty          | Create a minimal implementation of the SCIM 2.0 server                                                  |
| dotnet new scim               | Create a full-featured implementation of the SCIM 2.0 server with all components ready to use           |
| dotnet new credissuer         | Create the credential issuer API                                                                        |
| dotnet new credissueradminui  | Create the credential issuer administration UI                                                          |
| dotnet new fastfedappprov     | Create a FastFed application provider                                                                   |
| dotnet new fastfedidprov      | Create a FastFed identity provider                                                                      |

## Create Visual Studio Solution

Open a command prompt and execute the following commands to create the directory structure for the solution.

```ba...

---
### Source: installation

# Dotnet Template

Install SimpleIdServer templates.

```
dotnet new --install SimpleIdServer.Templates
```

This will add the following templates

| Command line                  | Description                                                                                      |
| ----------------------------- | ------------------------------------------------------------------------------------------------ |
| dotnet new idserver           | Create Identity Server. By default, Entity Framework is configured to use SQLServer              |
| dotnet new idserveradmin      | Create Identity Server website. By default, Entity Framework is configured to use SQLServer      |
| dotnet new idserveradminempty | Create an administration website with a minimalistic implementation                              |
| dotnet new scimempty          | Create SCIM server with a minimalistic implementation                                            |
| dotnet new scim               | Create SCIM Server.                                                                              |
| dotnet new credissuer         | Create credential issuer API.                                                                    |
| dotnet new credissueradminui  | Create credential issuer administration UI.                                                      |
| dotnet new fastfedappprov     | Create FastFed application provider                                                              |
| dotnet new fastfedidprov      | Create FastFed identity provider                                                                 |

## Create Visual Studio Solution

Open a command prompt and execute the following commands to create the directory structure for the solution.

```
mkdir Quickstart
cd Quickstart
mkdir src
dotnet new sln -n Quickstart
```

## Create IdentityServer project

To create a web project named `IdServer` with the `SimpleIdServer.IdServer` package installed, execute the command line :

```
cd s...

---
### Source: idserver

# Realm

In modern identity management, flexibility and isolation are key. The realm concept addresses these needs by allowing multiple independent workspaces to operate on the same identity server. This approach is particularly useful when managing environments such as TEST, VAL, and PRD on a single server instance.

## What is a Realm?

A realm represents an isolated workspace within an identity server. Each realm can be configured independently, meaning it has its own set of clients, users, and groups. This isolation ensures that environments can operate without interfering with one another, which is especially beneficial in development and production settings.

## Key Features of a Realm

* **Isolation**: Each realm maintains its own configuration and security policies.
* **Flexibility**: Different environments (such as TEST, VAL, and PRD) can be managed under one server instance.
* **Scalability**: Organizations can easily scale and manage various environments without the overhead of multiple identity servers.

## Enabling the Realm Feature

To activate the realm functionality, developers can use the `EnableRealm ` function provided in the fluent API. This function configures the identity server to support multiple independent workspaces, making it straightforward to manage separate environments on a single server.

## Code Example in C#

Below is an example of a C# program that demonstrates how to configure an identity server with realm support enabled. The code sets up a simple identity server with a single API scope, a client, and the realm functionality activated.

```csharp  title="Program.cs"
var scope = ScopeBuilder.CreateApiScope("api1", false).Build();
var clients = new List<Client>
{
    ClientBuilder.BuildApiClient("client", "secret").AddScope(scope).Build()
};
var scopes = new List<Scope>
{
    scope
};
builder.AddSidIdentityServer()
    .AddDeveloperSigningCredential()
    .AddInMemoryClients(clients)
    .AddInMemoryScopes(scopes)
    .EnableRealm...

---
### Source: idserver

# Enabling Swagger

Swagger is an open-source framework that facilitates designing, building, documenting, and consuming RESTful APIs. It provides a user-friendly interface that allows developers not only to view API endpoints but also to interact with them directly. This interactive documentation greatly enhances both development and testing processes, ensuring that APIs remain well-documented and easily accessible.

## Enabling Swagger on the Identity Server

To enable Swagger on your identity server, you must first install the NuGet package `SimpleIdServer.IdServer.Swagger`. 
It is crucial that the identity server is configured to authenticate users—typically via a login and password—because without this, Swagger will be unable to acquire the necessary access token to secure API endpoints.

```bash  title="cmd.exe"
dotnet add package SimpleIdServer.IdServer.Swagger
```

## Configuring Swagger Dependencies

After installing the package, the next step is to edit the `Program.cs` file. 
In this file, you need to call the `AddSwagger` function from the fluent API. 
This function registers the dependencies for Swagger and takes a parameter used to extract comments from a DLL, which helps document the entities exposed by the Swagger endpoint, such as REST API parameters and operations.

Below is an example of how to integrate Swagger in C#:

```csharp
AddSwagger(opt =>
{
    opt.IncludeDocumentation<AccessTokenTypeService>();
});
```

## Setting Up XML Documentation Files

If the XML files required for documentation are not present in the build output directory, you must update your csproj file. Adding the following target ensures that the XML documentation files are copied to the output directory during the build process:

```xml
<Target Name="CopyReferenceFiles" BeforeTargets="Build">
	<ItemGroup>
		<XmlReferenceFiles Condition="Exists('$(OutputPath)%(Filename).dll')" Include="%(Reference.RelativeDir)%(Reference.Filename).xml" />
	</ItemGroup>
	<Message Text="Copying...

---
### Source: idserver

# Compliant with FAPI2.0

FAPI 2.0 (Financial-grade API) is an open standard designed to enhance the security of APIs in the financial sector. It builds on OAuth 2.0 and OpenID Connect by introducing stricter security requirements such as advanced client authentication methods and mandatory upgrades to more secure TLS versions. By implementing FAPI 2.0 guidelines, financial institutions and other sensitive sectors can significantly reduce the risk of unauthorized access and data breaches.

## Building a FAPI 2.0 Compliant Identity Server

In today's digital landscape, ensuring robust security is not only recommended but essential. FAPI 2.0 provides a set of security best practices designed to protect sensitive financial data during API transactions. One critical component of meeting these standards is the proper implementation of client authentication and secure communication protocols. This article explores how to configure an identity server that complies with FAPI 2.0 security recommendations.

**Key Security Enhancements**

**Advanced Client Authentication**: FAPI 2.0 mandates the use of secure client authentication methods. In the example discussed, two methods are highlighted:

* *tls_client_auth*
* *self_signed_tls_client_auth* : These methods ensure that only trusted clients can initiate secure communications with the server, reducing the likelihood of unauthorized access.

**TLS 1.2 Upgrade**: A vital security measure in the FAPI 2.0 standard is the requirement to use TLS 1.2 or above for HTTPS connections. Upgrading to TLS 1.2 strengthens the encryption and ensures that the data in transit remains secure against modern cyber threats.

## Implementation Overview

To adhere to the FAPI 2.0 security profile, developers can utilize the `EnableFapiSecurityProfile` function from the fluent API. This single call encapsulates the necessary adjustments for both client authentication and secure connection upgrades. By integrating this function into the server setup,...

---
### Source: auth

# One Time Password Authentication

This article explains how to configure one-time password (OTP) authentication on your identity server using the `SimpleIdServer.IdServer.Otp` NuGet package. 
OTPs are generated by mobile applications that support the Time-based One-Time Password (TOTP) algorithm, providing an extra layer of security during user authentication.

## Installation

To begin, install the SimpleIdServer.IdServer.Otp package on your identity server. Open your command line interface and execute the following command:

```bash  title="cmd.exe"
dotnet add package SimpleIdServer.IdServer.Otp
```

Unlike other SimpleIdServer authentication libraries, this package does not offer options to alter its behavior. Therefore, do not modify the `appsettings.json` configuration file for OTP authentication.

## Configuring the Identity Server

After installing the package, you must integrate OTP authentication by calling the `AddOtpAuthentication` function from the fluent API. 
This function registers all necessary dependencies for OTP-based authentication. Below is a C# code snippet that demonstrates how to set up your identity server with OTP authentication:

```csharp  title="Program.cs"
webApplicationBuilder.Configuration.AddJsonFile("appsettings.json")
    .AddJsonFile($"appsettings.{webApplicationBuilder.Environment.EnvironmentName}.json", optional: true)
    .AddEnvironmentVariables();
webApplicationBuilder.AddSidIdentityServer()
    .AddDeveloperSigningCredential()
    .AddInMemoryUsers(Config.Users)
    .AddInMemoryLanguages(Config.Languages)
    .AddOtpAuthentication(true);
var app = webApplicationBuilder.Build();
app.Services.SeedData();
app.UseSid();
app.Run();
```

Note that, unlike other authentication libraries (such as those for SMS or email), the private key used to generate OTP codes is not stored in the package's configuration (specifically in the OTPValue property of appsettings.json). Instead, the private key is stored in the credentials of the log...

---
### Source: auth

# Email Authentication

In this article, we will walk through the process of adding email configuration to your identity server project by integrating the `SimpleIdServer.IdServer.Email` NuGet package. This package allows you to implement email-based authentication, which can be used for user registration or generating one-time codes for authentication. We'll cover installing the package, adding dependencies, configuring the library, and provide practical examples to guide you through the setup.

## Installing the NuGet Package

To begin, you need to install the `SimpleIdServer.IdServer.Email` NuGet package into your project. This package provides the tools necessary to enable email authentication functionality.

```bash  title="cmd.exe"
dotnet add package SimpleIdServer.IdServer.Email
```

Once installed, you're ready to add the required dependencies to your project.

## Adding Dependencies with AddEmailAuthentication()

To integrate email authentication into your identity server, you need to add the necessary dependencies by calling the `AddEmailAuthentication()` method in your Program.cs file. This method is part of the fluent API provided by the identity server framework.

The `AddEmailAuthentication()` function accepts an optional boolean parameter that determines whether email authentication should be the default method for your identity server. Here’s an example:

```csharp  title="Program.cs"
webApplicationBuilder.AddSidIdentityServer()
    .AddDeveloperSigningCredential()
    .AddInMemoryUsers(users)
    .AddInMemoryLanguages(Config.Languages)
    .AddEmailAuthentication(true); // Sets email as the default authentication method
```

In this case, passing `true` makes email authentication the default. If you pass `false` or omit the parameter, it will be available but not the default method.

## Configuring the Library in appsettings.json

The email authentication library is configured by editing your `appsettings.json` file. 
You’ll need to add a section na...

---
### Source: auth

# Webauthn Authentication

WebAuthn (Web Authentication) is a modern authentication standard that enables secure, passwordless login experiences by leveraging public key cryptography. 
By using hardware security keys or built-in biometric sensors, WebAuthn significantly reduces the risks associated with traditional password-based authentication, providing an additional layer of security against phishing and other attacks.

To integrate WebAuthn authentication into your identity server, you first need to install the NuGet package `SimpleIdServer.IdServer.Fido`. This package provides the necessary components to implement WebAuthn using the FIDO2 protocol.

## Step 1 : Install the NuGet Package

Open your command line and execute the following command:

```bash  title="cmd.exe"
dotnet add package SimpleIdServer.IdServer.Fido
```

This command adds the package to your project, ensuring that you have all the dependencies needed for WebAuthn.

## Step 2 : Configure the Identity Server

After installing the package, you need to configure your identity server by modifying the `Program.cs` file. The configuration is done using a fluent API call to `AddWebauthnAuthentication`, which accepts two parameters:

* The first parameter allows you to customize the default configuration of the [Fido2NetLib](https://github.com/passwordless-lib/fido2-net-lib) library.
* The second parameter indicates whether WebAuthn should be the default authentication method for the identity server.

Below is an example of a fully configured identity server in C#:

```csharp  title="Program.cs"
webApplicationBuilder.Configuration.AddJsonFile("appsettings.json")
    .AddJsonFile($"appsettings.{webApplicationBuilder.Environment.EnvironmentName}.json", optional: true)
    .AddEnvironmentVariables();
webApplicationBuilder.AddSidIdentityServer()
    .AddDeveloperSigningCredential()
    .AddInMemoryRealms(Config.Realms)
    .AddInMemoryUsers(Config.Users)
    .AddInMemoryLanguages(Config.Languages)
    .Add...

---
### Source: auth

# Login & Password Authentication

Login and password authentication is integrated into all .NET Identity Server templates except for the `idserverempty` template.

## Overview

The core functionality for login and password authentication is provided by the NuGet package `SimpleIdServer.IdServer.Pwd`. 
This package encapsulates the authentication logic required for user login and password management in your identity server implementation.

```bash  title="cmd.exe"
dotnet add package SimpleIdServer.IdServer.Pwd
```

## Dependency Registration

To enable login and password authentication, the necessary dependencies are registered by invoking the `AddPwdAuthentication()` function from the fluent API, typically within the `program.cs` file. This function accepts a parameter that determines whether login and password authentication should be the default method for the identity server.

## Configuration Options

The behavior of the authentication module is configurable via the `appsettings.json` file. To customize the module, add an `IdServerPasswordOptions` section to your configuration file. Within this section, you can set the following parameters:

| Parameter | Description |
| --------- | ----------- |
| NotificationMode | Specifies the communication channel used by the NuGet package to send a URL for updating the password. This could be via SMS, email, or another method. |
| ResetPasswordTitle | Defines the title of the message sent to the user. |
| Message | Contains the content of the message sent to the user. The message should include the URL leading to the password update form. |
| ResetPasswordLinkExpirationInSeconds | Sets the duration (in seconds) after which the password update URL will expire. |
| CanResetPassword | Determines whether the option to reset the password (i.e., the link) should be displayed to the user. |

```json title="appsettings.json"
  "IdServerPasswordOptions": {
    "NotificationMode": "console",
    "ResetPasswordTitle": "Reset your pa...

---
### Source: auth

# Mobile Authentication

Connecting to the identity server through our mobile application is a streamlined process. 
To get started, you first need to install the NuGet package `SimpleIdServer.IdServer.Fido`. 
This package is essential for enabling mobile authentication features within your server environment.

```bash  title="cmd.exe"
dotnet add package SimpleIdServer.IdServer.Fido
```

## Integrating the Package with Your Identity Server

Once the NuGet package is installed, the next step is to integrate it into your identity server. 
This is done by invoking the `AddMobileAuthentication` function from the fluent API. The function accepts two parameters:

1. **Configuration Override**: The first parameter allows you to override the default configuration settings for the [Fido2NetLib](https://github.com/passwordless-lib/fido2-net-lib) library.
2. **Default Authentication Method**: The second parameter specifies whether mobile authentication should be set as the default method for your identity server.

Below is a sample C# code snippet that demonstrates how to add mobile authentication to your server:

```csharp  title="Program.cs"
webApplicationBuilder.Configuration.AddJsonFile("appsettings.json")
    .AddJsonFile($"appsettings.{webApplicationBuilder.Environment.EnvironmentName}.json", optional: true)
    .AddEnvironmentVariables();
webApplicationBuilder.AddSidIdentityServer()
    .AddDeveloperSigningCredential()
    .AddInMemoryRealms(Config.Realms)
    .AddInMemoryUsers(Config.Users)
    .AddInMemoryLanguages(Config.Languages)
    .AddMobileAuthentication(null, true);

var app = webApplicationBuilder.Build();
app.Services.SeedData();
app.UseSid();
app.Run();
```

## Configuring Mobile Options

The mobile authentication library is configurable via the `appsettings.json` file. 
By adding a `MobileOptions` property, you can customize specific aspects of the authentication process. One key configuration is the expiration time for the QR code, controlled by the prope...

---
### Source: auth

# Sms Authentication

In this article, we’ll walk through how to add SMS authentication to your application using the `SimpleIdServer.IdServer.Sms` NuGet package. This package leverages [Twilio](https://www.twilio.com/) to deliver SMS messages to end users, ensuring a secure and user-friendly verification process.

## Overview

SMS authentication is an effective way to enhance the security of your application by verifying user identity through a one-time password (OTP) sent via SMS. The `SimpleIdServer.IdServer.Sms` package simplifies the integration process by providing out-of-the-box support for SMS-based OTP verification. The package can be seamlessly configured to match the default authentication approach on your site.

## Installation

To begin, you need to install the NuGet package:

```bash  title="cmd.exe"
dotnet add package SimpleIdServer.IdServer.Sms
```

This package uses Twilio’s services for sending SMS messages. Make sure you have a Twilio account ready for use.

## Configuring SMS Authentication

### 1. Update Your Configuration File

To configure the SMS authentication library, open your appsettings.json file and add the property `IdServerSmsOptions`. This configuration section includes the following parameters:

| Parameter | Description |
| --------- | ----------- |
| AccountSid | Your Twilio Account SID. For more details on obtaining this value, visit this [link](https://help.twilio.com/articles/14726256820123-What-is-a-Twilio-Account-SID-and-where-can-I-find-it-). |
| AuthToken | Your Twilio authentication token. More information on how to retrieve this token can be found [here](https://help.twilio.com/articles/223136027-Auth-Tokens-and-How-to-Change-Them). |
|  FromPhoneNumber | The phone number configured in your Twilio account from which messages will be sent. |
| Message | The SMS message template sent to users. The OTP code can be embedded using string formatting (e.g., "The confirmation code is {0}"). |
| OTPType | The type of OTP algorithm...

---
### Source: migrations

# Migrating from Duende to SimpleIdServer

If you're currently using [Duende](http://duendesoftware.com/) IdentityServer version 7, migrating to SimpleIdServer is a smooth and straightforward process.
With the help of our migration tool, you can quickly transition your identity server without hassle.

## How to Migrate

To begin the migration, you will need to install the `SimpleIdServer.IdServer.Migrations.Duende` NuGet package on your identity server.
This package provides the necessary tools to facilitate the migration from Duende to SimpleIdServer.

```cmd title="cmd.exe"
dotnet add package SimpleIdServer.IdServer.Migrations.Duende
```

Once the NuGet package is installed, follow these steps to configure your migration:

Edit the Program.cs file; Add two essential functions:

* **EnableMigration**: This function registers the dependencies needed to execute the migration.

* **AddDuendeMigration** : This function registers the dependencies for migrating data from a Duende database to a SimpleIdServer database. It takes a lambda expression as a parameter, where you can specify the database connection string.

Here's an example of how to configure the migration:

```csharp title="Program.cs"
builder.AddSidIdentityServer()
    .EnableMigration()
    .AddDuendeMigration(a =>
    {
        a.UseSqlServer(""); // Add your connection string here
    });
```

## Running the Migration

Once the migration is set up, you can execute it in two ways:

1. **Manual Execution via Admin Portal**: You can trigger the migration manually by navigating to the `Migrations` tab in the administration portal of your identity server.

![Authenticate](./imgs/migrations.png)

2. **Automatic Execution on Server Startup**: If you want the migration to run automatically when the identity server starts, you can call the `LaunchMigration` function. This function takes a parameter, the realm, which determines where the data will be migrated. By default, this value is set to `master`.

Example :

...

---
### Source: logging

# Open telemetry

[OpenTelemetry](https://opentelemetry.io/) is an open-source observability framework that provides a set of APIs, SDKs, and tools to instrument, generate, collect, and export telemetry data (such as metrics, logs, and traces). It helps developers gain deep visibility into their applications by standardizing how telemetry data is collected and transmitted to observability backends like Prometheus, Jaeger, Honeycomb, and others. OpenTelemetry is a vendor-neutral standard supported by the Cloud Native Computing Foundation (CNCF), making it a preferred choice for monitoring distributed systems and microservices.

SimpleIdServer can be easily configured to support OpenTelemetry. To get started, install the NuGet package:

```bash  title="cmd.exe"
dotnet add package SimpleIdServer.IdServer.OpenTelemetry
```

Then, update your `Program.cs` file by invoking the `EnableOpenTelemetry()` method from the fluent API. This method accepts two callbacks:

* One for configuring metrics
* One for configuring traces

```csharp title="Program.cs"
EnableOpenTelemetry(m =>
{
    m.AddConsoleExporter();
    m.AddOtlpExporter(o =>
    {
        o.Endpoint = new Uri("");
        o.Headers = "";
        o.Protocol = OtlpExportProtocol.HttpProtobuf;
    });
}, t =>
{
    t.AddEntityFrameworkCoreInstrumentation(o =>
    {
        o.EnrichWithIDbCommand = (activity, command) =>
        {
            var stateDisplayName = $"{command.CommandType} main";
            activity.DisplayName = stateDisplayName;
            activity.SetTag("db.name", stateDisplayName);
            activity.SetTag("db.text", command.CommandText);
        };
    });
    t.AddConsoleExporter();
    t.AddOtlpExporter(o =>
    {
        o.Endpoint = new Uri("");
        o.Headers = "";
        o.Protocol = OtlpExportProtocol.HttpProtobuf;
    });
});
```

## Default Instrumentation 

By default, the following OpenTelemetry instruments are enabled:

* **AddAspNetCoreInstrumentation**: Monitors incoming HTTP...

---
### Source: quickstart

# Implementing a minimal OpenID Server

In this article, we'll explore how to quickly set up an OpenID server using the `SimpleIdServer.IdServer` NuGet package in an ASP.NET Core application. This solution is perfect for developers who need a lightweight identity server implementation.

## Quick Start with a Pre-Configured Template

If you prefer an even faster setup, you can generate a fully pre-configured solution by simply running the following command:

```batch title="cmd.exe"
dotnet new idserverempty
```

This command creates a new ASP.NET Core project that is already configured as a minimal OpenID server. It saves you the steps of manually installing the NuGet package and setting up the configuration.

## Getting Started Manually

For those who wish to understand the details or customize the implementation, follow these steps:

### Step 1: Create the Project and Install the Package

First, create a new ASP.NET Core project and install the required NuGet package:

```batch title="cmd.exe"
dotnet add package SimpleIdServer.IdServer
```

### Step 2: Configure the OpenID Server

Open your `Program.cs` file and add the following code to configure the OpenID server:

```csharp  title="Program.cs"
var scope = ScopeBuilder.CreateApiScope("api1", false).Build();
var clients = new List<Client>
{
    ClientBuilder.BuildApiClient("client", "secret").AddScope(scope).Build()
};
var scopes = new List<Scope>
{ 
    scope
};
webApplicationBuilder.AddSidIdentityServer()
    .AddDeveloperSigningCredential()
    .AddInMemoryClients(clients)
    .AddInMemoryScopes(scopes);

var app = webApplicationBuilder.Build();
app.UseSid();
app.Run();
```

### Code Explanation

1. **API Scope Creation**: An API scope named `api1` is created.
2. **Client Configuration**: A client is set up with the ID `client` and secret `secret`, and the API scope is added to its configuration.
2. **Server Setup**: The identity server is configured to use in-memory clients and scopes.
4. **Development Signing...

---
### Source: hosting

# Load balancing

Load balancing is a method used to distribute incoming network traffic across multiple servers. 
This ensures that no single server becomes overwhelmed, leading to better reliability, improved performance, and high availability. 
When deploying an Identity Server behind a load balancer, special considerations must be taken to ensure consistent behavior across all server instances.

The following configuration steps are essential for running the Identity Server in a load-balanced environment.

## 1. Persist Cryptographic Keys

The cryptographic keys used for encrypting/decrypting cookies and session storage data must be **persisted**. 
This is crucial to ensure that all instances of the server can access the same keys, allowing users to seamlessly interact with different server nodes.

To persist these keys, you should use the `UseEfStore` method from the fluent API.

Here is an example in C#, where cryptographic keys are stored in a SQL Server database:

```csharp  title="Program.cs"
const string connectionString = "";
...
.AddDeveloperSigningCredential()
.UseEfStore(e =>
{
    e.UseSqlServer(connectionString, o =>
    {
        o.MigrationsAssembly("SimpleIdServer.IdServer.SqlServerMigrations");
        o.UseQuerySplittingBehavior(QuerySplittingBehavior.SplitQuery);
    });
}, e =>
{
    e.UseSqlServer(connectionString, o =>
    {
        o.MigrationsAssembly("SimpleIdServer.IdServer.SqlServerMigrations");
        o.UseQuerySplittingBehavior(QuerySplittingBehavior.SplitQuery);
    });
});
```

## 2. Configure a Persistent Distributed Cache

The distributed cache should not rely on in-memory storage. It must be persistent and accessible by all Identity Server instances. 
This cache is used to store:
* The state of the user registration process.
* Temporary codes such as OTPs or refresh tokens with a limited lifespan.

Below is an example of using SQL Server as a distributed cache:

```csharp  title="Program.cs"
services.AddDistributedSqlServerCache...

---
### Source: hosting

# NGINX

[NGINX](https://nginx.org/) is a robust, high-performance web server and reverse proxy that is widely used to manage high-traffic websites and applications. Known for its scalability and efficient handling of concurrent connections, NGINX is an ideal choice for deploying identity servers behind a secure and reliable proxy layer.

## Ensuring Proper HTTP Header Forwarding

For an identity server to operate correctly when behind NGINX, it is critical that certain HTTP headers are passed along to the identity server. In particular:

* **X-Forwarded-Proto**: This header identifies whether the client connected using HTTP or HTTPS. Its presence is essential because, without it, the URLs returned by the `/.well-known/openid-configuration` endpoint might not use the https schema, potentially leading to authentication issues.

* **X-Forwarded-For**: This header carries the original client IP address. Maintaining this information is important for monitoring and security purposes.

To handle these headers seamlessly, the identity server’s API includes a function called `ForwardHttpHeader` in the fluent API.
This function ensures that the required HTTP headers are forwarded properly, maintaining the integrity of the client’s request information.

## Meeting FAPI 2.0 Security Requirements

When operating under the security standards mandated by FAPI 2.0, additional precautions are necessary. 
The identity server must enable the FAPI security profile by invoking the `EnableFapiSecurityProfile` method available in the fluent API. 
This action internally triggers the `AddCertificateForwarding` function, which extracts client certificates (specifically X509Certificate2 objects) from the HTTP header `ssl-client-cert`.

As a consequence, your NGINX configuration must be updated to forward this client certificate information. 
This ensures that the identity server can perform the necessary certificate validations and maintain a secure authentication process.

## C# Implementat...

---
### Source: protocols

# Integrating SAML 2.0 into Your Identity Server

[SAML 2.0 (Security Assertion Markup Language 2.0)](https://www.oasis-open.org/standard/saml/) is an XML-based open standard that facilitates secure, cross-domain communication for exchanging authentication and authorization data. 
It is widely used in federated identity scenarios, enabling single sign-on (SSO) across various services. 
By leveraging SAML 2.0, organizations can improve security and streamline user access, reducing the need for multiple logins while maintaining robust identity verification.

## Adding SAML 2.0 Support to Your Identity Server

To enable SAML 2.0 capabilities on your identity server, you need to install the NuGet package `SimpleIdServer.IdServer.Saml.Idp`. 
This package equips your server with the necessary functionalities to act as a SAML 2.0 identity provider.

```bash  title="cmd.exe"
dotnet add package SimpleIdServer.IdServer.Saml.Idp
```

## Configuring the SAML 2.0 Identity Provider

After installing the package, update your `Program.cs` file to call the `AddSamlIdp` function available in the fluent API. 
This function accepts a parameter that allows you to configure various properties of the `SamlIdpOptions` class. Below is a breakdown of the key properties:

| Property | Description |
| -------- | ----------- |
| SignAuthnRequest | Indicates whether the authentication requests are signed and validated |
| RevocationMode | Specifies the mode used to check for the revocation of an X509 certificate |
| CertificateValidationMode | Defines the method for validating the certificate |
| ContactPersons | A list of contact persons; this list is returned by the `/saml/metadata` endpoint |

## Deploying Your SAML 2.0 Identity Server

Once the identity server is configured to operate as a SAML 2.0 server, you can proceed to build and add a SAML client using the `ClientBuilder`. 
The following C# example demonstrates how to configure your identity server with SAML 2.0 support:

```csharp  ti...

---
### Source: protocols

# Integrating WS-Federation into Your Identity Server

WS-Federation is a protocol that enables secure identity federation across disparate systems by allowing users to authenticate once and access multiple applications and services. 
Essentially, it allows identity providers to share authentication tokens with service providers, thus supporting a seamless Single Sign-On (SSO) experience even across different security realms.

## Installing the WS-Federation Package

To enable your identity server to act as a WS-Federation server, you must first install the NuGet package `SimpleIdServer.IdServer.WsFederation`. 
This package provides the necessary components to integrate WS-Federation into your server, ensuring that the proper authentication mechanisms are available.

```bash  title="cmd.exe"
dotnet add package SimpleIdServer.IdServer.WsFederation
```

## Configuring WS-Federation

Once the package is installed, you need to register the WS-Federation authentication method. 
To do this, edit your `Program.cs` file and call the `AddWsFederation` function from the fluent API. 
This method accepts a parameter that allows you to adjust various properties of the `IdServerWsFederationOptions`. 
Key configurable properties include:

| Property | Description |
| -------- | ----------- |
| DefaultKid | Key identifier used to retrieve the key that signs the response. |
| DefaultTokenType | Specifies the SAML2.0 assertion format. The default is set to `urn:oasis:names:tc:SAML:2.0:assertion`. |
| DefaultNameIdentifierFormat | Specifies the format of the NameID property. The default is `urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified`.  |

## Creating a WS-Federation Client

After configuring WS-Federation, use the `ClientBuilder` to create a WS-Federation client. 
This client will represent a service that uses WS-Federation for authentication. An example of creating a client is shown below:

```csharp
var clients = new List<Client>
{
    WsClientBuilder.BuildWsFederationCli...

---
### Source: idserveradmin

# Load balancing

When an administration site is deployed across multiple instances behind a load balancer, it is crucial that all instances share the same cryptographic keys. 
Without a consistent key store, users might experience failed authentications or session inconsistencies because each server could potentially use different keys to encrypt and decrypt data. Persisting these keys in a centralized location ensures that every instance of the administration site can access the necessary keys to operate seamlessly.

## Using a Shared Directory for Cryptographic Keys

The current best practice involves storing the cryptographic keys in a shared directory that is accessible to all instances of the administration site. 
This approach not only simplifies key management but also guarantees consistency across servers. 
By persisting the keys in a single, common location, the risk of key mismatch is minimized, and overall system reliability is enhanced.

A practical way to achieve this in a .NET environment is to edit the `Program.cs` file of your application. 
The key step involves calling the `PersistDataprotection` method from the fluent API provided by your development framework. This method takes as its parameter the path to the shared directory where the keys will be stored.

Here’s a simple example of how you might implement this in C#:

```csharp  title="Program.cs"
adminBuilder.PersistDataprotection("C:\");
```

In this code snippet, the `PersistDataprotection` method is invoked with the `DataProtectionPath` property, ensuring that the cryptographic keys are stored in a location accessible to all instances of the administration site....

---
### Source: idserveradmin

# Realm

When working with an Identity Server that supports the concept of realms, it's important to ensure that realm support is also enabled in the Admin UI. 
Without this configuration, the admin interface won't be able to properly route and manage different realms.

To activate realm support in the Admin UI, you need to modify the `Program.cs` file and enable the feature using the fluent API method `EnableRealm()`.

Here is a sample C# configuration:

```csharp  title="Program.cs"
var builder = WebApplication.CreateBuilder(args);

// Add services to the container.
builder.Services.AddRazorComponents()
    .AddInteractiveServerComponents();

builder.Services.AddIdserverAdmin("https://localhost:5001")
    .EnableRealm()
var app = builder.Build();

app.UseIdserverAdmin();
app.UseHttpsRedirection();
app.UseAntiforgery();
app.MapRazorComponents<App>()
    .AddInteractiveServerRenderMode();
app.Run();
```

Once this option is enabled, each realm will be accessible through its own dedicated URL:

```
https://localhost:5002/<realm>/clients
```

This means that if you have a realm named finance, you'll be able to manage its clients by visiting:

```
https://localhost:5002/finance/clients
```

Additionally, a list of all available realms can be retrieved from the following endpoint:

```
https://localhost:5002/availablerealms
```

Here’s an example of how it looks in the browser:

![Realms](./imgs/availablerealms.png)...

---
### Source: version-5.0.0

# SCIM

The SCIM server acts as a central repository where different representations coexist, including Users or Groups.

It can be used by the [Identity Provider](../glossary) as a provisioning source. When a user is created or updated in SCIM, their local account in the [Identity Provider](../glossary) will be automatically created or updated.

Only version 2.0 of SCIM is supported.

## Storage

The following storage options are supported. Each NuGet package contains migration scripts to create or update the database structure.

<table>
    <thead>
        <tr><th>Name</th><th>Nuget package</th><th>JSON Path</th><th>Value</th></tr>
    </thead>
    <tbody>
        <tr>
            <td rowspan="2"><b>SQLServer</b></td>
            <td rowspan="2"><a href="https://www.nuget.org/packages/SimpleIdServer.Scim.SqlServerMigrations" target="_blank">SimpleIdServer.Scim.SqlServerMigrations</a></td>
            <td>$.StorageConfiguration.ConnectionString</td>
            <td></td>
        </tr>
        <tr>
            <td>$.StorageConfiguration.Type</td>
            <td>SQLSERVER</td>
        </tr>
        <tr>
            <td rowspan="2"><b>Postgresql</b></td>
            <td rowspan="2"><a href="https://www.nuget.org/packages/SimpleIdServer.Scim.PostgreMigrations" target="_blank">SimpleIdServer.Scim.PostgreMigrations</a></td>
            <td>$.StorageConfiguration.ConnectionString</td>
            <td></td>
        </tr>
        <tr>
            <td>$.StorageConfiguration.Type</td>
            <td>POSTGRE</td>
        </tr>
        <tr>
            <td rowspan="2"><b>Mongodb</b></td>
            <td rowspan="2"></td>
            <td>$.StorageConfiguration.ConnectionString</td>
            <td></td>
        </tr>
        <tr>
            <td>$.StorageConfiguration.Type</td>
            <td>MONGODB</td>
        </tr>
        <tr>
            <td rowspan="2"><b>MYSQL</b></td>
            <td rowspan="2"><a href="https://www.nuget.org/packages/SimpleIdServer.Scim.MySQLMigrati...

---
### Source: version-5.0.0

# Glossary

| Word                  | Definition                                                                                     |
| ------------------------------ | ---------------------------------------------------------------------------------------------- |
| **API Scope** | Restrict access to the REST API/resources. |
| **Automatic Identity Provisioning Workflow** | Retrieve users from one storage and create their accounts in the local Identity Provider. |
| **Authentication Method** | A process through which the Identity Management System verifies who the user or application is. |
| **Category** | A category describes the type of client, for example, Single Page Application (SPA) |
| **Client** | The client is the application that is attempting to act on behalf of the user or access the user's resources. |
| **Enrollment Process** | Register the mobile application in the Identity Server is necessary if you wish to receive PUSH notifications. |
| **Identity And Access Management (IAM)** | Identity and Access Management (IAM) is an approach that manages and organizes all of your user identities into one system with a consistent set or rules and policies. | 
| **Identity Provider (IDP)** | An Identity Provider (IDP) is a system that creates, maintains, and manages a user's digital identity. |
| **Identity Scope** | OPENID/Identity scopes are used by a client during authentication to authorize access to a user's details, like name and picture. |
| **Just In Time Provisioning (JIT)** | Used to create users the first time they log in to an application via an external Identity Provider |
| **Manual Identity Provisioning Workflow** | Enables visitors to your web application to create a local account with the Identity Provider. |
| **Mapping Rule** | A set of rules used to transform input data into output claims. |
| **User Attribute** | A user account can contain one or more attributes or claims. Unlike the User Property, this list is not static. |
| **User prope...

---
### Source: version-5.0.0

# Overview

import ClientCertificate from './images/clientcertificate.png';
import Architecture from '@site/src/components/global/Architecture';

:::warning

When attempting to authenticate with the Identity Provider or access the administration website, a prompt will appear, requesting user credentials. Please click the 'Cancel' button to proceed to the authentication screen. SimpleIdServer is configured by default to accept client certificates.

<div style={{textAlign:"center"}}>
    <img src={ClientCertificate} style={{width: 400}} />
</div>
:::

:::info

Click on one of the elements in the architecture diagram to navigate through the documentation.

:::

<Architecture></Architecture>

SimpleIdServer is the first open-source project developed with .NET that comprehensively covers all aspects of an **Identity and Access Management** software

<table>
    <thead>
        <tr>
            <th>IAM aspects</th>
            <th>SimpleIdServer's features</th>
        </tr>
    </thead>
    <tbody>
        <tr><td rowspan="3"><b>Authentication</b></td><td>Supports multiple security protocols such as : <b>OPENID</b>, <b>SAML2.0</b> and <b>WS-Federation</b></td></tr>
        <tr><td>Configure one or more external identity providers, such as <b>Facebook</b>.</td></tr>
        <tr><td>Utilize various authentication methods such as <b>Mobile application</b>, <b>OTP Code</b>, <b>Email</b>, <b>SMS</b> and <b>Login & Password</b>.</td></tr>
        <tr><td><b>Authorization</b></td><td>Control the user's permissions in one or more applications using <b>Role-Based Access Control (RBAC)</b>.</td></tr>
        <tr><td rowspan="2"><b>User management</b></td><td>Configure one or more automatic identity provisioning workflows to fetch users automatically from <b>LDAP</b> and/or <b>SCIM 2.0</b> REST API.</td></tr>
        <tr><td>Configure one or more <b>manual identity provisioning workflows</b> that can be used by the end-user to create an account.</td></tr>
        <tr><td><b>Central...

---
### Source: tutorial

# Delegation or Impersonation

There are situations in which a REST API needs to act on behalf of users or other clients.

A subject can act on behalf of another subject in two ways: either through impersonation or delegation.

**Impersonation** occurs when the subject in a token is indistinguishable from the original one. The recipient of the token will typically be unaware that impersonation is taking place.

In case of a **Delegation** , a token contains explicit information that one subject delegates its rights to another entity. The call chain is preserved using the `act` claim.

In this tutorial, we will implement the following delegation scenario. The `SecondAPI` REST API acts on behalf of the end-user.

```mermaid
graph LR;
    Website-->|Pass access token of the user|SecondAPI-->|Pass the impersonated access token|FirstAPI
```

1. The website calls a REST API to retrieve the list of shops.
2. The REST API uses the `urn:ietf:params:oauth:grant-type:token-exchange` grant type to receive an access token valid on the `shopApiOther` scope and acts on behalf of the authenticated user. This access token is used to access the second REST API.
3. The REST API receives the access token and checks its audience.

## 1. Define the first permission

1. Open the Identity Server website at [https://localhost:5002](https://localhost:5002).
2. Open the Scopes screen and click on the `Add scope` button.
3. Select `API value` and click on next.
4. Fill-in the form like this and click on the `Save` button to confirm the creation.

| Parameter   | Value   |
| ----------- | ------- |
| Name        | shopApi |
| Description | shopApi |

5. Navigate to the new scope, then select the `API Resources` tab and click on the `Add API resource` button.
6. Fill-in the form like this and click on the `Add` button to confirm the creation.

| Parameter   | Value   |
| ----------- | ------- |
| Name        | shopApi |
| Audience    | shopApi |
| Description | shopApi |

## 2. Define the second...

---
### Source: tutorial

# Credential issuer

import VcQrCode from './images/vc-qr.png';
import WalletCredential from './images/wallet-credential.png';

A credential issuer is a protected REST API capable of issuing Verifiable Credentials.

The Digital Credentials Protocols (DPC) working group of the OPENID standard has authored a technical specification for developing Credential Issuers. For more information, please refer to the [official documentation](https://openid.net/specs/openid-4-verifiable-credential-issuance-1_0.html).

In this article, we will develop a REST API for a University capable of issuing University degrees to its students. The REST API adheres to the following technical specifications:

* Verifiable credentials are returned in the [ldp_vc](https://identity.foundation/claim-format-registry/#term:ldp-registry) format.
* The [did:key](https://w3c-ccg.github.io/did-method-key/) algorithm is utilized to transform the credential into a verifiable credential.

## 1. Configure a scope

If a `university_degree` scope is configured, then skip this step.

Utilize the administration UI to configure a new scope :

1. Open the IdentityServer website at [https://localhost:5002](https://localhost:5002).
2. On the Scopes screen, click on the `Add scope` button.
3. Select API value and click on next.
4. Fill-in the form like this and click on the Save button to confirm the creation.

| Parameter         | Value             |
| ----------------- | ----------------- |
| Name              | university_degree |
| Description       | University degree | 

## 2. Configure an application

Utilize the administration UI to configure a new OpenID client :

1. Open the IdentityServer website at https://localhost:5002.
2. In the Clients screen, click on `Add client` button.
3. Select `Credential Issuer`.
4. Fill-in the form like this and click on the `Save` button to confirm the creation.

| Parameter     | Value                    |
| ------------- | ------------------------ |
| Identifier    | Cre...

---
### Source: tutorial

# Machine to Machine (M2M)

Machine-to-machine communication (M2M communication) refers to the direct interaction and exchange of data between two or more machines without human intervention. 
It involves the automated exchange of information, commands, or instructions between devices or systems.

The appropriate grant type to use is typically the `Client Credentials Grant`.  The Client Credentials Grant allows the machine (client) to authenticate itself directly with the authorization server using its own credentials, such as a client ID and client secret. This grant type is suitable when the machine needs to access protected resources on behalf of itself, without involving any end-user interactions.

:::info
The source code of this project can be found [here](https://github.com/simpleidserver/SimpleIdServer/tree/master/samples/RequestAccessTokenM2M).
:::

To implement the M2M communication in a console application, you'll need to follow the following steps.

## 1. Configure a scope

If a `read` scope is configured, then skip this step.

Utilize the administration UI to configure a new scope :

1. Open the IdentityServer website at [https://localhost:5002](https://localhost:5002).
2. On the Scopes screen, click on the `Add scope` button.
3. Select `API value` and click on next.
4. Fill-in the form like this and click on the `Save` button to confirm the creation.

| Parameter   | Value |
| ----------- | ----- |
| Name        | read  |
| Description | Read  |

5. Navigate to the new scope, then select the `API Resources` tab and click on the `Add API resource` button.
6. Fill-in the form like this and click on the `Add` button to confirm the creation.

| Parameter | Value    |
| --------- | -------- |
| Name      | shopApi  |
| Value     | Shop API |

## 2. Configure an application

Utilize the administration UI to configure a new OpenID client :

1. Open the IdentityServer website at [https://localhost:5002](https://localhost:5002).
2. On the Clients screen, click o...

---
### Source: tutorial

# Protect an API

In this tutorial, we will explain how to protect a REST API using ASP.NET Core.

The validation of the JWT token passed in the HTTP request typically involves the following steps :

1. **Signature Verification**: The first step is to verify the token's signature to ensure its integrity and authenticity. The signature is generated using a secret key or public/private key pair. The server or verifier needs access to the appropriate key to verify the signature. This step ensures that the token has not been tampered with during transit.
2. **Expiration Check**: The token includes an expiration time (exp) claim that specifies when the token expires. The verifier checks this claim to ensure that the token has not expired. If the current time is after the expiration time, the token is considered invalid and access is denied.
3. **Issuer Validation**: The token includes an issuer claim (iss) that identifies the entity that issued the token. The verifier checks this claim to ensure that the token is issued by a trusted authority. The verifier compares the issuer claim against a list of trusted issuers or a specific issuer that it expects.
4. **Audience Verification**: The token includes an audience claim (aud) that specifies the intended audience or recipient of the token. The verifier checks this claim to ensure that the token is intended for the specific API or application. The verifier compares the audience claim against the expected audience value or a list of valid audiences.

:::info
The source code of this project can be found [here](https://github.com/simpleidserver/SimpleIdServer/tree/master/samples/ProtectRESTApiJWT).
:::

## 1. Define permission

In SimpleIdServer, a permission consists of defining a scope along with its associated resources.
A **scope** defines an action, such as `read` or `delete`, which can be executed by any client that has access to this scope.
A **resource** defines a REST API, such as `shopApi`, that can accept the access ...

---
### Source: tutorial

# Grant Management

Grant Management was introduced by FAPI 2.0. This standard aims to replace the various consent management APIs that have been developed in open banking markets, such as [OPEN BANKING UK](https://www.openbanking.org.uk/).

These capabilities include 

* Granting access and returning a `grant_id`.
* Querying the details of a grant throught a `GET`.
* Update of a grant.
* Deletion of a grant.

The standard also incorporates the use of `Rich Authorization Request (RAR)`. It enables clients to specify their detailed authorization requirements using the expressive nature of JSON data structures. For example:

```
{
   "type":"account_information",
   "actions":[
      "list_accounts",
      "read_balances",
      "read_transactions"
   ],
   "locations":[
      "https://example.com/accounts"
   ]
}
```

For more information please refer to the [official documentation](https://openid.net/specs/fapi-grant-management-01.html).

The OPENBANKING UK Standard identifies two types of Third-Party Providers (`TPPs`):

* Offer Account Information Services (`AISPs`) : gather read-only financial information.. 
* Payment Initiation Services (`PISPs`) : can access and present financial information, but also move money from a user's bank account.

In this tutorial, we will explain how to create an `AISP website` that fetches all the bank accounts of the authenticated user from an `Account REST.API Service`.

* The authorization policy implemented by the REST API is basic. It checks if the access token contains at least one authorization data type equal to list_accounts.
* The Third-Party Website requires the user's consent to access the `list_accounts` Authorization Data as well as the `openid` and `profile` scopes. When the consent is accepted, the Website stores the `grant_id` returned by the Identity Server in an in-memory store.

The `grant_id` can be used by the website to manage the lifecycle of a grant, which includes the following actions:

* Querying the gran...

---
### Source: tutorial

---
hide_table_of_contents: true
---

import DocsCards from '@site/src/components/global/DocsCards';
import DocsCard from '@site/src/components/global/DocsCard';

# Start building

## Standard applications

<DocsCards>
    <DocsCard header="Single-Page Application" href="spa">
        <p>A client-side application running in a browser.</p>
    </DocsCard>
    <DocsCard header="Regular Web Application" href="regularweb">
        <p>A server-side application running on your infrastructure.</p>
    </DocsCard>
    <DocsCard header="Protect a REST.API Service" href="protectapi">
        <p>An API protected by SimpleIdServer.</p>
    </DocsCard>
    <DocsCard header="Machine to Machine" href="m2m">
        <p>Machine-to-machine method of communication.</p>
    </DocsCard>
</DocsCards>

# Applications compliant with FAPI 2.0

According to the [specification](https://openid.bitbucket.io/fapi/fapi-2_0-security-profile.html), there is no mechanism that would allow `public clients` to be secured to the same degree.

<DocsCards>
    <DocsCard header="Highly secured Regular Web Application" href="highlysecuredregularweb">
        <p>A server-side application running on your infrastructure compliant with the FAPI recommendations.</p>
    </DocsCard>
    <DocsCard header="Client-Initiated Backchannel" href="ciba">
        <p>Authentication process on behalf of the end-user.</p>
    </DocsCard>
    <DocsCard header="Grant Management" href="grantmgt">
        <p>Consent management APIs that have been developed in open banking markets.</p>
    </DocsCard>
</DocsCards>

# Credential issuer

<DocsCards>
    <DocsCard header="Credential issuer" href="credentialissuer">
        <p>Issue Verifiable Credentials</p>
    </DocsCard>
</DocsCards>

# Other applications

<DocsCards>
    <DocsCard header="WS-Federation RP" href="wsfederation">
        <p>A server-side application running on your infrastructure that utilizes WS-Federation.</p>
    </DocsCard>
    <DocsCard header="SAML2.0 SP" hre...

---
### Source: tutorial

# Highly Secured regular Web Application

In this tutorial, we will provide a comprehensive explanation of the process involved in creating a highly secure regular Web Application that adheres to all the security recommendations outlined in the FAPI (Financial-grade API) specifications. The FAPI specifications can be found at [https://openid.net/specs/fapi-2_0-baseline.html#name-requirements-for-clients](https://openid.net/specs/fapi-2_0-baseline.html#name-requirements-for-clients) :

* The client shall support `MTLS` or `DPoP` as mechanism for sender-constrained access tokens.
* The client shall include `request` or `request_uri` parameter as defined in Section 6 of [OIDC](https://openid.net/specs/openid-connect-core-1_0.html) in the authentication request.
* If the Authorization Request is too large for example a [Rich Authorization Request](https://datatracker.ietf.org/doc/html/draft-ietf-oauth-rar-23), then it is recommended to use [Pushed Authorization Request (PAR)](https://datatracker.ietf.org/doc/html/rfc9126).
* [JWT-Secured OAUTH2.0 authorisation response](https://openid.net/specs/openid-financial-api-jarm.html) (JARM) is used to sign and / or encrypt the authorisation response, it protects against replay, credential leaks and mix-up attacks.
* The `PS256` or `ES256` algorithms must be used.

Based on the algorithm you have chosen to implement for Proof of Possession, please refer to the appropriate chapter to configure your highly secure web application

:::info
The source code of this project can be found [here](https://github.com/simpleidserver/SimpleIdServer/tree/master/samples/HighlySecuredServersideWebsite).
:::

## MTLS

The website will be configured with the following settings:

| Configuration                            | Value           |
| ---------------------------------------- | --------------- |
| Client Authentication Method             | tls_client_auth |
| Authorization Signed Response Algorithm  | ES256           | 
| Identity Token Sig...

---
### Source: tutorial

# Client-Initiated Backchannel Authentication (CIBA)

import MobileNotification from './images/mobile-notification.png';

Client-Initiated Backchannel Authentication (CIBA) is an authentication flow where the client application initiates the authentication process on behalf of the end-user. 
It is designed for scenarios where the end-user may not have a browser or cannot actively participate in the authentication process.

According to the specification found at [https://openid.net/specs/openid-client-initiated-backchannel-authentication-core-1_0.html](https://openid.net/specs/openid-client-initiated-backchannel-authentication-core-1_0.html), Client-Initiated Backchannel Authentication (CIBA) is not applicable to Public Clients. Only Confidential Clients, such as Console Applications, Websites, or REST APIs, are eligible to use CIBA.

The CIBA specification defines two types of devices:

* `Consumption Device` : This device initiates the CIBA flow by interacting with the OPENID Server.
* `Authentication Device` : This device receives notifications coming from the OPENID Server.

A classical use case is an E-Commerce REST API requesting an access token from the OPENID Server of the Bank. In this scenario, the `Consumption Device` is represented by the REST API, and the `Authentication Device` is the Bank Mobile Application. The Bank Mobile Application receives notifications from the OPENID Server. When the end-user accepts the consent, the Consumption Device can obtain an access token and interact with the Bank API to initiate the money transfer.

In this tutorial, we will explain how to create a Console Application (`Consumption Device`) that initiates a CIBA Authentication Request and obtains an Access Token by polling the `Token` endpoint.

The client will have the following configuration:

| Configuration                            | Value           |
| ---------------------------------------- | --------------- |
| Client Authentication Method             | tls_c...

---
### Source: advancedsettings

# Auditing

The administration UI contains an auditing screen used to search for events.

![Monitoring](images/monitoring-1.png)

Following events are present :

* AuthorizationFailureEvent
* AuthenticationSuccessEvent
* ClientAuthenticationFailureEvent
* ClientAuthenticationSuccessEvent
* ClientRegisteredFailureEvent
* ClientRegisteredSuccessEvent
* ConsentGrantedEvent
* ConsentRevokedEvent
* TokenIntrospectionFailureEvent
* TokenIntrospectionSuccessEvent
* TokenIssuedFailureEvent
* TokenIssuedSuccessEvent
* TokenRevokedFailureEvent
* TokenRevokedSuccessEvent
* UserInfoFailureEvent
* UserInfoSuccessEvent
* UserLoginSuccessEvent
* UserLogoutSuccessEvent
* PushedAuthorizationRequestSuccessEvent
* PushedAuthorizationRequestFailureEvent...

---
### Source: iam

# Authentication methods

An [Authentication Method](../glossary) is of utmost importance as it ensures that the incoming user is indeed the person they claim to be

During the authentication process, the end-user presents their credentials to the [Identity Provider](../glossary). These credentials must be sufficiently complex and unique to the end-user, as any compromise could enable malicious use, allowing unauthorized access to another user's account.

Credentials can take various forms:
* A message signed by a cryptographic key owned by the end-user.
* A password.
* An OTP code generated by a mobile device.
* An OTP code sent by the Identity Server via email or SMS.

Each type of credential carries different security risks. For instance, using a password is riskier than using a cryptographic key. When configuring the manual identity provisioning workflow, it is essential to consider these security risks.

SimpleIdServer supports multiple authentication mechanisms.

| Code         | Name               | Description                                           |
| ------------ | ------------------ | ----------------------------------------------------- |
| **pwd**      | Password           | Login & Password                                      |
| **sms**      | SMS                | Send an OTP code via SMS                              |
| **email**    | Email              | Send an OTP code via email                            |
| **webauthn** | WebAuthn           | Utilize a FIDO-compliant device from your web browser |
| **mobile**   | Mobile application | Scan the QR code with the mobile application          |

## SMS

The SMS authentication module utilizes the [Twilio API](https://pages.twilio.com/) to send SMS messages to mobile devices.

Before you can use this module, you need to update its configuration.

To obtain the `Account SID`, `Auth Token`, and `Phone number of the sender` please refer to the [official documentation](https://www.twilio.com/docs/messa...

---
### Source: iam

# OPENID

The SimpleIdServer's [Identity Provider](../glossary) can act as an OPENID server.

## Supported Grant Types

The following Grant Types are supported

| Name                                                 | RFC  |
| ---------------------------------------------------- | ---- |
| authorization_code                                   | [https://datatracker.ietf.org/doc/html/rfc6749#section-1.3.1](https://datatracker.ietf.org/doc/html/rfc6749#section-1.3.1)     |
| client_credentials                                   | [https://datatracker.ietf.org/doc/html/rfc6749#section-4.4](https://datatracker.ietf.org/doc/html/rfc6749#section-4.4)     |
| password                                             | [https://datatracker.ietf.org/doc/html/rfc6749#section-1.3.3](https://datatracker.ietf.org/doc/html/rfc6749#section-1.3.3)     |
| refresh_token                                        | [https://datatracker.ietf.org/doc/html/rfc6749#section-1.5](https://datatracker.ietf.org/doc/html/rfc6749#section-1.5)     |
| urn:openid:params:grant-type:ciba                    | [https://openid.net/specs/openid-client-initiated-backchannel-authentication-core-1_0.html](https://openid.net/specs/openid-client-initiated-backchannel-authentication-core-1_0.html)     |
| urn:ietf:params:oauth:grant-type:device_code         | [https://www.ietf.org/rfc/rfc8628.html#section-3.4](https://www.ietf.org/rfc/rfc8628.html#section-3.4)     |
| urn:ietf:params:oauth:grant-type:pre-authorized_code | [https://openid.net/specs/openid-4-verifiable-credential-issuance-1_0-10.html](https://openid.net/specs/openid-4-verifiable-credential-issuance-1_0-10.html)     |
| urn:ietf:params:oauth:grant-type:uma-ticket          | [https://docs.kantarainitiative.org/uma/wg/rec-oauth-uma-grant-2.0.html](https://docs.kantarainitiative.org/uma/wg/rec-oauth-uma-grant-2.0.html)     |
| urn:ietf:params:oauth:grant-type:token-exchange | [https://datatracker.ietf.org/doc/html/rfc8693](https://datatracker.ietf.org/doc/ht...

---
### Source: iam

# Automatic

import DocsCards from '@site/src/components/global/DocsCards';
import DocsCard from '@site/src/components/global/DocsCard';

The [Automatic Identity Provisioning](../glossary) workflow in SimpleIdServer can be configured to extract users from various types of storage and create their accounts in the local [Identity Provider](../glossary).

The workflow consists of two steps:

1. **Extract** : Retrieve users from the storage and store the results in CSV files. Only new or modified users are extracted.
2. **Import** : Read CSV files and create or update the local accounts.

There are two supported types of storage.

<DocsCards>
    <DocsCard header="LDAP" href="#ldap">
    </DocsCard>
    <DocsCard header="SCIM" href="#scim">
    </DocsCard>
</DocsCards>

## LDAP

To configure automatic identity provisioning with LDAP, follow these steps :

1. Navigate to the `Identity Provisioning` menu and click on the `Automatic Identity Provisioning` button.
2. Select `LDAP`.
3. Navigate to the `Properties` tab.
4. Update the properties with the appropriate values

| Key                          | Description                                                                                        | Default value               |
| ---------------------------- | -------------------------------------------------------------------------------------------------- | --------------------------- |
| Server                       | DNS of your server                                                                                 | localhost                   |
| Port                         | LDAP Port                                                                                          | 389                         |
| Bind DN                      | DN of the LDAP Admin                                                                               | cn=admin,dc=xl,dc=com       |
| Bind Credentials             | Password of the LDAP Admin                                         ...

---
### Source: developer

# Identity Server

## Nuget Packages

| Name                         | Description                            |
| ---------------------------- | -------------------------------------- |
| SimpleIdServer.IdServer      | Identity Server (OPENID)               |
| SimpleIdServer.IdServer.Pwd  | Login / Password authentication module |
| SimpleIdServer.Configuration | Manage the configuration               |

## Quick Start

Open a command prompt and execute the following commands to create the directory structure for the solution.

```
mkdir IdentityService
cd IdentityService
mkdir src
dotnet new sln -n IdentityService
```

Create a web project named IdentityService and install the  `SimpleIdServer.IdServer`,  `SimpleIdServer.IdServer.Pwd`, `SimpleIdServer.Configuration` Nuget packages.

```
cd src
dotnet new web -n IdentityService
cd IdentityService
dotnet add package SimpleIdServer.IdServer
dotnet add package SimpleIdServer.IdServer.Pwd
dotnet add package SimpleIdServer.Configuration
```

Add the `IdentityService` project to your Visual Studio solution.

```
cd ..\..
dotnet sln add ./src/IdentityService/IdentityService.csproj
```

Open the Visual Studio Solution, add a `DefaultConfiguration.cs` file, and copy the following content. 
This class contains the default Scopes, Clients, Users, and Realms.

```
public class DefaultConfiguration
{
    public static Scope CredentialTemplates = new Scope
    {
        Id = Guid.NewGuid().ToString(),
        Type = ScopeTypes.APIRESOURCE,
        Name = "credential_templates",
        Realms = new List<SimpleIdServer.IdServer.Domains.Realm>
        {
            SimpleIdServer.IdServer.Constants.StandardRealms.Master
        },
        Protocol = ScopeProtocols.OAUTH,
        IsExposedInConfigurationEdp = true,
        CreateDateTime = DateTime.UtcNow,
        UpdateDateTime = DateTime.UtcNow
    };

    public static ICollection<Scope> Scopes => new List<Scope>
    {
        SimpleIdServer.IdServer.Constants.StandardScopes.Ope...

---
### Source: installation

# DOTNET Template

Install SimpleIdServer templates.

```
dotnet new --install SimpleIdServer.Templates
```

This will add the following templates

| Command line                 | Description                                                                                      |
| ---------------------------- | ------------------------------------------------------------------------------------------------ |
| dotnet new idserver          | Create Identity Server. By default, Entity Framework is configured to use SQLServer              |
| dotnet new idserverwebsite   | Create Identity Server website. By default, Entity Framework is configured to use SQLServer      |
| dotnet new scim              | Create SCIM Server.                                                                              |
| dotnet new credissuer        | Create credential issuer API.                                                                    |
| dotnet new credissueradminui | Create credential issuer administration UI.                                                      |

## Create Visual Studio Solution

Open a command prompt and execute the following commands to create the directory structure for the solution.

```
mkdir Quickstart
cd Quickstart
mkdir src
dotnet new sln -n Quickstart
```

## Create IdentityServer project

To create a web project named `IdServer` with the `SimpleIdServer.IdServer` package installed, execute the command line :

```
cd src
dotnet new idserver -n IdServer
```

The following files will be created within a new `src/IdServer` directory :

* `IdServer.csproj` : Project file with the `SimpleIdServer.IdServer` NuGet package added.
* `appsettings.json` : Contains the ConnectionString.
* `Program.cs` : Main application entry point.
* `IdServerConfiguration.cs` : Contains the `Clients`, `Resources`.

Next, add the `IdServer` project into the Visual Studio Solution

```
cd ..
dotnet sln add ./src/IdServer/IdServer.csproj
```

Run the IdServer project, ensuring...

---
### Source: version-4.0.1

# DOTNET Template

Install SimpleIdServer templates.

```
dotnet new --install SimpleIdServer.Templates
```

This will add the following templates

| Command line                 | Description                                                                                      |
| ---------------------------- | ------------------------------------------------------------------------------------------------ |
| dotnet new idserver          | Create Identity Server. By default, Entity Framework is configured to use SQLServer              |
| dotnet new idserverwebsite   | Create Identity Server website. By default, Entity Framework is configured to use SQLServer      |
| dotnet new scimef            | Create SCIM Server with EF support. By default, Entity Framework is configured to use SQLServer  |
| dotnet new scimongodb        | Create SCIM Server with MongoDB support                                                          |

## Create Visual Studio Solution

Open a command prompt and execute the following commands to create the directory structure for the solution.

```
mkdir Quickstart
cd Quickstart
mkdir src
dotnet new sln -n Quickstart
```

## Create IdentityServer project

To create a web project named `IdServer` with the `SimpleIdServer.IdServer` package installed and Entity Framework (EF) configured to use SQLServer, execute the command line :

```
cd src
dotnet new idserver -n IdServer --connectionString "Data Source=.;Initial Catalog=IdServer;Integrated Security=True;TrustServerCertificate=True"
```

The following files will be created within a new `src/IdServer` directory :

* `IdServer.csproj` : Project file with the `SimpleIdServer.IdServer` NuGet package added.
* `appsettings.json` : Contains the ConnectionString.
* `Program.cs` : Main application entry point.
* `IdServerConfiguration.cs` : Contains the `Clients`, `Resources`.

Next, add the `IdServer` project into the Visual Studio Solution

```
cd ..
dotnet sln add ./src/IdServer/IdServer.csproj
```
...

---
### Source: openidconnect

# Specifications

SimpleIdServer implements the following specifications

**OpenID Connect**

* OpenID Connect Core 1.0 ([specification](https://openid.net/specs/openid-connect-core-1_0.html))
* OpenID Connect Discovery 1.0 ([specification](https://openid.net/specs/openid-connect-discovery-1_0.html))
* OpenID Connect RP-Initiated Logout 1.0 ([specification](https://openid.net/specs/openid-connect-rpinitiated-1_0.html))
* OpenID Connect Session Management 1.0 ([specification](https://openid.net/specs/openid-connect-session-1_0.html))
* OpenID Connect Front-Channel Logout 1.0 ([specification](https://openid.net/specs/openid-connect-frontchannel-1_0.html))
* OpenID Connect Back-Channel Logout 1.0 ([specification](https://openid.net/specs/openid-connect-backchannel-1_0.html))
* OAuth 2.0 Multiple Response Type Encoding Practices ([specification](https://openid.net/specs/oauth-v2-multiple-response-types-1_0.html))
* OAuth 2.0 Form Post Response Mode ([specification](https://openid.net/specs/oauth-v2-form-post-response-mode-1_0.html))

**OAuth 2**

* OAuth 2.0 ([RFC 6749](http://tools.ietf.org/html/rfc6749))
* OAuth 2.0 Bearer Token Usage ([RFC 6750](http://tools.ietf.org/html/rfc6750))
* JSON Web Token ([RFC 7519](http://tools.ietf.org/html/rfc7519))
* OAuth 2.0 Token Revocation ([RFC 7009](https://tools.ietf.org/html/rfc7009))
* OAuth 2.0 Token Introspection ([RFC 7662](https://tools.ietf.org/html/rfc7662))
* Proof Key for Code Exchange by OAuth Public Clients ([RFC 7636](https://tools.ietf.org/html/rfc7636))
* OAuth 2.0 JSON Web Tokens for Client Authentication ([RFC 7523](https://tools.ietf.org/html/rfc7523))
* OAuth 2.0 Device Authorization Grant ([RFC 8628](https://tools.ietf.org/html/rfc8628))
* Proof-of-Possession Key Semantics for JSON Web Tokens ([RFC 7800](https://tools.ietf.org/html/rfc7800))
* OAuth 2.0 Mutual TLS Client Authentication and Certificate-Bound Access Tokens ([RFC 8705](https://tools.ietf.org/html/rfc8705))
* OAuth 2.0 Token Exchange ([RFC 8693](...

---
### Source: openidconnect

# Supported grant types

## Authorization Code

The Authorization Code grant type is an OAuth 2.0 flow that allows a client application to request authorization to access protected resources on behalf of a user. 
It is commonly used when the client application is a web application running on a server.

Here's a step-by-step explanation of how the Authorization Code grant type works:

1. The client application redirects the user to an authorization server with the necessary parameters. These parameters typically include the client ID, the requested scope of access, a redirect URI, and a response type set to "code."
2. The user is presented with a login screen by the authorization server and enters their credentials.
3. Once authenticated, the authorization server presents the user with a consent screen, requesting their permission to grant the requested access rights to the client application.
4. If the user grants permission, the authorization server redirects the user back to the client application's redirect URI, along with an authorization code. The redirect URI is provided as part of the initial request in step 1.
5. The client application receives the authorization code from the redirect URI.
6. The client application makes a back-end request to the authorization server, providing the authorization code, the client secret (if applicable), and the redirect URI.
7. The authorization server verifies the provided information, including validating the authorization code and verifying the client's identity. If the verification is successful, the authorization server generates an access token and, optionally, a refresh token.
8. The authorization server responds to the client application with an access token and, if issued, a refresh token. The access token is a short-lived token that grants access to protected resources. The refresh token is a long-lived token that can be used to obtain a new access token when the current one expires.
9. The client application can th...

---
### Source: openidconnect

# Dynamic client registration API

The Dynamic Client Registration API is an optional feature provided by the OAuth 2.0 framework that allows client applications to dynamically register themselves with an authorization server. 
This API enables client applications to programmatically provide information about themselves to the server, eliminating the need for manual registration and configuration.

Here's an overview of how the Dynamic Client Registration API works:

1. Registration Request: The client application sends a registration request to the authorization server's registration endpoint, typically using the HTTP POST method. The request contains a set of parameters that provide information about the client application, such as its name, redirect URIs, supported grant types, client type, etc.
2. Registration Response : The authorization server processes the registration request and responds with a registration response. This response includes important information for the client application, such as a unique client identifier (client_id) and a client secret (client_secret). The response may also contain other metadata or configuration information specific to the authorization server's implementation.

By using the Dynamic Client Registration API, client applications can automate the registration process, reduce manual configuration efforts, and ensure compatibility with the authorization server's requirements. 
It provides flexibility for client applications to dynamically adjust their registration details as needed, enhancing the overall efficiency and scalability of the OAuth 2.0 ecosystem. 

### API Calls

Obtain an access token that is valid for the registration scope.

```
POST: https://<domainUri>/token

Content-Type: x-www-form-urlencoded

client_id=registerClient
&grant_type=client_credentials
&client_secret=password
&scope=register
```

Send the following request to create a minimalist client :

**Request**

```
POST: https://<domainUri>/register

Aut...

---
### Source: openidconnect

# Level of assurance

The Requested Authentication Context Class Reference (ACR) is a parameter used in authentication protocols, such as OpenID Connect, to specify the level or type of authentication required by the client. 
It helps in defining the authentication requirements for a particular request.

When a client initiates an authentication request, it can include the ACR parameter to indicate the desired level of assurance or specific authentication method. 
The value of the ACR parameter can be a predefined string or a custom value agreed upon by the client and the server.

The server receiving the authentication request can then evaluate the ACR value and determine how to fulfill the requested authentication requirements. 
It may prompt the user for specific authentication factors, such as a username and password, multi-factor authentication, or any other mechanism supported by the server.

By utilizing the Requested ACR, clients can communicate their authentication preferences to the server, allowing for flexible and tailored authentication experiences based on the desired security level or specific requirements of the client application.

### Api Call

The `acr_values` parameter is defined by the OpenID Specification and serves to indicate the desired level of authentication requested by the client application.

If there is an ACR named `sid-2` configured with authentication methods such as pwd (password) and email, you can proceed by executing the following request :

```
GET /authorization?
   response_type=code&
   &client_id=your_client_id
   &redirect_uri=https://your-app.com/callback
   &scope=openid profile
   &state=1234567890
   &acr_values=sid-2
```

First, the user-agent will be redirected to the login page where the user will enter their login credentials (username and password). Upon successful submission, the user-agent will be further redirected to the email page, where the user will input the OTP (One-Time Password) code.

The identity toke...

---
### Source: tutorial

# Grant Management

Grant Management has been introduced by FAPI 2.0. This standard aims to replace the various consent management APIs that have been developed in open banking markets.

These capabilities include 

* Granting access and returning a `grant_id`.
* Querying the details of a grant throught a `GET`.
* Update of a grant.
* Deletion of a grant.

The standard also incorporates the use of Rich Authorization Request (RAR). It enables clients to specify their detailed authorization requirements using the expressive nature of JSON data structures. For example:

```
{
   "type":"account_information",
   "actions":[
      "list_accounts",
      "read_balances",
      "read_transactions"
   ],
   "locations":[
      "https://example.com/accounts"
   ]
}
```

For more information please refer to the [official documentation](https://openid.net/specs/fapi-grant-management-01.html).

In this tutorial, we will explain how to create a `Third Party Website (Server Site Web App)` that fetches all the bank accounts of the authenticated user from a `REST.API service`.

* The authorization policy implemented by the REST API is basic. It checks if the access token contains at least one authorization data type equal to list_accounts.
* The Third-Party Website requires the user's consent to access the `list_accounts` Authorization Data as well as the `openid` and `profile` scopes. When the consent is accepted, the Website stores the `grant_id` returned by the Identity Server in an in-memory store.

The `grant_id` can be used by the website to manage the lifecycle of a grant, which includes the following actions:

* Querying the grant.
* Revoke the grant.

The Third-Party website will have the following configuration:

| Configuration                            | Value                                                         |
| ---------------------------------------- | ------------------------------------------------------------- |
| Client Authentication Method             | ...

---
### Source: tutorial

---
hide_table_of_contents: true
---

import DocsCards from '@site/src/components/global/DocsCards';
import DocsCard from '@site/src/components/global/DocsCard';

# Start building

## Choose your application

<DocsCards>
    <DocsCard header="Single-Page Application" href="/docs/tutorial/spa">
        <p>A client-side application running in a browser.</p>
    </DocsCard>
    <DocsCard header="Regular Web Application" href="/docs/tutorial/regularweb">
        <p>A server-side application running on your infrastructure.</p>
    </DocsCard>
    <DocsCard header="Protect a REST.API Service" href="/docs/tutorial/protectapi">
        <p>An API protected by SimpleIdServer.</p>
    </DocsCard>
    <DocsCard header="Machine to Machine" href="/docs/tutorial/m2m">
        <p>Machine-to-machine method of communication.</p>
    </DocsCard>
</DocsCards>

# Start building applications compliant with FAPI

According to the [specification](https://openid.bitbucket.io/fapi/fapi-2_0-security-profile.html), there is no mechanism that would allow `public clients` to be secured to the same degree.

<DocsCards>
    <DocsCard header="Highly secured Regular Web Application" href="/docs/tutorial/highlysecuredregularweb">
        <p>A server-side application running on your infrastructure compliant with the FAPI recommendations.</p>
    </DocsCard>
    <DocsCard header="Client-Initiated Backchannel" href="/docs/tutorial/ciba">
        <p>Authentication process on behalf of the end-user.</p>
    </DocsCard>
    <DocsCard header="Grant Management" href="/docs/tutorial/grantmgt">
        <p>Consent management APIs that have been developed in open banking markets.</p>
    </DocsCard>
</DocsCards>...

---
### Source: tutorial

# Highly Secured regular Web Application

In this tutorial, we will provide a comprehensive explanation of the process involved in creating a highly secure regular Web Application that adheres to all the security recommendations outlined in the FAPI (Financial-grade API) specifications. The FAPI specifications can be found at [https://openid.net/specs/fapi-2_0-baseline.html#name-requirements-for-clients](https://openid.net/specs/fapi-2_0-baseline.html#name-requirements-for-clients) :

* The client shall support MTLS as mechanism for sender-constrained access tokens.
* The client shall include `request` or `request_uri` parameter as defined in Section 6 of [OIDC](https://openid.net/specs/openid-connect-core-1_0.html) in the authentication request.
* If the Authorization Request is too large for example a [Rich Authorization Request](https://datatracker.ietf.org/doc/html/draft-ietf-oauth-rar-23), then it is recommended to use [Pushed Authorization Request (PAR)](https://datatracker.ietf.org/doc/html/rfc9126).
* [JWT-Secured OAUTH2.0 authorisation response](https://openid.net/specs/openid-financial-api-jarm.html) (JARM) is used to sign and / or encrypt the authorisation response, it protects against replay, credential leaks and mix-up attacks.
* The PS256 or ES256 algorithms must be used.

The website will be configured with the following settings:

| Configuration                            | Value           |
| ---------------------------------------- | --------------- |
| Client Authentication Method             | tls_client_auth |
| Authorization Signed Response Algorithm  | ES256           | 
| Identity Token Signed Response Algorithm | ES256           |
| Request Object Signed Response Algorithm | ES256           |
| Pushed Authorization Request             | Yes             |
| Response Mode                            | jwt             |

:::info
The source code of this project can be found [here](https://github.com/simpleidserver/SimpleIdServer/tree/master/samp...

---
### Source: tutorial

# Client-Initiated Backchannel Authentication (CIBA)

Client-Initiated Backchannel Authentication (CIBA) is an authentication flow where the client application initiates the authentication process on behalf of the end-user. 
It is designed for scenarios where the end-user may not have a browser or cannot actively participate in the authentication process.

According to the specification found at [https://openid.net/specs/openid-client-initiated-backchannel-authentication-core-1_0.html](https://openid.net/specs/openid-client-initiated-backchannel-authentication-core-1_0.html), Client-Initiated Backchannel Authentication (CIBA) is not applicable to Public Clients. Only Confidential Clients, such as Console Applications, Websites, or REST APIs, are eligible to use CIBA.

In this tutorial, we will explain how to create a Console Application that initiates a CIBA Authentication Request and obtains an Access Token by polling the `Token` endpoint.

The client will have the following configuration:

| Configuration                            | Value           |
| ---------------------------------------- | --------------- |
| Client Authentication Method             | tls_client_auth |

:::info
The source code of this project can be found [here](https://github.com/simpleidserver/SimpleIdServer/tree/master/samples/DeviceUseCIBA).
:::

To implement the CIBA in a console application, you'll need to follow the following steps.

## 1. Configure a client certificate

Utilize the administration UI to create a client certificate.

1. Open the IdentityServer website at [https://localhost:5002](https://localhost:5002).
2. In the Certificate Authorities screen, choose a Certificate Authority from the available options. Remember that the selected Certificate Authority should be trusted by your machine. You can download the certificate and import it into the appropriate Certificate Store.
3. Click on the `Client Certificates` tab and then proceed to click on the `Add Client Certificate` ...

---
### Source: identityprovisioning

# SCIM

Users stored in SCIM can be imported into the Identity Server.

In this tutorial, we will explain how to import users from SCIM to the Identity Server.

## Create some users

Open POSTMAN and execute the following requests to create two users.

**First request**

```
HTTP POST : http://localhost:5003/Users

Authorization Bearer ba521b3b-02f7-4a37-b03c-58f713bf88e7

Content
{
  "schemas": [
    "urn:ietf:params:scim:schemas:core:2.0:User",
    "urn:ietf:params:scim:schemas:extension:enterprise:2.0:User"
  ],
  "userName": "firstUser",
  "active": true,
  "displayName": "lennay",
  "externalId": "e1f4c134-2dec-4754-bb50-9e786e4ecae9",
  "department": "Department",
  "name": {
    "formatted": "Andrew Ryan",
    "familyName": "Ryan",
    "givenName": "Andrew"
  },
  "emails": [
    {
      "primary": true,
      "type": "work",
      "value": "andrew@gmail.com"
    },
    {
      "primary": false,
      "type": "home",
      "value": "andrewhome@gmail.com"
    }
  ]
}
```

**Second request**

```
HTTP POST : http://localhost:5003/Users

Authorization Bearer ba521b3b-02f7-4a37-b03c-58f713bf88e7

Content
{
  "schemas": [
    "urn:ietf:params:scim:schemas:core:2.0:User",
    "urn:ietf:params:scim:schemas:extension:enterprise:2.0:User"
  ],
  "userName": "secondUser",
  "active": true,
  "displayName": "lennay",
  "externalId": "e1f4c134-2dec-4754-bb50-9e786e4ecae9",
  "department": "Department",
  "name": {
    "formatted": "Andrew Ryan",
    "familyName": "Ryan",
    "givenName": "Andrew"
  },
  "emails": [
    {
      "primary": true,
      "type": "work",
      "value": "andrew@gmail.com"
    },
    {
      "primary": false,
      "type": "home",
      "value": "andrewhome@gmail.com"
    }
  ]
}
```

## Extract

Browse the [administration UI](http://localhost:5002), navigate to the `Identity Provisioning` screen, and click on `SCIM`.

In the `Properties` tab, you can update the attributes of the extraction job

| Field                       | Description       ...

---
### Source: idmanagement

# System for Cross-domain Identity Management

The System for Cross-domain Identity Management (SCIM) protocol version 2.0 is utilized for managing the Identity.

By default, the API is protected by an API Key. 
Any client wishing to execute an operation must include one of the following keys in the `Authorization` header.

| Owner    | Value                                |
| -------- | ------------------------------------ |
| IdServer | ba521b3b-02f7-4a37-b03c-58f713bf88e7 |
| AzureAd  | 1595a72a-2804-495d-8a8a-2c861e7a736a |

The keys have access to the following scopes

| Scope                | Description                       |
| -------------------- | --------------------------------- |
| query_scim_resource  | Retrieve resource attributes      |
| add_scim_resource    | Add resource                      |
| delete_scim_resource | Delete resource                   |
| update_scim_resource | Update resource                   |
| bulk_scim_resource   | Allows to execute bulk operations |

To automatically add users from SCIM to the Identity Server, an Identity Provisioning process must be configured.
For more information, [read the documentation](/docs/identityprovisioning/scim.md)....

---
### Source: idmanagement

# SCIM - Example messages

## POST User

Minimal request for creating a user, username is the only mandatory field.

**Request**

```
HTTP POST: https://<domainUri>/Users

Authorization: Bearer ba521b3b-02f7-4a37-b03c-58f713bf88e7 

{
    "schemas": ["urn:ietf:params:scim:schemas:core:2.0:User"],
    "externalId": "external",
    "userName": "sid",
    "name": {
        "formatted": "formatted",
        "givenName": "givenName",
        "middleName": "middleName",
        "familyName": "familyName"
    }
}
```

**Response**

```
{
  "id": "6dc4ceb0-b376-4d4c-9ef0-e6c25e359754",
  "userName": "sid",
  "name": {
    "formatted": "formatted",
    "givenName": "givenName",
    "middleName": "middleName",
    "familyName": "familyName"
  },
  "groups": [],
  "photos": [],
  "roles": [],
  "emails": [],
  "x509Certificates": [],
  "ims": [],
  "addresses": [],
  "entitlements": [],
  "phoneNumbers": [],
  "meta": {
    "resourceType": "User",
    "created": "2023-06-12T11:12:45.0268402Z",
    "lastModified": "2023-06-12T11:12:45.0269172Z",
    "version": 0,
    "location": "https://localhost:5003/Users/6dc4ceb0-b376-4d4c-9ef0-e6c25e359754"
  },
  "externalId": "external",
  "schemas": [
    "urn:ietf:params:scim:schemas:core:2.0:User"
  ]
}
```

## GET User

### Get one user

**Request**

```
HTTP GET: https://<domainUri>:5003/Users/<id>

Authorization: Bearer ba521b3b-02f7-4a37-b03c-58f713bf88e7
```

### Search users

**Request**

```
HTTP GET: https://<domainUri>:5003/Users?filter=(emails[type eq "home"]) and (active eq false)

Authorization: Bearer ba521b3b-02f7-4a37-b03c-58f713bf88e7
``` 

The filter parameter must contain at least one valid expression. Each expression must contain an attribute name followed by an attribute operator and optional value.

The operators supported in the expression are listed below :

| Operator | Description              | Behavior                                                                                                            ...

---
### Source: fapi

# Financial-grade API (FAPI)

SimpleIdServer supports the Financial-grade API profile.

It is a highly secured OAuth profile that aims to provide specific implementation, guideline for security and interoperability.
It can be applied to APIs in any Market area that requires a higher level of security than provided by standard OAuth or OpenID Connect for example : Open Banking.

**FAPI 1.0**

* Financial-grade API Security Profile 1.0 - Part 1: Baseline ([specification](https://openid.net/specs/openid-financial-api-part-1-1_0.html))
* Financial-grade API Security Profile 1.0 - Part 2: Advanced ([specification](https://openid.net/specs/openid-financial-api-part-2-1_0.html))
* JWT Secured Authorization Response Mode for OAuth 2.0 ([specification](https://openid.net/specs/oauth-v2-jarm-final.html))

**FAPI 2.0**

* FAPI: Client Initiated Backchannel Authentication (CIBA) Profile ([specification](https://bitbucket.org/openid/fapi/src/master/Financial_API_WD_CIBA.md))
* FAPI 2.0 Security Profile ([specification](https://openid.bitbucket.io/fapi/fapi-2_0-security-profile.html))
* Grant Management for OAuth 2.0 (Draft) ([specification](https://openid.bitbucket.io/fapi/oauth-v2-grant-management.html))...

---
### Source: fapi

# Grant Management for OAuth 2.0

The FAPI specification introduces the concept of a Grant Management API as part of its security profile.

The FAPI Grant Management API provides a standardized approach to managing and controlling authorization grants in the context of financial-grade applications. 

The basic design principle is that creation and update of grants is always requested using an OAuth authorization request while querying the status of a grant and revoking it are performed using the new Grant Management API.

According to the specification, a grant consists of `scopes`, `claims`, and `authorization_details`.

Here is a high-level overview of the typical flow:

1. Create grant : The client application sends an authorization request to the authorization server, including the query parameter `grant_management_action` with the value `create`.
2. Get the grant identifier : The client application utilizes the authorization code grant type to obtain an access token. Upon successful completion, the authorization server returns a `grant_id`, which will be used to manage the grant associated with the authorization.
3. Get a grant : The client application utilizes the `grant_id` to retrieve a grant from the Grant endpoint.

The client can utilize the new authorization request parameter called `grant_management_action` to update a grant.
It can have one of the following values 

| Action  | Description                                                                                             |
| ------- | ------------------------------------------------------------------------------------------------------- |
| create  | Create a fresh grant                                                                                    |
| merge   | Merge the permissions consented by the resource owner                                                   |
| replace | Change the grant to be only the permissions requested by the client and consented by the resource owner |...

---
### Source: fapi

# Security profile

The FAPI Security profile defines the security prerequisites for API resources that are safeguarded by the OAuth 2.0 Authorization request.

There are two security profiles available. The Financial-grade Security Profile 1.0 baseline is appropriate for safeguarding APIs with a moderate inherent risk. However, if a higher level of security is desired, it is recommended to utilize the Financial-grade API Security Profile 1.0 - Part 2: advanced.

We establish the default configuration for each type of client and security profile.

**Public client**

| Profile  | PKCE     | Code Challenge Method |
| -------- | -------- | --------------------- |
| Baseline | REQUIRED | S256                  |

Public clients are not supported when utilizing the advanced security profile.

**Confidential client**

| Profile  | Client Authentication methods                    | Identity Token Signed Response Alg | Request Object Signing Alg | Authorization Signed Response Alg |
| -------- | ------------------------------------------------ | ---------------------------------- | -------------------------- | --------------------------------- |
| Baseline | Mutual TLS, client_secret_jwt or private_key_jwt | ES256                              | Not required               | Not required                      |
| Advanced | Mutual TLS, client_secret_jwt or private_key_jwt | ES256                              | ES256                      | ES256                             |

The latest version of the FAPI Security Profile, version 2.0, has a wider scope compared to FAPI 1.0. It is not only focused on financial applications but is designed to be universally applicable for protected APIs that expose high-value and sensitive data. This includes applications such as e-health and e-government applications.

Main Differences to FAPI 1.0

| FAPI 1.0                             | FAPI 2.0              |
| ------------------------------------ | --------------------- |
| JAR             ...

---
### Source: fapi

# Client Initiated Backchannel Authentication (CIBA) Profile

Client Initiated Backchannel Authentication (CIBA) is an extension to the OAuth 2.0 framework that allows for authentication without user interaction. 
Traditionally, in OAuth 2.0, the user is prompted to provide their credentials directly to the authorization server during the authorization process. 
However, in scenarios where user interaction is not feasible or desired, CIBA provides an alternative mechanism.

The Client Initiated Backchannel Authentication (CIBA) process involves several steps. Here is a high-level overview of the typical flow:
1. Client Initiation: The client application sends an authentication request to the authorization server on behalf of the user. This request includes information such as the client identifier, requested scopes, and the desired authentication method.
2. Authentication Request Processing: The authorization server receives the authentication request from the client and validates the request parameters. It determines the appropriate authentication method based on the client's request and configuration.
3. User Authentication: The authorization server initiates the user authentication process. This can involve presenting a user interface, redirecting the user to an external authentication device or service, or using any other designated authentication method.
4. User Consent: If required, the authorization server obtains the user's consent for the requested scopes and permissions. This step ensures that the user explicitly approves the client's access to their protected resources.
5. Authentication Result Notification: Once the user is successfully authenticated, the authorization server sends a result notification back to the client. This notification typically includes an authentication reference (e.g., an authentication request ID) and any other relevant details.
6. Client Polling: The client periodically polls the authorization server's token endpoint, using the...

---
### Source: version-4.0.8

# SCIM

The SCIM server acts as a central repository where different representations coexist, including Users or Groups.

It can be used by the [Identity Provider](../glossary) as a provisioning source. When a user is created or updated in SCIM, their local account in the [Identity Provider](../glossary) will be automatically created or updated.

Only version 2.0 of SCIM is supported.

## Storage

The following storage options are supported. Each NuGet package contains migration scripts to create or update the database structure.

<table>
    <thead>
        <tr><th>Name</th><th>Nuget package</th><th>JSON Path</th><th>Value</th></tr>
    </thead>
    <tbody>
        <tr>
            <td rowspan="2"><b>SQLServer</b></td>
            <td rowspan="2"><a href="https://www.nuget.org/packages/SimpleIdServer.Scim.SqlServerMigrations" target="_blank">SimpleIdServer.Scim.SqlServerMigrations</a></td>
            <td>$.StorageConfiguration.ConnectionString</td>
            <td></td>
        </tr>
        <tr>
            <td>$.StorageConfiguration.Type</td>
            <td>SQLSERVER</td>
        </tr>
        <tr>
            <td rowspan="2"><b>Postgresql</b></td>
            <td rowspan="2"><a href="https://www.nuget.org/packages/SimpleIdServer.Scim.PostgreMigrations" target="_blank">SimpleIdServer.Scim.PostgreMigrations</a></td>
            <td>$.StorageConfiguration.ConnectionString</td>
            <td></td>
        </tr>
        <tr>
            <td>$.StorageConfiguration.Type</td>
            <td>POSTGRE</td>
        </tr>
        <tr>
            <td rowspan="2"><b>Mongodb</b></td>
            <td rowspan="2"></td>
            <td>$.StorageConfiguration.ConnectionString</td>
            <td></td>
        </tr>
        <tr>
            <td>$.StorageConfiguration.Type</td>
            <td>MONGODB</td>
        </tr>
        <tr>
            <td rowspan="2"><b>MYSQL</b></td>
            <td rowspan="2"><a href="https://www.nuget.org/packages/SimpleIdServer.Scim.MySQLMigrati...

---
### Source: installation

# DOTNET Template

Install SimpleIdServer templates.

```
dotnet new --install SimpleIdServer.Templates
```

This will add the following templates

| Command line                 | Description                                                                                      |
| ---------------------------- | ------------------------------------------------------------------------------------------------ |
| dotnet new idserver          | Create Identity Server. By default, Entity Framework is configured to use SQLServer              |
| dotnet new idserverwebsite   | Create Identity Server website. By default, Entity Framework is configured to use SQLServer      |
| dotnet new scim              | Create SCIM Server.                                                                              |
| dotnet new credissuer        | Create credential issuer API.                                                                    |
| dotnet new credissueradminui | Create credential issuer administration UI.                                                      |

## Create Visual Studio Solution

Open a command prompt and execute the following commands to create the directory structure for the solution.

```
mkdir Quickstart
cd Quickstart
mkdir src
dotnet new sln -n Quickstart
```

## Create IdentityServer project

To create a web project named `IdServer` with the `SimpleIdServer.IdServer` package installed, execute the command line :

```
cd src
dotnet new idserver -n IdServer
```

The following files will be created within a new `src/IdServer` directory :

* `IdServer.csproj` : Project file with the `SimpleIdServer.IdServer` NuGet package added.
* `appsettings.json` : Contains the ConnectionString.
* `Program.cs` : Main application entry point.
* `IdServerConfiguration.cs` : Contains the `Clients`, `Resources`.

Next, add the `IdServer` project into the Visual Studio Solution

```
cd ..
dotnet sln add ./src/IdServer/IdServer.csproj
```

Run the IdServer project, ensuring...

---
### Source: version-4.0.4-rc1

# DOTNET Template

Install SimpleIdServer templates.

```
dotnet new --install SimpleIdServer.Templates
```

This will add the following templates

| Command line                 | Description                                                                                      |
| ---------------------------- | ------------------------------------------------------------------------------------------------ |
| dotnet new idserver          | Create Identity Server. By default, Entity Framework is configured to use SQLServer              |
| dotnet new idserverwebsite   | Create Identity Server website. By default, Entity Framework is configured to use SQLServer      |
| dotnet new scim              | Create SCIM Server.                                                                              |

## Create Visual Studio Solution

Open a command prompt and execute the following commands to create the directory structure for the solution.

```
mkdir Quickstart
cd Quickstart
mkdir src
dotnet new sln -n Quickstart
```

## Create IdentityServer project

To create a web project named `IdServer` with the `SimpleIdServer.IdServer` package installed and Entity Framework (EF) configured to use SQLServer, execute the command line :

```
cd src
dotnet new idserver -n IdServer --storageConnectionString "Data Source=.;Initial Catalog=IdServer;Integrated Security=True;TrustServerCertificate=True" --distributedCacheConnectionString "Data Source=.;Initial Catalog=IdServer;Integrated Security=True;TrustServerCertificate=True"
```

The following files will be created within a new `src/IdServer` directory :

* `IdServer.csproj` : Project file with the `SimpleIdServer.IdServer` NuGet package added.
* `appsettings.json` : Contains the ConnectionString.
* `Program.cs` : Main application entry point.
* `IdServerConfiguration.cs` : Contains the `Clients`, `Resources`.

Next, add the `IdServer` project into the Visual Studio Solution

```
cd ..
dotnet sln add ./src/IdServer/IdServer.csproj
...

---
### Source: tutorial

---
hide_table_of_contents: true
---

import DocsCards from '@site/src/components/global/DocsCards';
import DocsCard from '@site/src/components/global/DocsCard';

# Start building

## Standard applications

<DocsCards>
    <DocsCard header="Single-Page Application" href="/docs/tutorial/spa">
        <p>A client-side application running in a browser.</p>
    </DocsCard>
    <DocsCard header="Regular Web Application" href="/docs/tutorial/regularweb">
        <p>A server-side application running on your infrastructure.</p>
    </DocsCard>
    <DocsCard header="Protect a REST.API Service" href="/docs/tutorial/protectapi">
        <p>An API protected by SimpleIdServer.</p>
    </DocsCard>
    <DocsCard header="Machine to Machine" href="/docs/tutorial/m2m">
        <p>Machine-to-machine method of communication.</p>
    </DocsCard>
</DocsCards>

# Applications compliant with FAPI 2.0

According to the [specification](https://openid.bitbucket.io/fapi/fapi-2_0-security-profile.html), there is no mechanism that would allow `public clients` to be secured to the same degree.

<DocsCards>
    <DocsCard header="Highly secured Regular Web Application" href="/docs/tutorial/highlysecuredregularweb">
        <p>A server-side application running on your infrastructure compliant with the FAPI recommendations.</p>
    </DocsCard>
    <DocsCard header="Client-Initiated Backchannel" href="/docs/tutorial/ciba">
        <p>Authentication process on behalf of the end-user.</p>
    </DocsCard>
    <DocsCard header="Grant Management" href="/docs/tutorial/grantmgt">
        <p>Consent management APIs that have been developed in open banking markets.</p>
    </DocsCard>
</DocsCards>

# Other applications

<DocsCards>
    <DocsCard header="WS-Federation RP" href="/docs/tutorial/wsfederation">
        <p>A server-side application running on your infrastructure that utilizes WS-Federation.</p>
    </DocsCard>
    <DocsCard header="SAML2.0 SP" href="/docs/tutorial/saml">
        <p>A Service Provide...

---
### Source: tutorial

# Client-Initiated Backchannel Authentication (CIBA)

Client-Initiated Backchannel Authentication (CIBA) is an authentication flow where the client application initiates the authentication process on behalf of the end-user. 
It is designed for scenarios where the end-user may not have a browser or cannot actively participate in the authentication process.

According to the specification found at [https://openid.net/specs/openid-client-initiated-backchannel-authentication-core-1_0.html](https://openid.net/specs/openid-client-initiated-backchannel-authentication-core-1_0.html), Client-Initiated Backchannel Authentication (CIBA) is not applicable to Public Clients. Only Confidential Clients, such as Console Applications, Websites, or REST APIs, are eligible to use CIBA.

The CIBA specification defines two types of devices:

* `Consumption Device` : This device initiates the CIBA flow by interacting with the OPENID Server.
* `Authentication Device` : This device receives notifications coming from the OPENID Server.

A classical use case is an E-Commerce REST API requesting an access token from the OPENID Server of the Bank. In this scenario, the `Consumption Device` is represented by the REST API, and the `Authentication Device` is the Bank Mobile Application. The Bank Mobile Application receives notifications from the OPENID Server. When the end-user accepts the consent, the Consumption Device can obtain an access token and interact with the Bank API to initiate the money transfer.

In this tutorial, we will explain how to create a Console Application (`Consumption Device`) that initiates a CIBA Authentication Request and obtains an Access Token by polling the `Token` endpoint.

The client will have the following configuration:

| Configuration                            | Value           |
| ---------------------------------------- | --------------- |
| Client Authentication Method             | tls_client_auth |

:::info
The source code of this project can be found [...

---
### Source: adminui

# Managing Clients

In the Administration UI, you can easily create, update, or add clients.

A wizard is displayed to facilitate the creation of the clients; they are grouped by template.

There are three templates :

1. `Standard`: This template assists in creating an application that adheres to the standard security protocols, such as `WS-Federation` or `OPENID`.
2. `FAPI2.0`  This template assists in creating an application used in the Financial Domain. This application must be highly secure and must adhere to a set of security practices.
3. `Credential Issuer` : This template assists in creating an application capable of issuing credentials in a trusted and secure manner.

Each template contains a set of clients.

## Standard

* `User Agent Based Application` : A client-side application running in a browser (Angular, EmberJS, VueJS etc...). Client secret and/or refresh tokens cannot be stored by these applications because there is a security risk.
* `Machine` : Machine-to-machine (M2M) applications, such as CLIs, daemons, or services running on your back-end, the system authenticates and authorizes the app rather than a user.
* `Web Application` : Web application executed on server (ASP.NET CORE, SPRING etc...).
* `Mobile`: A desktop or mobile application running on a user's device.
* `WS-Fed Relying Party` : A WS-Federation relying party commonly used by older Microsoft applications.
* `Device` : An IoT application or otherwise browserless or input constrained device.

## FAPI2.0

* `Highly secure Web Application`: The web application is executed on a server (ASP.NET CORE, SPRING, etc.) and implements all the security requirements proposed by FAPI 2.0.
* `Grant Management`: The web application is executed on a server (ASP.NET CORE, SPRING, etc.) and implements all the security requirements proposed by FAPI 2.0. Additionally, it supports grant management.
* `External Device Authentication`: Authentication is performed via an Authentication Device by the user wh...

---
### Source: hosting

# NGINX

[NGINX](https://nginx.org/) is a robust, high-performance web server and reverse proxy that is widely used to manage high-traffic websites and applications. Known for its scalability and efficient handling of concurrent connections, NGINX is an ideal choice for deploying identity servers behind a secure and reliable proxy layer.

## Ensuring Proper HTTP Header Forwarding

For an identity server to operate correctly when behind NGINX, it is critical that certain HTTP headers are passed along to the identity server. In particular:

* **X-Forwarded-Proto**: This header identifies whether the client connected using HTTP or HTTPS. Its presence is essential because, without it, the URLs returned by the `/.well-known/openid-configuration` endpoint might not use the https schema, potentially leading to authentication issues.

* **X-Forwarded-For**: This header carries the original client IP address. Maintaining this information is important for monitoring and security purposes.

To handle these headers seamlessly, the identity server’s API includes a function called `ForwardHttpHeader` in the fluent API.
This function ensures that the required HTTP headers are forwarded properly, maintaining the integrity of the client’s request information.

## Meeting FAPI 2.0 Security Requirements

When operating under the security standards mandated by FAPI 2.0, additional precautions are necessary. 
The identity server must enable the FAPI security profile by invoking the `EnableFapiSecurityProfile` method available in the fluent API. 
This action internally triggers the `AddCertificateForwarding` function, which extracts client certificates (specifically X509Certificate2 objects) from the HTTP header `ssl-client-cert`.

As a consequence, your NGINX configuration must be updated to forward this client certificate information. 
This ensures that the identity server can perform the necessary certificate validations and maintain a secure authentication process.

## C# Implementat...

---
### Source: scim

# Security

By default, when a minimal version of the SCIM server is installed, none of the endpoints are secured. This means that, out of the box, all SCIM operations are publicly accessible—suitable for quick testing or prototyping, but not for production scenarios.

To protect SCIM endpoints using API keys, follow these steps:

## Install the Nuget Package

Add the `SimpleIdServer.Scim.ApiKeyAuth` package to your project. This package provides the middleware and configuration types needed to enforce API key authentication.

```batch title="cmd.exe"
dotnet add package SimpleIdServer.Scim.ApiKeyAuth
```

## Edit Program.cs

In your `Program.cs`, after registering SCIM with `AddScim()`, invoke the `EnableApiKeyAuth()` extension method. This method can be called with or without a parameter of type `ApiKeysConfiguration`.

```csharp title="Program.cs"
services.AddScim()
        .EnableApiKeyAuth()
```

**Without Parameters**: If you call `EnableApiKeyAuth()` without passing an `ApiKeysConfiguration` instance, the SCIM server will use a default set of API keys (see the table below).

**With ApiKeysConfiguration**: You may supply a custom **ApiKeysConfiguration** object that explicitly defines one or more realm-to-key mappings. Each key in the configuration corresponds to a "realm" that you have configured in SCIM. Incoming requests must present one of those valid keys in the Authorization: Bearer KEY header.

| Owner | Value | 
| ----- | ----- |
| IdServer | ba521b3b-02f7-4a37-b03c-58f713bf88e7 |
| AzureAd | 1595a72a-2804-495d-8a8a-2c861e7a736a |...

---
### Source: scim

# Realm

A realm on a SCIM server functions as an isolated domain where users, groups, and other identities can be managed independently. This separation means that operations performed on one realm do not interfere with those on another. By partitioning identity data in this manner, developers and system administrators can tailor access control and authorization policies on a per-realm basis.

## Default Configuration

Out of the box, the SCIM server is pre-configured with two default realms:

* **idserver**
* **azuread**

Both realms are independently accessible via URLs structured as follows:

```
https://localhost:5003/<realm>/Users
```

For example, to interact with the `idserver` realm, you would use:

```
https://localhost:5003/idserver/Users
```

The independence of realms means that each realm maintains its own set of users, groups, and metadata.

## Activating Realms: No Additional NuGet Package Required

One of the convenient aspects of this SCIM implementation is that activating realms does not require the installation of an extra NuGet package. The functionality is directly built into the SCIM services.

To enable the realm functionality, you need to edit your Program.cs file. You simply invoke the `EnableRealm` method when configuring the SCIM services. Here is an example of a minimal setup:

```csharp title="Program.cs"
var builder = WebApplication.CreateBuilder(args);

builder.Services.AddScim()
    .EnableRealm();
var app = builder.Build();
app.UseScim();
app.Run();
```

By executing this configuration, the SCIM server automatically sets up the two default realms (idserver and azuread).

## Securing Realm Operations with API Keys

To secure realm-level operations in a customizable way, you can explicitly enable API key authentication by using the `SimpleIdServer.Scim.ApiKeyAuth` NuGet package.

```batch title="cmd.exe"
dotnet add package SimpleIdServer.Scim.ApiKeyAuth
```

In your `Program.cs`, after configuring SCIM with `AddScim(...)`, call the `E...

---
### Source: auth

# Login & Password Authentication

Login and password authentication is integrated into all .NET Identity Server templates except for the `idserverempty` template.

## Overview

The core functionality for login and password authentication is provided by the NuGet package `SimpleIdServer.IdServer.Pwd`. 
This package encapsulates the authentication logic required for user login and password management in your identity server implementation.

```bash  title="cmd.exe"
dotnet add package SimpleIdServer.IdServer.Pwd
```

## Dependency Registration

To enable login and password authentication, the necessary dependencies are registered by invoking the `AddPwdAuthentication()` function from the fluent API, typically within the `program.cs` file. This function accepts a parameter that determines whether login and password authentication should be the default method for the identity server.

## Configuration Options

The behavior of the authentication module is configurable via the `appsettings.json` file. To customize the module, add an `IdServerPasswordOptions` section to your configuration file. Within this section, you can set the following parameters:

| Parameter | Description |
| --------- | ----------- |
| NotificationMode | Specifies the communication channel used by the NuGet package to send a URL for updating the password. This could be via SMS, email, or another method. |
| ResetPasswordTitle | Defines the title of the message sent to the user. |
| Message | Contains the content of the message sent to the user. The message should include the URL leading to the password update form. |
| ResetPasswordLinkExpirationInSeconds | Sets the duration (in seconds) after which the password update URL will expire. |
| CanResetPassword | Determines whether the option to reset the password (i.e., the link) should be displayed to the user. |
| EnableValidation | Enable or disable the password validation |
| RequiredLength          | Gets or sets the minimum length that a password...

---
### Source: version-4.0.4

# SCIM

The SCIM server acts as a central repository where different representations coexist, including Users or Groups.

It can be used by the [Identity Provider](../glossary) as a provisioning source. When a user is created or updated in SCIM, their local account in the [Identity Provider](../glossary) will be automatically created or updated.

Only version 2.0 of SCIM is supported.

## Storage

The following storage options are supported. Each NuGet package contains migration scripts to create or update the database structure.

<table>
    <thead>
        <tr><th>Name</th><th>Nuget package</th><th>JSON Path</th><th>Value</th></tr>
    </thead>
    <tbody>
        <tr>
            <td rowspan="2"><b>SQLServer</b></td>
            <td rowspan="2"><a href="https://www.nuget.org/packages/SimpleIdServer.Scim.SqlServerMigrations" target="_blank">SimpleIdServer.Scim.SqlServerMigrations</a></td>
            <td>$.StorageConfiguration.ConnectionString</td>
            <td></td>
        </tr>
        <tr>
            <td>$.StorageConfiguration.Type</td>
            <td>SQLSERVER</td>
        </tr>
        <tr>
            <td rowspan="2"><b>Postgresql</b></td>
            <td rowspan="2"><a href="https://www.nuget.org/packages/SimpleIdServer.Scim.PostgreMigrations" target="_blank">SimpleIdServer.Scim.PostgreMigrations</a></td>
            <td>$.StorageConfiguration.ConnectionString</td>
            <td></td>
        </tr>
        <tr>
            <td>$.StorageConfiguration.Type</td>
            <td>POSTGRE</td>
        </tr>
        <tr>
            <td rowspan="2"><b>Mongodb</b></td>
            <td rowspan="2"></td>
            <td>$.StorageConfiguration.ConnectionString</td>
            <td></td>
        </tr>
        <tr>
            <td>$.StorageConfiguration.Type</td>
            <td>MONGODB</td>
        </tr>
    </tbody>
</table>


## Azure LDAP Provisioning

To establish user provisioning from Azure Active Directory (AD) to the SCIM Endpoint, you can follow this t...

---
### Source: version-4.0.4

# Installation

import DocsCards from '@site/src/components/global/DocsCards';
import DocsCard from '@site/src/components/global/DocsCard';

The entire SimpleIdServer solution can be easily installed and deployed through various methods: [Copy and Paste](#copy-and-paste), [Docker](#docker) or [Kubernetes](#kubernetes).

If you want to install only certain parts of the solution or customize specific features like the UI, you can use our [DOTNET Template](#dotnet-template) project.


<DocsCards>
    <DocsCard header="One-shot installation" href="#copy-and-paste">
        <p>Install the entire solution with a single command..</p>
    </DocsCard>
    <DocsCard header="Custom installation" href="#dotnet-template">
        <p>Utilize our DOTNET Template to install specific parts of the solution.</p>
    </DocsCard>
</DocsCards>

## Copy and paste

Installing SimpleIdServer is as simple as downloading it, unzipping it, and updating the connection string. 
By default, the project is configured to use the SQLServer database. Other databases are supported. For more information, refer to the [configuration](configuration) section.

The archive folder contains three projects: 

| Name            | Port           | Description            |
| --------------- | -------------- | ---------------------- | 
| IdServer        | https://*:5001 | Identity server        |
| IdServerWebsite | https://*:5002 | Administration website |
| Scim            | https://*:5003 | SCIM server            |

The technical account used to run the `IdServer` and `Scim` servers must have the privilege to create tables and databases. Otherwise, the application cannot deploy the database.
By default, the development certificate is utilized to host the applications under HTTPS. To install it on your local machine, execute the command line `dotnet dev-certs https`.
For more information, refer to the [documentation](https://learn.microsoft.com/en-us/dotnet/core/tools/dotnet-dev-certs).

### Windows

Procedure ...

---
### Source: tutorial

---
hide_table_of_contents: true
---

import DocsCards from '@site/src/components/global/DocsCards';
import DocsCard from '@site/src/components/global/DocsCard';

# Start building

## Standard applications

<DocsCards>
    <DocsCard header="Single-Page Application" href="spa">
        <p>A client-side application running in a browser.</p>
    </DocsCard>
    <DocsCard header="Regular Web Application" href="regularweb">
        <p>A server-side application running on your infrastructure.</p>
    </DocsCard>
    <DocsCard header="Protect a REST.API Service" href="protectapi">
        <p>An API protected by SimpleIdServer.</p>
    </DocsCard>
    <DocsCard header="Machine to Machine" href="m2m">
        <p>Machine-to-machine method of communication.</p>
    </DocsCard>
</DocsCards>

# Applications compliant with FAPI 2.0

According to the [specification](https://openid.bitbucket.io/fapi/fapi-2_0-security-profile.html), there is no mechanism that would allow `public clients` to be secured to the same degree.

<DocsCards>
    <DocsCard header="Highly secured Regular Web Application" href="highlysecuredregularweb">
        <p>A server-side application running on your infrastructure compliant with the FAPI recommendations.</p>
    </DocsCard>
    <DocsCard header="Client-Initiated Backchannel" href="ciba">
        <p>Authentication process on behalf of the end-user.</p>
    </DocsCard>
    <DocsCard header="Grant Management" href="grantmgt">
        <p>Consent management APIs that have been developed in open banking markets.</p>
    </DocsCard>
</DocsCards>

# Other applications

<DocsCards>
    <DocsCard header="WS-Federation RP" href="wsfederation">
        <p>A server-side application running on your infrastructure that utilizes WS-Federation.</p>
    </DocsCard>
    <DocsCard header="SAML2.0 SP" href="saml">
        <p>A Service Provider (SP) is the entity providing the service, typically in the form of an application</p>
    </DocsCard>
</DocsCards>

## Identity provi...

---
### Source: iam

# OPENID

The SimpleIdServer's [Identity Provider](../glossary) can act as an OPENID server.

## Supported Grant Types

The following Grant Types are supported

| Name                                                 | RFC  |
| ---------------------------------------------------- | ---- |
| authorization_code                                   | [https://datatracker.ietf.org/doc/html/rfc6749#section-1.3.1](https://datatracker.ietf.org/doc/html/rfc6749#section-1.3.1)     |
| client_credentials                                   | [https://datatracker.ietf.org/doc/html/rfc6749#section-4.4](https://datatracker.ietf.org/doc/html/rfc6749#section-4.4)     |
| password                                             | [https://datatracker.ietf.org/doc/html/rfc6749#section-1.3.3](https://datatracker.ietf.org/doc/html/rfc6749#section-1.3.3)     |
| refresh_token                                        | [https://datatracker.ietf.org/doc/html/rfc6749#section-1.5](https://datatracker.ietf.org/doc/html/rfc6749#section-1.5)     |
| urn:openid:params:grant-type:ciba                    | [https://openid.net/specs/openid-client-initiated-backchannel-authentication-core-1_0.html](https://openid.net/specs/openid-client-initiated-backchannel-authentication-core-1_0.html)     |
| urn:ietf:params:oauth:grant-type:device_code         | [https://www.ietf.org/rfc/rfc8628.html#section-3.4](https://www.ietf.org/rfc/rfc8628.html#section-3.4)     |
| urn:ietf:params:oauth:grant-type:pre-authorized_code | [https://openid.net/specs/openid-4-verifiable-credential-issuance-1_0-10.html](https://openid.net/specs/openid-4-verifiable-credential-issuance-1_0-10.html)     |
| urn:ietf:params:oauth:grant-type:uma-ticket          | [https://docs.kantarainitiative.org/uma/wg/rec-oauth-uma-grant-2.0.html](https://docs.kantarainitiative.org/uma/wg/rec-oauth-uma-grant-2.0.html)     |

## Supported authentication methods

The following client authentication methods are supported.

| Name                        | RFC |...

---
### Source: tutorial

---
hide_table_of_contents: true
---

import DocsCards from '@site/src/components/global/DocsCards';
import DocsCard from '@site/src/components/global/DocsCard';

# Start building

## Standard applications

<DocsCards>
    <DocsCard header="Single-Page Application" href="spa">
        <p>A client-side application running in a browser.</p>
    </DocsCard>
    <DocsCard header="Regular Web Application" href="regularweb">
        <p>A server-side application running on your infrastructure.</p>
    </DocsCard>
    <DocsCard header="Protect a REST.API Service" href="protectapi">
        <p>An API protected by SimpleIdServer.</p>
    </DocsCard>
    <DocsCard header="Machine to Machine" href="m2m">
        <p>Machine-to-machine method of communication.</p>
    </DocsCard>
</DocsCards>

# Applications compliant with FAPI 2.0

According to the [specification](https://openid.bitbucket.io/fapi/fapi-2_0-security-profile.html), there is no mechanism that would allow `public clients` to be secured to the same degree.

<DocsCards>
    <DocsCard header="Highly secured Regular Web Application" href="highlysecuredregularweb">
        <p>A server-side application running on your infrastructure compliant with the FAPI recommendations.</p>
    </DocsCard>
    <DocsCard header="Client-Initiated Backchannel" href="ciba">
        <p>Authentication process on behalf of the end-user.</p>
    </DocsCard>
    <DocsCard header="Grant Management" href="grantmgt">
        <p>Consent management APIs that have been developed in open banking markets.</p>
    </DocsCard>
</DocsCards>

# Other applications

<DocsCards>
    <DocsCard header="WS-Federation RP" href="wsfederation">
        <p>A server-side application running on your infrastructure that utilizes WS-Federation.</p>
    </DocsCard>
    <DocsCard header="SAML2.0 SP" href="saml">
        <p>A Service Provider (SP) is the entity providing the service, typically in the form of an application</p>
    </DocsCard>
</DocsCards>

## Identity provi...

---
### Source: installation

# DOTNET Template

Install SimpleIdServer templates.

```
dotnet new --install SimpleIdServer.Templates
```

This will add the following templates

| Command line                 | Description                                                                                      |
| ---------------------------- | ------------------------------------------------------------------------------------------------ |
| dotnet new idserver          | Create Identity Server. By default, Entity Framework is configured to use SQLServer              |
| dotnet new idserverwebsite   | Create Identity Server website. By default, Entity Framework is configured to use SQLServer      |
| dotnet new scim              | Create SCIM Server.                                                                              |

## Create Visual Studio Solution

Open a command prompt and execute the following commands to create the directory structure for the solution.

```
mkdir Quickstart
cd Quickstart
mkdir src
dotnet new sln -n Quickstart
```

## Create IdentityServer project

To create a web project named `IdServer` with the `SimpleIdServer.IdServer` package installed, execute the command line :

```
cd src
dotnet new idserver -n IdServer
```

The following files will be created within a new `src/IdServer` directory :

* `IdServer.csproj` : Project file with the `SimpleIdServer.IdServer` NuGet package added.
* `appsettings.json` : Contains the ConnectionString.
* `Program.cs` : Main application entry point.
* `IdServerConfiguration.cs` : Contains the `Clients`, `Resources`.

Next, add the `IdServer` project into the Visual Studio Solution

```
cd ..
dotnet sln add ./src/IdServer/IdServer.csproj
```

Run the IdServer project, ensuring that it listens on the URL `https://localhost:5001`.

```
cd src/IdServer
dotnet run --urls=https://localhost:5001
```

The IdentityServer is now ready to be used. 

By default, there is one administrator account configured. You can access their profile by naviga...

---
### Source: tutorial

---
hide_table_of_contents: true
---

import DocsCards from '@site/src/components/global/DocsCards';
import DocsCard from '@site/src/components/global/DocsCard';

# Start building

## Standard applications

<DocsCards>
    <DocsCard header="Single-Page Application" href="/docs/tutorial/spa">
        <p>A client-side application running in a browser.</p>
    </DocsCard>
    <DocsCard header="Regular Web Application" href="/docs/tutorial/regularweb">
        <p>A server-side application running on your infrastructure.</p>
    </DocsCard>
    <DocsCard header="Protect a REST.API Service" href="/docs/tutorial/protectapi">
        <p>An API protected by SimpleIdServer.</p>
    </DocsCard>
    <DocsCard header="Machine to Machine" href="/docs/tutorial/m2m">
        <p>Machine-to-machine method of communication.</p>
    </DocsCard>
</DocsCards>

# Applications compliant with FAPI 2.0

According to the [specification](https://openid.bitbucket.io/fapi/fapi-2_0-security-profile.html), there is no mechanism that would allow `public clients` to be secured to the same degree.

<DocsCards>
    <DocsCard header="Highly secured Regular Web Application" href="/docs/tutorial/highlysecuredregularweb">
        <p>A server-side application running on your infrastructure compliant with the FAPI recommendations.</p>
    </DocsCard>
    <DocsCard header="Client-Initiated Backchannel" href="/docs/tutorial/ciba">
        <p>Authentication process on behalf of the end-user.</p>
    </DocsCard>
    <DocsCard header="Grant Management" href="/docs/tutorial/grantmgt">
        <p>Consent management APIs that have been developed in open banking markets.</p>
    </DocsCard>
</DocsCards>

# Other applications

<DocsCards>
    <DocsCard header="WS-Federation RP" href="/docs/tutorial/wsfederation">
        <p>A server-side application running on your infrastructure that utilizes WS-Federation.</p>
    </DocsCard>
</DocsCards>...

---
### Source: tutorial

---
hide_table_of_contents: true
---

import DocsCards from '@site/src/components/global/DocsCards';
import DocsCard from '@site/src/components/global/DocsCard';

# Start building

## Standard applications

<DocsCards>
    <DocsCard header="Single-Page Application" href="spa">
        <p>A client-side application running in a browser.</p>
    </DocsCard>
    <DocsCard header="Regular Web Application" href="regularweb">
        <p>A server-side application running on your infrastructure.</p>
    </DocsCard>
    <DocsCard header="Protect a REST.API Service" href="protectapi">
        <p>An API protected by SimpleIdServer.</p>
    </DocsCard>
    <DocsCard header="Machine to Machine" href="m2m">
        <p>Machine-to-machine method of communication.</p>
    </DocsCard>
</DocsCards>

# Applications compliant with FAPI 2.0

According to the [specification](https://openid.bitbucket.io/fapi/fapi-2_0-security-profile.html), there is no mechanism that would allow `public clients` to be secured to the same degree.

<DocsCards>
    <DocsCard header="Highly secured Regular Web Application" href="highlysecuredregularweb">
        <p>A server-side application running on your infrastructure compliant with the FAPI recommendations.</p>
    </DocsCard>
    <DocsCard header="Client-Initiated Backchannel" href="ciba">
        <p>Authentication process on behalf of the end-user.</p>
    </DocsCard>
    <DocsCard header="Grant Management" href="grantmgt">
        <p>Consent management APIs that have been developed in open banking markets.</p>
    </DocsCard>
</DocsCards>

# Credential issuer

<DocsCards>
    <DocsCard header="Credential issuer" href="credentialissuer">
        <p>Issue Verifiable Credentials</p>
    </DocsCard>
</DocsCards>

# Other applications

<DocsCards>
    <DocsCard header="WS-Federation RP" href="wsfederation">
        <p>A server-side application running on your infrastructure that utilizes WS-Federation.</p>
    </DocsCard>
    <DocsCard header="SAML2.0 SP" hre...

---
### Source: installation

# DOTNET Template

Install SimpleIdServer templates.

```
dotnet new --install SimpleIdServer.Templates
```

This will add the following templates

| Command line                 | Description                                                                                      |
| ---------------------------- | ------------------------------------------------------------------------------------------------ |
| dotnet new idserver          | Create Identity Server. By default, Entity Framework is configured to use SQLServer              |
| dotnet new idserverwebsite   | Create Identity Server website. By default, Entity Framework is configured to use SQLServer      |
| dotnet new scim              | Create SCIM Server.                                                                              |
| dotnet new credissuer        | Create credential issuer API.                                                                    |
| dotnet new credissueradminui | Create credential issuer administration UI.                                                      |
| dotnet new fastfedappprov    | Create FastFed application provider                                                              |
| dotnet new fastfedidprov     | Create FastFed identity provider                                                                 |

## Create Visual Studio Solution

Open a command prompt and execute the following commands to create the directory structure for the solution.

```
mkdir Quickstart
cd Quickstart
mkdir src
dotnet new sln -n Quickstart
```

## Create IdentityServer project

To create a web project named `IdServer` with the `SimpleIdServer.IdServer` package installed, execute the command line :

```
cd src
dotnet new idserver -n IdServer
```

The following files will be created within a new `src/IdServer` directory :

* `IdServer.csproj` : Project file with the `SimpleIdServer.IdServer` NuGet package added.
* `appsettings.json` : Contains the ConnectionString.
* `Program.cs...

---
### Source: tutorial

---
hide_table_of_contents: true
---

import DocsCards from '@site/src/components/global/DocsCards';
import DocsCard from '@site/src/components/global/DocsCard';

# Start building

## Standard applications

<DocsCards>
    <DocsCard header="Single-Page Application" href="spa">
        <p>A client-side application running in a browser.</p>
    </DocsCard>
    <DocsCard header="Regular Web Application" href="regularweb">
        <p>A server-side application running on your infrastructure.</p>
    </DocsCard>
    <DocsCard header="Protect a REST.API Service" href="protectapi">
        <p>An API protected by SimpleIdServer.</p>
    </DocsCard>
    <DocsCard header="Machine to Machine" href="m2m">
        <p>Machine-to-machine method of communication.</p>
    </DocsCard>
</DocsCards>

# Applications compliant with FAPI 2.0

According to the [specification](https://openid.bitbucket.io/fapi/fapi-2_0-security-profile.html), there is no mechanism that would allow `public clients` to be secured to the same degree.

<DocsCards>
    <DocsCard header="Highly secured Regular Web Application" href="highlysecuredregularweb">
        <p>A server-side application running on your infrastructure compliant with the FAPI recommendations.</p>
    </DocsCard>
    <DocsCard header="Client-Initiated Backchannel" href="ciba">
        <p>Authentication process on behalf of the end-user.</p>
    </DocsCard>
    <DocsCard header="Grant Management" href="grantmgt">
        <p>Consent management APIs that have been developed in open banking markets.</p>
    </DocsCard>
</DocsCards>

# Credential issuer

<DocsCards>
    <DocsCard header="Credential issuer" href="credentialissuer">
        <p>Issue Verifiable Credentials</p>
    </DocsCard>
</DocsCards>

# Other applications

<DocsCards>
    <DocsCard header="WS-Federation RP" href="wsfederation">
        <p>A server-side application running on your infrastructure that utilizes WS-Federation.</p>
    </DocsCard>
    <DocsCard header="SAML2.0 SP" hre...

---
### Source: installation

# DOTNET Template

Install SimpleIdServer templates.

```
dotnet new --install SimpleIdServer.Templates
```

This will add the following templates

| Command line                 | Description                                                                                      |
| ---------------------------- | ------------------------------------------------------------------------------------------------ |
| dotnet new idserver          | Create Identity Server. By default, Entity Framework is configured to use SQLServer              |
| dotnet new idserverwebsite   | Create Identity Server website. By default, Entity Framework is configured to use SQLServer      |
| dotnet new scim              | Create SCIM Server.                                                                              |
| dotnet new credissuer        | Create credential issuer API.                                                                    |
| dotnet new credissueradminui | Create credential issuer administration UI.                                                      |

## Create Visual Studio Solution

Open a command prompt and execute the following commands to create the directory structure for the solution.

```
mkdir Quickstart
cd Quickstart
mkdir src
dotnet new sln -n Quickstart
```

## Create IdentityServer project

To create a web project named `IdServer` with the `SimpleIdServer.IdServer` package installed, execute the command line :

```
cd src
dotnet new idserver -n IdServer
```

The following files will be created within a new `src/IdServer` directory :

* `IdServer.csproj` : Project file with the `SimpleIdServer.IdServer` NuGet package added.
* `appsettings.json` : Contains the ConnectionString.
* `Program.cs` : Main application entry point.
* `IdServerConfiguration.cs` : Contains the `Clients`, `Resources`.

Next, add the `IdServer` project into the Visual Studio Solution

```
cd ..
dotnet sln add ./src/IdServer/IdServer.csproj
```

Run the IdServer project, ensuring...

---
### Source: version-4.0.5

# Installation

import DocsCards from '@site/src/components/global/DocsCards';
import DocsCard from '@site/src/components/global/DocsCard';

The entire SimpleIdServer solution can be easily installed and deployed through various methods: [Copy and Paste](#copy-and-paste), [Docker](#docker) or [Kubernetes](#kubernetes).

If you want to install only certain parts of the solution or customize specific features like the UI, you can use our [DOTNET Template](#dotnet-template) project.


<DocsCards>
    <DocsCard header="One-shot installation" href="#copy-and-paste">
        <p>Install the entire solution with a single command..</p>
    </DocsCard>
    <DocsCard header="Custom installation" href="#dotnet-template">
        <p>Utilize our DOTNET Template to install specific parts of the solution.</p>
    </DocsCard>
</DocsCards>

## Copy and paste

Installing SimpleIdServer is as simple as downloading it, unzipping it, and updating the connection string. 
By default, the project is configured to use the SQLServer database. Other databases are supported. For more information, refer to the [configuration](configuration) section.

The archive folder contains three projects: 

| Name            | Port           | Description            |
| --------------- | -------------- | ---------------------- | 
| IdServer        | https://*:5001 | Identity server        |
| IdServerWebsite | https://*:5002 | Administration website |
| Scim            | https://*:5003 | SCIM server            |

The technical account used to run the `IdServer` and `Scim` servers must have the privilege to create tables and databases. Otherwise, the application cannot deploy the database.
By default, the development certificate is utilized to host the applications under HTTPS. To install it on your local machine, execute the command line `dotnet dev-certs https`.
For more information, refer to the [documentation](https://learn.microsoft.com/en-us/dotnet/core/tools/dotnet-dev-certs).

### Windows

Procedure ...

---
### Source: blog

---
slug: enroll-mobile-application
title: Enroll mobile application
authors: SimpleIdServer
tags: [fido, ctap2, u2f, mobile, enrollment]
---

## Introduction

One of the biggest challenges in developing an [Identity And Access Management](../glossary) solution like SimpleIdServer was choosing the best enrollment process for our mobile application.

Before explaining it, we must define what an [Enrollment Process](../docs/glossary) is.


## Enrollment Process

In some scenarios, an application needs the consent of the end-user to obtain their personal information, such as their bank account, or to authorize a payment.

The standard [OpenID Connect Client-Initiated Backchannel Authentication Flow](https://openid.net/specs/openid-client-initiated-backchannel-authentication-core-1_0.html) exists to fulfill this need. 

The Holder of personal information, for example, a bank, must be able to notify the end-user that a third party is trying to access their personal information.

Notifications are sent to mobile devices to obtain the consent of the end-users. Therefore, mobile devices must be known by the Holder to receive notifications.

We chose [Firebase Cloud Messaging tool](https://firebase.google.com/docs/cloud-messaging?hl=fr) to send push notifications to devices because it is the most widely used.

An Enrollment Process for the mobile application is needed to register the [Firebase Token](https://firebase.google.com/docs/reference/unity/class/firebase/messaging/firebase-messaging#gettokenasync).

Now that we understand the necessity to implement an Enrollment Process, we must choose the best approach to implement it.

There are two approaches :
* **Naive** implementation, similar to a commercial product.
* Use **standard** security protocols like FIDO and pass the Firebase Token as metadata.

## Naive implementation

### Forgerock

Generate a [QR Code](https://backstage.forgerock.com/docs/idcloud/latest/am-authentication/authn-mfa-download-app.html) with the foll...
