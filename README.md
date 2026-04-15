# PortScan | Fast TCP Port Scanner

![Network Scanner](https://img.shields.io/badge/Purpose-Network%20Scanner-cyan?style=for-the-badge)
![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

---

## Fast TCP Port Scanning

A blazing fast, concurrent TCP port scanner for network administrators and security professionals.

**Use it for:**
- Network inventory and auditing
- Finding open services on servers
- Security assessments
- Debugging connectivity issues

---

## Features

- 🚀 **Concurrent scanning** - Scan multiple ports in parallel
- 🎯 **Custom port ranges** - Scan specific ports or ranges
- 📊 **Service detection** - Identifies common services
- 📝 **Multiple output formats** - Text, JSON
- 🔒 **Configurable timeouts** - Adjust for slow networks
- 📦 **Single binary** - No dependencies

---

## Installation

```bash
git clone https://github.com/simplestar-992/portscan.git
cd portscan
go build -o portscan -ldflags="-s -w"
```

---

## Usage

```bash
# Scan common ports on localhost
./portscan -host localhost

# Scan specific port range
./portscan -host 192.168.1.1 -start 1 -end 1000

# Scan with service detection
./portscan -host scanme.nmap.org -services

# JSON output for scripting
./portscan -host example.com -json results.json

# Concurrent scanning (default 100)
./portscan -host example.com -concurrency 200
```

---

## Examples

```bash
# Quick scan of top 100 ports
./portscan -host 10.0.0.1 -top 100

# Full scan of all ports
./portscan -host 10.0.0.1 -start 1 -end 65535

# Scan common web ports
./portscan -host example.com -ports 80,443,8080,8443

# Save results
./portscan -host example.com -json scan.json
```

---

## Output

```
PortScan Results for: example.com
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

PORT     STATE    SERVICE
22/tcp   open     ssh
80/tcp   open     http
443/tcp  open     https
3306/tcp filtered mysql
8080/tcp open     http-proxy

Scanned 100 ports in 2.3s
```

---

## License

MIT © 2024 [simplestar-992](https://github.com/simplestar-992)
