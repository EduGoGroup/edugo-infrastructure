# AGENTS.md — edugo-infrastructure

> Detalle local. Reglas globales del ecosistema en `../../AGENTS.md` (no las repitas).
> Norte actual del proyecto en `docs/ACTIVE.md`. Mapa de módulos y arquitectura en `README.md`
> y `docs/` (architecture, repository-map, processes, releasing, automation, roadmap).

## Propósito

**Base de infraestructura y contratos compartidos** de EduGo: el esquema relacional Postgres (schemas,
migraciones, entities, seeds), los **JSON Schema** que validan los eventos del ecosistema, la topología
local de Docker Compose, y herramientas de generación de datos. No es un servicio de runtime: es el
sustrato sobre el que corren las APIs y el worker.

## Módulos

| Módulo | Rol |
| --- | --- |
| `postgres` | Schema relacional (`auth`, `iam`, `academic`, `assessment`, `content`, `ui_config`, `notifications`, `audit`, ...), `migrations/`, `entities/`, `seeds/` (`system/` = contrato + `playground_v2/` = datos, con `base` por defecto; ver MP-09), runner. Tiene su propio `go.mod`. |
| `schemas` | Validación de contratos vía JSON Schema para los eventos (`events/`); empareja con `edugo-shared/messaging/events`. |
| `tools/mock-generator` | Generación de datasets Go desde SQL. |
| `docker` | Topología local con Docker Compose. |

## Cómo usar

`Makefile` raíz + un `make` por módulo. Patrón observado: `make -C <modulo> release-check` valida cada
superficie (postgres, schemas, tools/mock-generator, docker).
Gates antes de un PR, desde la raíz y con `GOWORK=off`: `make ci-local` (fmt-check + vet + lint + tests +
`make vuln`). `make vuln` corre `govulncheck` (versión en `GOVULNCHECK_VERSION` del `Makefile`, espejo de
`tools.govulncheck` en `.github/config/versions.yml` y del `env` de `ci.yml`) en cada módulo Go; la CI lo corre
en el job por módulo y **falla** si hay una vulnerabilidad alcanzable (plan 054, H.2; Dependabot apagado).
**Gate local obligatorio: `GOWORK=off make test-integration`** (plan 054, S.6; decisión del dueño del
2026-11-14). Corre la integración de `postgres/` (`ENABLE_INTEGRATION_TESTS=true`, `-tags integration`,
`-count=1`) contra **un solo Postgres por corrida**, así que **pide Docker en marcha**:
`scripts/with-test-postgres.sh` lo arranca y lo borra al salir, y cada prueba pide su base vacía a
`postgres/internal/pgtest` (`NewDatabase`). **Una prueba nueva no levanta su propio contenedor**: usa
`pgtest`. Un `go test` de un paquete suelto, sin el script, también vale: `pgtest` arranca un contenedor
para ese binario; un `go test ./...` sin el script arranca uno por paquete, así que el gate es el `make`. Con
Docker fuera de la Mac (contexto `mint`), el puerto queda en el loopback del otro host: se pasa un servidor
alcanzable en `EDUGO_TEST_PG_ADDR` y el script no arranca nada.
Vara: 188 tests en verde (`--- PASS` de nivel superior; 292 contando subtests), en unos 15 s (2026-12-06). Se corre **antes de cada
PR que toque `postgres/`**, sobre todo migraciones, seeds o entities, y el código de salida se lee sin pipe.
**La CI no lo corre**: `make test` y `make ci-local` van con `-short` y sin el tag, de modo que un verde de CI
no dice nada de la integración. El lint sí ve esos ficheros: `.golangci.yml` lleva `run.build-tags: [integration]`.
Scripts en `scripts/`: `dev-setup.sh` (ambiente local), `seed-data.sh` (aplicar seeds),
`module-release.sh` / `auto-release.sh` (release por módulo).

## Convenciones y gotchas locales

- **PROHIBIDO tocar seeds y migraciones sin confirmar** (regla global): `postgres/seeds/` y
  `postgres/migrations/` son la fuente de verdad de datos del ecosistema; un cambio aquí afecta a todas
  las APIs y al worker.
