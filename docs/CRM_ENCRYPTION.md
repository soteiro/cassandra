# Cifrado del CRM en Backend (`#154`)

Guía técnica y operativa del cifrado autenticado para los datos personales del CRM en Cassandra.

---

## 1. Alcance y límites explícitos

**Objetivo:** proteger el contenido del CRM ante la obtención de la base de datos PostgreSQL o de sus respaldos sin la llave de cifrado. El backend descifra los datos únicamente para el usuario autenticado y propietario del registro.

### Datos cifrados
| Tabla | Columnas cifradas | Notas |
|---|---|---|
| `persona` | `nombre`, `alias`, `entorno`, `informacion`, `organizacion`, `cargo`, `email`, `telefono`, `enlace`, `proximo_seguimiento_nota` | Incluye el perfil propio (`es_yo = true`) y registros eliminados lógicamente (`eliminado = true`). Los campos opcionales conservan `""`/`NULL` cuando están vacíos. |
| `empresas` | `nombre` | Incluye registros eliminados lógicamente (`eliminado = true`). El backend descifra por usuario para deduplicar (mayúsculas, acentos y espacios) y vincular `persona.empresa_id`. |
| `oportunidades` | `titulo`, `proximo_seguimiento_nota`, `aprendizaje_cierre`, `notas` | Incluye registros eliminados lógicamente (`eliminado = true`). |
| `interacciones` | `interaccion` | Incluye registros eliminados lógicamente. |
| `reflexiones` | `reflexion` | Incluye registros eliminados lógicamente. |
| `eventos` | *(sanitizado)* | Los triggers `eventos_persona`, `eventos_empresas` y `eventos_oportunidades` marcan todas las columnas protegidas como privadas (`{"modificado": true}` en updates; omitidos en inserts). |

IDs, relaciones (`user_id`, `persona_id`, `empresa_id`, `proyecto_id`), fechas (`fecha_creacion`, `fecha_actualizacion`, `fecha_interaccion`, `proximo_seguimiento_fecha`, `fecha_inicio`, `fecha_propuesta`, `fecha_cierre`, `fecha_etapa`), montos (`monto_estimado`), banderas (`es_yo`, `eliminado`), `persona.tipo_relacion`, `persona.origen`, `oportunidades.etapa`, `oportunidades.origen`, `oportunidades.motivo_cierre`, `interacciones.tipo` y `reflexiones.tipo` permanecen consultables para consultas, filtros, conteos de actividad, analíticas y controles de propiedad.

### Fuera de alcance
- Tabla `users` (credenciales `bcrypt`, sesiones, email, nombre y alias de cuenta).
- Proyectos, tareas, notas de proyecto, documentos, logs de proyecto, finanzas, lista de deseos, calendario, API keys del MCP e integraciones (TickTick tiene su propio cifrado con `INTEGRATIONS_ENCRYPTION_KEY`).
- Protección frente a un atacante que ya tenga control del servidor backend y acceso simultáneo a `/etc/cassandra/*.env`.

---

## 2. Formato criptográfico y propiedades

Implementado en [`backend/internal/crmcrypto`](../backend/internal/crmcrypto/crmcrypto.go) usando la biblioteca estándar de Go (`crypto/aes`, `crypto/cipher`, `crypto/rand`):

- **Algoritmo:** AES-256-GCM (clave de 32 bytes / 256 bits, nonce aleatorio de 12 bytes por operación desde `crypto/rand`, tag de autenticación de 16 bytes).
- **Formato almacenado en columnas `TEXT`:**
  ```text
  enc:v1:<key_id>:<base64url_raw(nonce || ciphertext || tag)>
  ```
  - `key_id`: 1 a 32 caracteres `[a-zA-Z0-9_-]` (ej. `prod-k1`, `qa-k1`, `dev-k1`).
