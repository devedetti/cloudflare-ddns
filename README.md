# cloudflare-ddns

**[English version](README.en.md)**

Herramienta de línea de comandos para actualizar registros DNS de Cloudflare. Soporta múltiples dominios y subdominios con configuración externa.

## Características

- Soporta múltiples dominios/subdominios (incluso en diferentes zonas de Cloudflare)
- Configuración externa en formato INI simple
- Binario estático (sin dependencias) ideal para Alpine Linux
- Validación de IPs (IPv4 e IPv6)
- Mensajes de error claros
- Código simple y bien documentado

## Instalación

### Opción 1: Compilar desde código fuente

```bash
# Clonar o descargar el proyecto
cd cloudflare-ddns

# Compilar (requiere Go instalado)
go build -o cloudflare-ddns

# Copiar el binario a una ubicación en el PATH
sudo cp cloudflare-ddns /usr/local/bin/
sudo chmod +x /usr/local/bin/cloudflare-ddns
```

### Opción 2: Compilar binario estático para Alpine Linux

```bash
# Compilar con flags para binario estático
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -ldflags '-extldflags "-static"' -o cloudflare-ddns

# Verificar que es estático
ldd cloudflare-ddns  # Debe decir "not a dynamic executable"
file cloudflare-ddns # Debe decir "statically linked"

# Copiar a Alpine
sudo cp cloudflare-ddns /usr/local/bin/
sudo chmod +x /usr/local/bin/cloudflare-ddns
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
- Ejemplo válido IPv6: `2001:db8::1`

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
