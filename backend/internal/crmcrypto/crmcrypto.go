// Package crmcrypto implementa cifrado autenticado (AES-256-GCM) con formato
// versionado para los campos protegidos del CRM (personas, interacciones y reflexiones).
//
// Formato almacenado en texto:
//
//	enc:v1:<key_id>:<base64url_raw(nonce || ciphertext || tag)>
//
// Cada operación genera un nonce aleatorio de 12 bytes desde crypto/rand y autentica
// además el contexto del campo (AAD: tabla, columna y user_id) para detectar alteraciones
// o intercambio de valores entre filas, columnas o usuarios.
//
// Los errores devueltos por este paquete nunca incluyen texto en claro, ciphertext ni
// material de llaves.
package crmcrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

const (
	// Version es la versión actual del formato de cifrado del CRM.
	Version = "v1"
	// Prefix identifica inequívocamente un valor cifrado con la versión actual.
	Prefix = "enc:" + Version + ":"
	// KeySize es el tamaño requerido para AES-256 (32 bytes).
	KeySize = 32
	// MaxKeyIDLength limita el identificador de llave en el encabezado del formato.
	MaxKeyIDLength = 32
)

var (
	// ErrCipherNotConfigured indica que se intentó cifrar/descifrar sin un Cipher válido.
	ErrCipherNotConfigured = errors.New("cifrado del CRM no configurado")
	// ErrInvalidFormat indica que el valor almacenado no cumple el formato versionado esperado.
	ErrInvalidFormat = errors.New("formato de dato cifrado del CRM inválido")
	// ErrUnknownKey indica que el key_id del valor no está presente en el anillo de llaves.
	ErrUnknownKey = errors.New("llave de cifrado del CRM desconocida")
	// ErrDecryptFailed indica fallo de autenticación o descifrado (llave errónea, dato alterado o AAD distinto).
	ErrDecryptFailed = errors.New("no se pudo descifrar el dato del CRM")
)

// Cipher cifra con la llave activa y descifra con cualquier llave cargada en el anillo.
type Cipher struct {
	activeKeyID string
	aeads       map[string]cipher.AEAD
	randReader  io.Reader
}

// New construye un Cipher a partir de un mapa key_id -> clave de 32 bytes y la llave activa.
func New(keys map[string][]byte, activeKeyID string) (*Cipher, error) {
	if len(keys) == 0 {
		return nil, errors.New("se requiere al menos una llave de cifrado para el CRM")
	}
	activeKeyID = strings.TrimSpace(activeKeyID)
	if activeKeyID == "" {
		if len(keys) == 1 {
			for id := range keys {
				activeKeyID = id
			}
		} else {
			return nil, errors.New("hay múltiples llaves CRM; especifica CRM_ENCRYPTION_ACTIVE_KEY_ID")
		}
	}

	aeads := make(map[string]cipher.AEAD, len(keys))
	for rawID, key := range keys {
		id := strings.TrimSpace(rawID)
		if !IsValidKeyID(id) {
			return nil, fmt.Errorf("identificador de llave CRM inválido (%q): usar 1..%d caracteres [a-zA-Z0-9_-]", rawID, MaxKeyIDLength)
		}
		if _, dup := aeads[id]; dup {
			return nil, fmt.Errorf("identificador de llave CRM duplicado: %q", id)
		}
		if len(key) != KeySize {
			return nil, fmt.Errorf("la llave CRM %q debe tener %d bytes", id, KeySize)
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, fmt.Errorf("no se pudo inicializar AES para llave CRM %q", id)
		}
		aead, err := cipher.NewGCM(block)
		if err != nil {
			return nil, fmt.Errorf("no se pudo inicializar GCM para llave CRM %q", id)
		}
		aeads[id] = aead
	}

	if _, ok := aeads[activeKeyID]; !ok {
		return nil, fmt.Errorf("CRM_ENCRYPTION_ACTIVE_KEY_ID=%q no existe en CRM_ENCRYPTION_KEYS", activeKeyID)
	}

	return &Cipher{
		activeKeyID: activeKeyID,
		aeads:       aeads,
		randReader:  rand.Reader,
	}, nil
}

// ParseKeyRing analiza CRM_ENCRYPTION_KEYS (lista "id:base64,id2:base64") y
// CRM_ENCRYPTION_ACTIVE_KEY_ID. Los mensajes de error nunca exponen el material de llave.
func ParseKeyRing(keysSpec, activeKeyID string) (*Cipher, error) {
	keysSpec = strings.TrimSpace(keysSpec)
	if keysSpec == "" {
		return nil, errors.New("CRM_ENCRYPTION_KEYS no está definido; genera una llave con: echo \"k1:$(openssl rand -base64 32)\"")
	}

	parts := strings.Split(keysSpec, ",")
	keys := make(map[string][]byte, len(parts))
	for i, part := range parts {
		entry := strings.TrimSpace(part)
		if entry == "" {
			return nil, fmt.Errorf("CRM_ENCRYPTION_KEYS contiene una entrada vacía en la posición %d", i+1)
		}
		id, encoded, ok := strings.Cut(entry, ":")
		if !ok {
			return nil, fmt.Errorf("CRM_ENCRYPTION_KEYS entrada %d inválida: debe tener el formato <key_id>:<base64>", i+1)
		}
		id = strings.TrimSpace(id)
		encoded = strings.TrimSpace(encoded)
		if !IsValidKeyID(id) {
			return nil, fmt.Errorf("CRM_ENCRYPTION_KEYS entrada %d: key_id inválido (usar 1..%d caracteres [a-zA-Z0-9_-])", i+1, MaxKeyIDLength)
		}
		if _, dup := keys[id]; dup {
			return nil, fmt.Errorf("CRM_ENCRYPTION_KEYS contiene key_id duplicado: %q", id)
		}
		if encoded == "" {
			return nil, fmt.Errorf("CRM_ENCRYPTION_KEYS llave %q vacía", id)
		}
		raw, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil || len(raw) != KeySize {
			return nil, fmt.Errorf("CRM_ENCRYPTION_KEYS llave %q debe contener %d bytes codificados en base64 estándar", id, KeySize)
		}
		keys[id] = raw
	}

	return New(keys, activeKeyID)
}

