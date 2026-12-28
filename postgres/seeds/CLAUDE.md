# Reglas para modificar seeds

## SchemaVersion — cuándo hacer bump

Al cierre de cada fase del rebuild (Fase 2 en adelante), incrementar `SchemaVersion` en `../migrations/version.go`.

Fuera del rebuild, cualquier cambio que altere el output de `ComputeFilesHash()` debe acompañarse de bump:
- Renombre de capa (campo `Name()` en un `Layer`)
- Bump de `SeedVersion` en cualquier capa del sistema
- Agregado o eliminación de capas en `system.Layers()`

> **Nota (MP-09, 2026-06-14):** `playground_v2/` (incluido `base`) **NO entra** en `ComputeFilesHash()`
> — son fotos de datos, no contrato. Cambiar `base` u otro fixture v2 no exige bump de `SchemaVersion`.
> Solo el contrato (`system/`) cuenta para el hash.

> **Nota (AR-02.2, 2026-12-04):** `next/` tampoco entra en `ComputeFilesHash()` ni exige bump de
> `SchemaVersion`. Lleva su propia versión (`next.SeedVersion()`), que entra en el hash de la fila de versión
> **solo** cuando se migra con `SeedLine: "next"` (`migrations.ExpectedContentHashForLine`). El hash de la
> línea de hoy no cambia.

**Regla de e2e**: cualquier cambio bajo `e2e/framework/`, `e2e/fixtures/`, `e2e/scenarios/` o `e2e/exports/` también requiere bump — el framework forma parte del contrato que valida el migrator.

## Estructura

> **Modelo vigente (MP-09, 2026-06-14): un solo mundo de datos.**
> - `system/` (L0–L4) = **CONTRATO PURO** (esquema, roles, permisos, templates SDUI, M2M). Cero datos
>   de tenant. Siempre se aplica.
> - `playground_v2/` = **único mundo de datos** (fotos inmutables, versionadas, componibles). `base` es
>   el **fixture por defecto**: `make docker-recreate` / `cloud-migrate` siembran `system` + `base`.
>   Los focalizados (`n4_evaluacion`, `onboarding`, `n1_inscripcion`, `n17_secciones`, `multi_unidad`,
>   `n0n1_escuelas`) son **on-top** desde el plan 053 T5.2: no crean usuarios. Van encima de `base`;
>   sus usuarios (`playground_v2.ScenarioUsers`) los crea antes la API de identidad y luego se aplica
>   `playground_v2.ApplyOnTop`, que los resuelve por email y encola su sync en
>   `auth.identity_sync_outbox`. `all` solo expande a los autónomos (`base`, `mp10_material`,
>   `f6_representante`), que invocan `base.Apply` (trunca todo): aplícalos antes que cualquier on-top.
>   `demo` (HU-DEMO.5) es autónomo pero queda **fuera de `all`** (registro `standalone`): es el mundo de
>   la base de demo y solo se aplica con `--playground-v2=demo` sobre una base recién recreada (no trunca).
>   Su comprobación «se niega si encuentra otra escuela» **no protege por el migrador**: `--playground-v2`
>   fuerza la recreación y los esquemas se borran antes. Solo vale para quien llama a `demo.Apply` como
>   librería; contra la base equivocada, la guarda es `scripts/plan-b/demo-db-guard.sh` del repo raíz.
> - **Eliminados:** `seeds/demo/` y `seeds/playground/` (v1). Ya no existen ni se invocan. Si ves
>   referencias a ellos en docs viejas/journal, es historia. `playground_v2/demo/` es otra cosa: el
>   fixture de la demo en KMP.

### Dos líneas de seed (R-091, AR-02.2)

Una base lleva **una línea o la otra**, nunca las dos:

- **La de hoy**: `system/` + `playground_v2/` (lo de arriba). Es lo que siembran `make docker-recreate`,
  `cloud-migrate` y los gates de integración. **No se toca** mientras dure el MVP-02.
- **La nueva**: `next/`, con su contrato y su mundo juntos, en la base `edugo_next`
  (`make docker-recreate-next`, `migrator -seed-line=next`, `MigrateOptions.SeedLine = "next"`). Con ella
  `Migrate` salta `system.ApplySystem` y `playground_v2`, y llama a `next.Apply`.

### next/ — La línea nueva (contrato y mundo, crece con cada MVP)

