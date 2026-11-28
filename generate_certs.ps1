$openssl = "C:\Program Files\Git\usr\bin\openssl.exe"

$ErrorActionPreference = "Stop"

New-Item -ItemType Directory -Force -Path "certs" | Out-Null
Set-Location "certs"

# 1. Створення Root CA
& $openssl req -x509 -newkey rsa:2048 -nodes `
    -keyout ca.key `
    -out ca.crt `
    -days 365 `
    -subj "/CN=MyRootCA"

if ($LASTEXITCODE -ne 0) { throw "Помилка створення Root CA" }

# 2. Створення серверного ключа та CSR
& $openssl req -newkey rsa:2048 -nodes `
    -keyout server.key `
    -out server.csr `
    -subj "/CN=localhost"

if ($LASTEXITCODE -ne 0) { throw "Помилка створення серверного CSR" }

# 3. Розширення серверного сертифіката
"subjectAltName=DNS:localhost,IP:127.0.0.1" | Set-Content -Encoding ascii server.ext

# 4. Підпис серверного сертифіката Root CA
& $openssl x509 -req `
    -in server.csr `
    -CA ca.crt `
    -CAkey ca.key `
    -CAcreateserial `
    -out server.crt `
    -days 365 `
    -extfile server.ext

if ($LASTEXITCODE -ne 0) { throw "Помилка підпису серверного сертифіката" }

# 5. Створення клієнтського ключа та CSR
& $openssl req -newkey rsa:2048 -nodes `
    -keyout client.key `
    -out client.csr `
    -subj "/CN=dispatcher-agent-01"

if ($LASTEXITCODE -ne 0) { throw "Помилка створення клієнтського CSR" }

# 6. Підпис клієнтського сертифіката Root CA
& $openssl x509 -req `
    -in client.csr `
    -CA ca.crt `
    -CAkey ca.key `
    -CAcreateserial `
    -out client.crt `
    -days 365

if ($LASTEXITCODE -ne 0) { throw "Помилка підпису клієнтського сертифіката" }

Write-Host "`nСертифікати успішно створено!" -ForegroundColor Green
Get-ChildItem *.crt, *.key
