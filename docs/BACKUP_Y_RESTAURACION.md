# Respaldo y Restauración de PostgreSQL (`cassandra_prod`)

Guía operativa del flujo de respaldos cifrados y recuperación de la base de datos de producción de Cassandra. Sirve tanto como runbook ante incidentes como referencia validada para reproducir la infraestructura con Ansible.

---

## 1. Arquitectura y componentes (insumo para Ansible)

| Componente | Ruta | Propietario / Permisos | Notas |
|---|---|---|---|
| Dump local cifrado | `/usr/local/sbin/cassandra-backup-db.sh` | `root:postgres` `750` | `pg_dump -Fc`, `pg_restore -l`, cifrado `age`, `.sha256`/`.meta`, `flock`, publicación atómica |
| Subida y verificación Drive | `/usr/local/sbin/cassandra-backup-upload.sh` | `root:postgres` `750` | `rclone copy --checksum` (sin `sync`) + `rclone check --one-way`, excluye `.*.lock` y `*.tmp` |
| Retención local y Drive | `/usr/local/sbin/cassandra-backup-prune.sh` | `root:postgres` `750` | 7 días local / 30 días Drive (`rclone --filter` determinista), protege siempre la última copia |
| Orquestador + métricas | `/usr/local/sbin/cassandra-backup-run.sh` | `root:postgres` `750` | Ejecuta `db` → `upload` (hasta 3 reintentos) → `prune`, escribe métricas `.prom` en `trap EXIT` |
| Restauración aislada | `/usr/local/sbin/cassandra-restore-isolated.sh` | `root:postgres` `750` | Solo acepta destino `cassandra_restore_*`, valida `.sha256` y `pg_restore -l` |
| Clave pública `age` | `/etc/cassandra-backup/age.pub` | `root:postgres` `640` | Solo cifra en el VPS; la clave privada nunca está en el servidor |
| Config `rclone` | `/etc/cassandra-backup/rclone/rclone.conf` | `postgres:postgres` `700`/`600` | Carpeta propia para permitir renovación atómica de token OAuth |
| Respaldos locales | `/var/backups/cassandra/postgres/` | `postgres:postgres` `700` (`600` archivos) | Tríos `cassandra_prod_YYYYMMDD_HHMMSS.dump.age` (+ `.sha256`, `.meta`) |
| Métricas Prometheus | `/var/lib/cassandra-backup/metrics/cassandra_backup.prom` | `postgres:postgres` `755`/`644` | Leído por Grafana Alloy (`textfile`), scrapeado cada 15 s por Prometheus |
| Unidades `systemd` | `/etc/systemd/system/cassandra-backup.{service,timer}` | `root:root` `644` | `User=postgres`, `Type=oneshot`, `OnCalendar=*-*-* 11,18:00:00 America/Santiago` |
| Collector Alloy | `/etc/alloy/config.alloy` | — | Bloque `textfile { directory = "/var/lib/cassandra-backup/metrics" }` en `prometheus.exporter.unix.default` |
| SMTP Grafana | `/etc/grafana/grafana.ini` (`[smtp]`) | `root:grafana` `640` | Resend en `smtp.resend.com:2587` (requiere TCP `2587` Outbound en Hetzner Firewall) |
| Respaldo pre-deploy | `/etc/sudoers.d/cassandra-deploy` | `root:root` `440` | Permite a `cassandra-deploy` ejecutar `cassandra-backup-db.sh` sin argumentos como `postgres` |

> **SELinux Enforcing:** tras crear o actualizar scripts/unidades/directorios, ejecutar `sudo restorecon -v <ruta>` para mantener contextos válidos.

---

## 2. Programación, retención y custodia de secretos

- **Horarios:** `11:00` y `18:00` (`America/Santiago`), gestionado por `cassandra-backup.timer` (`Persistent=true`, `AccuracySec=1min`, maneja cambios de horario estacionales).
- **Retención:**
  - **Local:** 7 días (~14 copias programadas + eventuales pre-deploy).
  - **Google Drive (`gdrive:cassandra-backups/postgres`):** 30 días (~60 copias).
  - **Protección:** nunca elimina la última copia disponible ni en local ni en Drive, aunque supere el plazo por fallos acumulados.