| Fichero | Qué lleva |
|---|---|
| `next.go` | `SeedVersion()`, `Apply(db)` (valida y escribe en una transacción) y `Validate(contract, world)` |
| `ids.go` | Los ids literales: los del contrato (rango `5eed00DD-…`) y los del mundo (los de `base`, a propósito) |
| `contract.go` | Roles, permisos, grants, recursos del menú y tipos de invitación |
| `screens.go` | Plantillas, instancias SDUI (con su `slot_data` completo) y `resource_screens` |
| `world.go` | Escuelas, unidades, períodos, materia y oferta, usuarios, membresías, `user_roles` y anuncios |
| `guardian.go` | El representante (AR-03.1): sus cuentas, los acudidos, sus membresías y `user_roles`, los vínculos de `guardian_relations` y `validateGuardians` |
| `school_admin.go` | El directivo (AR-04.1): rol `school_admin`, recursos `reports` y `context`, tipo de invitación `admin`, panel `dashboard-schooladmin` y la cuenta `admin.sanignacio@edugo.test`; desde la HU-04.1b, la directora de dos escuelas `directora.rojas@edugo.test` |
| `school_admin_units.go` | Las unidades del directivo (HU-04.2): recurso `units` (bajo `academic`, delante de `announcements`), cuatro permisos `academic.units.*`, pantallas `units-list` y `units-form` (escritura directa, `clearable: false`, 6 códigos en `errors`) y sus `resource_screens` |
| `school_admin_admissions.go` | Las admisiones (AR-05.1): recursos `invitations` y `join_requests`, nueve permisos del directivo, tipo de invitación `guardian`, las ocho equivalencias de tipo a rol (`school_invitation_roles`), las tres cuentas sin escuela y `validateInvitationRoles` |
| `school_admin_invitations.go` | Las invitaciones del directivo (HU-05.1): pantallas `invitations-list` (sin paginar) e `invitation-form` (escritura directa, `after_create: "open_item"`, código `copyable`, acción `revoke`) y sus `resource_screens`; sin permisos nuevos |
| `school_admin_join_requests.go` | Las solicitudes de ingreso (HU-05.3): pantallas `join-requests-list` (la bandeja de la escuela, sin acciones) y `join-request-form` (solo lectura, escritura directa, un «Aprobar» por tipo con su permiso y «Rechazar») y sus `resource_screens`; sin permisos nuevos. Solo el directivo aprueba: `TestOnlyTheSchoolAdminApproves` dice por qué antes de dárselo a otro rol |
| `student_topics.go` | Los temas del alumno, aparte de los del docente (AR-06.3): recursos `materials_student` (en el menú) y `my_teaching` (fuera), sus tres permisos y el grant del docente. Los dos grants del alumno van en `roleGrants()`, en el hueco de los que sustituyen: **es la única excepción a «los grants nuevos van al final»**. El recurso `materials` se queda sin grants ni pantallas hasta que lo recoja el docente |
| `school_settings.go` | Los ajustes de cada escuela (AR-06.3): generar y corregir con IA, encendidos, y la nota de corte (60 y 70, distintas a propósito); `validateSchoolSettings` los cruza con el catálogo de `entities` |

**Cómo crece**: cada fila entra con la ficha (HU o arranque) que la usa. Nada «por si acaso»: un rol, un
permiso o una pantalla que ninguna ruta de la tabla de la ficha use no se copia. Al añadir filas:

1. Añádelas al `Contract` o al `World` y sube `seedVersion` en `next.go` (es para quien lo lee). El hash de la
   fila de versión no depende de acordarse: `SeedVersion()` lleva detrás la huella de las filas
   (`0.1.0+<12 hex>`), que se calcula del contenido.
2. `Validate` debe seguir pasando: cada grant apunta a un permiso del contrato, cada pantalla lleva
   `rendering`, `api_base_path` y un permiso del contrato, cada landing es una pantalla de la línea.
3. Sube los conteos de `next_integration_test.go` (`lineRowCounts`): la prueba afirma el número exacto de
   filas por tabla, ni una más.
4. Añade la ruta nueva a `routeTable` en `edugo-dev-environment/test/integration/next_line_routes/`.

**Las fechas son fijas.** `SeedVersion()` lleva la huella de las filas: con una fecha relativa a hoy, la base saldría
«desactualizada» cada día. Lo que tiene que poder empezarse vence en `OpenAssessmentsDue` (2030).

**Lo que no hace**: no importa `system/` ni `playground_v2/` (tampoco `playground_v2/common`, que arrastra
`system/l4`). Los usuarios no llevan credencial: entran por identity-core, igual que los de `base`.

### system/ — Datos del sistema (SIEMPRE se aplican)

Datos que deben existir en cualquier ambiente: roles, permisos, resources, screen templates, screen instances, concept types.

Implementado por capas que cumplen la interfaz `Layer` (métodos `Name()`, `SeedVersion()`, `Apply()`).