- **AAD (Additional Authenticated Data):** `crm:v1:<tabla>:<columna>:<user_id>`. Impide mover un ciphertext entre usuarios, columnas o tablas sin que falle la autenticación GCM.
- **Límites funcionales conservados:** las columnas `persona.nombre`, `persona.alias` y `persona.entorno` son `TEXT` en PostgreSQL (migración `000039`), pero el backend valida `100`, `100` y `200` caracteres Unicode respectivamente antes de cifrar.
- **Comportamiento fail-closed:**
  - Sin configuración válida de llaves, el backend no arranca ni ejecuta subcomandos de escritura.
  - Nunca se generan llaves sustitutas ni se guarda texto en claro ante errores.
  - En lectura, cualquier valor no vacío sin formato `enc:v1:...` válido o con fallo de autenticación devuelve error controlado (500 genérico); **nunca** hay fallback a texto en claro.
  - Los logs y respuestas de error no exponen contenido protegido del CRM ni material de llaves.

---

## 3. Configuración, generación y custodia de llaves

| Variable | Obligatoria | Descripción |
|---|---|---|
| `CRM_ENCRYPTION_KEYS` | **Sí** | Lista separada por comas de `<key_id>:<base64-32-bytes>`. Debe ser independiente de `JWT_SECRET`, `INTEGRATIONS_ENCRYPTION_KEY` y las API keys MCP. |
| `CRM_ENCRYPTION_ACTIVE_KEY_ID` | Si hay >1 llave | Identificador de la llave usada para nuevas escrituras. Si `CRM_ENCRYPTION_KEYS` tiene una sola llave, se selecciona automáticamente. |

### Reglas de gestión
1. **Una llave distinta por entorno** (`dev`, `qa`, `prod`): nunca reutilizar la misma llave entre entornos.
2. **Fuera del repositorio, la BD y los respaldos:** se configura únicamente en `/etc/cassandra/{prod,qa}.env` (`root:cassandra`, permisos `640`) o en `backend/.env` local (ignorado por Git).
3. **Generación:**
   ```bash
   echo "CRM_ENCRYPTION_KEYS=prod-k1:$(openssl rand -base64 32)"
   ```
4. **Custodia externa obligatoria (antes de migrar datos):** guardar el par `<key_id>:<base64>` y el entorno al que pertenece en **KeePass local + Proton Pass** junto con la clave privada `age` de respaldos.

---

## 4. Orden de despliegue y migración regresiva

### 4.1 Desarrollo local
1. Agrega una llave local a `backend/.env`:
   ```bash
   echo "CRM_ENCRYPTION_KEYS=dev-k1:$(openssl rand -base64 32)" >> backend/.env
   ```
2. Simula, migra y verifica los datos existentes de tu BD local:
   ```bash
   cd backend
   go run . migrate-crm-encryption --dry-run
   go run . migrate-crm-encryption
   go run . migrate-crm-encryption --check
   ```

### 4.2 QA
1. Antes de mergear a `qa`, agrega una llave exclusiva en `/etc/cassandra/qa.env`:
   ```bash
   sudo bash -c 'echo "CRM_ENCRYPTION_KEYS=qa-k1:$(openssl rand -base64 32)" >> /etc/cassandra/qa.env'
   ```
2. Al mergear a `qa`, `deploy/cassandra-deploy` verifica que exista `CRM_ENCRYPTION_KEYS`, reinicia `cassandra_qa`, aplica la migración `000039`, arranca el binario y corre `seed-demo` (que ya inserta el CRM cifrado).
3. Verificación en QA:
   ```bash
   sudo -u cassandra bash -c 'set -a; . /etc/cassandra/qa.env; set +a; /opt/cassandra-qa/current/cassandra-app migrate-crm-encryption --check'
   ```

### 4.3 Producción (con datos existentes)
> **Importante:** no desplegar el binario nuevo sin haber agregado `CRM_ENCRYPTION_KEYS` a `/etc/cassandra/prod.env` y haber guardado su copia de recuperación en KeePass + Proton Pass.

