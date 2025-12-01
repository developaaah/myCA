<p align="center">
    <img src="assets/Logo.png" alt="MyCA Logo" width="300">
</p>

# myCA - Minimalistic Internal PKI Tool

A lightweight Go-based CLI tool for managing an **internal Public Key Infrastructure (PKI)**.

- Generates and maintains a self-signed Root CA
- Issues and renews service and client certificates
- Renew Certificates when they approach expiration
- Optional PKCS#12 (.p12) export for browser/user usage
- Supports both server and client certificates (mTLS)
- Made with Ansible in mind


## Installation
```bash
# Clone repository
git clone https://github.com/developaaah/myCA.git
cd myCa

# Download dependencies
go mod download

# Build binary
make all
```


## Quick Start
### Create a Root CA (one-time)
```bash
./bin/myca ca -dir /etc/pki/internal \
  -cn "My Org Internal Root CA" \
  -org "My Org" \
  -days 3650
```
This creates the `ca-cert.pem` and `ca-key.pem` files in the specified directory.

> **Note:** Never share the `ca-key.pem` file with anyone! This file should always be kept private and local.

### Issue Service Certificate
In this example we'll use Nomad as the Service.
```bash
./bin/myca cert \
  -cn "nomad-server-1.internal" \
  -dns "nomad-server-1.internal,nomad.service.consul" \
  -ip "10.0.0.10"
  -dir /etc/nomad/tls 
```

This will generate the following files:
```text
/etc/nomad/tls/nomad-server-1.internal.crt
/etc/nomad/tls/nomad-server-1.internal.key
```

### Generate `.p12` for browser/user certificate
```bash
./bin/myca cert \
  -cn "alice" \
  -dir ./users
  -p12
  -p12-pass "SuperSecure" 
```
This creates:
```text
./users/alice.crt
./users/alice.key
./users/alice.p12  ← suitable for browser import
```
> **Note:** The PKCS#12 password is optional.

## Typical Use Cases
| Use Case         | Command                                                       |
|------------------|---------------------------------------------------------------|
| Nomad            | `myca cert -cn <hostname> -dir /etc/nomad/tls`                |
| Consul           | `myca cert -cn "consul-server-1.internal" -dir /etc/consul/tls` |
| HAProxy mTLS     | `myca cert -cn "haproxy-client" -dir /etc/haproxy/tls`          |
| User Certificate | `myca cert -cn "alice" -dir ./users -p12 -p12-pass "password"`  |

## Usage with Ansible
```yaml
- name: Issue/Renew Service Certificate
  shell: |
    myca cert \
      -cn "myservice.services.internal" \
      -dns "myservice.services.internal,services.internal" \
      -ip "10.0.0.1" \
      -dir "/etc/myservice/tls"
  register: myca_result
  changed_when: "'Issued certificate' in myca_result.stdout"
```

## Best Practices
- Keep the Root CA private and local
- Use automation to renew certificates frequently
- Use mTLS internally for service-to-service communication
- Rotate certificates proactively
- Consider Vault/ACME integration for larger infrastructures

## Contributing
Contributions are welcome! <br>
I'm no Go developer (yet), so any help is appreciated.

## License
MIT License – feel free to use and adapt.