# 🔐 Secure Config Validator

![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=flat-square&logo=go&logoColor=white)
![Version](https://img.shields.io/badge/Version-v3.0.0-00ADD8?style=flat-square)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)
![PRs](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)

> Security tool by [AetherCodeHQ](https://github.com/AetherCodeHQ)

`security` `cryptography` `cli` `golang` `regex`

---

## What is Secure-Config-Validator?

**Secure-Config-Validator** is a security-focused tool that analyzes and validates code, configurations, or data for vulnerabilities.

## Features

- ✅ Pattern matching and analysis
- 🚀 **Zero dependencies** — only Go standard library
- 📦 **Single binary** — compile and run anywhere
- 🔄 **Offline capable** — no internet required

## Installation

```bash
# Clone
git clone https://github.com/AetherCodeHQ/Secure-Config-Validator.git
cd Secure-Config-Validator

# Build
go build -o secure-config-validator .

# Run
./secure-config-validator <file> [yaml|json|env|ini]
```

### Or directly with `go run`:
```bash
go run main.go <file> [yaml|json|env|ini]
```

## Usage

```bash
# Basic usage
./secure-config-validator <file> [yaml|json|env|ini]

# With flags
./secure-config-validator <file> [yaml|json|env|ini] value <file> [yaml|json|env|ini]
```

### Example Output

```
$ ./secure-config-validator <file> [yaml|json|env|ini]
<file> [yaml|json|env|ini]
[%s] %s: %d match(es)\n
         fix: %s\n
```

## Project Structure

```
Secure-Config-Validator/
  main.go          # Entry point (64 lines)
  go.mod            # Go module definition
  go.sum            # Dependency checksums
  README.md         # This file
  LICENSE           # MIT License
  CHANGELOG.md      # Version history
```

## Contributing

Contributions are welcome! Feel free to open issues or submit pull requests.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

MIT License - see [LICENSE](LICENSE) for details.

---

Built with ❤️ by [AetherCodeHQ](https://github.com/AetherCodeHQ)
