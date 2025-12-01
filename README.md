# myCA - Minimalistic Internal PKI Tool

A lightweight Go-based CLI tool for managing an **internal Public Key Infrastructure (PKI)**.

- Generates and maintains a self-signed Root CA
- Issues and renews service and client certificates
- Renew Certificates when they approach expiration
- Optional PKCS#12 (.p12) export for browser/user usage
- Supports both server and client certificates (mTLS)
- Made with Ansible in mind