// GenerateKeyBase64 genera una clave aleatoria de 32 bytes en base64 estándar.
func GenerateKeyBase64() (string, error) {
	buf := make([]byte, KeySize)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("error generando llave aleatoria: %w", err)
	}
	return base64.StdEncoding.EncodeToString(buf), nil
}

// IsValidKeyID valida que keyID sea seguro para el formato "enc:v1:<key_id>:<payload>".
func IsValidKeyID(keyID string) bool {
	if len(keyID) == 0 || len(keyID) > MaxKeyIDLength {
		return false
	}
	for i := 0; i < len(keyID); i++ {
		c := keyID[i]
		isAlphaNum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		if !isAlphaNum && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

// FieldContext arma el AAD (Additional Authenticated Data) que ata un ciphertext
// a su tabla, columna y propietario (user_id).
func FieldContext(table, column string, userID int) []byte {
	return []byte("crm:" + Version + ":" + table + ":" + column + ":" + strconv.Itoa(userID))
}

// ActiveKeyID devuelve el identificador de la llave activa para nuevas escrituras.
func (c *Cipher) ActiveKeyID() string {
	if c == nil {
		return ""
	}
	return c.activeKeyID
}

// HasKey indica si el anillo contiene una llave para el keyID indicado.
func (c *Cipher) HasKey(keyID string) bool {
	if c == nil {
		return false
	}
	_, ok := c.aeads[keyID]
	return ok
}

// KeyIDs devuelve los identificadores cargados (ordenados), sin exponer material secreto.
func (c *Cipher) KeyIDs() []string {
	if c == nil {
		return nil
	}
	ids := make([]string, 0, len(c.aeads))
	for id := range c.aeads {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// ParseEnvelope inspecciona si value tiene el formato estructural "enc:v1:<key_id>:<payload>".
// No autentica el contenido; usar Decrypt para validar integridad.
func ParseEnvelope(value string) (keyID string, payload string, ok bool) {
	rest, found := strings.CutPrefix(value, Prefix)
	if !found {
		return "", "", false
	}
	id, b64, found := strings.Cut(rest, ":")
	if !found || !IsValidKeyID(id) || b64 == "" || strings.ContainsRune(b64, ':') {
		return "", "", false
	}
	return id, b64, true
}

// IsEncrypted indica si value tiene la estructura del formato versionado actual.
func IsEncrypted(value string) bool {
	_, _, ok := ParseEnvelope(value)
	return ok
}

// Encrypt cifra plaintext con la llave activa y AAD opcional.
func (c *Cipher) Encrypt(aad []byte, plaintext string) (string, error) {
	if c == nil {
		return "", ErrCipherNotConfigured
	}
	aead, ok := c.aeads[c.activeKeyID]
	if !ok {
		return "", ErrCipherNotConfigured
	}
	reader := c.randReader
	if reader == nil {
		reader = rand.Reader
	}

	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(reader, nonce); err != nil {
		return "", errors.New("no se pudo generar entropía para cifrar el dato del CRM")
	}

	sealed := aead.Seal(nonce, nonce, []byte(plaintext), aad)
	encoded := base64.RawURLEncoding.EncodeToString(sealed)
	return Prefix + c.activeKeyID + ":" + encoded, nil
}

// Decrypt descifra y autentica un valor en formato versionado. Nunca hace fallback a texto en claro.
func (c *Cipher) Decrypt(aad []byte, value string) (string, error) {
	if c == nil {
		return "", ErrCipherNotConfigured
	}
	keyID, b64, ok := ParseEnvelope(value)
	if !ok {
		return "", ErrInvalidFormat
	}
	aead, ok := c.aeads[keyID]
	if !ok {
		return "", fmt.Errorf("%w: key_id=%s", ErrUnknownKey, keyID)
	}
	raw, err := base64.RawURLEncoding.DecodeString(b64)
	if err != nil {
		return "", ErrInvalidFormat
	}
	nonceSize := aead.NonceSize()
	if len(raw) < nonceSize+aead.Overhead() {
		return "", ErrInvalidFormat
	}
	plain, err := aead.Open(nil, raw[:nonceSize], raw[nonceSize:], aad)
	if err != nil {
		return "", ErrDecryptFailed
	}
	return string(plain), nil
}

// EncryptOptional conserva cadenas vacías como "" y cifra cualquier valor no vacío.
func (c *Cipher) EncryptOptional(aad []byte, plaintext string) (string, error) {
	if c == nil {
		return "", ErrCipherNotConfigured
	}
	if plaintext == "" {
		return "", nil
	}
	return c.Encrypt(aad, plaintext)
}

// DecryptOptional devuelve "" para cadenas vacías y exige cifrado válido para cualquier otro valor.
func (c *Cipher) DecryptOptional(aad []byte, value string) (string, error) {
	if c == nil {
		return "", ErrCipherNotConfigured
	}
	if value == "" {
		return "", nil
	}
	return c.Decrypt(aad, value)
}
