# cloudflare-ddns

[![Tests](https://github.com/devedetti/cloudflare-ddns/actions/workflows/test.yml/badge.svg)](https://github.com/devedetti/cloudflare-ddns/actions/workflows/test.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/devedetti/cloudflare-ddns)](https://goreportcard.com/report/github.com/devedetti/cloudflare-ddns)
[![Release](https://img.shields.io/github/v/release/devedetti/cloudflare-ddns)](https://github.com/devedetti/cloudflare-ddns/releases/latest)
[![Go Version](https://img.shields.io/badge/go-1.25-00ADD8?logo=go)](https://go.dev/)

**[English version](README.en.md)**

Herramienta de línea de comandos para actualizar registros DNS de Cloudflare. Soporta múltiples dominios y subdominios con configuración externa.

## Características

- Soporta múltiples dominios/subdominios (incluso en diferentes zonas de Cloudflare)
- Configuración externa en formato INI simple
- Binario estático (sin dependencias) ideal para Alpine Linux
- Validación de IPs (IPv4)
- Mensajes de error claros
- Código simple y bien documentado

## Instalación

### Opción 1: Descargar binario pre-compilado (Recomendado)

Descarga el binario para tu arquitectura desde la [página de releases](https://github.com/devedetti/cloudflare-ddns/releases/latest):

**Linux AMD64:**
```bash
curl -LO https://github.com/devedetti/cloudflare-ddns/releases/latest/download/cloudflare-ddns-linux-amd64
chmod +x cloudflare-ddns-linux-amd64
sudo mv cloudflare-ddns-linux-amd64 /usr/local/bin/cloudflare-ddns
```

**Linux ARM64 (Raspberry Pi, servidores ARM):**
```bash
curl -LO https://github.com/devedetti/cloudflare-ddns/releases/latest/download/cloudflare-ddns-linux-arm64
chmod +x cloudflare-ddns-linux-arm64
sudo mv cloudflare-ddns-linux-arm64 /usr/local/bin/cloudflare-ddns
```

**Verificar instalación:**
```bash
cloudflare-ddns --version
cloudflare-ddns --help
```

**Verificar checksum (opcional pero recomendado):**
```bash
curl -LO https://github.com/devedetti/cloudflare-ddns/releases/latest/download/cloudflare-ddns-linux-amd64.sha256
sha256sum -c cloudflare-ddns-linux-amd64.sha256
```

### Opción 2: Compilar desde código fuente

```bash
# Clonar el repositorio
git clone https://github.com/devedetti/cloudflare-ddns.git
cd cloudflare-ddns

# Compilar usando Makefile
make build-static

# Instalar
sudo make install
```

## Configuración

### 1. Crear el directorio de configuración

```bash
sudo mkdir -p /etc/cloudflare-ddns
```

### 2. Crear el archivo de configuración

```bash
sudo nano /etc/cloudflare-ddns/config.conf
```

Usar el formato INI (ver [examples/config.conf.example](examples/config.conf.example) para ejemplo completo):

```ini
[global]
api_token=tu_token_de_cloudflare

[pepito.example.com]
zone_id=abc123def456
record_id=xyz789uvw012
ttl=120
proxied=false

[vpn.otherdomain.com]
zone_id=def456ghi789
record_id=uvw012xyz345
ttl=300
proxied=true
```

### 3. Asegurar el archivo de configuración

```bash
sudo chmod 600 /etc/cloudflare-ddns/config.conf
```

### Obtener las credenciales de Cloudflare

#### API Token
1. Ir a https://dash.cloudflare.com/profile/api-tokens
2. Crear token con permiso: **Zone.DNS (Edit)**
3. Copiar el token al archivo de configuración

#### Zone ID
1. Ir a https://dash.cloudflare.com
2. Seleccionar tu dominio
3. En la página Overview, columna derecha, copiar el "Zone ID"

#### Record ID
Opción via API (más fácil):
```bash
curl -X GET "https://api.cloudflare.com/client/v4/zones/{zone_id}/dns_records" \
     -H "Authorization: Bearer {api_token}" \
     -H "Content-Type: application/json" | jq
```

Buscar el registro que quieres actualizar y copiar su `id`.

## Uso

### Sintaxis básica

```bash
cloudflare-ddns <domain> <ip>
```

### Ejemplos

```bash
# Actualizar un subdominio a una IP específica
cloudflare-ddns pepito.example.com 203.0.113.45

# Actualizar con la IP pública actual
cloudflare-ddns home.example.com $(curl -s ifconfig.me)

# Usar desde un script
#!/bin/sh
IP=$(curl -s ifconfig.me)
cloudflare-ddns vpn.mydomain.com "$IP"
```

### Usar configuración custom

Por defecto busca `/etc/cloudflare-ddns/config.conf`, pero puedes especificar otra ubicación:

```bash
CLOUDFLARE_DDNS_CONFIG=/path/to/custom/config.conf cloudflare-ddns domain.com 1.2.3.4
```

### Ver ayuda

```bash
cloudflare-ddns --help
```

## Códigos de Salida

- `0` - Éxito
- `1` - Error de validación (IP o dominio inválido)
- `2` - Error de configuración (archivo no encontrado o dominio no configurado)
- `3` - Error de API (fallo al comunicarse con Cloudflare)

Útil para usar en scripts:

```bash
if cloudflare-ddns home.example.com "$IP"; then
    echo "DNS actualizado exitosamente"
else
    echo "Error al actualizar DNS (código $?)"
fi
```

## Integración con Cron

Ejemplo de script para actualizar automáticamente cada 5 minutos:

```bash
# /usr/local/bin/update-ddns.sh
#!/bin/sh
IP=$(curl -s ifconfig.me)
/usr/local/bin/cloudflare-ddns home.example.com "$IP"
```

Crontab:
```bash
# Actualizar cada 5 minutos
*/5 * * * * /usr/local/bin/update-ddns.sh >> /var/log/ddns.log 2>&1
```

## Estructura del Proyecto

```
cloudflare-ddns/
├── main.go              # Entry point, CLI, orquestación
├── config.go            # Parser de configuración INI
├── cloudflare.go        # Cliente de la API de Cloudflare
├── validation.go        # Validación de IPs y dominios
├── go.mod               # Definición del módulo Go
├── examples/
│   └── config.conf.example  # Archivo de configuración de ejemplo
├── README.md            # Este archivo
└── update.sh            # Script shell original (referencia)
```

## Introducción a Go (para entender el código)

Si no conoces Go, aquí hay conceptos básicos para leer el código:

### Paquetes
```go
package main  // Todo programa ejecutable usa "package main"
```

### Importar librerías
```go
import (
    "fmt"    // Formateo e impresión
    "os"     // Operaciones del sistema operativo
)
```

### Funciones
```go
func MiFuncion(parametro string) error {
    // código
    return nil  // nil significa "sin error"
}
```

### Structs (estructuras de datos)
```go
type Config struct {
    APIToken string           // Campo público (empieza con mayúscula)
    Domains  map[string]DomainConfig  // Map = diccionario/hash
}
```

### Error handling
Go no usa try/catch, sino que las funciones retornan errores:
```go
result, err := AlgunaFuncion()
if err != nil {
    // Manejar el error
    return err
}
// Usar result
```

### Tags JSON
Los tags `json:"..."` controlan cómo se serializa a JSON:
```go
type Request struct {
    Name string `json:"name"`  // Se convierte a {"name": "valor"}
}
```

### Comentarios
```go
// Comentario de una línea

/* Comentario
   de múltiples
   líneas */
```

## Troubleshooting

### Error: "no se pudo abrir el archivo de configuración"
- Verificar que `/etc/cloudflare-ddns/config.conf` existe
- Verificar permisos: `ls -l /etc/cloudflare-ddns/config.conf`
- O especificar ruta con `CLOUDFLARE_DDNS_CONFIG=...`

### Error: "el dominio 'X' no está configurado"
- Verificar que el dominio esté en `config.conf`
- Los nombres son case-sensitive: `Example.com` ≠ `example.com`
- Ver la lista de dominios disponibles en el mensaje de error

### Error: "'X' no es una dirección IP válida"
- Verificar que la IP tenga formato válido
- Ejemplo válido IPv4: `203.0.113.45`

### Error de API "Authentication error" o "Invalid token"
- Verificar que el API token sea correcto
- Verificar que el token tenga permisos de **Zone.DNS (Edit)**
- El token puede haber expirado

### Error: "falta zone_id" o "falta record_id"
- Verificar que cada sección de dominio tenga `zone_id` y `record_id`
- Ver [Obtener las credenciales de Cloudflare](#obtener-las-credenciales-de-cloudflare)

## Desarrollo

### Requisitos
- Go 1.20 o superior

### Compilar
```bash
go build -o cloudflare-ddns
```

### Ejecutar sin compilar
```bash
go run . domain.com 1.2.3.4
```

### Testing manual
```bash
# Crear configuración de prueba
mkdir -p test
cat > test/config.conf <<EOF
[global]
api_token=test_token

[test.example.com]
zone_id=test_zone
record_id=test_record
ttl=120
proxied=false
EOF

# Probar con config custom
CLOUDFLARE_DDNS_CONFIG=test/config.conf ./cloudflare-ddns test.example.com 1.2.3.4
```

## Contribuir

Pull requests son bienvenidos. Para cambios grandes, por favor abrir un issue primero para discutir los cambios.

## Releases y Versionado

Este proyecto usa releases automáticas con GitHub Actions:

- **Tags**: Cada release se marca con un tag semántico (ej: `v1.0.0`, `v1.2.3`)
- **Binarios**: Pre-compilados para Linux AMD64 y ARM64
- **Optimizados**: Binarios estáticos sin dependencias (~6MB)
- **Checksums**: Cada binario incluye SHA256 checksum
- **Cambios**: Ver las release notes en la [página de releases](https://github.com/devedetti/cloudflare-ddns/releases)

### Crear un Release (para mantenedores)

```bash
# 1. Hacer cambios y commitear
git add .
git commit -m "Add new feature"
git push origin main

# 2. Crear tag con el nuevo número de versión
git tag -a v1.1.0 -m "Release v1.1.0: Descripción de cambios"

# 3. Push del tag (esto activa el workflow de CI/CD)
git push origin v1.1.0

# GitHub Actions automáticamente:
# - Compilará los binarios optimizados
# - Creará el GitHub Release
# - Subirá los binarios como assets
```

**Versionado Semántico:**
- **PATCH** (v1.0.X): Bug fixes, sin cambios de API
- **MINOR** (v1.X.0): Nuevas características, compatible con versión anterior
- **MAJOR** (vX.0.0): Cambios que rompen compatibilidad

## Licencia

[MIT](LICENSE)

## Comparación con el script original

| Característica | Script Shell | Programa Go |
|----------------|--------------|-------------|
| Múltiples dominios | No | Sí |
| Configuración externa | No | Sí |
| Validación de entrada | Básica | Completa |
| Manejo de errores | Limitado | Detallado |
| Mensajes de ayuda | No | Sí |
| Dependencias | curl | Ninguna |
| Performance | Rápido | Muy rápido |
| Portabilidad | Requiere shell + curl | Binario estático |