1. **Preparar y custodiar la llave:**
   - Generar `prod-k1:<base64>`, guardarla en KeePass local y Proton Pass.
   - Agregar `CRM_ENCRYPTION_KEYS=prod-k1:<base64>` a `/etc/cassandra/prod.env` (`root:cassandra 640`).
2. **Respaldo previo cifrado:**
   ```bash
   sudo -u postgres /usr/local/sbin/cassandra-backup-db.sh
   ```
   *(El propio `deploy/cassandra-deploy` también crea un respaldo pre-deploy antes de activar).*
3. **Desplegar la release** (el binario aplica la migración `000039`: ensancha columnas `persona` a `TEXT`, actualiza el trigger `eventos_persona` y sanitiza eventos históricos).
4. **Ventana controlada de migración regresiva (corte breve para evitar escrituras mixtas):**
   ```bash
   sudo systemctl stop cassandra@prod.service

   # 1. Simular y validar llaves
   sudo -u cassandra bash -c 'set -a; . /etc/cassandra/prod.env; set +a; /opt/cassandra-prod/current/cassandra-app migrate-crm-encryption --dry-run'

   # 2. Cifrar todos los registros existentes (activos, perfil es_yo y eliminados)
   sudo -u cassandra bash -c 'set -a; . /etc/cassandra/prod.env; set +a; /opt/cassandra-prod/current/cassandra-app migrate-crm-encryption'

   # 3. Verificar cero datos en claro y descifrado íntegro
   sudo -u cassandra bash -c 'set -a; . /etc/cassandra/prod.env; set +a; /opt/cassandra-prod/current/cassandra-app migrate-crm-encryption --check'

   sudo systemctl start cassandra@prod.service
   ```
   - La herramienta usa un advisory lock de PostgreSQL, procesa en lotes transaccionales con `SET LOCAL cassandra.omitir_eventos = '1'`, reconoce registros ya cifrados (`enc:v1:...`) y **puede reanudarse o repetirse sin cifrar dos veces**.
5. **Verificación post-migración:**
   - Abrir `/crm` en la web y comprobar personas (incluido perfil propio), búsqueda, interacciones y reflexiones.
   - Comprobar en SQL que `persona`, `interacciones`, `reflexiones` y `eventos` no revelan texto en claro.
   - Ejecutar un respaldo nuevo (`sudo systemctl start cassandra-backup.service`) y verificar que el dump resultante solo contiene valores `enc:v1:prod-k1:...` y ninguna llave.

---

## 5. Reversión (rollback) y compatibilidad

- **Antes de ejecutar `migrate-crm-encryption`:** la migración `000039` es aditiva (`VARCHAR` → `TEXT`), por lo que el rollback automático de `deploy/cassandra-deploy` al binario anterior sigue funcionando si falla el arranque.
- **Después de ejecutar `migrate-crm-encryption`:** los datos del CRM ya están en formato `enc:v1:...`. **Un binario anterior NO sabe descifrarlos** y mostraría los ciphertexts en la interfaz. Si fuera necesario volver a una versión anterior al cifrado:
  1. Detener `cassandra@prod.service`.
  2. Restaurar el respaldo pre-migración en una base aislada y promoverla según el runbook de recuperación ([`BACKUP_Y_RESTAURACION.md`](BACKUP_Y_RESTAURACION.md)).
  3. Activar el binario anterior compatible con ese respaldo.

---

## 6. Rotación manual de llaves

1. Generar nueva llave `prod-k2` y guardarla en KeePass + Proton Pass (**conservando `prod-k1` en custodia**).
2. Editar `/etc/cassandra/prod.env` manteniendo ambas llaves y activando la nueva:
   ```ini
   CRM_ENCRYPTION_KEYS=prod-k1:<base64-anterior>,prod-k2:<base64-nueva>
   CRM_ENCRYPTION_ACTIVE_KEY_ID=prod-k2
   ```
