// Package config lee la configuración de la aplicación desde variables de
// entorno. Es lo primero que se ejecuta al arrancar el servidor.
package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Config agrupa todos los valores que el servidor necesita para arrancar.
// Vive en infraestructura (no en dominio) porque leer variables de entorno
// es un detalle de "cómo se despliega la app", no una regla de negocio.
type Config struct {
	Entorno             string
	ServerHost          string
	ServerPort          string
	DatabaseURL         string
	CORSAllowedOrigins  []string
	JWTSecret           string
	StripeSecretKey     string
	StripeWebhookSecret string
	SMTPHost            string
	SMTPPort            string
	SMTPRemitente       string
}

// Cargar lee un archivo .env si existe (útil en desarrollo local) y luego
// construye el Config a partir de las variables de entorno del proceso.
//
// Las variables ya presentes en el entorno (por ejemplo, las que pone
// Docker o un pipeline de CI) siempre tienen prioridad sobre las del
// archivo .env: el archivo solo rellena lo que falte.
func Cargar(rutaEnv string) (Config, error) {
	cargarArchivoEnv(rutaEnv)

	cfg := Config{
		Entorno:             obtenerEnv("ENTORNO", "desarrollo"),
		ServerHost:          obtenerEnv("SERVER_HOST", "0.0.0.0"),
		ServerPort:          obtenerEnv("SERVER_PORT", "8080"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		CORSAllowedOrigins:  dividirYLimpiar(os.Getenv("CORS_ALLOWED_ORIGINS")),
		JWTSecret:           os.Getenv("JWT_SECRET"),
		StripeSecretKey:     os.Getenv("STRIPE_SECRET_KEY"),
		StripeWebhookSecret: os.Getenv("STRIPE_WEBHOOK_SECRET"),
		SMTPHost:            obtenerEnv("SMTP_HOST", "localhost"),
		SMTPPort:            obtenerEnv("SMTP_PORT", "1025"),
		SMTPRemitente:       obtenerEnv("SMTP_REMITENTE", "pedidos@tienda.local"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("config: falta la variable de entorno DATABASE_URL")
	}
	if cfg.JWTSecret == "" {
		return Config{}, fmt.Errorf("config: falta la variable de entorno JWT_SECRET")
	}

	return cfg, nil
}

// cargarArchivoEnv lee un archivo con líneas "CLAVE=VALOR" y las coloca en
// el entorno del proceso solo si esa clave todavía no está definida.
// Si el archivo no existe, no pasa nada: en producción no debería existir.
func cargarArchivoEnv(ruta string) {
	archivo, err := os.Open(ruta)
	if err != nil {
		return
	}
	defer archivo.Close()

	lector := bufio.NewScanner(archivo)
	for lector.Scan() {
		linea := strings.TrimSpace(lector.Text())
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}

		clave, valor, encontrado := strings.Cut(linea, "=")
		if !encontrado {
			continue
		}

		clave = strings.TrimSpace(clave)
		valor = strings.TrimSpace(valor)

		if _, yaDefinida := os.LookupEnv(clave); !yaDefinida {
			os.Setenv(clave, valor)
		}
	}
}

func obtenerEnv(clave, porDefecto string) string {
	if valor, ok := os.LookupEnv(clave); ok && valor != "" {
		return valor
	}
	return porDefecto
}

func dividirYLimpiar(csv string) []string {
	if csv == "" {
		return nil
	}

	partes := strings.Split(csv, ",")
	resultado := make([]string, 0, len(partes))
	for _, parte := range partes {
		parte = strings.TrimSpace(parte)
		if parte != "" {
			resultado = append(resultado, parte)
		}
	}
	return resultado
}
