# Enterprise Infrastructure Monitor (Go & Docker)

Una herramienta de monitoreo de alta disponibilidad escrita en **Go**, diseñada para la verificación de salud de infraestructuras críticas mediante conexiones TCP concurrentes.

## 🚀 Propósito del Proyecto
Este monitor nace de la necesidad de garantizar la **continuidad del negocio** y la **resiliencia operativa**. A diferencia de los monitores tradicionales, esta herramienta utiliza la concurrencia nativa de Go para observar múltiples activos (Bases de Datos, Redis, Gateways) de forma simultánea con un impacto mínimo en los recursos del sistema.

## ✨ Características Principales
- **Concurrencia con Goroutines:** Capacidad para monitorear cientos de servicios en paralelo de forma eficiente.
- **Graceful Shutdown:** Manejo avanzado de señales del sistema operativo (`SIGINT`, `SIGTERM`) mediante `context` y `sync.WaitGroup` para asegurar un cierre limpio sin procesos huérfanos.
- **Seguridad en Conectividad:** Implementación de `DialTimeout` para prevenir el agotamiento de descriptores de archivos y bloqueos de memoria.
- **Arquitectura Rootless:** Totalmente compatible con entornos de contenedores seguros (**Podman** y **Docker**).
- **Logging Estructurado:** Registro detallado de latencias y estados críticos para integración con sistemas de alerta.

## 🛠️ Stack Tecnológico
- **Lenguaje:** Go (Golang) 1.21+
- **Entorno:** Fedora Linux / WSL2
- **Contenerización:** Docker / Podman (OCI Compliant)
- **Control de Versiones:** Git

## 📦 Instalación y Ejecución

### Requisitos Previos
- Go instalado (`sudo dnf install golang` en Fedora)
- Motor de contenedores (Podman o Docker)

### Ejecución Local
```bash
# Clonar el repositorio
git clone https://github.com/Migfive/go-infra-monitor.git
cd go-infra-monitor

# Ejecutar el monitor
go run main.go