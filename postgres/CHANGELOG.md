# Changelog

Este changelog comienza la nueva serie documental del modulo `postgres`.

Los tags historicos del modulo siguen existiendo en Git. El ultimo tag observado en esta fase es `postgres/v0.61.0`, pero el detalle narrativo de versiones anteriores no fue reconstruido aqui.

## [Unreleased]

AR-06.15 (MVP-06, fase 2): el alumno y el representante leen las secciones de sus temas. `seedVersion` de `seeds/next` pasa de 0.36.0 a **0.37.0**. Sin migraciones ni filas nuevas: `SchemaVersion` y `ComputeFilesHash()` no cambian.

> **Nota de despliegue:** pide **recrear la base** (`make -C migrator docker-recreate-next`). Va **después** de publicar learning con la AR-06.15: la lista de temas del acudido pasa a pedirse a learning, y los dos detalles piden `sections` y su ruta de descarga, que antes no existen.

### Changed

- `seeds/next/screens_guardian.go`: `ward-materials-list` va con `"api_prefix": "learning"` (antes `academic`).
- `seeds/next/screens.go` y `screens_guardian.go`: el bloque `files` de `material-detail` y de `ward-material-detail` lista `sections`, con `name`, `media_type`, `page_from`, `page_to` y `author_name`, y abre por `/{id}/sections/{file_id}/download-url`. El bloque conserva su nombre, y su rótulo pasa de «Archivos» a «Secciones».

## [0.900.77] - 2027-01-01

AR-06.14 (MVP-06, fase 2): el docente asigna sus temas. `seedVersion` de `seeds/next` pasa de 0.35.0 a **0.36.0**. Sin migraciones: `SchemaVersion` y `ComputeFilesHash()` no cambian.

> **Nota de despliegue:** pide **recrear la base** (`make -C migrator docker-recreate-next`). Recrearla da al docente las tres rutas de las clases de un tema, así que va **después** de publicar learning con la AR-06.14.

### Added

- `seeds/next/teacher_topic_assign.go`: el permiso `content.materials.assign`, solo para el docente.

## [0.900.76] - 2027-01-01

AR-06.13b (MVP-06, fase 2): todo tema lleva materia, y el docente, sus permisos de temas. `SchemaVersion` pasa de 3.123.0 a **3.124.0** y `ComputeFilesHash()` cambia. `seedVersion` de `seeds/next` pasa de 0.34.0 a **0.35.0**.

> **Nota de despliegue:** pide **recrear la base** (`make -C migrator docker-recreate-next`), y no convierte datos: un tema sin materia haría fallar la migración. Recrearla da al docente las rutas de temas, así que va **después** de publicar learning con la AR-06.13b.

### Changed

- `content.materials.subject_id` es `NOT NULL`, y `materials_subject_fkey` pasa de `SET NULL` a `RESTRICT`: una materia con temas no se borra de la base (ADR 0056 §2). `entities.Material.SubjectID` deja de ser puntero.

### Added

- `seeds/next/teacher_topics.go`: los permisos `content.materials.create`, `.update` y `.delete`, y los cinco de temas para el docente; y las dos secciones del libro sembrado en «Fracciones equivalentes».

## [0.900.75] - 2027-01-01

AR-06.12 (MVP-06, fase 2): las secciones del libro sembrado. `seedVersion` de `seeds/next` pasa de 0.33.0 a **0.34.0**. Sin migraciones: `SchemaVersion` y `ComputeFilesHash()` no cambian.

> **Nota de despliegue:** pide **recrear la base** (`make -C migrator docker-recreate-next`). El PDF es el que ya había.

### Added

- `seeds/next/books.go`: «Fracciones equivalentes», páginas 1 a 2, de prof.martinez, y «Tabla y ejercicios», página 2, de prof.gonzalez. `Validate` cruza cada sección con su libro, con su última página y con la escuela de quien la hizo.

## [0.900.74] - 2027-01-01

AR-06.7c (MVP-06, fase 2): una pregunta de 0 puntos y una evaluación que no enseña las correctas se guardan tal cual. `SchemaVersion` pasa de 3.122.0 a **3.123.0**. `ComputeFilesHash()` cambia; las semillas, no.

> **Nota de despliegue:** no pide recrear la base: las columnas quedan iguales, con su valor por defecto. El migrador dará por desactualizada la que ya existe, porque cambia su huella, y un escenario encima (`make docker-on-top`) pide recrearla antes.

### Changed

- `entities.Question.Points` y `entities.Assessment.ShowCorrectAnswers` salen sin `default:` en la etiqueta, y su valor por defecto en la base (1 y `true`) lo pone `post_gorm.sql`. Con él en la etiqueta, GORM escribía 1 y `true` en lugar de un 0 o un `false`, sin avisar. **Quien inserte con la entidad sin poner el valor guarda ahora 0 o `false`**; un `INSERT` en SQL sin la columna sigue recibiendo 1 y `true`.

### Added

- `entities/zero_default_test.go`: falla si un número o un booleano nuevo declara en su etiqueta un valor por defecto que no es cero. Los 20 que ya lo hacían van en una lista con nombre.

## [0.900.73] - 2026-12-31

AR-06.11b (MVP-06, fase 2): el primer libro sembrado. `seedVersion` de `seeds/next` pasa de 0.32.0 a **0.33.0**. Sin migraciones: `SchemaVersion` y `ComputeFilesHash()` no cambian.

> **Nota de despliegue:** pide **recrear la base** (`make -C migrator docker-recreate-next`). El PDF lo suben los guiones del raíz, `scripts/next-materials-upload.sh` y `demo-reset`, con la AR-06.11b.

### Added

- `seeds/next/books.go`: «Fracciones equivalentes (libro)», de prof.martinez en San Ignacio, compartido y confirmado, con el PDF que ya había. `Validate` cruza cada libro con su escuela, su persona, la clave que firma learning y el PDF de `_demo/materials/`.

## [0.900.72] - 2026-12-31

AR-06.10 (MVP-06, fase 2): el esquema del Libro (ADR 0056). `SchemaVersion` pasa de 3.121.0 a **3.122.0** y `seedVersion` de `seeds/next`, de 0.31.0 a **0.32.0**. `ComputeFilesHash()` cambia.

> **Nota de despliegue:** pide **recrear la base** (`make -C migrator docker-recreate-next`). Ninguna API usa todavía estas tablas ni estos permisos. `uat` no lo recibe (R-218).

### Added

- Tablas `content.books`, `content.book_sections` y `content.material_section`, con seis claves foráneas, cuatro índices y dos disparadores de `updated_at`, sin CHECK. Una sección que usa un tema no se borra, y su libro tampoco: lo impide `material_section_section_fkey` (`RESTRICT`).
- `seeds/next/books.go`: los recursos `books` y `book_sections`, fuera del menú, y sus diez permisos con su grant al docente (ordinales 57 a 66). Sin filas de libros.

## [0.900.71] - 2026-12-31

AR-06.26 (MVP-06, fase 3): la unidad de un miembro se elige buscando. `seedVersion` de `seeds/next` pasa de 0.30.0 a **0.31.0**. Sin migraciones ni filas nuevas: `SchemaVersion` y `ComputeFilesHash()` no cambian.

> **Nota de despliegue:** pide **recrear la base** (`make -C migrator docker-recreate-next`) y el cliente con la AR-06.26: el de antes ignora `search` y enseña solo las veinte primeras unidades.

### Added

- `seeds/next`: el validador de los formularios comprueba `options_source.search` y `selected_label_key`, con las reglas del cliente.

### Changed

- `memberships-form`: «Unidad» lleva `search` y `selected_label_key`, y su `limit` baja de 100 a 20.

## [0.900.70] - 2026-12-31

AR-06.8 (MVP-06, fase 2): el docente publica y asigna sus evaluaciones a varias clases. `seedVersion` de `seeds/next` pasa de 0.29.0 a **0.30.0**. Sin migraciones: `SchemaVersion` y `ComputeFilesHash()` no cambian.

> **Nota de despliegue:** pide **recrear la base** (`make -C migrator docker-recreate-next`), detrás de learning con la AR-06.8.

### Added

- `seeds/next/teacher_assign.go`: `content.assessments.publish` y `.assign`, y sus dos grants al docente (ordinales 55 y 56).
- El mundo de `seeds/next`: el aula «5to B» y la materia «Lenguaje» en San Ignacio; las clases de Matemáticas en 5to B y Lenguaje en 5to A, las dos de `prof.martinez` con la membresía que ya tenía; y `est.emilia@edugo.test`, alumna de Matemáticas en 5to B.

## [0.900.69] - 2026-12-30

AR-06.7 (MVP-06, fase 2): una sola nota de corte por evaluación, y el docente edita y borra las suyas. `SchemaVersion` pasa de 3.120.0 a **3.121.0** y `seedVersion` de `seeds/next`, de 0.28.0 a **0.29.0**. `ComputeFilesHash()` cambia.

> **Nota de despliegue:** pide **recrear la base** (`make -C migrator docker-recreate-next`) y learning con `ASSESSMENT_DEFAULT_PASS_THRESHOLD`: el de antes escribe `passing_score`, que ya no existe. `uat` no lo recibe (R-218).

### Added

- `seeds/next/teacher_assessment_edit.go`: `content.assessments.update` y `.delete`, y sus dos grants al docente (ordinales 53 y 54).

### Changed

- **BREAKING**: `assessment.assessment.pass_threshold` pierde su valor por defecto. Sigue obligatoria: quien inserta la escribe.

### Removed

- **BREAKING**: `assessment.assessment.passing_score`, con su CHECK `assessment_passing_score_check`, y `mongo_document_id`, con su índice único `assessment_mongo_unique`.

## [0.900.68] - 2026-12-30

AR-06.25 (MVP-06, fase 3): la lista de evaluaciones del docente declara que se busca. `seeds/next` pasa de `seedVersion` 0.27.0 a **0.28.0**. Sin migraciones, permisos, recursos ni filas nuevas; `SchemaVersion` y `ComputeFilesHash()` no cambian.

> **Nota de despliegue:** pide **recrear la base** de la línea nueva (`make -C migrator docker-recreate-next`). Un cliente anterior no lee el bloque y la lista sigue como estaba.

### Added

- `seeds/next/screens_teacher.go`: el bloque `search` (`param` y `label`) en `assessments-management-list`. La búsqueda la hace learning en `GET /api/v1/assessments?search=`.

## [0.900.67] - 2026-12-28

AR-06.4 (MVP-06, fase 2): el autor de un tema y de una evaluación es la persona. `SchemaVersion` pasa de 3.119.0 a **3.120.0** y `seedVersion` de `seeds/next`, de 0.26.0 a **0.27.0**. `ComputeFilesHash()` cambia.

> **Nota de despliegue:** pide **recrear la base** (`make -C migrator docker-recreate-next`) y learning con los campos nuevos. No se convierten datos, y `uat` no lo recibe (R-218).

### Changed

- **BREAKING**: `content.materials.uploaded_by_membership_id` pasa a `uploaded_by_user_id`, y `assessment.assessment.created_by_membership_id`, a `created_by_user_id`. Las dos son obligatorias, con índice y con clave a `auth.users`, `RESTRICT` (`materials_uploaded_by_fkey` y `assessment_created_by_fkey`).
- `seeds/next`: sus temas y evaluaciones son de la persona. Sin filas nuevas.

### Removed

- Cuatro CHECK de valores cerrados: `materials_status_check`, `assessment_source_type_check`, `assessment_status_check` y `assessment_purpose_check`. Los valida learning.
- **BREAKING**: de la semilla vieja, los mundos `demo`, `mp10_material`, `f6_representante` y `n4_evaluacion` de `playground_v2`, y el caso `assessments-list` de `screen_only` en `seeds/e2e`. `all` queda en `base`.

## [0.900.66] - 2026-12-28

AR-06.3 (MVP-06, fase 2): semillas mínimas y los temas del alumno, aparte. `seeds/next` pasa de `seedVersion` 0.25.0 a **0.26.0** y `SchemaVersion`, de 3.118.0 a **3.119.0**. `ComputeFilesHash()` cambia. Sin tablas, columnas, índices, claves foráneas ni CHECK.

> **Nota de despliegue:** pide **recrear la base** (`make -C migrator docker-recreate-next`), y learning con las rutas `GET /me/materials/:id`: con el de antes, el alumno recibe 403 en sus temas.

### Added

- Extensión `unaccent` en `public`, para comparar sin tildes. Ninguna consulta la usa todavía.
- `assessment.pass_threshold` en el catálogo de ajustes de escuela, de un tipo nuevo, `SettingTypePercent` (entero de 1 a 100). Sin variable ni valor en código: `ResolveDefault` da `""`, «la escuela no la tiene».
- `seeds/next/student_topics.go`: recursos `materials_student` y `my_teaching`, permisos `content.materials_student.read` y `.download` y `academic.my_teaching.read:own`, y el grant de este último al docente (ordinal 52).
- `seeds/next/school_settings.go`: seis ajustes, la IA encendida en las dos escuelas y su nota de corte (60 y 70). `Validate` rechaza una clave desconocida, un valor fuera de rango, una escuela ajena y una fila repetida.

### Changed

- Los dos grants del alumno sobre sus temas pasan de `content.materials.*` a `content.materials_student.*`, en su mismo id. Sus dos pantallas cuelgan del recurso nuevo, y `material-detail` lee de `/api/v1/me/materials`. Nadie lleva ya `content.materials.*`.
- «Prueba de fracciones», «Control cronometrado» y «Evaluación de geometría» vencen el 2030-12-18 23:00 UTC (`OpenAssessmentsDue`).
- Los dos textos de «Cerrar revisión» dicen que una respuesta sin puntos cuenta cero.

### Removed

- `next.MaterialsAPIBasePath`: ninguna pantalla de la línea usa la ruta del docente.

## [0.900.65] - 2026-12-27

HU-05.3 (MVP-05, fase 3): las solicitudes de ingreso en `seeds/next` (`seedVersion` 0.24.0 → **0.25.0**). Sin migraciones, permisos, recursos ni cuentas nuevas; `SchemaVersion` y `ComputeFilesHash()` no cambian.

> **Nota de despliegue:** pide **recrear la base** de la línea nueva (`make -C migrator docker-recreate-next`).

### Added

- `seeds/next/school_admin_join_requests.go`: `join-requests-list` y `join-request-form`, con un «Aprobar» por tipo, «Rechazar» y sus dos `resource_screens`. «Solicitudes» sale ya en el menú del directivo.
- `TestOnlyTheSchoolAdminApproves`: se pone roja si otro rol gana un permiso de aprobar.

## [0.900.64] - 2026-12-26

HU-05.1 (MVP-05, fase 2): las invitaciones del directivo en `seeds/next` (`seedVersion` 0.23.0 → **0.24.0**). Sin migraciones, permisos, recursos ni cuentas nuevas; `SchemaVersion` y `ComputeFilesHash()` no cambian.

> **Nota de despliegue:** pide **recrear la base** de la línea nueva (`make -C migrator docker-recreate-next`).