- **Un solo mundo de seeds (MP-09, 2026-06-14):** `system/` (L0–L4) = **contrato puro**; `playground_v2/`
  = **único mundo de datos**, con `base` como fixture **por defecto**. `make docker-recreate` sin flags →
  `system` + `base` (2 escuelas, 9 usuarios `@edugo.test`; entran por identity-core con `12345678`, sin credencial en infra). Fixtures autónomos:
  `make docker-playground-v2 P=<fixture>` (`base`, `mp10_material`, `f6_representante`; `all` = esos tres).
  `demo` (HU-DEMO.5, `playground_v2/demo/`) es autónomo pero **no entra en `all`**: solo va en la base de demo,
  recién recreada, con `--playground-v2=demo`; no trunca. **Ojo:** su comprobación «se niega si encuentra otra
  escuela» solo protege a quien llama a `demo.Apply` como librería. Por el migrador no actúa nunca:
  `--playground-v2` fuerza la recreación y los esquemas se borran antes de llegar a ella, así que
  `make cloud-playground-v2 P=demo` borra la base a la que apunte. La única guarda contra la base equivocada es
  `scripts/plan-b/demo-db-guard.sh`, en el repo raíz.
  Los 6 escenarios con usuarios son **on-top** (plan 053 T5.2): no crean usuarios; sus usuarios
  (`playground_v2.ScenarioUsers`) los crea la API y luego se llama a `playground_v2.ApplyOnTop`. `seeds/demo/` y `seeds/playground/` (v1) **fueron eliminados** (`playground_v2/demo/` es otra cosa).
- **Dos líneas de seed (R-091, AR-02.2):** además de la de hoy existe `postgres/seeds/next/`, con su contrato
  y su mundo juntos, para la base `edugo_next` (`make docker-recreate-next`, `migrator -seed-line=next`,
  `MigrateOptions.SeedLine = "next"`). Una base lleva una línea o la otra. `next` no importa `system/` ni
  `playground_v2/`, no entra en `ComputeFilesHash()` y crece con cada MVP: cada fila entra con la ficha que la
  usa. La de hoy **no se toca**. Reglas en `postgres/seeds/CLAUDE.md`.
- **Schemas separados, una sola BD**: Postgres está particionado por schemas de dominio; cada API declara
  su `search_path` (p.ej. identity `auth,iam,academic,audit,public`; learning `content,assessment,auth,public`).
  Las entities y migraciones aquí definen esos schemas.
- **Permisos SDUI** se siembran vía `slot.permission` en los seeds (única fuente; ver `../../documentacion/adrs/0003-permisos-unificados-slot-permission.md`).
- **Contratos de eventos**: si cambias un schema en `schemas/events/`, sincroniza con
  `edugo-shared/messaging/events` y con los procesadores del worker.
- Release por módulo: tags modulares y `release.yml`; cada módulo lleva su `CHANGELOG.md`.
- Reglas globales: código en inglés, logs/docs en español, fechas UTC en BD y transporte.

## Versionado de dependencias `edugo-shared`: migrar hacia adelante, nunca re-taguear

> **Por qué:** los módulos Go de aquí (`postgres`, `migrator`, `schemas`, `tools/mock-generator`)
> consumen `edugo-shared`. Si un módulo de shared se **re-taguea** (mismo número, contenido distinto —
> p. ej. tras un "clean reset"), el build **local pasa** (el `go.work` lo resuelve del filesystem sin
> checksum) pero **CI/cloud falla**: Go descarga el tag de GitHub, lo hashea y lo compara contra el
> `go.sum` → `SECURITY ERROR: checksum mismatch`. El "historial" vive en el `go.sum` commiteado (repos
> privados: no hay sumdb global).

**Regla:** el estándar de versión de los módulos shared es **`0.900.X`** (→ `1.0.0` en producción).
- **Nunca re-pushees un tag existente.** Si cambia el contenido, **sube el número** (tag nuevo e inmutable).
- **Si vas a modificar (o tu cambio arrastra) un módulo shared aún en `v0.1.0`, migrálo a `0.900.X`**: bump
  del tag + bump del `require` en **todos** los consumidores + `go mod tidy`. No lo dejes "bajo estándar".
- Tras migrar, **retira el `replace` transitorio del `go.work`** (es muleta local, no fix). El objetivo es
  que CI/cloud resuelva contra el tag real.

> Detalle y el caso `audit`/`audit/postgres` que originó la regla: `../edugo-shared/AGENTS.md`
> (sección "Versionado de módulos").