- **Google Cloud OAuth para `rclone`:**
  - Se usa un proyecto propio en Google Cloud con **Google Drive API** habilitada (necesario porque `rclone` retira el `client_id` compartido en 2026).
  - **OAuth Consent Screen:** tipo **External**, estado **In production** (*Publish App*) — obligatorio para evitar que el `refresh_token` caduque cada 7 días.
  - **Credencial:** OAuth Client ID tipo **Desktop app**.
  - **Scope `rclone`:** `drive.file` (aislado únicamente a archivos y carpetas creados por `rclone`).
- **Custodia fuera del servidor (KeePass local + Proton Pass):**
  - Clave privada `age` (`AGE-SECRET-KEY-...`).
  - `/etc/cassandra-backup/rclone/rclone.conf` y `client_id` / `client_secret` de Google Cloud.
  - API key de Resend (SMTP Grafana).
  - Futuras llaves de cifrado del CRM (cuando se implemente Cassandra `#154`).

---

## 3. Observabilidad, alertas y operación diaria

- **Logs:** `sudo journalctl -u cassandra-backup.service -n 30 --no-pager` (recolectados automáticamente en Loki con `unit="cassandra-backup.service"`).
- **Métricas expuestas en Prometheus:**
  - `cassandra_backup_stage_status{stage="db|upload|prune"}` (`1` = ok, `0` = fallo; distingue fallo local vs remoto).
  - `cassandra_backup_last_success_timestamp_seconds` (solo avanza cuando pasan todas las etapas).
  - `cassandra_backup_upload_attempts` y `cassandra_backup_last_size_bytes`.
- **Alertas en Grafana → Email (Resend `:2587`):**
  1. `Cassandra Backup Failed`: `cassandra_backup_stage_status < 1` (evalúa cada `1m`, `For: 0s`).
  2. `Cassandra Backup Stale`: `time() - cassandra_backup_last_success_timestamp_seconds > 64800` (18 h; evalúa cada `5m`, `For: 5m`).
- **Comandos útiles de operación:**
  ```bash
  # Ejecutar respaldo completo manual ahora
  sudo systemctl start cassandra-backup.service

  # Reintentar solo subida a Drive sin regenerar dump
  sudo -u postgres /usr/local/sbin/cassandra-backup-upload.sh

  # Revisar retención sin borrar nada
  sudo -u postgres DRY_RUN=1 /usr/local/sbin/cassandra-backup-prune.sh

  # Ver próximo disparo del timer
  systemctl list-timers cassandra-backup.timer
  ```

---

## 4. Requisitos y selección de copia para restauración

- **Versiones validadas:** PostgreSQL / `pg_restore` **18.7** (requiere >= 18.x), `age` **1.3.2**, `rclone` **v1.75.2**.
- **Base `cassandra_prod`:** owner `soteiro`, encoding `UTF8`, locale `libc` / `en_US.UTF-8`, privilegios `soteiro=CTc` y `opencode=c`.
- **Compatibilidad de esquema:** verificar `schema_migrations` (`version`, `dirty = f`) contra la versión del binario de Cassandra que se va a usar (ej. v0.31.0 = migración 38).
- **Elegir una copia por fecha (`cassandra_prod_YYYYMMDD_HHMMSS.dump.age`):**
  - **Local:** `sudo -u postgres ls -1t /var/backups/cassandra/postgres/cassandra_prod_*.dump.age`
  - **Drive (CLI):** `sudo -u postgres rclone lsf gdrive:cassandra-backups/postgres --config /etc/cassandra-backup/rclone/rclone.conf --include 'cassandra_prod_*.dump.age' | sort -r`
  - **Drive (web, sin depender del VPS):** descargar `.dump.age` + `.sha256` desde la carpeta `cassandra-backups/postgres/`.

---

## 5. Restauración en base aislada (ensayos y verificación)

La clave privada `age` **no se sube al servidor**: el descifrado se realiza en RAM (`/dev/shm`) en el equipo del operador.