### Added

- `seeds/next/school_admin_invitations.go`: `invitations-list` e `invitation-form`, con «Revocar» y sus dos `resource_screens`. «Invitaciones» sale ya en el menú del directivo.
- `seeds/next/form_fields.go`: `Validate` comprueba `edit_only`, `copyable` y `after_create` con las reglas del cliente (AR-05.5).

## [0.900.63] - 2026-12-24

AR-05.11 (MVP-05, fase 2): otras 17 claves foráneas que las entidades declaraban, con el prefijo `fk_`, y la base no tenía. `SchemaVersion` 3.117.0 → **3.118.0**; `ComputeFilesHash()` cambia. Sin tablas, columnas, índices ni `CHECK`, y sin tocar los datos de ningún seed.

> **Nota de despliegue:** pide **recrear la base** (`make -C migrator docker-recreate-next`). No se aplica sobre una base con
> datos. Borrar un rol, un recurso o una plantilla en uso, o una membresía con componentes de nota o
> intentos, lo rechaza la base (`23503`); también dar un rol a un usuario que no existe.

### Added

- `migrations/sql/post_gorm.sql`: 17 claves en `iam` (10), `ui_config` (5) y `academic` (2).
- `migrations/foreign_keys_integration_test.go`: mira ya todas las claves declaradas, también las `fk_`, y exige que cada etiqueta diga su regla de borrado. `fk_schools_concept_type` queda fuera a propósito, en `knownMissing` (R-204): las dos escuelas de `playground_v2/base` apuntan a tipos de concepto que no existen.

### Changed

- `grade_item_membership_fkey`, `grade_item_subject_fkey`, `grade_item_period_fkey` y `assessment_attempt_student_fkey`, que ya existían, pasan de `CASCADE` a `RESTRICT` (R-203).
- Etiquetas de las entidades: `RESTRICT` en el rol de `UserRole` (declaraba `CASCADE`) y en el tipo de concepto de `School` (`SET NULL`); y la regla, donde faltaba: `ResourceScreen`, `ScreenInstance`, `ScreenTemplate`, `ScreenUserPreference` y el docente de `Grade` (`SET NULL`, la que ya tenía la base).

## [0.900.62] - 2026-12-24

AR-05.10 (MVP-05, fase 2): las 26 claves foráneas que las entidades declaraban y la base no tenía. `SchemaVersion` 3.116.0 → **3.117.0**; `ComputeFilesHash()` cambia. Sin tablas, columnas, índices ni `CHECK`, y sin tocar los datos de ningún seed.

> **Nota de despliegue:** pide **recrear la base** (`make -C migrator docker-recreate-next`). No se aplica sobre una base con
> datos. Con las claves, borrar una membresía, una materia o un período con notas o asistencias lo rechaza la base (`23503`).

### Added

- `migrations/sql/post_gorm.sql`: 26 claves en `academic` (23), `content` (1) y `notifications` (2).
- `migrations/foreign_keys_integration_test.go`: compara las claves `_fkey` que declaran las entidades con las de la base recién migrada, y falla si falta una o si no coinciden su tabla, su columna, su destino o su regla de borrado.

### Changed

- `entities/grade.go` y `entities/attendance.go`: `OnDelete:RESTRICT` en las cinco claves hacia la membresía, la materia y el período (antes declaraban `CASCADE`).
- `memberships_invitation_type_fkey`, que ya existía, pasa de `CASCADE` a `RESTRICT`: un tipo de invitación con miembros no se borra (R-199). Las de `school_invitations`, `school_join_requests` y `school_invitation_roles` siguen en `CASCADE`.

### Removed

- `seeds/playground_v2/playground_v2_integration_test.go` (`TestApplyOnTop_Scenarios`): solo vigilaba la línea de seed de hoy (R-200). Los datos de esa línea no se tocan. **`n0n1_escuelas` no se siembra sobre el esquema 3.117.0**: sus tres períodos apuntan a una unidad que no existe y `academic_periods_unit_fkey` los rechaza.

## [0.900.61] - 2026-12-24

AR-05.1 (MVP-05, fase 2): las admisiones en la línea nueva (`seeds/next/`). Sin DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.22.0 → **0.23.0**.

> **Nota de despliegue:** la versión `0.23.0` pide **recrear la base** (`make -C migrator docker-recreate-next`), y después
> `scripts/identity/local-core/local-core.sh accounts` en el raíz, que copia las tres cuentas nuevas al identity-core local.

### Added

- `seeds/next/school_admin_admissions.go`: recursos `invitations` («Invitaciones») y `join_requests` («Solicitudes»), bajo `academic`, sin pantalla todavía (platform los poda del menú); nueve permisos con su grant solo al directivo (ordinales 43 a 51): `academic.invitations.create`, `.read` y `.revoke`, `academic.join_requests.read` y `.reject`, y los sellos `academic.join_request_approvals.{school,unit}.{teacher,student}`.
- Tipo de invitación `guardian` («Representante», con unidad obligatoria).
- Ocho equivalencias en `academic.school_invitation_roles`: `teacher`, `student`, `guardian` y `admin`, en las dos escuelas. `Validate` exige que cada una resuelva su escuela, su tipo y su rol, y que no se repitan.
- Tres cuentas sin escuela: `prof.ibarra@edugo.test`, `est.lucas@edugo.test` y `tutor.silva@edugo.test`, solo en `auth.users`.

## [0.900.60] - 2026-12-23

Cambio suelto de pulido (R-190, P10 del informe del MVP-04), solo en la línea nueva (`seeds/next/`). Sin DDL, sin filas nuevas, sin tocar el seed de hoy ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.21.1 → **0.22.0**.

> **Nota de despliegue:** la versión `0.22.0` pide **recrear la base** (`make -C migrator docker-recreate-next`), porque
> `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza filas ya sembradas. La columna «Unidad» de las sesiones necesita
> la versión de `edugo-api-academic` que devuelve `academic_unit_name`, y `fallback_key`, la del cliente que lo lee: con
> versiones anteriores, la columna sale vacía y un anuncio sin fecha de publicación, sin fecha.

### Changed

- «Matemáticas», con tilde, en la materia y en el anuncio que la nombra (deuda 377).
- `my-materials-list`: sin la columna `file_count`, que la fila pintaba como un número sin rótulo (deuda 377).
- `announcements-list` y `announcement-detail`: la fecha de un anuncio es la de publicación en los dos, con `"fallback_key": "created_at"` para el que no la trae, que platform da por publicado (bug 0223).
- `subject-offerings-list`: la fila empieza por su unidad (`academic_unit_name`) (deuda 387).
- `units-form`: el alta deja de llevar rótulo propio y dice «Guardar», el de la plantilla, como períodos, materias y sesiones (deuda 387).
- `periods-list`: un período sin activar dice «Inactivo», no «—» (deuda 387).

## [0.900.59] - 2026-12-23

Cambio suelto (R-190, P2 del informe del MVP-04), solo en la línea nueva (`seeds/next/`). Sin DDL, sin tocar el seed de hoy ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.21.0 → **0.21.1**.

> **Nota de despliegue:** la versión `0.21.1` pide **recrear la base** (`make -C migrator docker-recreate-next`), porque
> `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza filas ya sembradas.

### Changed

- `subject-offering-form` declara `SUBJECT_UNIT_MISMATCH` en sus `errors`, bajo «Unidad», con su texto: antes salía el código crudo.

## [0.900.58] - 2026-12-21

HU-04.6 (MVP-04, fase 3): inscribir a un alumno desde su sesión, en la línea nueva (`seeds/next/`). Sin DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.20.0 → **0.21.0**.

> **Nota de despliegue:** la versión `0.21.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas. El cliente necesita la versión de la HU-04.6: una anterior no conoce `as_list`, `params_from` ni
> `create_outcome`.

### Added

- `seeds/next/school_admin_enroll.go`: permiso `academic.subject_offerings.enroll` con su grant solo al directivo (ordinal 42); pantallas `offering-roster-list` (los alumnos de una sesión, sin paginar, con «Nuevo» por `.enroll`) y `offering-enroll-form` (solo alta, `write_mode: "direct"`, la sesión en la ruta, el alumno en un arreglo con `as_list`, la lista acotada a la unidad de la sesión con `params_from`, y `create_outcome` para leer el `200` con rechazos). Sin `resource_screens`: se llega por `opens` y `form`.

### Changed

- `subject-offerings-list`: acción de fila «Alumnos» (`roster`, permiso `academic.memberships.read`) que abre `offering-roster-list`.

## [0.900.57] - 2026-12-21

HU-04.5 (MVP-04, fase 3): los miembros del directivo en la línea nueva (`seeds/next/`). Sin DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.19.0 → **0.20.0**.

> **Nota de despliegue:** la versión `0.20.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas.

### Added

- `seeds/next/school_admin_members.go`: permiso `academic.memberships.update` con su grant solo al directivo (ordinal 41); pantallas `memberships-list` (paginada, columnas Nombre, Rol y Unidad, `unit_filter`, sin alta ni borrado) y `memberships-form` (`write_mode: "direct"`, nombre y rol `read_only`, unidad obligatoria, `UNIT_NOT_FOUND` y `MEMBERSHIP_IS_YOURS` bajo la unidad); y sus dos `resource_screens`.
- `academic.memberships.revoke`, `.activate` y `.assign` (dar de baja, reactivar y cambiar el rol; R-182 y R-183) **no** se siembran: ningún rol de la línea nueva los tiene, y las pruebas lo afirman.
- `dashboard-schooladmin`: atajo `open-memberships` («Miembros» → `memberships-list`, `academic.memberships.read`).
- `seeds/next/form_fields.go`: `Validate` admite `read_only` (booleano) en un campo y lo rechaza junto a `required: true` o `create_only: true`.

### Changed

- El recurso `memberships` («Miembros») entra en el menú, bajo `academic` y tras `subjects` (`sort_order: -1`).

## [0.900.56] - 2026-12-21

HU-04.4 (MVP-04, fase 3): las materias y sus sesiones del directivo en la línea nueva (`seeds/next/`), estrenando crear desde una lista hija (`form` en la lista, `parent_body` en el formulario) y el primer uso de `unit_filter`. Sin DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.18.1 → **0.19.0**.

> **Nota de despliegue:** la versión `0.19.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas.

### Added

- `seeds/next/school_admin_subjects.go`: recurso `subjects` («Materias», bajo `academic`, `sort_order: -2`, icono `book`) y recursos fuera del menú `subject_offerings` y `memberships`; siete permisos `academic.subjects.{read,create,update}`, `academic.subject_offerings.{read,create,update}` y `academic.memberships.read` (`scope: school`, sin `.delete`); grants solo al directivo (ordinales 34 a 40); cuatro pantallas `subjects-list` (paginada, acción de fila `open-offerings` «Sesiones»), `subject-form` (`write_mode: "direct"`, `always_send: []`, unidad opcional `create_only`), `subject-offerings-list` (lista hija con `form`, `parent_param: "subject_id"`, `api_base_path` con `?subject_id={subject_id}`, `unit_filter` y `create` relabelado «Nueva sesión») y `subject-offering-form` (`write_mode: "direct"`, `always_send: []`, `parent_body: {"subject_id": "subject_id"}`, período dependiente de la unidad con `include_ancestors`, docentes de la escuela y `SUBJECT_OFFERING_INVALID_INPUT` sin campo); y tres `resource_screens` de `subjects` (`list`, `form`, `child-list`).
- `dashboard-schooladmin`: atajo `open-subjects` («Materias» → `subjects-list`, `academic.subjects.read`).
- `seeds/next/form_fields.go` y `seeds/next/next.go`: `Validate` comprueba `parent_body` (solo en formularios, mapa no vacío de clave a parámetro, y cada parámetro debe ser el `parent_param` de una hija que nombra el formulario) y que el `form` de una lista apunte a un formulario del contrato.

## [0.900.55] - 2026-12-21

HU-04.3 (MVP-04, fase 3), arreglo: `period-form` salió en 0.900.54 sin `always_send`, que el cliente exige (AR-02.6), y el formulario no abría. Sin DDL ni filas nuevas; `SchemaVersion` no cambia. `next.SeedVersion()` 0.18.0 → **0.18.1** (pide recrear `edugo_next`).

### Fixed

- `seeds/next/school_admin_periods.go`: `period-form` declara `"always_send": []`.
- `seeds/next/form_fields.go`: `Validate` exige `always_send` (lista de textos no vacíos; puede ir vacía) en toda instancia de `form-basic-v1`, como `write_mode`.

## [0.900.54] - 2026-12-21

HU-04.3 (MVP-04, fase 3): los períodos académicos del directivo en la línea nueva (`seeds/next/`), con escritura directa, `number`, `date`, `remote_select` con `create_only` y `preselect`, acción con nombre `activate` y `actions_removed` en `Validate`. Sin DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.17.0 → **0.18.0**.

> **Nota de despliegue:** la versión `0.18.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas.

### Added

- `seeds/next/school_admin_periods.go`: recurso `periods` («Períodos», bajo `academic`, `sort_order: -3`, icono `calendar-range`), cuatro permisos `academic.periods.{read,create,update,activate}` (`scope: school`, sin `.delete`), grants solo al directivo (ordinales 30 a 33), pantallas `periods-list` (`pagination: "none"`, `items_key: "periods"`, `actions_removed: ["delete"]`, 7 columnas incluyendo `academic_unit_name` e `is_active`) y `period-form` (`write_mode: "direct"`, `actions_removed: ["delete"]`, 6 campos con `create_only` y `preselect` en `academic_unit_id`, 3 `texts`, 4 `errors` y acción `activate` con `request`, `visible_when`, `confirm`, `done_notice` y `PERIOD_ALREADY_ACTIVE`) y sus `resource_screens`.
- `dashboard-schooladmin`: atajo `open-periods` («Períodos» → `periods-list`, `academic.periods.read`).
- `seeds/next/next.go`: `Validate` respeta `actions_removed` (omite las acciones retiradas de la plantilla y rechaza retirar un `id` inexistente en su plantilla).
- `seeds/next/form_fields.go`: `Validate` acepta `create_only`, exige `missing` no vacío y sin claves extra en `options_source.preselect` (y rechaza `preselect` fuera de `options_source` de un `remote_select`), y comprueba que todo `errors[].field` no vacío exista en `fields`.

### Changed

- `seeds/next/school_admin_units.go`: `units.SortOrder` pasa de `-1` a `-4` para mantener el orden del menú `Unidades (-4) → Períodos (-3) → … → Anuncios (0)` sin mover `announcements`.

## [0.900.53] - 2026-12-21

AR-04.7b (MVP-04, fase 3): `write_mode` obligatorio en todo formulario de la línea nueva (`seeds/next/`). Sin DDL, sin filas nuevas, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.16.0 → **0.17.0**.