3. Reiniciar `cassandra@prod.service` (las nuevas escrituras ya usan `prod-k2`, mientras las lecturas siguen leyendo `prod-k1` y `prod-k2`).
4. Re-cifrar todos los registros históricos (incluidos eliminados lógicamente):
   ```bash
   sudo -u cassandra bash -c 'set -a; . /etc/cassandra/prod.env; set +a; /opt/cassandra-prod/current/cassandra-app migrate-crm-encryption --rotate --dry-run'
   sudo -u cassandra bash -c 'set -a; . /etc/cassandra/prod.env; set +a; /opt/cassandra-prod/current/cassandra-app migrate-crm-encryption --rotate'
   sudo -u cassandra bash -c 'set -a; . /etc/cassandra/prod.env; set +a; /opt/cassandra-prod/current/cassandra-app migrate-crm-encryption --check'
   ```
5. Una vez confirmado `--check` con `0` campos pendientes y que ya se dispone de un respaldo nuevo cifrado con `prod-k2`:
   - Se puede dejar solo `prod-k2` en `/etc/cassandra/prod.env` (opcional) y reiniciar `cassandra@prod.service`.
   - **Nunca eliminar `prod-k1` de la custodia externa** mientras existan respaldos históricos cifrados con `prod-k1`. Para restaurar uno de esos respaldos, basta cargar temporalmente `CRM_ENCRYPTION_KEYS=prod-k1:...,prod-k2:...` con `CRM_ENCRYPTION_ACTIVE_KEY_ID=prod-k2`.

---

## 7. Restauración de respaldos y tratamiento de datos históricos en claro

### Restauración de un respaldo cifrado
1. Restaurar el dump en una base aislada siguiendo el runbook de respaldos (`cassandra-restore-isolated.sh`).
2. Configurar en un archivo temporal con permisos `600` (o en memoria) el `DATABASE_URL_LOCAL` de la base aislada junto con la copia de recuperación de `CRM_ENCRYPTION_KEYS` desde KeePass/Proton Pass (incluyendo llaves anteriores si el respaldo es previo a una rotación).
3. Validar descifrado íntegro contra la base aislada:
   ```bash
   cassandra-app migrate-crm-encryption --check
   ```
4. Solo tras confirmar integridad y versión compatible (`schema_migrations`), promover la base aislada a producción.

### Respaldos y logs históricos previos a la migración (en claro)
La migración del CRM **no protege retroactivamente** copias ni logs generados antes de activarla. Inventario y política controlada:

| Artefacto histórico | Ubicación | Tratamiento |
|---|---|---|
| Respaldos locales programados (`age`) | `/var/backups/cassandra/postgres/*.dump.age` | Ya están cifrados en reposo con `age`; expiran automáticamente a los 7 días. No borrar manualmente antes de verificar un respaldo nuevo cifrado y restaurable. |
| Respaldos pre-deploy (`sql.gz`) | `/var/backups/cassandra/prod-*.sql.gz` | Permisos `700`/`600` (`cassandra-deploy`). Contienen CRM en claro para deploys previos a `#154`. Conservar el pre-migración durante la ventana de estabilización y luego retirar manualmente (o cifrar con `age` antes de archivar) cuando el respaldo nuevo esté validado. |
| Respaldos en Google Drive (`age`) | `gdrive:cassandra-backups/postgres/` | Cifrados con `age`; expiran a los 30 días por retención normal. |
| Logs históricos de `systemd` / Loki | `journalctl -u cassandra@prod` y Loki | Versiones anteriores registraban `nombre=%q` en `Persona.Create`. Los logs nuevos ya no incluyen contenido del CRM; los históricos rotan según la retención configurada de journald/Loki. Si se requiere borrado anticipado tras estabilizar producción, ejecutar `journalctl --vacuum-time=...` de forma manual y controlada. |

**Regla de seguridad:** ninguna limpieza automática debe eliminar respaldos recientes ni llaves anteriores necesarias para recuperación.
