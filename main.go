package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// Target define el componente de infraestructura a monitorear.
// En un entorno altamente escalable, estos datos provendrían de un archivo YAML,
// variables de entorno o un servicio de descubrimiento (ej. Consul o etcd).
type Target struct {
	Name    string
	Address string        // Formato Host:Port o IP:Port
	Timeout time.Duration // Control de seguridad para evitar bloqueos por latencia
}

// Monitor verifica la salud de un objetivo continuamente.
// Recibe un Context para soportar cancelaciones seguras y un WaitGroup para sincronización.
func Monitor(ctx context.Context, wg *sync.WaitGroup, t Target) {
	defer wg.Done()

	// Intervalo de verificación (ej. cada 5 segundos)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			// Apagado seguro: termina la goroutine limpiamente cuando se requiere
			log.Printf("[INFO] Deteniendo monitoreo seguro para: %s", t.Name)
			return
		case <-ticker.C:
			start := time.Now()
			
			// DialTimeout es crucial para la seguridad operativa; evita el agotamiento
			// de descriptores de archivos (File Descriptors) en caso de que el destino no responda.
			conn, err := net.DialTimeout("tcp", t.Address, t.Timeout)
			latency := time.Since(start)

			if err != nil {
				log.Printf("[CRITICAL] %s INACCESIBLE | Address: %s | Error: %v", t.Name, t.Address, err)
				// Aquí se integraría una llamada a una API de alertas (Webhook, PagerDuty, Slack)
				continue
			}

			// Prevenir fugas de memoria cerrando la conexión inmediatamente
			conn.Close() 

			// Evaluación de métricas de performance
			if latency > 200*time.Millisecond {
				log.Printf("[WARN] %s | Latencia alta detectada: %v", t.Name, latency)
			} else {
				log.Printf("[OK] %s | Latencia: %v", t.Name, latency)
			}
		}
	}
}

func main() {
	log.Println("[INFO] Iniciando Enterprise Infrastructure Monitor...")

	// Contexto de cancelación para manejo seguro de señales del sistema operativo (Graceful Shutdown)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	// Definición de objetivos críticos. 
	// Por seguridad, las credenciales nunca deben estar en el código fuente.
	targets := []Target{
		{Name: "Core-Database", Address: "localhost:5432", Timeout: 2 * time.Second},
		{Name: "Cache-Redis", Address: "localhost:6379", Timeout: 1 * time.Second},
		{Name: "Payment-Gateway", Address: "google.com:443", Timeout: 3 * time.Second},
	}

	var wg sync.WaitGroup

	// Despliegue de Goroutines: Permite escalabilidad horizontal.
	// 100 objetivos consumirían muy poca memoria debido a la ligereza de Go.
	for _, t := range targets {
		wg.Add(1)
		go Monitor(ctx, &wg, t)
	}

	// Espera bloqueante hasta recibir señal del OS (ej. Ctrl+C o SIGTERM de Docker/Kubernetes)
	<-sigCh
	log.Println("[INFO] Señal de interrupción recibida. Iniciando apagado seguro (Graceful Shutdown)...")
	
	cancel()  // Envía la señal de cierre a todas las goroutines
	wg.Wait() // Espera a que todas las conexiones en curso finalicen correctamente

	log.Println("[INFO] Apagado completado exitosamente sin pérdida de datos ni procesos huérfanos.")
}