> **Nota de despliegue:** la versión `0.17.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas.

### Changed

- `seeds/next/screens.go`: `announcement-form` declara `"write_mode": "queue"`; se exporta `TemplateFormBasicName` (`"form-basic-v1"`).
- `seeds/next/form_fields.go` y `seeds/next/next.go`: `Validate` pasa el nombre de la plantilla al validador y exige `write_mode` (`queue` o `direct`) en toda instancia de `form-basic-v1`; las demás plantillas no lo requieren, aunque si lo declaran se sigue validando su valor.

## [0.900.52] - 2026-12-20

HU-04.2 (MVP-04, fase 3): las unidades académicas del directivo en la línea nueva (`seeds/next/`), con escritura directa, `clearable: false` en «Pertenece a» y el validador ampliado. Sin DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.15.0 → **0.16.0**.

> **Nota de despliegue:** la versión `0.16.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas.

### Added

- `seeds/next/school_admin_units.go`: recurso `units` (bajo `academic`, `sort_order: -1`, delante de `announcements`), cuatro permisos `academic.units.{read,create,update,delete}` (`scope: school`), grants solo al directivo (ordinales 26 a 29), pantallas `units-list` y `units-form` (`write_mode: "direct"`, `always_send: ["parent_unit_id"]`, `clearable: false`, 6 códigos en `errors`, sin `UNIT_PARENT_DIFFERENT_SCHOOL` tras la AR-04.4b) y sus `resource_screens`.
- `dashboard-schooladmin`: atajo `open-units` («Unidades» → `units-list`, `academic.units.read`).
- `seeds/next/form_fields.go`: `Validate` comprueba `write_mode` (`queue` o `direct`), `clearable` solo en `remote_select`, y `options_source` con las reglas del cliente: siempre en `remote_select` y solo ahí, `api_prefix` conocido, `path` bajo `/api/` sin llaves ni query, `value_key` y `label_key` presentes y `limit`, si viene, en `1..100`; `items_key` es opcional.

## [0.900.51] - 2026-12-18

AR-04.2 (MVP-04, fase 2): el formulario del anuncio de la línea nueva (`seeds/next/`) declara sus textos, y `Validate` conoce los tipos de campo. Sin DDL, sin filas nuevas, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.14.0 → **0.15.0**.

> **Nota de despliegue:** la versión `0.15.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas.

### Added

- `announcement-form`: bloque `texts` en su `slot_data` con los cuatro textos que el cliente llevaba fijos («Cargando el anuncio…», «No puedes editar este anuncio», «El anuncio ya no existe» y «¿Eliminar este anuncio?»).
- `seeds/next/form_fields.go`: `Validate` rechaza un campo de formulario sin `key`, de un tipo que la línea no conoce (`text`, `textarea`, `select`, `toggle`, `datetime`, `number`, `date`, `remote_select`) o un `number` con `min` mayor que `max`.

## [0.900.50] - 2026-12-18

HU-04.1b (MVP-04, fase 2): la línea nueva (`seeds/next/`) siembra una directora de dos escuelas, para probar que quien ve la escuela entera entra sin aula también cuando el canje no le resuelve contexto. Sin DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.13.0 → **0.14.0**.

> **Nota de despliegue:** la versión `0.14.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas.

### Added

- Cuenta `directora.rojas@edugo.test` (Elena Rojas, `00000000-…-0003`), con membresía sin unidad y de tipo `admin` en San Ignacio (`bb…15`) y en Academia Global English (`bb…16`), y su `user_role` `school_admin` en cada una (`cc…03` y `cc…04`).

## [0.900.49] - 2026-12-18

AR-04.1 (MVP-04, fase 2): la línea nueva (`seeds/next/`) siembra el rol `school_admin`, sus seis grants iniciales, la cuenta `admin.sanignacio@edugo.test`, el tipo de invitación `admin`, los recursos `reports` y `context` y el panel `dashboard-schooladmin`. Sin DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.12.0 → **0.13.0**.

> **Nota de despliegue:** la versión `0.13.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas.

### Added

- Rol `school_admin` («Administrador de Escuela», alcance `school`, inicio `dashboard-schooladmin`) al final de `iam.roles`, con seis grants: los cuatro de `academic.announcements.*`, `reports.stats.school` y `context.browse_units` (ordinales 20 a 25).
- Recursos raíz `reports` («Inicio», en el menú) y `context` (fuera del menú), permisos `reports.stats.school` y `context.browse_units`, tipo de invitación `admin` (`requires_unit: false`), pantalla combinada `dashboard-schooladmin` (`dashboard-v1`, `/api/v1/stats/school`, cinco métricas enteras y atajo «Anuncios») y su `resource_screen`.
- Cuenta `admin.sanignacio@edugo.test` (Carmen Valdes, `00000000-…-0002`), su membresía `bb…14` en San Ignacio sin unidad y su `user_role` `cc…02`.

## [0.900.48] - 2026-12-17

HU-03.6 (MVP-03, fase 3): la línea nueva (`seeds/next/`) siembra el permiso de descarga de materiales del acudido y las dos pantallas de detalle para materiales y evaluaciones (`ward-material-detail` y `ward-assessment-result`). Sin DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.11.0 → **0.12.0**.

> **Nota de despliegue:** la versión `0.12.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas.

### Added

- Permiso `academic.my_wards_materials.download` («Descargar materiales del acudido», acción `download`, `scope: "unit"`) sobre el recurso `my_wards_materials`, con grant exclusivo para `guardian` (ordinal 19).
- Pantallas SDUI `ward-material-detail` (`detail-read-v1`, `learning`, `/api/v1/me/wards/materials/{id}` y `/{id}/files/{file_id}/download-url`) y `ward-assessment-result` (`detail-result-v1`, `learning`, `/api/v1/me/wards/assessments/{id}/result`, «Su respuesta»), enlazadas como `detail` de `my_wards_materials` y `my_wards_assessments`.

## [0.900.47] - 2026-12-17

HU-03.5 (MVP-03, fase 3): la línea nueva (`seeds/next/`) siembra el panel de inicio del representante (`dashboard-guardian`) y lo fija como su pantalla de inicio. Sin DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.10.0 → **0.11.0**.

> **Nota de despliegue:** la versión `0.11.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas (incluido `landing_screen_key` del rol `guardian`).

### Added

- **Menú, permiso y pantalla de inicio del representante**: recurso raíz `dashboard` («Inicio», icono `dashboard`, `scope: "unit"`), permiso `dashboard.view` y su grant exclusivo para `guardian` (ordinal 18), plantilla combinada `dashboard-v1` (`pattern: "dashboard"`), instancia `dashboard-guardian` (`academic`, `stats_path: /api/v1/guardians/me/stats`, las 3 métricas con sus conteos y textos vacíos, y los 5 atajos en `actions_added`) y `resource_screen` por defecto; `guardian.landing_screen_key` pasa de `announcements-list` a `dashboard-guardian`.

## [0.900.46] - 2026-12-17

HU-03.4 (MVP-03, fase 3): la línea nueva (`seeds/next/`) siembra las evaluaciones, los materiales y la lectura del anuncio
del representante. Sin DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no
cambia. `next.SeedVersion()` 0.9.0 → **0.10.0**.

> **Nota de despliegue:** la versión `0.10.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas.

### Added

- **Menú y permisos del representante**: recursos `my_wards_assessments` («Evaluaciones», icono `clipboard`) y `my_wards_materials` («Materiales», icono `book`) bajo `academic`, permisos `academic.my_wards_assessments.read:own` y `academic.my_wards_materials.read:own` (`scope: "unit"`) y sus grants para `guardian` (ordinales 16 y 17).
- **Pantallas SDUI totales**: `ward-assessments-list` (`learning`, `/api/v1/me/wards/assessments`, `pagination: "none"`, `row_id_key: "assessment.id"`), `ward-materials-list` (`academic`, `/api/v1/me/wards/materials`, `page`/`limit` de 20, sin `file_count`), plantilla `detail-text-v1` (sin `open_file`) y `announcement-detail` (`platform`, `/api/v1/announcements/{id}`) enlazada como `detail` del recurso `announcements`.
- **Datos en el mundo**: material `ready` de Matemáticas 5.º A sin asignar («Repaso de fracciones», `e1…02`) para medir la deuda 105, y anuncio de la Academia para `guardian` sin caducidad («Reunión de apoderados», `a3…04`).

## [0.900.45] - 2026-12-16

HU-03.3 (MVP-03, fase 2): la línea nueva (`seeds/next/`) siembra las pantallas, los permisos y los registros de notas y
asistencia del representante. Sin DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones;
`SchemaVersion` no cambia. `next.SeedVersion()` 0.8.0 → **0.9.0**. Tag previsto: `postgres/v0.900.45`.

> **Nota de despliegue:** la versión `0.9.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas.

### Added

- **Menú y permisos del representante**: recursos `my_wards_grades` («Notas», icono `award`) y `my_wards_attendance`
  («Asistencia», icono `check-square`) bajo `academic`, permisos `academic.my_wards_grades.read:own` y
  `academic.my_wards_attendance.read:own` (`scope: "unit"`) y sus dos grants para `guardian` (ordinales 14 y 15).
- **Pantallas SDUI totales** (`list-read-v1`, `api_prefix: "academic"`, paginación `page`/`limit` de 20):
  `ward-grades-list` (`/api/v1/me/wards/grades`, `items_key: "grades"`) y `ward-attendance-list`
  (`/api/v1/me/wards/attendance`, `items_key: "records"`, con etiquetas de `status`).
- **Datos en el mundo**: materia `English Basics A2` (`dd…07`) y su oferta en «Class Monday» (`c5…02`),
  inscripciones de Carlos (San Ignacio y Academia) y Diego (San Ignacio), 4 notas (`a0…01`, `a0…03`, `ee…01`, `a0…04`)
  y 10 filas de asistencia (`a1…01` a `a1…08`, `ef…01`, `ef…02`), más la validación `validateWardRecords` en `Validate`.
- **Pruebas**: `seeds/next/ward_records_test.go` (nueva) y cobertura actualizada en `guardian_test.go`, `next_test.go` y
  `next_integration_test.go`.

## [0.900.44] - 2026-12-15

AR-03.1 (MVP-03, fase 2): la línea nueva (`seeds/next/`) siembra el rol representante, sus cuentas y sus vínculos. Sin
DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia.
`next.SeedVersion()` 0.7.0 → **0.8.0**. Tag previsto: `postgres/v0.900.44`.

> **Nota de despliegue:** la versión `0.8.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas.

### Added

- **Rol `guardian` («Apoderado»)** al final de `c.Roles` (`5eed0001-…-0004`, alcance `unit`, inicio provisional
  `announcements-list`) con un único grant (`academic.announcements.read`, ordinal 13).
- **Cuentas de representante y acudidos** (con su `sub` de `base`): `tutor.mendoza`, `tutor.castro`, `est.carlos` y
  `est.diego`.
- **Membresías y roles de usuario**: Carlos en San Ignacio · 5to A (`bb…01`) y Academia · Class Monday (`bb…02`),
  Diego en San Ignacio · 5to A (`bb…04`, propuesta 2 / R-169), roles `student` de Carlos y Diego (`cc…10`, `cc…11`,
  `cc…13`) y roles `guardian` sin membresía propia para Mendoza y Castro (`cc…17`, `cc…18`, `cc…19`).
- **Vínculos en `academic.guardian_relations`** (`9a…01` a `9a…04`) y validación `validateGuardians` en `Validate`.
- **Pruebas**: `seeds/next/guardian_test.go` (nueva) y cobertura actualizada en `next_test.go` y `next_integration_test.go`.

## [0.900.43] - 2026-12-14

HU-02.6 (MVP-02, fase 3): la línea nueva (`seeds/next/`) siembra la calificación de respuestas y cierre de revisión. Sin
DDL, sin tocar el seed de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia.
`next.SeedVersion()` 0.6.0 → **0.7.0**. Tag: `postgres/v0.900.43`.

> **Nota de despliegue:** la versión `0.7.0` pide **recrear la base** (`make -C migrator docker-recreate-next` /
> `MigrateOptions{Force: true, SeedLine: "next"}`), porque `next.Apply` usa `ON CONFLICT DO NOTHING` y no actualiza
> filas ya sembradas (como el `slot_data` de `assessment-review-dashboard` o `questions_count` y puntajes de los
> intentos de `AssessmentReviewID`).

### Added

- **Plantilla `review-v1`** (`pattern: "review"`): acciones `grade` («Calificar») y `finalize` («Cerrar revisión») con
  `$resource$.review` (`slot.permission`, ADR 0003).
- **Pantalla combinada `attempt-review-detail`**: `rendering: "combined"`, permiso `content.assessments.review`,
  `api_prefix: "learning"`, sus tres rutas explícitas (`detail_path`, `review_answer_path`, `finalize_path`), textos en
  español (§2 y §5, incluida «Anulada: no cuenta para la nota» por R-148) y reglas de campos (`points_awarded` min 0 y
  máximo `max_points`, `feedback` y `teacher_feedback` max 2000). Enlazada bajo `assessments` como `screen_type: "review"`.
- **Acción de fila `open-attempt`** en `assessment-review-dashboard`: abre `attempt-review-detail` con
  `params: {"attempt_id": "id"}`, `title_from: "student_name"` y permiso `content.assessments.review`.
- **Docente no titular `prof.gonzalez`** (`prof.gonzalez@edugo.test`, `00000000-0000-0000-0000-000000000006`, propuesta
  13): membresía docente activa en San Ignacio · 5.º A y rol `teacher`, sin titularidad de `OfferingMathID` (ADR 0034).
- **Propuesta E4 (R-149)**: 5.ª pregunta abierta en «Evaluación de geometría» (`AssessmentReviewID`, `questions_count: 5`)
  y respuesta `open_ended` con `review_status: "cancelled"` en el intento `pending_review` de Mateo
  (`AttemptReviewMateoID`, puntaje recalculado sin contar la anulada: 4 de 10, 40 %); en el intento de Valentina queda
  `pending` (5 de 12, 41,67 %).
- **Pruebas**: `seeds/next/review_grade_test.go` (nueva) y cobertura actualizada en `next_test.go`,
  `review_assessment_test.go` y `next_integration_test.go`.

## [0.900.42] - 2026-12-11

HU-02.5 (MVP-02, fase 3): la línea nueva (`seeds/next/`) siembra la revisión docente. Sin DDL, sin tocar el seed de
hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.5.0 →
**0.6.0**. Tag: `postgres/v0.900.42`.

### Added

- **Permisos del docente**: `content.assessments.read`, `content.assessments.review` y `content.assessments.create`.
- **Menú**: Contenido › Evaluaciones para el docente, con las pantallas `assessments-management-list` (rol `list`) y
  `assessment-review-dashboard` (rol `child-list`, nuevo).
- **`assessments-management-list`**: la acción de fila `review-results` («Revisar intentos»,
  `content.assessments.review`), que abre la lista hija con `assessment_id` y el título de la evaluación.
- **`assessment-review-dashboard`**: lista hija sin paginación de `GET /api/v1/assessments/{assessment_id}/attempts`,
  con los filtros «Por revisar» (por defecto), «Calificados» y «Todos», las etiquetas de estado y la marca
  «Propuesta de la IA».