1. **En el equipo del operador (verificar `.sha256` y descifrar en RAM):**
   ```bash
   sha256sum -c <copia>.dump.age.sha256
   (
     umask 077
     K=$(mktemp /dev/shm/agekey.XXXXXX)
     trap 'rm -f "$K"' EXIT
     read -rsp "Pega tu clave AGE-SECRET-KEY-... y presiona Enter: " KEY; echo
     printf '%s\n' "$KEY" > "$K"
     age -d -i "$K" <copia>.dump.age > /tmp/restore.dump
   )
   scp /tmp/restore.dump soteiro@<HOST_VPS>:/tmp/restore.dump
   rm -f /tmp/restore.dump
   ```

2. **En el VPS (restaurar en base aislada, validar y limpiar):**
   ```bash
   chmod 644 /tmp/restore.dump
   sudo -u postgres /usr/local/sbin/cassandra-restore-isolated.sh /tmp/restore.dump cassandra_restore_test
   rm -f /tmp/restore.dump

   # Revisar conteo real de registros
   sudo -u postgres psql -d cassandra_restore_test -c \
     "ANALYZE; SELECT relname, n_live_tup FROM pg_stat_user_tables WHERE n_live_tup > 0 ORDER BY n_live_tup DESC LIMIT 10;"

   # Limpiar base temporal
   sudo -u postgres dropdb cassandra_restore_test
   ```

- **Evidencia de ensayos (07-12-2026):**
  - Copia desde Google Drive (`cassandra_prod_20261206_211340.dump.age`): `sha256sum -c` OK, restaurada en `< 1 s`, 35 tablas, `schema_migrations = 37 (dirty=f)`.
  - Copia local (`cassandra_prod_20261207_160856.dump.age`): `sha256sum -c` OK, restaurada en `< 1 s`, 35 tablas, `schema_migrations = 38 (dirty=f)`, datos confirmados tras `ANALYZE`.

---

## 6. Runbook de recuperación de producción (`cassandra_prod`)

> **Regla de seguridad:** primero restaurar y validar siempre en una base aislada (`cassandra_restore_stage`) antes de detener producción.

1. **Preparar y validar la copia en `cassandra_restore_stage`** siguiendo la sección 5 (sin hacer `dropdb`). Confirmar que `schema_migrations` (`dirty = f`) es compatible con el binario actual de Cassandra y que los datos esperados están presentes.
2. **Detener escrituras en producción:**
   ```bash
   sudo systemctl stop cassandra@prod.service
   ```
3. **Preservar el estado actual de producción** (cerrar conexiones activas y renombrar `cassandra_prod` en lugar de borrarla):
   ```bash
   STAMP=$(date +%Y%m%d_%H%M%S)
   sudo -u postgres psql -d postgres -v ON_ERROR_STOP=1 <<SQL
   SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'cassandra_prod' AND pid <> pg_backend_pid();
   ALTER DATABASE cassandra_prod RENAME TO cassandra_prod_pre_restore_${STAMP};
   ALTER DATABASE cassandra_restore_stage RENAME TO cassandra_prod;
   SQL
   ```
   *(Si el usuario `opencode` tenía permiso `CONNECT`, confirmar con `\l cassandra_prod` y re-otorgar `GRANT CONNECT ON DATABASE cassandra_prod TO opencode;` si corresponde).*
4. **Levantar Cassandra y verificar servicio:**
   ```bash
   sudo systemctl start cassandra@prod.service
   sudo systemctl status cassandra@prod.service --no-pager
   curl -s http://127.0.0.1:8080/api/version
   ```
   Verificar acceso web, login y datos recientes (y lectura de campos cifrados CRM cuando exista Cassandra `#154`).
5. **Rollback inmediato si algo falla:**
   ```bash
   sudo systemctl stop cassandra@prod.service
   sudo -u postgres psql -d postgres -v ON_ERROR_STOP=1 <<SQL
   SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'cassandra_prod' AND pid <> pg_backend_pid();
   ALTER DATABASE cassandra_prod RENAME TO cassandra_restore_failed_${STAMP};
   ALTER DATABASE cassandra_prod_pre_restore_${STAMP} RENAME TO cassandra_prod;
   SQL
   sudo systemctl start cassandra@prod.service
   ```
6. **Limpieza posterior:** una vez confirmada la estabilidad de producción, eliminar `cassandra_prod_pre_restore_${STAMP}` con `sudo -u postgres dropdb`.

*(La provisión de un servidor nuevo desde cero se cubre en Ansible `#280`/`#277`, no en este dump).*
