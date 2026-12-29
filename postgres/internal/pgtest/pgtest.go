// Package pgtest da a cada prueba de integración del módulo postgres su propia base vacía, en UN solo
// servidor Postgres por corrida, en vez de un contenedor por prueba.
//
// De dónde sale el servidor:
//
//   - EDUGO_TEST_PG_ADDR=host:puerto (lo exporta `make test-integration`): un servidor ya arrancado, con
//     el superusuario test/test. Un contenedor para toda la corrida.
//   - Si no está (un `go test` suelto, a mano): este paquete arranca un postgres:15-alpine la primera vez
//     que una prueba pide una base y lo comparte con todas las pruebas de ese binario. Ryuk, el
//     recolector de testcontainers, lo borra cuando termina el proceso.
//
// Cada NewDatabase crea una base con nombre aleatorio, de dueño test, y la borra al limpiar: las pruebas
// quedan aisladas entre sí en el mismo servidor. Por eso las migraciones y los seeds no deben crear roles
// ni cambiar la configuración del servidor, que es global al clúster (hoy no lo hacen).
package pgtest

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	_ "github.com/lib/pq" // driver "postgres"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// EnvAddr es la variable con el host:puerto de un servidor de pruebas ya arrancado.
const EnvAddr = "EDUGO_TEST_PG_ADDR"

// User y Password son las credenciales del servidor de pruebas; las dos son «test» (no es un secreto).
const (
	User     = "test"
	Password = "test" // edugo:not-a-secret
)

const (
	image          = "postgres:15-alpine"
	readyTimeout   = 60 * time.Second
	containerTries = 3
)

var (
	once     sync.Once
	addr     string
	admin    *sql.DB
	setupErr error
)

// NewDatabase crea una base vacía, de dueño test, en el servidor compartido y devuelve un *sql.DB abierto
// y comprobado hacia ella. Al limpiar cierra la conexión y borra la base.
func NewDatabase(tb testing.TB) *sql.DB {
	tb.Helper()
	once.Do(setup)
	if setupErr != nil {
		tb.Fatalf("pgtest: no hay servidor Postgres de pruebas: %v", setupErr)
	}

	name, err := randomName()
	if err != nil {
		tb.Fatalf("pgtest: nombre de la base: %v", err)
	}
	ctx := context.Background()
	if _, err := admin.ExecContext(ctx, fmt.Sprintf(`CREATE DATABASE %q OWNER %q`, name, User)); err != nil {
		tb.Fatalf("pgtest: CREATE DATABASE %s: %v", name, err)
	}
	// Las limpiezas corren en orden inverso: el borrado se registra primero para que corra tras el cierre.
	tb.Cleanup(func() {
		if _, err := admin.ExecContext(context.Background(), fmt.Sprintf(`DROP DATABASE IF EXISTS %q WITH (FORCE)`, name)); err != nil {
			tb.Logf("pgtest: DROP DATABASE %s: %v", name, err)
		}
	})

	db, err := sql.Open("postgres", dsn(name))
	if err != nil {
		tb.Fatalf("pgtest: sql.Open %s: %v", name, err)
	}
	tb.Cleanup(func() { _ = db.Close() })
	if err := db.PingContext(ctx); err != nil {
		tb.Fatalf("pgtest: ping %s: %v", name, err)
	}
	return db
}

func setup() {
	addr = os.Getenv(EnvAddr)
	if addr == "" {
		addr, setupErr = startContainer()
		if setupErr != nil {
			return
		}
	}
	admin, setupErr = openAdmin()
}

// openAdmin conecta con la base «postgres» del servidor y reintenta hasta que acepte conexiones.
func openAdmin() (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn("postgres"))
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(readyTimeout)
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = db.PingContext(ctx)
		cancel()
		if err == nil {
			return db, nil
		}
		if time.Now().After(deadline) {
			_ = db.Close()
			return nil, fmt.Errorf("el servidor en %s no aceptó conexiones en %s: %w", addr, readyTimeout, err)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// startContainer arranca un contenedor y devuelve su host:puerto. Docker Desktop a veces da por arrancado
// un contenedor cuyo puerto aún no está publicado, o no lo publica nunca: se pregunta varias veces, y un
// contenedor que no lo publica se sustituye, hasta containerTries veces.
func startContainer() (string, error) {
	var errs []error
	for try := 1; try <= containerTries; try++ {
		a, err := startOnce()
		if err == nil {
			return a, nil
		}
		errs = append(errs, fmt.Errorf("intento %d: %w", try, err))
	}
	return "", errors.Join(errs...)
}

func startOnce() (string, error) {
	ctx := context.Background()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        image,
			ExposedPorts: []string{"5432/tcp"},
			Env: map[string]string{
				"POSTGRES_USER":     User,
				"POSTGRES_PASSWORD": Password,
			},
			Cmd:        []string{"-c", "max_wal_size=128MB"},
			Tmpfs:      map[string]string{"/var/lib/postgresql/data": "rw,size=1g"},
			WaitingFor: wait.ForLog("database system is ready to accept connections").WithOccurrence(2),
		},
		Started: true,
	})
	if err != nil {
		// Run can return a created container together with the error: remove it here, not via Ryuk.
		_ = testcontainers.TerminateContainer(c)
		return "", err
	}
	host, err := c.Host(ctx)
	if err != nil {
		_ = c.Terminate(ctx)
		return "", err
	}
	deadline := time.Now().Add(15 * time.Second)
	for {
		port, err := c.MappedPort(ctx, "5432/tcp")
		if err == nil {
			return net.JoinHostPort(host, port.Port()), nil
		}
		if time.Now().After(deadline) {
			_ = c.Terminate(ctx)
			return "", fmt.Errorf("el puerto 5432 no se publicó: %w", err)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

func dsn(database string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		host, port = addr, "5432"
	}
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", host, port, User, Password, database)
}

func randomName() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "t_" + hex.EncodeToString(b), nil
}