- `system/layer.go` — interfaz `Layer`.
- `system/system.go` — `Layers()`, `ApplySystem(db, upTo)`. Post-Fase-2: `Layers()` retorna `[]Layer{layers.NewL0()}` (legacy desactivado por ADR-6).
- `system/layers/` — capas L0..L4 del rebuild.
  - `l0_*.go` — capa L0 (mínimo viable: ~17 filas — recurso `announcements` + rol `super_admin` + permisos CRUD + 3 templates + 1 ScreenInstance + user bootstrap).
  - `l1_*.go` — capa L1 readonly (rol `announcement_viewer` + escuela mínima + membership).
  - `l2_*.go` — capa L2 (segunda pantalla `announcement-form`).
  - `l3_*.go` — capa L3 (recurso `materials` con CRUD parcial sin delete + 2 pantallas).
  - `l4_full.go` + `l4_constants.go` — capa L4 (sistema completo, datos por dominio en `system/l4/`).
  - `l*_apply_twice_integration_test.go` — tests integration de idempotencia; su base vacía la da `internal/pgtest` (un Postgres por corrida).
- `system/l4/` — sub-paquete con los datos de L4 por dominio (resources, roles_permissions, screen_templates, screen_instances, resource_screens, concept_types) + accessors públicos para que el cross-checker los consuma.

### playground_v2/ — Único mundo de datos (escuelas, usuarios, académico)

Fotos inmutables y componibles sobre el contrato L0–L4. `base` es el default neutro; el resto son
focalizados que componen encima.

- `playground_v2/playground_v2.go` — registry de fixtures (`base`, `n4_evaluacion`, `onboarding`, …).
- `playground_v2/base/base.go` — `base.Apply(gdb)`. **Fixture por defecto** que reproduce el dataset de
  desarrollo (2 escuelas, 9 usuarios `@edugo.test`, login `12345678`). Es la fuente que consumen también
  los tests de integración de las 4 APIs y los flow-tests de dev-environment (repointados desde el viejo
  `demo.ApplyDemo`). super_admin del mundo `base` = `super@edugo.test` (`base` resiembra `auth.users`, así
  que el bootstrap L0 `super_admin@edugo.system` queda sobrescrito dentro de este mundo).
- `playground_v2/demo/` — `demo.Apply(gdb)`. El mundo de la demo en KMP (MVP-DEMO): «Colegio Los Aromos»,
  cuatro cuentas con el `sub` de identity-core como id y 18 alumnos de relleno, con fechas relativas al
  momento de aplicar. Rango de ids propio `de0000DD-…`, partido por dominio. Fuera de `all`.
- `playground_v2/common/` — helpers compartidos de seed (`Seed*` con `Spec` structs).

### e2e/ — Fixtures focalizables (plan E2E + system-data-quality, Fase C)

A partir de Fase C el seed E2E pasa de ser una pila aditiva (`fase0..fase4`) a un framework de fixtures compositivas:

- `e2e/framework/` — interfaces, composer, cleanup selectivo, registry, helpers de upsert seguro y logger estructurado.
- `e2e/fixtures/` — piezas atómicas (role_only, screen_only, readonly_role, partial_crud, menu_subtree, guardian_relation, l0_constants_export).
- `e2e/scenarios/` — recetas canónicas (observer_audits, teacher_grades_only, guardian_views_child, l0_minimal).
- `e2e/exports/` — JSON `fixtures-constants.json` (artefacto de build, no se commitea) consumido por los tests Kotlin del KMP.

> **ADR-6 (Fase 2)**: las fixtures `legacy_*.go`, el scenario `scenario_legacy_e2e.go`, el paquete shim `e2e/e2e.go` + `fase{2,3,4}_*.go` y el test `legacy_compat_integration_test.go` fueron eliminados. Los scenarios `observer_audits`, `teacher_grades_only` y `guardian_views_child` quedan **skip-eados temporalmente** en el integration test porque dependen de permisos del catálogo legacy (`audit:read`, `grades:create`, etc.) que sólo se reintroducen en L4. Reactivar al cierre de Fase 6.

## Cambio pequeño vs fuerte

- **Pequeño**: editar datos en `system/layers/l*_*.go` o `system/l4/*.go`, ajustar `SeedVersion` (o `L4_SEED_VERSION`) de la capa afectada.
- **Fuerte**: refactor de capa, agregar nueva capa, cambiar interfaz `Layer`, cambiar `Layers()` — requiere bump `SchemaVersion` y recrear con `make docker-recreate`.

## Regla de pantallas (post-Fase-6)

La fuente de verdad de pantallas cambia según la capa:

- **L0** (`system/layers/l0_*.go`): 3 templates base (list/detail/form-basic-v1 con `definition.zones` canónico) + pantalla `announcements-list`. Si el render dinámico de KMP rompe en cualquier pantalla list/detail/form, revisar primero `l0_screens.go` (ahí está el JSON de `zones` que el SDUI engine exige).
- **L1..L3** (`system/layers/l{1,2,3}_*.go`): incremental — viewer + memberships (L1), `announcement-form` (L2), recurso `materials` con CRUD parcial (L3).
- **L4** (`system/l4/*.go`): sistema completo reorganizado por dominio. Cualquier cambio en runtime sobre pantallas/recursos/roles/permisos del producto vive aquí.