- **Datos**: dos alumnos de relleno en 5.º A, «Evaluación de geometría» de prof.martinez en la oferta de
  matemáticas (R-146) y dos intentos `pending_review`.

### Changed

- **`next.Validate`**: el permiso de cada acción de fila que abre una pantalla tiene que ser del contrato.
- est.sofia ve seis evaluaciones en vez de cinco (R-146).

## [0.900.41] - 2026-12-11

HU-02.4 (MVP-02, fase 3): la línea nueva (`seeds/next/`) crea anuncios. Sin filas nuevas, sin DDL, sin tocar el seed
de hoy (`system/`, `playground_v2/`) ni las migraciones; `SchemaVersion` no cambia. `next.SeedVersion()` 0.4.0 →
**0.5.0**. Tag: `postgres/v0.900.41`.

### Changed

- **`announcement-form`**: `title` pasa a «Nuevo anuncio» (el título del modo crear; `edit_title` sigue en «Editar
  anuncio») y gana `actions_added` con `save_new` («Publicar», `academic.announcements.create`, `create-only`), que
  sustituye la de la plantilla («Guardar»). «Nuevo» en `announcements-list` ya lo traía la plantilla `list-basic-v1`.
- **`next.Validate`**: mira también el permiso de cada acción de `actions_added` (slot.permission, ADR 0003): uno que
  falte o que no sea del contrato es un error con el nombre de la pantalla.

## [0.900.40] - 2026-12-10

HU-PDF.3 (micro plan de los PDF, R-138 D7 y R-142): las páginas de cada trozo. `SchemaVersion` 3.115.0 →
**3.116.0** (`ComputeFilesHash()` no cambia). Sin tocar `pre_gorm.sql`, `post_gorm.sql`, ningún `CHECK` ni
ningún seed. Tag: `postgres/v0.900.40`.

### Added

- **Entity `content.material_pipeline_chunk`**: `page_from` y `page_to` (`integer`, nullable, sin default y sin
  `CHECK`): de qué página a qué página del PDF va el trozo, desde 1 y las dos incluidas. `NULL` en los trozos
  anteriores.
- **`migrations/worker_state_columns_integration_test.go`**: `TestPipelineChunkPageColumns_Shape` fija el tipo,
  la nulabilidad y la ausencia de default y de `CHECK` de las dos columnas.

## [0.900.39] - 2026-12-08

AR-WORKER.1 (MVP-WORKER, fase 2; PR 62): nueve columnas aditivas en cinco tablas del estado veraz de `learning`,
sin tocar `pre_gorm.sql`, `post_gorm.sql`, ningún `CHECK` existente ni ningún seed (R-105, R-107, R-126).
`SchemaVersion` 3.114.0 → **3.115.0** (`ComputeFilesHash()` no cambia). Tag: `postgres/v0.900.39`.

