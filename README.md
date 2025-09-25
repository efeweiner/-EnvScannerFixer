# EnvScannerFixer

EnvScannerFixer, scanner modlarının `.env` ve `config.yaml` dosyalarını doğru okuyup okumadığını test eden bir CLI aracıdır.

## Özellikler
- Eksik environment değişkenlerini tespit eder
- Aktif modlara göre uyarı verir
- `.env.example` ve `config.yaml` ile uyumlu çalışır

## Kurulum
```bash
go run main.go --check-env

---

### 📄 `usage.md` – Kullanım Örnekleri

```markdown
## Komutlar

```bash
go run main.go --check-env

---

# EnvScannerFixer

EnvScannerFixer is a CLI tool that tests whether scanner modes are reading `.env` and `config.yaml` files correctly.

## Features
- Detects missing environment variables
- Warns based on active modes
- Works with `.env.example` and `config.yaml`

## Installation
```bash
go run main.go --check-env

---

### 📄 `usage.md` – Usage Examples

```markdown
## Commands

```bash
go run main.go --check-en
