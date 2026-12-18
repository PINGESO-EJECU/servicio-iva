package servidorhttp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"servicio-iva/internal/registro"
)

// Comprobar permite que la imagen compruebe su salud sin incluir otro ejecutable.
func Comprobar(puerto, ruta string) error {
	cliente := &http.Client{Timeout: 3 * time.Second}
	respuesta, err := cliente.Get("http://127.0.0.1:" + puerto + ruta)
	if err != nil {
		return err
	}
	defer respuesta.Body.Close()
	if respuesta.StatusCode != http.StatusOK {
		return fmt.Errorf("%s respondió HTTP %d", ruta, respuesta.StatusCode)
	}
	return nil
}

// Servir abre el puerto y cierra ordenadamente el servidor al recibir una señal.
func Servir(puerto, servicio, version string, handler http.Handler) error {
	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer detener()

	escucha, err := net.Listen("tcp", ":"+puerto)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("servicio", servicio)
	slog.SetDefault(logger)
	servidor := &http.Server{
		Handler:           registro.Middleware(logger, handler),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	estado := make(chan error, 1)
	go func() { estado <- servidor.Serve(escucha) }()
	logger.Info("servidor iniciado", "version", version,
		"puerto", escucha.Addr().(*net.TCPAddr).Port)

	select {
	case err := <-estado:
		return err
	case <-ctx.Done():
		cierre, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelar()
		if err := servidor.Shutdown(cierre); err != nil {
			// Una conexión abierta que nunca envió una petición puede retener el cierre ordenado
			// hasta el límite. Pasado ese tiempo se cierran las conexiones que queden.
			logger.Warn("cierre forzado: quedaban conexiones abiertas", "error", err.Error())
			_ = servidor.Close()
		}
		if err := <-estado; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