Cambio suelto previo (PR #61), pedido por Jhoan el 2026-12-06: la integración levanta **un Postgres por
corrida** y no uno por prueba. Solo toca pruebas y su arranque: sin DDL, sin datos de seed, `SchemaVersion` no
cambia. Son las viñetas de `internal/pgtest` en adelante, bajo «Changed».

### Added

- **Entities (`content` y `assessment`)**, nueve columnas aditivas (nullable salvo `resume_count`):
  - `content.material_pipeline_job`: `outcome` (`varchar(20)`, `CHECK IN ('degraded')`), `waiting_on`
    (`varchar(20)`, `CHECK IN ('service')`), `reason_code` (`varchar(40)`), `resume_count` (`integer NOT NULL
    DEFAULT 0`) y `next_resume_at` (`timestamptz`).
  - `content.material_pipeline_chunk`: `reason_code` (`varchar(40)`).
  - `content.material_pipeline_candidate` (enmienda 2026-12-08): `reason_code` (`varchar(40)`).
  - `assessment.assessment_attempt_answer`: `ai_review_reason` (`varchar(40)`).
  - `assessment.ai_failure`: `cause_detail` (`varchar(20)`, `CHECK IN ('quality','time','service','data','unknown')`).
- **`migrations/worker_state_columns_integration_test.go`** (nueva): prueba `_Shape` (9 columnas / 5 tablas),
  `_NewChecks` (3 nuevos `CHECK` con `NULL` y rechazos), `_ExistingChecksUnchanged` (7 `CHECK` previos
  literales con `pg_get_constraintdef`) y `_AutoMigrateExistingTableChecks` (`AutoMigrate` crea los tres `CHECK` de
  etiqueta sobre dos tablas que ya existían, hechas con un DDL mínimo: no sustituye al ensayo del camino aditivo).

### Changed

- **`migrations/version.go`**: `SchemaVersion` pasa a `"3.115.0"` (solo tags GORM; `ComputeFilesHash()` no cambia).
- **`migrations/ai_failure_integration_test.go`**: `TestAIFailureTable_Exists` actualizado a 12 columnas y 4
  `CHECK`, sumando rechazo de `cause_detail` inválido sin alterar los rechazos previos.
- **`internal/pgtest`** (nuevo, PR #61): `NewDatabase(tb)` da a cada prueba una base vacía, de dueño `test`, en un
  servidor compartido, y la borra al limpiar. El servidor es el de `EDUGO_TEST_PG_ADDR` o, en un `go test`
  suelto, un contenedor por binario que el paquete arranca y que reemplaza si Docker no publica su puerto.
- Los doce sitios que arrancaban su propio contenedor (`migrations`, `seeds/e2e/internal/testdb`, `seeds/next`,
  `playground_v2` y su `demo`, `system/l4` y las cuatro capas de `system/layers`) piden su base a `pgtest`.
- **`make test-integration`** corre bajo `../scripts/with-test-postgres.sh`, que arranca un solo
  `postgres:15-alpine`, espera a que acepte conexiones por TCP, exporta su dirección y lo borra al salir. Sin
  `-p 1`: los paquetes corren en paralelo, cada uno en sus bases. Las mismas 188 pruebas, en unos 15 s (antes,
  unos 4 min y un rojo intermitente: `MappedPort: port "5432/tcp" not found`).

## [0.900.38] - 2026-12-06

HU-02.3 (MVP-02, fase 2): el resultado de un intento en la línea `next` (PR 58). **Sin DDL, sin tocar `system/` ni
`playground_v2/`**; `SchemaVersion` no cambia. Tag previsto: `postgres/v0.900.38`.

### Added

- **`seeds/next`, contrato**: la plantilla `detail-result-v1` (patrón `detail`, sin acciones: la de
  `detail-read-v1` pediría `content.assessments_student.download`, que no existe) y la pantalla
  `assessment-result` por SDUI total (R-093): título «Resultado», `api_base_path` `/api/v1/attempts`,
  `item_path` `/{id}/results`, `attempts_path` de los intentos de la estudiante y el bloque `result` (la
  cabecera en su orden con su rótulo y los rótulos de cada respuesta). Se enlaza a «Mis evaluaciones» como
  `result`, no como `detail`: la fila sigue abriendo la toma. Sin grants nuevos ni datos nuevos.
- `seedVersion` pasa a `0.4.0`; `next_test.go` y `next_integration_test.go`, al día.

## [0.900.37] - 2026-12-06

HU-02.2 (MVP-02, fase 2): rendir una evaluación asignada en la línea `next` (PR 55). **Sin DDL, sin tocar
`system/` ni `playground_v2/`**; `SchemaVersion` no cambia. Tag previsto: `postgres/v0.900.37`.

### Added

- **`seeds/next`, contrato**: el recurso «Mis evaluaciones» (`assessments_student`, hijo de «Contenido»,
  icono `clipboard`) con los permisos `content.assessments_student.read` y `content.assessments_student.attempt`
  (este último, constante local de learning), concedidos explícitos a `student`; la plantilla `take-v1`
  (patrón `take`, con la acción «Empezar» por `$resource$.attempt`); las pantallas `assigned-assessments-list`
  (SDUI total, columnas con ruta de puntos, `row_id_key` y `"pagination": "none"`) y `assessment-take` (vía
  combinada, con sus rótulos y las rutas de empezar, guardar una respuesta y entregar).
- **`seeds/next`, mundo** (`student_assessments.go`): cinco evaluaciones publicadas de examen de Matemáticas de
  5.º A, asignadas a la oferta de `est.sofia`, con el umbral en 60: E-1 con una pregunta de cada tipo, E-2
  cronometrada a 2 minutos, E-3 con la ventana cerrada, E-4 con un intento aprobado (71,43 %, con una
  respuesta revisada por la docente y una corta cancelada) y E-5 con un intento reprobado y sin cupo.
- `next.Validate` exige al `slot_data` las claves de su vía (`sdui`: `api_base_path`; `combined`:
  `api_prefix` y al menos una ruta `*_path`) y comprueba las evaluaciones (forma del `correct_answer` por tipo,
  posición de cada respuesta, puntaje de cada intento); `seedVersion` pasa a `0.3.0`.
- Pruebas: `student_assessments_test.go` (nueva), `next_test.go` y `next_integration_test.go`, al día.

## [0.900.36] - 2026-12-06

HU-02.1 (MVP-02, fase 2): el material del estudiante en la línea `next` (PR 52). **Sin DDL, sin tocar
`system/` ni `playground_v2/`**; `SchemaVersion` no cambia. Tag previsto: `postgres/v0.900.36`.

### Added

- **`seeds/next`**: los grants de lectura y descarga de materiales para `student`, el recurso padre
  «Contenido» con «Materiales», las plantillas `list-read-v1` y `detail-read-v1`, las pantallas
  `my-materials-list` y el detalle del material por SDUI total, la inscripción de `est.sofia` en la oferta de
  Matemáticas de 5.º A y un material con su `material_file` y su `material_assignment` (el objeto lo sube
  `scripts/next-materials-upload.sh` del raíz).
- `next.Validate` comprueba los materiales; `seedVersion` pasa a `0.2.0`.
- Pruebas: `next_test.go`, `next_integration_test.go` y `migrate_next_integration_test.go`, al día.

## [0.900.35] - 2026-12-05

AR-02.2 (MVP-02, fase 2): la línea nueva de seed, `next`. **Sin DDL, sin tocar `system/` ni
`playground_v2/`**; `SchemaVersion` y `ComputeFilesHash()` no cambian. Tag previsto: `postgres/v0.900.35`.

### Added

- **Paquete `seeds/next`**: contrato y mundo de la rodaja del MVP-01 en un solo paquete, para la base
  `edugo_next`. Tres roles (`super_admin`, `teacher`, `student`), los cuatro permisos de anuncios, los grants
  literales del docente (la estudiante, ninguno), los recursos `academic` y `announcements`, las plantillas
  `list-basic-v1` y `form-basic-v1`, las pantallas `announcements-list` y `announcement-form` con su
  `slot_data` completo (las dos, `rendering` y `api_base_path`; la lista, la paginación, `items_key` y
  `total_key`; el formulario, `item_path` y `always_send`), dos escuelas, cuatro unidades, tres usuarios y dos anuncios. `next.Validate` falla con el
  nombre de la fila si un grant, una pantalla o un landing apuntan al vacío.
- **`MigrateOptions.SeedLine`** (`""`/`current` = la de hoy; `next`): con `next`, `Migrate` salta
  `system.ApplySystem` y `playground_v2`, y llama a `next.Apply`. Se valida antes de borrar los esquemas:
  `next` con `PlaygroundV2` o `SeedUpToLayer`, o una línea desconocida, es un error y la base no se toca.
- **`ExpectedContentHashForLine(line)`**: el hash de la fila de versión de una base `next` mezcla el de las
  migraciones con `next.SeedVersion()` (la versión más la huella de las filas, calculada del contenido), así que un `Status` sin línea la da por desactualizada. El hash de la
  línea de hoy (`ExpectedContentHash()`) es el mismo de antes.
- Pruebas: `seeds/next/next_test.go` (puras), `seeds/next/next_integration_test.go` y
  `migrations/migrate_next_integration_test.go` (Postgres real).

## [0.900.34] - 2026-11-26

HU-IA.7 (MVP-IA, fase 5), PR 1 de 3: «Fallos de la IA» en el menú de la docente. `SchemaVersion`
3.113.0 → **3.114.0**; `L4_SEED_VERSION` 1.92.0 → **1.93.0**. Sin DDL. Tag previsto: `postgres/v0.900.34`.

### Added

- **Recurso `ai_failures`** (`b4000000-0000-0000-0000-000000000037`), «Fallos de la IA», bajo `content`,
  detrás de «Tomar Evaluación».
- **Permiso `content.ai_failures.review`** (`b4000000-0002-0037-0000-000000000001`) y el **literal** del
  mismo nombre en `teacher` (R-068), que heredan `assistant_teacher` y `observer`. `school_admin` lo alcanza
  por `content.*`; `readonly_auditor` no, por su deny `content.*.review`. Prueba:
  `TestContratoGrants_FallosDeLaIASoloLosVeQuienPuedeRevisar`.
- **Pantalla nativa `ai-failures-list`** (`b4400000-0000-0000-0000-00000000008c`, `list-basic-v1`): pide
  `content.ai_failures.review`, quita `create`, `edit` y `delete`, y declara tres acciones de fila
  (`requeue`, `review-myself`, `cancel`) con `content.assessments.review` y su `visible_when`. Su
  `resource_screen` por defecto, `b4500000-0000-0000-0000-0000000000c2`. Prueba:
  `TestL4_AIFailuresMenu_Seeded`.
- **Mundo `demo`**: tres filas en `assessment.ai_failure` sobre intentos de E-R (una `failed` de servicio con
  5 reintentos, una `failed` de dato y una `retrying` de servicio). `base` no siembra ninguna.

## [0.900.33] - 2026-11-26

HU-IA.6 (MVP-IA, fase 4), PR 1 de 3: la tabla de lo fallado en el carril de IA y `cancelled` en la
respuesta. `SchemaVersion` 3.112.0 → **3.113.0**. Sin seeds. Tag previsto: `postgres/v0.900.33`.

### Added

- **`assessment.ai_failure`** (`entities.AIFailure`), una fila por destino del carril de IA que se
  reabre: `target_type` (`attempt` o `question`) y `target_id` sin FK, `status` (`retrying`, `failed`,
  `resolved`, `cancelled`), `cause_class` (`service`, `data`), `last_error`, `retry_count`,
  `next_retry_at`, `closed_at`, `created_at` y `updated_at`. Tres CHECK
  (`ai_failure_target_type_check`, `ai_failure_status_check`, `ai_failure_cause_class_check`), el único
  `uq_ai_failure_target (target_type, target_id)` y el índice `idx_ai_failure_due (status, next_retry_at)`
  salen de los tags GORM; el trigger `set_updated_at`, de `post_gorm.sql`. Diseño: ADR 0050 del repo raíz.
  Prueba: `TestAIFailureTable_Exists`.

### Changed

- **`assessment.assessment_attempt_answer.review_status`** admite `cancelled` y **pierde su CHECK**
  (`assessment_attempt_answer_review_status_check`, R-062 del repo raíz): sale del tag de la entity y no
  se repone; los valores los valida learning. Es el único CHECK que sale. Sin `ALTER TABLE`: AutoMigrate
  no quita un CHECK que ya existe, así que **solo desaparece en una base recreada**; una base anterior
  sigue rechazando `cancelled` hasta entonces. Prueba: `TestAnswerReviewStatus_AcceptsCancelled`.

## [0.900.32] - 2026-11-23

HU-INF.3 (MVP-INF, fase 4): la docente escribe las alternativas al configurar la pregunta.
`SchemaVersion` 3.111.0 → **3.112.0**; `L4_SEED_VERSION` 1.91.0 → **1.92.0**. Sin DDL.

### Added

- **`assessment-question-form`**, tres campos nuevos debajo de «Respuesta correcta», visibles solo en la
  corta (`visible_when` `question_type = short_answer`): `answer_alternatives` («También se acepta»,
  `type: text-list`), `rule_gender_number` («Aceptar otro género y número», `toggle`) y
  `rule_accents_strict` («La tilde cuenta», `toggle`). Son claves solo de la pantalla: el contrato del
  formulario en `edugo-ui-kmp` las traduce al `answer_spec` de learning (ADR 0049 del repo raíz). El
  permiso del formulario no cambia. Prueba: `TestL4AssessmentQuestionFormAnswerSpecFields`.

## [0.900.31] - 2026-11-23

HU-DEMO.5 (MVP-DEMO, fase 4): el mundo de datos de la demo en KMP. `SchemaVersion` no cambia
(`playground_v2/` no entra en la huella); `playground_v2.SeedVersion` v0.4.0 → **v0.5.0**.

### Added

- **`playground_v2/demo/`**, el fixture `demo`: «Colegio Los Aromos» con la unidad «8.º Básico A», el
  período activo en la raíz (de −60 a +120 días del momento de aplicar), tres materias y tres sesiones de
  la docente; las cuatro cuentas de demo con el `sub` de identity-core como id y 18 alumnos de relleno sin
  login; cuatro evaluaciones (E-B en borrador, E-X por rendir, E-P de práctica y E-R con 4 intentos
  `pending_review`), el tema T1 con su archivo en `materials/{T1}/files/{F1}`, notas, asistencia de las
  tres últimas semanas, tres anuncios y los avisos de cada cuenta con el id de la fórmula de la API; y el
  recorte de la V5 (tres `deny` en `iam.user_grants`). Rango de ids propio `de0000DD-…`. No trunca: se
  niega si la base tiene otra escuela. No encola nada en `auth.identity_sync_outbox`.
- **Un registro aparte en `playground_v2.go`** (`standalone`): `Apply("demo")` y `Available()` lo
  recorren y `"all"` no. Pruebas: `demo_test.go` (sin base) y `demo_integration_test.go` y
  `demo_scenes_integration_test.go` (testcontainers).

HU-INF.2 (MVP-INF, fase 4): las alternativas aceptadas de la respuesta corta. `SchemaVersion` 3.110.0 →
**3.111.0**.

### Added

- **`assessment.question.answer_spec`** (`jsonb` NULL): el contrato versionado v1 del ADR 0049 del
  repo raíz (alternativas aceptadas y reglas de la corta). Campo `entities.Question.AnswerSpec` (`json.RawMessage`). Solo cambia el
  entity: `pre_gorm.sql` y `post_gorm.sql` no se tocan y `ComputeFilesHash()` no cambia. El `AutoMigrate`
  la crea en la base local; en Neon, el `ADD COLUMN` aditivo va antes de desplegar el learning que la lee.

### Security

- **GO-2026-6974**: `go.opentelemetry.io/otel`, `otel/metric` y `otel/trace` v1.44.0 → **v1.47.0**
  (indirectas; arrastran `go-logr/logr` v1.4.4 y `otel/log` v1.47.0). `make vuln` vuelve a verde.

## [0.900.30] - 2026-11-17

Plan 053 T6.2, Ola D (fin del login propio y del HS256 de
usuario; OK del dueño del 2026-11-17). `SchemaVersion` 3.109.0 → **3.110.0**.

### Removed

- **`auth.refresh_tokens`**: su único escritor era la rama HS256 de `switch-context` de identity, que la
  Ola B retiró. Se borran el entity `RefreshToken` (`entities/refresh_token.go`), su registro en el
  `AutoMigrate`, el índice parcial `idx_refresh_tokens_revoked_at` y su `TRUNCATE` en
  `playground_v2/base`. `post_gorm.sql` lleva `DROP TABLE IF EXISTS auth.refresh_tokens;`.
- **`auth.users.password_hash` y `auth.users.token_version`**: el login lo hace identity-core. Salen los
  campos públicos `entities.User.PasswordHash` y `entities.User.TokenVersion`. `post_gorm.sql` lleva
  `ALTER TABLE auth.users DROP COLUMN IF EXISTS password_hash;` y lo mismo para `token_version`.
- **Seeds sin credencial**, con los mismos usuarios, UUID y datos: `playground_v2/base` deja de sembrar
  `password_hash`; `common.UserSpec` pierde el campo `Password` y `common.BcryptHash` desaparece (solo
  alimentaban el hash); `fixtures.GuardianRelation` pierde `Password` (solo alimentaba el hash); L0 y los
  fixtures e2e dejan de hashear. Se quedan, porque los exporta `fixtures-constants.json`,
  `layers.L0_SUPER_ADMIN_PASSWORD` y el campo `Password` de `RoleOnly` y `GlobalUserNoMembership`.
  `L0_SEED_VERSION` 1.5.1 → 1.5.2; `SeedVersion` de `playground_v2` v0.3.0 → v0.4.0.
- `golang.org/x/crypto` pasa a dependencia indirecta.

### Notas de despliegue

- `post_gorm.sql` y `L0_SEED_VERSION` cambian, así que `ExpectedContentHash()` **cambia**. Recrear la BD
  local.
- Los `DROP` son idempotentes, pero, como en 0.900.29, no llegan solos a una BD ya migrada: el migrador
  responde `NeedsForce` y `post_gorm.sql` no es re-aplicable entero.
- En Neon, por el camino aditivo y **en este orden**, porque `password_hash` es `NOT NULL` sin default y
  el código de `main` aún la escribe: (1) `ALTER TABLE auth.users ALTER COLUMN password_hash DROP NOT
  NULL;`, (2) desplegar el código nuevo, (3) los tres `DROP`.
- Los consumidores que construyen `entities.User` con `PasswordHash`, o que insertan `password_hash` en
  SQL crudo, dejan de compilar o fallan al subir a esta versión.

## [0.900.29] - 2026-11-16

Plan 053 Ola 5 (T5.1 y T5.2 opción a). `SchemaVersion` 3.108.0 → **3.109.0**.

### Removed

- **`auth.login_attempts`** (T5.1): no tenía lector ni escritor en ningún repo. Se borran el entity
  `LoginAttempt`, su registro en el `AutoMigrate`, el índice `idx_login_attempts_rate_limit` y su
  `TRUNCATE` en `playground_v2/base`. `post_gorm.sql` lleva `DROP TABLE IF EXISTS auth.login_attempts`
  (AutoMigrate no borra tablas).

### Changed

- **Escenarios on-top de `playground_v2`** (T5.2): `onboarding`, `n1_inscripcion`, `n17_secciones`,
  `n4_evaluacion`, `multi_unidad` y `n0n1_escuelas` dejan de crear usuarios. Contrato nuevo en
  `playground_v2`: `ScenarioUser`, `OnTopScenarios()`, `ScenarioUsers(name)` y `ApplyOnTop(gdb, name)`,
  que resuelve los usuarios por email (error con todos los ausentes, sin escribir) y encola su
  sincronización en `auth.identity_sync_outbox`, en una transacción. `Apply(name)` de un on-top delega
  en `ApplyOnTop`; `all` solo expande a los autónomos (`base`, `mp10_material`, `f6_representante`).
  `SeedVersion` de `playground_v2` v0.2.0 → v0.3.0.

### Notas de despliegue

- `post_gorm.sql` cambia, así que `ComputeFilesHash()` **cambia**. Recrear la BD local.
- El migrador no re-aplica `post_gorm.sql` sobre una BD con tablas (`NeedsForce`) y el fichero no es
  re-aplicable entero, así que el `DROP` no llega solo a una BD ya migrada: la tabla desaparece al recrear
  (`docker-recreate` / `cloud-recreate`) o ejecutando la sentencia a mano.

## [0.900.28] - 2026-11-16

Plan 053 T3.7 (ADR 0040: escrituras hacia sistemas externos fuera de la transacción, outbox).
`SchemaVersion` 3.107.0 → **3.108.0**, aplicado aditivamente. Introduce el outbox de la sincronización de accesos con identity-core. **Sin
cambios de seeds.**

### Added

- **`auth.identity_sync_outbox`** (3.108.0, plan 053 T3.7): tabla nueva
  (`entities/identity_sync_outbox.go`, entity `IdentitySyncOutbox`). Outbox de la sincronización de
  accesos con identity-core: la transacción de negocio solo apunta aquí que los accesos de un usuario
  cambiaron y un proceso aparte hace la llamada externa fuera de la transacción. Una fila por usuario:
  - `user_id uuid` PK, **sin FK** a `auth.users` a propósito (la fila no debe atar el ciclo de vida del
    usuario).
  - `generation bigint NOT NULL DEFAULT 1`: sube en cada apunte; el envío solo borra la fila si
    `generation` sigue siendo la que leyó.
  - `attempts integer NOT NULL DEFAULT 0`.
  - `next_attempt_at timestamptz NOT NULL DEFAULT now()`, con índice
    `idx_identity_sync_outbox_next_attempt`.
  - `locked_until timestamptz NULL`: lease del proceso que está enviando.
  - `last_error text NULL`.
  - `created_at` / `updated_at timestamptz NOT NULL DEFAULT now()`; el trigger `set_updated_at` y el
    `COMMENT ON TABLE` viven en `post_gorm.sql`.

### Notas de despliegue

- **Cambio aditivo**: tabla nueva registrada en el `AutoMigrate` (bloque Auth de `gorm_migrator.go`).
  Toca `post_gorm.sql` (trigger + comentario), así que `ComputeFilesHash()` **cambia**; el bump de
  `SchemaVersion` es obligatorio. Recrear la BD local para tener la tabla; en Neon el `CREATE TABLE` es
  aditivo y llega en el paso de despliegue coordinado, no con este release.

## [0.900.27] - 2026-11-14

Plan 054 (homologación de Go y dependencias), HU-E0.1. Solo toolchain y dependencias: **sin cambios de
esquema, migraciones, seeds ni lógica**. `SchemaVersion` y `ComputeFilesHash()` no cambian.

### Changed

- Directiva `go 1.25.0` → **`go 1.27.4`**.
- Dependencias directas: `testcontainers-go` v0.42.0 → v0.45.0, `golang.org/x/crypto` v0.53.0 → v0.59.0,
  `gorm.io/gorm` v1.31.1 → v1.31.2, `gorm.io/driver/postgres` v1.6.0 → v1.6.3.
- Indirectas con aviso de seguridad, subidas por encima del mínimo con arreglo: `jackc/pgx/v5` v5.9.1 →
  v5.10.0, `klauspost/compress` v1.18.5 → v1.20.4 (GO-2026-6865), `moby/go-archive` v0.2.0 → v0.3.3,
  `golang.org/x/text` v0.38.0 → v0.44.0.

### Security

- `govulncheck v1.9.0` con `go1.27.4` y `GOWORK=off`: 0 vulnerabilidades alcanzables.

## [0.900.25] - 2026-07-16

Plan 042 F0 (artefacto «llm_prep» por pregunta — preparación para el LLM). `SchemaVersion` 3.105.0 →
**3.106.0**, aplicado aditivamente. Introduce las columnas donde vive el artefacto de preparación de
cada pregunta y su estado/anclaje de concurrencia.

### Added

- **`assessment.question.llm_prep`** (3.106.0, plan 042 F0): columna `jsonb NULL`
  (`entities/question.go`, campo `LLMPrep json.RawMessage`) con el artefacto de preparación
  (contrato versionado v1, D-042.2). Solo lo consume el carril LLM, nunca SQL.
- **`assessment.question.llm_prep_status`** (`varchar(20) NOT NULL DEFAULT 'none'`, campo
  `LLMPrepStatus string`): estado del artefacto con CHECK inline
  `none|pending|processing|ready|failed|stale`.
- **`assessment.question.llm_prep_source_hash`** (`varchar(64) NULL`, campo
  `LLMPrepSourceHash *string`): sha256 de `question_type+question_text+correct_answer+explanation`
  que ancla la concurrencia optimista de la preparación (D-042.5).
- **`assessment.question.llm_prep_feedback`** (`text NULL`, campo `LLMPrepFeedback *string`):
  comentario del profesor para re-preparar; se consume 1 vez y se limpia (D-042.7).
- **`assessment.question.llm_prep_updated_at`** (`timestamptz NULL`, campo
  `LLMPrepUpdatedAt *time.Time`): marca cuándo se escribió el prep por última vez.

### Notas de despliegue

- **Cambio aditivo**: solo tags GORM del entity (columnas nuevas, CHECK inline en el tag), no toca
  `pre_gorm.sql` ni `post_gorm.sql`, así que `ComputeFilesHash()` **no** cambia; el bump de
  `SchemaVersion` es obligatorio por la regla de cambios en entities. `AutoMigrate` agrega las
  columnas al recrear/migrar la BD local; en Neon los `ADD COLUMN` son aditivos y llegan en el paso
  de despliegue coordinado.

Consumidor real de la semilla: `edugo-dev-environment`.

## [0.900.24] - 2026-07-16

Plan 040 F4 (candado «en revisión por IA» del carril de corrección IA). `SchemaVersion` 3.104.0 →
**3.105.0**, aplicado aditivamente. Introduce el campo que evita que dos procesos de revisión por IA
tomen el mismo intento a la vez.

### Added

- **`assessment.assessment_attempt.ai_review_claimed_at`** (3.105.0, plan 040 F4): columna
  `timestamptz NULL` (`entities/assessment_attempt.go`, campo `AIReviewClaimedAt *time.Time`) que
  marca cuándo un proceso de revisión por IA tomó el candado «en revisión por IA» sobre el intento
  (candado con vencimiento; `NULL` = sin candado activo).

### Notas de despliegue

- **Cambio aditivo**: solo tag GORM del entity (columna nueva `NULL`), no toca `pre_gorm.sql` ni
  `post_gorm.sql`, así que `ComputeFilesHash()` **no** cambia; el bump de `SchemaVersion` es
  obligatorio por la regla de cambios en entities. `AutoMigrate` agrega la columna al recrear/migrar
  la BD local; en Neon el `ADD COLUMN` es aditivo y llega en el paso de despliegue coordinado.

Consumidor real de la semilla: `edugo-dev-environment`.

## [0.900.23] - 2026-07-15

Semilla SDUI: acción **«Revisiones»** en la toolbar del form de evaluaciones. `SchemaVersion` sin
cambios (**3.104.0**): no hay DDL, solo datos de `screenconfig`.

### Added

- **Acción «Revisiones»** en `assessments-form` (`system/l4/screen_instances_rows.go`): abre el
  tablero de revisión (`assessment-review-dashboard`, `event_id: view-reviews`) desde la evaluación,
  que hasta ahora solo se alcanzaba por el tablero «por calificar». Visible sobre evaluaciones
  `published`, permiso `content.assessments.read`, orden 25.

### Notas de despliegue

- **El `ExpectedContentHash` NO cambia.** Aunque combina migraciones y semillas, la parte de semillas
  se calcula sobre `nombre de capa + SeedVersion()` declarada (`seeds/version.go`), **no sobre el
  contenido de los archivos**. Este cambio no toca `L4_SEED_VERSION`, así que el hash queda en
  `9c21a3421fcf67ea` y `cloud-status` sigue verde. Verificado contra Neon con el migrator compilado
  contra esta versión.
- `ApplyScreenInstances` es `ON CONFLICT (screen_key) DO NOTHING` **a propósito** (no pisar
  customizaciones manuales en live): re-correr la semilla **no** actualiza una pantalla existente. En
  un environment ya sembrado, un cambio de `slot_data` se aplica con un UPDATE focalizado, o
  recreando. En un environment nuevo la semilla ya trae la acción.
- **Neon (staging) ya tenía esta acción aplicada a mano** (verificada campo por campo el 2026-07-15):
  este cambio es el código poniéndose al día para que un recreate desde cero la reproduzca. No hizo
  falta ningún UPDATE.

Consumidor real de la semilla: `edugo-dev-environment`.

## [0.900.22] - 2026-07-15

Planes 039 (terreno LLM) y 040 (corrección IA prevalidada). `SchemaVersion` 3.100.0 → **3.104.0**,
aplicado aditivamente (3.101.0 → 3.104.0). Introduce los cimientos de la revisión asistida por IA:
política por escuela, estado `ai_reviewed`, procedencia de la revisión, el evento
`attempt.review_requested` y el tablero de revisión de intentos en SDUI.

### Added

- **`identity.school_settings` + catálogo de claves** (3.101.0, plan 039): tabla de configuración por
  escuela con su catálogo de claves y seeds base; soporta la política por carril del terreno LLM
  (credenciales LLM viven por env del ecosistema; la escuela solo elige política).
- **`assessment.review_status = 'ai_reviewed'`** (3.102.0, plan 040 F0): nuevo estado de revisión para
  intentos corregidos por la IA (prevalidación), junto a los estados existentes.
- **`assessment.attempt_review.review_source`** (3.102.0, plan 040 F1): procedencia de la revisión
  (docente vs IA), para distinguir quién produjo la corrección.
- **Schema del evento `attempt.review_requested`** (3.102.0, plan 040 F1): contrato del evento que
  dispara la solicitud de revisión asistida (empareja con `edugo-shared/messaging/events`).
- **Template SDUI `review-dashboard-v1`** (3.103.0, plan 040 F3): plantilla dedicada al
  `assessment-review-dashboard` con chips de filtro (incl. «Prevalidado IA»).
- **Row-action «Revisar intentos»** (3.104.0, plan 040 T3c P2a): acción de fila en
  `assessments-management-list` que navega hacia `assessment-review-dashboard`.

## [0.900.21] - 2026-07-14

Planes 037 F1 (worker a dieta) y 038 Riel 0 (import externo de evaluaciones). `SchemaVersion`
3.98.0 → **3.100.0**, aplicado aditivamente (3.99.0 y 3.100.0). MongoDB sale del ecosistema (D-037.11).

### Added

- **`assessment.source_type = 'imported'`** (3.100.0, plan 038 Riel 0): el CHECK
  `assessment_source_type_check` admite el nuevo origen `imported` — evaluación creada desde un JSON
  externo (`assessment_import` v1) — junto a `manual` (UI) y `ai_generated` (LLM interno). El default
  sigue `manual`; el validador `oneof` se actualiza en paralelo.

### Removed

- **`academic.practice_result`** (3.99.0, plan 037 F1g): se elimina la tabla y su entity
  (`practice_result.go`), deprecada por el plan 036 (D-036.3). Era el espejo de `academic.grade_item`
  para evaluaciones de práctica; la trazabilidad de práctica vive ahora en el plano
  `assessment.practice_session` / `practice_session_answer` / `user_question_stat` (3.98.0). Se retira
  del AutoMigrate (`gorm_migrator.go`) y sus 3 bloques en `post_gorm.sql` (6 FKs, trigger
  `set_updated_at`, índice parcial `uq_practice_result_attempt`) → `ComputeFilesHash()` cambia.

### Changed

- **MongoDB fuera del ecosistema** (plan 037 D-037.11): limpieza de las referencias documentales en los
  comentarios de las entities. `assessment.mongo_document_id` queda como **columna legada reservada**
  (sin backing store documental); el `summary` de `material` se describe como resumen manual del docente,
  sin mención a Mongo. Sin cambio de schema.

## [0.900.20] - 2026-07-13

Planes 036 (plano de examen sano) y 035 F1 (capa de práctica). `SchemaVersion` 3.96.0 → **3.98.0**;
`L4_SEED_VERSION` con el field `purpose` + `visible_when` en `assessments-form`. Todo aplicado
aditivamente a Neon (3.97.0 y 3.98.0 estampados con hash combinado).

### Added

- **`assessment_attempt.teacher_feedback`** (3.97.0): comentario global del docente al finalizar la
  revisión (plan 036 D-036.4).
- **Capa de práctica** (3.98.0, plan 035 F1a): `assessment.purpose` (practice|exam|both, default exam)
  + `assessment.passing_score`; entities nuevas `practice_session`, `practice_session_answer`,
  `user_question_stat` (acumulador acotado, UNIQUE membership+question); backfill `purpose` ← `kind`.
- **Seed L4 `assessments-form`**: select `purpose` con `visible_when` en `max_attempts`/`passing_score`.

### Removed

- **`Assessment.Kind`** fuera de la entity (el seed/BD local nace sin `kind`; el DROP en Neon es la
  tarea 035-F1k, tras el deploy de learning sin referencias).

## [0.900.19] - 2026-07-13

Plan 032 (ola 2) — catálogo de evaluaciones. `SchemaVersion` 3.94.0 → **3.96.0**;
`L4_SEED_VERSION` 1.82.0 → **1.83.0**. Ambas aplicadas aditivamente a Neon.

### Added

- **`assessment.is_public`** (3.95.0): columna que habilita el catálogo de evaluaciones (visibilidad
  pública, autor mantiene propiedad).
- **Seed L4 — recurso `assessments-form`** (3.96.0): acciones `publish-catalog`/`unpublish-catalog`,
  con `visible_when` en lista combinado en AND. `L4_SEED_VERSION` **1.83.0**.

## [0.900.18] - 2026-07-12

Plan 033 Bloque B2a — etiquetas personales de materiales. `SchemaVersion` 3.93.0 → **3.94.0**;
`L4_SEED_VERSION` sin cambios (solo estructura, sin tocar seeds de datos).

### Added

- **`content.user_material_tags`**: etiquetas personales de materiales por usuario. Nueva entity
  `UserMaterialTag` con `UNIQUE(user_id, material_id, tag)` e índice por `user_id`, registrada en
  `AutoMigrate`. Aplicada aditivamente a Neon.

## [0.900.17] - 2026-07-03

Fix del bug 0081 (403 al abrir "Tomar Evaluación" como alumno). `SchemaVersion` 3.92.0 → **3.93.0**;
`L4_SEED_VERSION` 1.81.0 → **1.82.0**.

### Fixed

- **Seed L4 — recurso `assessments_student` ("Tomar Evaluación")**: la pantalla default era
  `assessments-list` (lista del docente, `GET /assessments`, permiso `content.assessments.read`) → 403
  al alumno. Se elimina ese mapping del recurso del estudiante; queda `assigned-assessments-list`
  (`GET /me/assigned-assessments`, permiso `content.assessments_student.read`) como única pantalla
  (`isDefault`). Bug 0081.

## [0.900.16] - 2026-06-30

Plan 033 Bloque B1b — biblioteca de materiales por grupos. `SchemaVersion` 3.90.0 → **3.92.0**;
`L4_SEED_VERSION` → **1.81.0**.

### Added

- **`content.material_assignment`**: distribución de materiales por grupo (`subject_offering_id`), calco
  de `assessment_assignment` (`material_id` → offering, `assigned_by_membership_id`,
  `available_from/until`, `UNIQUE(material_id, offering_id)`, FKs CASCADE/CASCADE/RESTRICT, trigger
  `updated_at`). Solo estructura; sin tocar seeds de datos.

### Fixed

- **Seed L4 — form de evaluación**: el campo Materia apuntaba al catálogo admin
  (`academic:/api/v1/subjects`, permiso podado del profesor → 403); ahora usa
  `academic:/api/v1/me/subjects` con `subtitle_field=code` (bug 0074).

## [0.900.15] - 2026-06-24

Plan 027 — permisología por proceso (altitud y arquetipos de acceso). Cierra fugas de ESCRITURA en roles
de consumo y mueve "ver lo mío" a recursos `my_*` dedicados. `SchemaVersion` 3.88.0 → **3.90.0**;
`L4_SEED_VERSION` → **1.80.0**. (Agrupa los commits `7fc5620` poda + recursos `my_*`, y `1afba1a` deny F4.8;
el release previo `v0.900.14` = 3.88.0 quedó sin documentar.)

### Added

- **Recursos `my_teaching` (profesor) y `my_attendance` (alumno)** con `read:own` — patrón "consume-lo-propio"
  espejo de `my_grades`/`my_memberships`/`my_wards_*`. Habilitan que profesor vea solo sus materias y alumno
  solo su asistencia, sin allows anchos sobre recursos compartidos.

### Changed

- **Poda de grants de consumo** (`l4/roles_permissions.go`): los wildcards anchos de los roles de consumo
  (alumno/representante) se recortan a `.read` literal, eliminando las fugas de escritura auditadas en F0
  (alumno podía `POST /attendance/batch` y crear/borrar anuncios/materiales; representante creaba/publicaba
  evaluaciones).
- **`school_admin` — deny F4.8** (`1afba1a`): se añade `deny` de `academic.*.read:own` (quita el ruido de los
  recursos `my_*` en el menú del admin) y de `admin.roles.{create,update,delete}` (el admin de escuela no crea
  roles IAM del contrato). Requiere el motor de menú deny-aware de `edugo-api-platform` (release `1920dce`).

> Detalle del plan: `../../../docs/plans/027-permisologia-por-proceso/` · cierre de despliegue:
> `../../../docs/plans/027-permisologia-por-proceso/despliegue.md`.

## [0.900.13] - 2026-06-19

Flag `is_system` para proteger el contrato de roles/permisos del sistema en runtime (deuda 0069).
`SchemaVersion` 3.80.0 → 3.81.0.

### Added

- **Columna `is_system` (`bool NOT NULL DEFAULT false`) en `iam.roles` e `iam.permissions`**: marca las
  entradas del contrato del sistema (sembradas por L0–L4) como inmutables en runtime. Cuando es `true`,
  los usecases de mutación (delete/update) de edugo-api-identity rechazan la operación para impedir que el
  catálogo de roles/permisos se borre o edite vía API; las entradas creadas por usuarios en runtime quedan
  en `false` (default). Se añaden índices parciales `idx_roles_system` / `idx_permissions_system` (vía tag
  GORM en las entities; `AutoMigrate` crea columna e índices). Los seeds L0–L4 marcan `is_system=true` en
  TODO rol/permiso del contrato (apply + accessors espejo, para que el cross-checker coincida):
  `L0_SEED_VERSION` 1.5.0 → 1.5.1, `L1_SEED_VERSION` 1.4.0 → 1.4.1, `L3_SEED_VERSION` 1.4.0 → 1.4.1,
  `L4_SEED_VERSION` 1.74.0 → 1.74.1 (L2 sin cambio). Requiere recrear BD (sin ALTER).

## [0.900.12] - 2026-06-18

Release previo no documentado en su momento (sincronización de seeds/merge dev).

## [0.900.11] - 2026-06-15

### Fixed
- **Mirror `L3ScreenInstances()`**: el accessor devolvía slice vacío desde la poda SDUI material
  (2026-06-07, v1.3.0), pero el seed real sí siembra la screen_instance mínima `materials-list`
  para satisfacer la FK `fk_resource_screens_screen_key`. El auditor `seed-audit` reportaba
  `RS_SCREEN_MISSING` en modo strict. Accessor actualizado para reflejar el seed real (v1.4.0).

## [0.900.10] - 2026-06-15

Eliminación completa del recurso/pantalla `progress` (`progress-dashboard`). `SchemaVersion`
3.70.0 → 3.71.0; `L4_SEED_VERSION` 1.66.0 → 1.67.0.

### Removed

- **Recurso L4 `progress` (…40) + su pantalla `progress-dashboard` (seed-only, sin DDL)**: la
  screen SDUI apuntaba a `/api/v1/stats/student` (endpoint inexistente → 404) y era redundante con
  el dashboard nativo del alumno; en el menú aparecía como "Reportes › Progreso" abriendo una
  pantalla vacía. Se eliminan: el recurso `progress` (`resources.go`, `resources_constants.go`), sus
  permisos `reports.progress.{read,read:own,update}` del catálogo y los grants `reports.progress.*` /
  `reports.progress.read:own` de los roles `student` y `guardian` (`roles_permissions.go`), la
  `screen_instance` `progress-dashboard` y su constante `L4_SCREEN_INST_PROGRESS_DASH_ID`
  (`screen_instances.go`, `screen_instances_constants.go`), y el mapping
  `progress → progress-dashboard` (`resource_screens.go`). UUIDs …40 (recurso) y …15
  (screen_instance) quedan libres. El recurso hermano `stats` (→ `stats-dashboard`,
  `/api/v1/stats/global`, vivo) y el padre `reports` se conservan intactos. Requiere recrear BD
  (sin ALTER).

## [0.900.9] - 2026-06-13

Poda del recurso/permisos `grades_detail` (plan 022 / ADR 0024 foco 3). `SchemaVersion` 3.65.0 → 3.66.0;
`L4_SEED_VERSION` 1.62.0 → 1.63.0.

### Removed

- **Recurso L4 `grades_detail` (…37) + sus 4 permisos `academic.grades_detail.{create,read,update,delete}`**
  (seed-only, sin DDL): se eliminan del catálogo L4 (`resources.go`, `resources_constants.go`,
  `roles_permissions.go`). El modo detallado de notas ya no se gobierna con un permiso: ahora lo decide
  `academic` leyendo `grade_profile` de la escuela. El permiso era un mensajero eliminable, así que se
  retira también el grant condicional por perfil que vivía en `identity`. UUID …37 queda libre. Requiere
  recrear BD (sin ALTER).

## [0.900.8] - 2026-06-13

### Fixed

- **Seed demo (`seedMemberships`)**: migrado de la columna `role` (eliminada por MP-08 F3) a
  `invitation_type_id` (FK → `academic.invitation_types`), alineando el demo con el esquema 3.64.0. El
  defecto hacía fallar la siembra demo de `postgres/v0.900.7` con `column "role" ... does not exist`.
  Las keys (`student`/`teacher`/`admin`/`coordinator`/`guardian`/`assistant`) se resuelven a su id vía
  `catalog.ResolveInvitationTypeID` (data-driven, sin UUIDs hardcodeados), igual que los playground_v2 y
  los playground legacy ya migrados. Sin cambio de esquema → `SchemaVersion` sigue 3.64.0.

## [0.900.7] - 2026-06-13

Cierre de varios micro-planes sobre el esquema: MP-08 (acceso por sistema + contexto de invitación
data-driven, swap `role`→`invitation_type_id`, split del permiso de aprobación), poda de features
muertas (MP-04 Track A / MP-01), rangos numéricos declarativos en forms SDUI (MP-03 F3), landing
data-driven (ADR 0024 F0) y persistencia de tenant en la notificación in-app. `SchemaVersion`
3.59.0 → 3.64.0; `L4_SEED_VERSION` 1.57.0 → 1.62.0.

### Added

- **MP-08 F0 (3.61.0, aditivo, solo esquema)**: 4 entities nuevas que modelan en datos el acceso por
  sistema y la equivalencia tipo-de-invitación → rol (todo por FK de id, nunca por nombre):
  `iam.systems` (catálogo de apps), `iam.system_roles` (puente sistema↔rol),
  `academic.invitation_types` (catálogo global de tipos de invitación) y
  `academic.school_invitation_roles` (equivalencia `(escuela, tipo) → rol` IAM, FK cross-schema
  `academic→iam`). Las 4 entran en AutoMigrate; `post_gorm.sql` agrega sus FKs y triggers
  `set_updated_at`. Sin seeds (los catálogos los siembra F1).
- **MP-08 F1 (seeds L4, `L4_SEED_VERSION` → 1.60.0)**: siembra de `systems`/`system_roles`/
  `invitation_types` y las equivalencias por escuela en las nuevas tablas del catálogo.

### Changed

- **MP-08 F3 (3.62.0, swap de columna, NO aditivo)**: la columna `role` (varchar + CHECK inline del
  enum de roles) se reemplaza por `invitation_type_id` (uuid, FK → `academic.invitation_types(id)`) en
  `academic.{memberships,school_invitations,school_join_requests}`. Se elimina el CHECK `..._role_check`
  (la validez la garantiza la FK) y el índice parcial `idx_memberships_unit_role_active` se reexpresa a
  `idx_memberships_unit_invitation_type_active` (en `post_gorm.sql`). Los seeds resuelven la key del tipo
  a su id vía `catalog.ResolveInvitationTypeID` (data-driven, sin UUIDs hardcodeados). Requiere recrear
  BD (sin ALTER).
- **MP-08 F4 (3.63.0, seed-only)**: el form `invitations-form` cambia el campo `role` (select estático,
  enum legacy muerto) por `invitation_type` (remote_select contra
  `GET /api/v1/schools/invitation-types`); y `schools-list` retira la acción `create` del header
  (`actions_removed ["create"]`) — el alta de escuelas pasa al admin-tool de Go (se conserva
  `schools-form` + `manage-concepts` y la edición de escuelas existentes). `L4_SEED_VERSION` → 1.61.0.
- **MP-08 aprobación SELLO x TIPO (3.64.0, seed-only)**: el permiso único
  `academic.join_request_approvals.<tipo>` se separa en
  `academic.join_request_approvals.{school,unit}.{student,teacher,guardian}` (catálogo 3 → 6 filas). El
  CHECK de permisos/grants se amplía de `{0,2}` a `{0,3}` segmentos (alinea con
  `enum.PathPermissionRegex` del shared, ahora 4 segmentos) en `permission.go` + `post_gorm.sql`. El
  grant de `teacher` pasa de `...student` a `...unit.student` (admite alumnos a su clase = sello de
  unidad, ya no firma el sello de colegio); `school_admin`/`super_admin` cubren ambos sub-namespaces por
  subárbol y `readonly_auditor` sigue denegado por su deny de prefijo. `L4_SEED_VERSION` → 1.62.0.
  Requiere recrear BD (sin ALTER).
- **ADR 0024 F0 (3.60.8)**: landing data-driven — `landing_screen_key` en roles y
  `default_landing_screen_key` en schools (la pantalla de aterrizaje deja de estar hardcodeada).
- **MP-03 F3 (3.60.6, seed-only)**: rangos numéricos declarativos en los forms SDUI. Cada campo
  `"type": "number"` lleva ahora `min`/`max` en su slot_data para que el front KMP valide antes de
  enviar, espejando el binding real del backend (assessments-form: `pass_threshold` 0–100,
  `max_attempts`/`time_limit_minutes` min=1; assessment-question-form: `points` min=0) y con un mínimo
  conservador donde el backend no declara rango. `L4_SEED_VERSION` → 1.58.0.
- **Notificación in-app (3.60.0, plan 020 F4.6.8)**: la entity `Notification` suma `school_id`/`unit_id`
  (uuid nullable) a `notifications.notifications` para que la lista in-app resuelva el context-switch
  multi-tenant al tocar (antes solo viajaban en el push). DDL aditivo vía AutoMigrate (2 columnas
  nullable, sin índice).
- **Seeds audit-detail (3.60.2/3.60.4/3.60.5, seed-only — MP-01 Ola 2)**: entry-point
  "Gestionar Conceptos" (`manage-concepts`) en `schools-form`, y nuevo template L4 `audit-detail-v1`
  que pinta los campos reales del evento de auditoría (actor, acción, recurso, status, severidad…) en
  solo lectura, en vez de los campos heredados de material/archivo. `L4_SEED_VERSION` 1.54.0 → 1.57.0.

### Removed

- **MP-04 Track A / MP-01 — poda de features muertas** (sin DROP; AutoMigrate nunca dropea, un recreate
  fresco simplemente ya no crea las tablas):
  - `content.courses` (3.60.1): se borra la entity `Course`, su registro en AutoMigrate y el `seedCourses`.
  - `content.progress` (3.60.3): se borra la entity `Progress`, su registro en AutoMigrate, sus 2 FKs y
    el trigger `set_updated_at` en `post_gorm.sql`.
  - `academic.{schedule,calendar_event,colors}` y el playground `focal_colors_demo` (3.60.7, MP-01 F3).
  Acompaña dedup de helpers de playground v2 → `playground_v2/common` (MP-01 F2.1) y la baja de los
  permisos/recursos muertos asociados.

## [0.900.6] - 2026-06-11

### Added

- Plan 020 N5 F1.1/F1.2: tablas `notifications.device_tokens` y `auth.service_clients`
  (entities GORM + índices parciales). Capa de seed L5-m2m con clientes `edugo-worker` y
  `edugo-api-learning` (scope `notifications.dispatch`, `secret_hash` bcrypt del dev secret de
  `push-secrets.env`). `SchemaVersion` 3.58.0 → 3.59.0; `L5_SEED_VERSION` 1.0.0.

## [0.900.5] - 2026-06-09

Despliegue del plan 019: `entity-picker` en `assessments-form.subject_id`, `view_when` read-only
fuera de borrador (ADR 0022), baja de los forms SDUI legacy `grades-form`/`user-roles` y fixture de
conformidad del contrato entity-picker. `SchemaVersion` 3.54.0 → 3.58.0; `L4_SEED_VERSION`
1.50.0 → 1.54.0.

### Changed

- Plan 017 F2 (picker de entidad): `assessments-form` migra el campo `subject_id` de
  `remote_select` a `entity-picker` (control nuevo). El selector de materia abre un modal con
  búsqueda server-side + paginación contra `academic:/api/v1/subjects` (`search_param=search`,
  `page_size=20`) en lugar de cargar todas las opciones al montar. Se conservan
  `remote_endpoint`/`display_field`/`value_field` (claves legacy con fallback en el resolver KMP
  `FormFieldsResolver`). Seed-only (sin DDL). `SchemaVersion` 3.55.0 → 3.56.0; `L4_SEED_VERSION`
  1.51.0 → 1.52.0.

- ADR 0022 (campos estructurales solo en borrador): `assessments-form` declara `view_when`
  (`{"field":"status","in":["published","archived"]}`) a nivel `slot_data`; el front pone el form en
  read-only total fuera de borrador. Acompaña el backend `learning`: el update persiste `subject_id`
  solo en borrador y rechaza el update fuera de borrador con 400 `BUSINESS_ASSESSMENT_NOT_DRAFT`;
  `AssessmentResponse` añade `subject_name` (subquery a `academic.subjects`) para el label del picker.
  Seed-only (sin DDL). `SchemaVersion` 3.56.0 → 3.57.0; `L4_SEED_VERSION` 1.52.0 → 1.53.0.

### Removed

- Poda de dos pantallas SDUI legacy huérfanas: (1) `grades-form` (reemplazada por las nativas
  `my-grade-detail`/`grades-batch`) y (2) `user-roles` (huérfana, sin reemplazo ni entry-point).
  Ambas tenían controles `remote_select` MUERTOS (`student_id`/`subject_id`, `user_id`). Se eliminan
  sus `screen_instances` + mappings en `resource_screens` + constantes. Sin cambios de roles ni
  permisos. Seed-only (sin DDL). `SchemaVersion` 3.57.0 → 3.58.0; `L4_SEED_VERSION` 1.53.0 → 1.54.0.

### Tests

- Fixture de conformidad del contrato `entity-picker` (plan 019 WI-5): test de validación del
  `slot_data` sembrado para `assessments-form.subject_id`, asegurando que el control migrado cumple
  el contrato esperado por el front.
- `gofmt` sobre `migrations/version.go` para pasar el `fmt-check` de CI (sin cambios semánticos).

## [0.900.4] - 2026-06-08

Material maestro-detalle (material = tema + N archivos), tipo de pregunta `multiple_select`,
seeds de evaluaciones en playground `n4_evaluacion` y poda de row-action SDUI heredada.
`SchemaVersion` 3.50.0 → 3.54.0; `L4_SEED_VERSION` 1.47.0 → 1.50.0.

### Added

- Tabla `content.material_file`: relación 1:N entre `content.materials` (ahora «tema») y sus
  archivos adjuntos (`original_filename`, `file_key`, `file_url`, `mime_type`, `file_size_bytes`,
  `position`, `uploaded_by_membership_id`). Permite que un material agrupe N recursos descargables.
- Columna `content.materials.summary` (`text`, nullable): resumen en Markdown del material/tema,
  editable a mano por el docente.
- Eliminada la tabla `content.material_version` (reemplazada por `content.material_file` en el
  modelo maestro-detalle; EduGo no está en producción).
- Tipo de pregunta `multiple_select` en `assessment.question`: CHECK extendido
  `question_type IN ('multiple_choice','true_false','short_answer','essay','multiple_select')`
  con validación que `correct_answer` es un array JSON cuando `question_type='multiple_select'`.
  Solo disponible en authoring (toma pendiente, deuda 009/010).
- Playground v2 `n4_evaluacion` gana 2 evaluaciones «Sistema Solar» (draft + published) con los
  5 tipos de pregunta (`multiple_choice`, `true_false`, `short_answer`, `essay`,
  `multiple_select`): fixture completa para validar authoring y toma de evaluaciones.
  `L4_SEED_VERSION` 1.47.0 → 1.50.0.

### Changed

- Poda de la row-action SDUI `edit` heredada en `assessment-questions-list`: la acción era un
  fantasma (no mapea a ninguna pantalla nativa) y generaba un botón inoperante en la UI.
  `L4_SEED_VERSION` bump incluido.
- `SchemaVersion` 3.50.0 → 3.54.0 (material maestro-detalle F1: → 3.52.0;
  `multiple_select` F2: → 3.54.0).

## [0.900.3] - 2026-06-07

Cierre de N4 (evaluación/contenido sobre la sesión + notas con procedencia). Planes 015 /
ADR 0019 / ADR 0020. `SchemaVersion` 3.48.0 → 3.50.0; `L4_SEED_VERSION` 1.45.0 → 1.47.0.

### Added

- Tabla `academic.grade_item` (N4 / ADR 0020 — modo detallado): componente de nota anclado a
  `(membership_id, subject_id, period_id)` con autor (`created_by_membership_id`) y trazabilidad al
  origen automático (`source_attempt_id` → `assessment.assessment_attempt`, `source_assessment_id` →
  `assessment.assessment`, ambas FK `ON DELETE SET NULL`). FKs académicas a `memberships`/`subjects`/
  `academic_periods` y UNIQUE parcial `uq_grade_item_attempt (membership_id, subject_id, period_id,
  source_attempt_id) WHERE source_attempt_id IS NOT NULL` (un solo componente `auto_scored` por intento
  de origen; los manuales quedan fuera del índice). Trigger `set_updated_at`.
- Tabla `academic.grade_history` (N4 / ADR 0020): auditoría append-only de override de notas, con FKs a
  `grades`/`grade_item` (CASCADE) y al `changed_by_membership_id` (RESTRICT), y CHECK XOR
  `grade_history_target_xor_check` (cada fila apunta a EXACTAMENTE uno de `grade_id`/`grade_item_id`).
  Sin `updated_at`/trigger (es append-only; `changed_at` lo fija el insert).
- Columna `academic.grades.source` (`varchar(20)` NOT NULL, default `'manual'`, CHECK
  `source IN ('auto_scored','manual','auto_llm')`): procedencia de la nota unificada (N4 / ADR 0020).
- Columna `academic.schools.grade_profile` (`varchar(20)` NOT NULL, default `'basic'`, CHECK
  `grade_profile IN ('basic','detailed')`): perfil de notas de la escuela (básico/detallado).
- Recurso L4 `grades_detail` ("Desglose de Notas", no menú-visible, scope `unit`) + 4 permisos
  `academic.grades_detail.{create,read,update,delete}`: catálogo del modo detallado de notas. Recurso
  propio (no comparte `resource_id` con `grades` por el unique `(resource_id, action)`); el grant es
  condicional por `schools.grade_profile` y lo inyecta identity en runtime (no se otorga vía
  `roleGrantPatterns`).
- Playground v2 `n4_evaluacion` (N4 F5.1): escuela "Colegio N4 Evaluacion" con
  `grade_profile='detailed'`, oferta de Ciencias Naturales, docente, alumnas (Ana/Bruno/Caro) y período
  activo; registrado en `playground_v2.go`. Soporta el E2E de cierre de N4.

### Changed

- Reconstrucción del subsistema de evaluación/contenido sobre el modelo de sesión (N4 F1, ADR 0019).
  Demolición + recreación sin backfill (EduGo no está en producción). Las tablas viejas llaveadas a
  `auth.users` y a subject/grade texto-libre se reescriben ancladas a
  `memberships`/`subjects`/`subject_offerings`:
  - `assessment.assessment`: `created_by_user_id` → `created_by_membership_id` (RESTRICT), subject/grade
    texto → `subject_id` (→ `academic.subjects` RESTRICT), `school_id` NOT NULL (CASCADE), `status IN
    (draft,published,archived)`.
  - `assessment.question` / `question_option` (renombradas a singular): la opción correcta vive en
    `question.correct_answer` (sin `is_correct` en la opción).
  - `assessment.assessment_material`: N:N con PK compuesta `(assessment_id, material_id)` → `content.materials`.
  - `assessment.assessment_assignment`: puente a la sesión — se elimina `student_id` XOR
    `academic_unit_id`; target = `subject_offering_id` (→ `academic.subject_offerings` CASCADE) + UNIQUE
    `(assessment_id, subject_offering_id)`.
  - `assessment.assessment_attempt`: `student_id` → `student_membership_id`; UNIQUE parcial
    `(assessment_id, student_membership_id) WHERE status='in_progress'` (un solo intento activo).
  - `assessment.attempt_review`: `reviewer_id` → `reviewer_membership_id`.
  - `content.materials`: subject/grade texto → `subject_id` (SET NULL, nullable), `uploaded_by_teacher_id`
    → `uploaded_by_membership_id` (RESTRICT); `content.material_version`: `changed_by` →
    `changed_by_membership_id`; `content.progress`: PK `(material_id, user_id)` →
    `(material_id, student_membership_id)`.
  - ELIMINADAS las tablas analíticas viejas `assessment.attempt_analytics` y `assessment.assessment_stats`
    (llaveadas a `auth.users`; analítica diferida) y los índices de assignment por
    `student_id`/`academic_unit_id`. Todas las FKs cross-schema y los UNIQUE viven en `post_gorm.sql`
    (GORM no los materializa sin campo de relación). `content.courses` queda fuera de alcance (intacto).
  - Se podan los playgrounds muertos `focal_evaluacion` / `focal_evaluacion_v2` / `focal_botonera` /
    `focal_static_screens` y se sanea el seed demo de evaluación.
- Seed SDUI de evaluación alineado al contrato nuevo (N4 F2.6): `assessment-question-form` gana el field
  `option-list` (`correct_answer` por opción); `assessments-form` / assignment / listas alineadas a
  `content.assessments.*` y al esquema nuevo (`subject_id`, `subject_offering`); `assessment-modality`
  eliminada (concepto muerto). `L4_SEED_VERSION` 1.45.0 → 1.46.0.
- `SchemaVersion` 3.48.0 → 3.50.0 (F1: 3.48.0 → 3.49.0; F4a: 3.49.0 → 3.50.0).
- `L4_SEED_VERSION` 1.45.0 → 1.47.0 (F2.6: → 1.46.0; F4a catálogo modo detallado: → 1.47.0).

## [0.900.2] - 2026-06-06

### Added

- Campo `PeriodID uuid.UUID` (`period_id`, NOT NULL, indexado) en la entity exportada
  `entities.SubjectOfferingEnrollment`: copia denormalizada del período de la oferta que habilita
  queries por materia/período sin JOIN a `subject_offerings` y completa el invariante de inscripción.
  Lo consume `edugo-api-academic`.
- FK `grades_teacher_fkey` en `academic.grades.teacher_id` → `academic.memberships(id)`
  ON DELETE SET NULL (materializada en `post_gorm.sql`; `teacher_id` nullable, la nota persiste sin
  docente al expirar su membresía). Notas por sesión de materia (N3, plan 013).
- Seeds L4 de notas/asistencia por sesión (N3 / N3.5, planes 012/013/014): entry-points
  `take-attendance`, `view-attendance`, `view-attendance-summary` y `put-grades` reubicados como
  row-actions en la card de cada sesión (`sessions-by-subject-list`, scope `row`); acción
  `view-grades-summary` + instancia `grades-subject-summary` (resumen de notas por sesión del docente);
  instancia `grades-batch` (pantalla "Poner notas"). Recurso `my_grades` ("Mis Notas") + permiso
  `academic.my_grades.read:own` con grant al rol student + instancia `my-grades-list`. `L4_SEED_VERSION`
  1.42.9 → 1.45.0.

### Changed

- Invariante de inscripción ampliado a período: el uniqueIndex `uq_enrollment_student_subject` pasa de
  `(student_membership_id, subject_id)` a `(student_membership_id, subject_id, period_id)`. Un alumno no
  puede inscribirse dos veces en la misma materia dentro del mismo período (bug 0036), pero sí puede
  cursarla en períodos distintos.
- `SchemaVersion` 3.47.3 → 3.48.0.
- SDUI de notas (`grades-*`): `api_prefix` `learning → academic` — las calificaciones viven en la API
  academic, no learning (plan 012, bug 0034).
- Tightening de privacidad: se quita el wildcard `academic.grades.*` del rol student (recibía notas
  ajenas vía `GET /grades`); el alumno queda solo con `academic.my_grades.read:own` ("Mis Notas"). El rol
  guardian conserva `academic.grades.*` a propósito.

## [0.900.1] - 2026-06-05

### Added

- Invariante "una oferta por materia": `subject_offering_enrollments` gana `subject_id`
  (copia denormalizada e inmutable del `subject_id` de la oferta) + uniqueIndex
  `uq_enrollment_student_subject (student_membership_id, subject_id)` + FK. Sostiene el guard
  del usecase de inscripción que rechaza doble inscripción de un alumno en la misma materia
  (bug 0036, PRE 1b).

### Changed

- Asistencia token-scoped (tenant→JWT, plan 012, PRE 1a): el form `attendance-batch` pierde el
  campo tenant `unit_id` (la unidad se deriva del JWT) y se elimina el screen huérfano
  `attendance-form` (cierra 2 de los latentes del bug 0034).
- Seeds L4 de asistencia por sesión de materia (N2, plan 008): `api_prefix` `learning → academic`
  en las instancias `attendance-*`; entry-point `take-attendance` (pasar lista) y acciones
  `submit-batch` / `view-attendance` / `view-attendance-summary` en `subjects-form`.
- `SchemaVersion` 3.45.0 → 3.47.3; `L4_SEED_VERSION` 1.42.4 → 1.42.9.

## [0.900.0] - 2026-06-05

### Changed

- El form `sessions-by-subject-form` limita el campo `section_label` a 10 caracteres
  (atributo `max_length: 10` en su `slot_data`), alineado con la validación del backend
  (`section_label max=10`): el SDUI ahora previene la entrada de más de 10 caracteres en
  lugar de fallar el guardado con 400. Soporte de `max_length` añadido al SDUI del KMP
  (modelo `Slot.maxLength` + `FormFieldsResolver` + `SlotRenderer.applyMaxLength`).
- El form `units-form` gana el campo `type` (select required, options
  school/grade/class/section/club/department): el DTO `CreateUnitRequest` lo exige
  `binding:"required"` y sin él el backend respondía 400 al crear una unidad.
- El form `units-form` se sanea (plan 011 Eje C): se QUITAN los campos `level` y
  `period_id`, que el DTO `CreateUnitRequest` no acepta y el contrato KMP
  `UnitsFormContract` descartaba en silencio. El form queda con `name` + `type`. El
  `UnitsFormContract` del KMP migra además de `/api/v1/schools/{schoolId}/units` al
  endpoint JWT-only `/api/v1/units` (school_id del token, no del path; bug 0015).
- `L4_SEED_VERSION` 1.42.1 → 1.42.4. Sin cambios de esquema (`SchemaVersion` intacto) ni de permisos.

## [0.5.0] - 2026-06-03

### Changed

- `academic.academic_periods` gana la columna `academic_unit_id` (uuid, NOT NULL, con índice
  y FK a `academic.academic_units(id)` ON DELETE CASCADE), espejo de `school_id`: el período
  queda atado además a la unidad académica.
- El índice único parcial `idx_academic_periods_active` pasa de `(school_id)` a
  `(school_id, academic_unit_id) WHERE is_active = true`; la exclusividad del período activo
  ahora es por unidad, no por escuela.
- `SchemaVersion` 3.44.0 → 3.45.0. Seeds que insertan períodos (demo y playgrounds v2
  `n1_inscripcion` / `n17_secciones` / `multi_unidad`, más la fixture e2e `screen_only`)
  propagan `academic_unit_id`.

## [0.4.0] - 2026-06-02

### Added

- Playground v2 `n0n1_escuelas`: 3 escuelas, 13 docentes y una solicitud N0 pendiente
  (InglesLab), para validar el flujo de aprobación N0/N1.

### Changed

- `sessions-by-subject-form` pasa de scope `school` a `unit`; se elimina la pestaña *Alumnos*
  del detalle de materia y la instancia `studentsBySubjectList` asociada.
- Ajustes en los playgrounds v2 `multi_unidad`, `n17_secciones` y `n1_inscripcion`, y en la
  entidad `subject`.
- `L4_SEED_VERSION` 1.37.0 → 1.41.0; `SchemaVersion` 3.41.0 → 3.43.0; demo `SeedVersion`
  `development-gorm-v3` → `development-gorm-v4`.

### Removed

- `v2_screens_catalog`: el CRUD de los 4 recursos meta SDUI se migró al admin-tool de Go.

## [0.3.0] - 2026-05-30

### Added

- Playground v2 `multi_unidad` para validar el selector de unidad (multi-unidad).

### Changed

- Scope `unit` en los recursos `memberships`, `subjects` y `subject_offerings`
  (contexto requerido derivado del scope del recurso).
- `L4_SEED_VERSION` 1.35.0 → 1.37.0.

### Removed

- Poda del menú SDUI: se eliminan 6 recursos sin pantalla KMP asociada.

## [0.2.0] - 2026-05-28

### Added
- Seeds SDUI de N1.7 (`L4_SEED_VERSION` 1.35.0):
  - Pantallas nativas `batch-enroll` (inscripción por lote), `enroll-one` (inscripción 1-a-1) y `sessions-by-subject-list` (listado de sesiones por materia).
  - Entrada de menú "Sesiones de Materia".
- Master-detail generalizado a N detalles vía `detail_configs` (antes limitado a un único detalle).
- Playground v2 `n17_secciones`: secciones A/B y un docente con dos sesiones.

### Changed
- `L4_SEED_VERSION` bumpeado a `1.35.0`.

## [0.1.0] - 2026-05-27

### Added
- Reinicio de la versión a `v0.1.0` (borrón y cuenta nueva).
- Estructura limpia y alineación del esquema de base de datos relacional y seeds para PostgreSQL.

## [0.77.2] - 2026-03-30
### Changed
- fix seeds structure

## [0.77.1] - 2026-03-29
### Changed
- fix seeds structure

## [0.77.0] - 2026-03-29
### Changed
- fix seeds structure

## [0.76.0] - 2026-03-28
### Changed
- fix seeds production

## [0.75.0] - 2026-03-28
### Changed
- fix seeds UI

## [0.74.0] - 2026-03-28
### Changed
- fix seeds

## [0.73.0] - 2026-03-27
### Added
- fix seeds

## [0.72.0] - 2026-03-27
### Added
- Agregar assessments:assign y assessments:review a permisos del sistema
- Asignar ambos a super_admin, school_admin, school_director, school_coordinator, teacher
- Agregar 2 assessments manuales de ejemplo con preguntas PG, opciones y asignaciones
- Bump SchemaVersion 1.2.0 → 1.3.0

### Changed
- 003_permissions.sql — 2 permisos nuevos (68 total)
- 004_role_permissions.sql — 10 asignaciones nuevas (5 roles x 2 permisos)
- 008_assessments.sql — 2 assessments manuales + 6 preguntas PG + opciones + 3 asignaciones
- version.go — SchemaVersion 1.3.0

## [0.71.0] - 2026-03-27

### Added
- Tablas para el sistema de evaluaciones: `assessment.questions`, `assessment.question_options`, `assessment.assessment_assignments`.
- Tablas para el sistema de revisiones: `assessment.attempt_reviews`.
- Tablas para el sistema de notificaciones: `notifications.notifications`.
- Entidades GORM para todas las nuevas tablas: `Question`, `QuestionOption`, `AssessmentAssignment`, `AttemptReview`, `Notification`.

### Changed
- Modificada la tabla `assessment.assessment` para soportar `source_type` (manual/ai_generated) y hacer `mongo_document_id` opcional.
- Actualizada la tabla `assessment.assessment_attempt_answer` con referencia a `question_id` y `review_status`.

## [0.70.0] - 2026-03-25

### Added
- Nuevo rol `readonly_auditor` (scope: `school`) en seeds de produccion.
- 27 permisos de solo lectura asignados a `readonly_auditor` (todos los recursos del ecosistema).
- Permisos `context:browse_schools` y `context:browse_units` para `school_coordinator` (total: 43).
- Permisos `context:browse_schools` y `context:browse_units` para `school_assistant` (total: 15).
- Usuario de prueba `readonly@edugo.test` (U-21) en seeds de desarrollo.
- Membership `m028` para usuario ReadOnly en San Ignacio (rol: `readonly_auditor`).
- Asignacion de rol `ur27` para usuario ReadOnly en seeds de desarrollo.

### Changed
- `SchemaVersion` bumpeado de `1.1.0` a `1.1.4`.

## [0.66.0] - 2026-03-23

### Changed
- Renombrada la clave de permiso `system:settings` a `system_settings:settings` en seeds de produccion.
- Actualizada la instancia de pantalla `system-settings` para usar la nueva clave de permiso y la plantilla `settings-system-v1`.

### Added
- Nueva plantilla de pantalla `settings-system-v1` en seeds de produccion.

## [0.65.0] - 2026-03-20

### Added
- Nueva documentacion fase 1 del modulo.
- Documentacion fase 2 de integracion ecosistemica del modulo.
- Indice local en `docs/` con procesos, arquitectura e integracion.
- `Makefile` uniforme con `release-check` y wrappers de release.
- CLI `cmd/seed` para ejecutar seeds embebidos sin scripts externos.
- `internal/dbutil`: paquete interno con `BuildDBURL` y `EnvFirst`, compartido por `cmd/runner` y `cmd/seed`.
- `internal/sqlutil`: paquete interno con `IsEmptyOrComment`, compartido por `migrations` y `seeds`.

### Changed
- `README.md` reescrito para representar el estado actual del modulo y no la documentacion heredada.
- `cmd/runner` ahora usa migraciones y seeds embebidos en lugar de rutas obsoletas del filesystem.
- `migrations/embed.go` y `seeds/embed.go` simplifican su API publica: se eliminaron `GetScript`, `ListScripts` y `GetScriptsByLayer` (sin callers confirmados en todo el ecosistema).

### Removed
- `cmd/migrate/`: CLI legacy de migraciones incrementales (`up/down/status/create/force`). Era incompatible con el modelo actual de recreacion completa de schema y no tenia callers en ningun proyecto del ecosistema.
- Targets de Makefile: `migrate-up`, `migrate-down`, `migrate-status`, `migrate-create`.
