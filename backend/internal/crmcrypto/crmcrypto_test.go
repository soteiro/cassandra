package crmcrypto

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func testKey(seed byte) string {
	b := bytes.Repeat([]byte{seed}, KeySize)
	return base64.StdEncoding.EncodeToString(b)
}

func TestEncryptDecryptRoundtripAndRandomness(t *testing.T) {
	c, err := ParseKeyRing("k1:"+testKey(0x11), "")
	if err != nil {
		t.Fatalf("ParseKeyRing: %v", err)
	}
	if c.ActiveKeyID() != "k1" {
		t.Fatalf("ActiveKeyID = %q, se esperaba k1", c.ActiveKeyID())
	}

	aad := FieldContext("persona", "nombre", 7)
	samples := []string{
		"Ada Lovelace",
		"áéíóú ñ 日本語 🔐",
		"",
		strings.Repeat("texto largo con saltos\n", 500),
	}

	for _, plain := range samples {
		enc1, err := c.Encrypt(aad, plain)
		if err != nil {
			t.Fatalf("Encrypt: %v", err)
		}
		enc2, err := c.Encrypt(aad, plain)
		if err != nil {
			t.Fatalf("Encrypt 2: %v", err)
		}
		if !strings.HasPrefix(enc1, "enc:v1:k1:") {
			t.Errorf("formato inesperado: %q", enc1)
		}
		if !IsEncrypted(enc1) {
			t.Errorf("IsEncrypted(%q) = false", enc1)
		}
		if enc1 == enc2 {
			t.Errorf("dos cifrados del mismo texto produjeron el mismo ciphertext (nonce no aleatorio)")
		}
		if plain != "" && strings.Contains(enc1, plain) {
			t.Errorf("el ciphertext contiene el texto en claro")
		}

		got, err := c.Decrypt(aad, enc1)
		if err != nil {
			t.Fatalf("Decrypt: %v", err)
		}
		if got != plain {
			t.Errorf("Decrypt = %q, se esperaba %q", got, plain)
		}
	}
}

func TestEncryptDecryptOptional(t *testing.T) {
	c, err := ParseKeyRing("k1:"+testKey(0x22), "k1")
	if err != nil {
		t.Fatal(err)
	}
	aad := FieldContext("persona", "alias", 1)

	got, err := c.EncryptOptional(aad, "")
	if err != nil || got != "" {
		t.Fatalf("EncryptOptional vacío = (%q, %v), se esperaba (\"\", nil)", got, err)
	}
	got, err = c.DecryptOptional(aad, "")
	if err != nil || got != "" {
		t.Fatalf("DecryptOptional vacío = (%q, %v), se esperaba (\"\", nil)", got, err)
	}

	enc, err := c.EncryptOptional(aad, "carlita")
	if err != nil || !IsEncrypted(enc) {
		t.Fatalf("EncryptOptional no vacío = (%q, %v)", enc, err)
	}
	plain, err := c.DecryptOptional(aad, enc)
	if err != nil || plain != "carlita" {
		t.Fatalf("DecryptOptional = (%q, %v), se esperaba carlita", plain, err)
	}

	// Texto en claro en BD no debe aceptarse nunca como fallback.
	if _, err := c.DecryptOptional(aad, "carlita"); !errors.Is(err, ErrInvalidFormat) {
		t.Errorf("DecryptOptional en texto en claro = %v, se esperaba ErrInvalidFormat", err)
	}
}

func TestTamperingWrongKeyAndWrongAADRejected(t *testing.T) {
	c1, err := ParseKeyRing("k1:"+testKey(0x31), "k1")
	if err != nil {
		t.Fatal(err)
	}
	aad := FieldContext("interacciones", "interaccion", 10)
	enc, err := c1.Encrypt(aad, "reunión confidencial")
	if err != nil {
		t.Fatal(err)
	}

	// 1. Alteración de un bit en el payload.
	keyID, b64, ok := ParseEnvelope(enc)
	if !ok {
		t.Fatal("ParseEnvelope falló")
	}
	raw, err := base64.RawURLEncoding.DecodeString(b64)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 0x01
	tampered := Prefix + keyID + ":" + base64.RawURLEncoding.EncodeToString(raw)
	if _, err := c1.Decrypt(aad, tampered); !errors.Is(err, ErrDecryptFailed) {
		t.Errorf("tampered tag: err = %v, se esperaba ErrDecryptFailed", err)
	}

	// 2. Alteración del nonce.
	raw2, _ := base64.RawURLEncoding.DecodeString(b64)
	raw2[0] ^= 0x80
	tamperedNonce := Prefix + keyID + ":" + base64.RawURLEncoding.EncodeToString(raw2)
	if _, err := c1.Decrypt(aad, tamperedNonce); !errors.Is(err, ErrDecryptFailed) {
		t.Errorf("tampered nonce: err = %v, se esperaba ErrDecryptFailed", err)
	}

	// 3. AAD de otro usuario / otra columna / otra tabla.
	for name, otherAAD := range map[string][]byte{
		"otro usuario": FieldContext("interacciones", "interaccion", 11),
		"otra columna": FieldContext("interacciones", "otro", 10),
		"otra tabla":   FieldContext("reflexiones", "interaccion", 10),
		"AAD vacío":    nil,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := c1.Decrypt(otherAAD, enc); !errors.Is(err, ErrDecryptFailed) {
				t.Errorf("%s: err = %v, se esperaba ErrDecryptFailed", name, err)
			}
		})
	}

	// 4. Mismo key_id pero material distinto.
	cWrong, err := ParseKeyRing("k1:"+testKey(0x99), "k1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cWrong.Decrypt(aad, enc); !errors.Is(err, ErrDecryptFailed) {
		t.Errorf("llave distinta con mismo id: err = %v, se esperaba ErrDecryptFailed", err)
	}

	// 5. key_id desconocido.
	cOtherID, err := ParseKeyRing("k2:"+testKey(0x31), "k2")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cOtherID.Decrypt(aad, enc); !errors.Is(err, ErrUnknownKey) {
		t.Errorf("key_id desconocido: err = %v, se esperaba ErrUnknownKey", err)
	}

	// 6. Texto en claro o formato corrupto.
	for _, bad := range []string{
		"texto en claro",
		"enc:v2:k1:abc",
		"enc:v1::abc",
		"enc:v1:k1:",
		"enc:v1:k1:no-es-base64!!!",
		"enc:v1:k1:AAAA", // demasiado corto
	} {
		if _, err := c1.Decrypt(aad, bad); err == nil {
			t.Errorf("Decrypt(%q) no devolvió error", bad)
		}
	}
}

func TestKeyRotationKeyRing(t *testing.T) {
	k1 := testKey(0x41)
	k2 := testKey(0x42)

	cOld, err := ParseKeyRing("k1:"+k1, "k1")
	if err != nil {
		t.Fatal(err)
	}
	aad := FieldContext("reflexiones", "reflexion", 5)
	oldEnc, err := cOld.Encrypt(aad, "reflexión histórica")
	if err != nil {
		t.Fatal(err)
	}

	// Anillo con k2 activa y k1 conservada para lectura de datos/respaldos previos.
	cRot, err := ParseKeyRing("k2:"+k2+",k1:"+k1, "k2")
	if err != nil {
		t.Fatal(err)
	}
	if cRot.ActiveKeyID() != "k2" {
		t.Fatalf("ActiveKeyID = %q, se esperaba k2", cRot.ActiveKeyID())
	}
	if got, err := cRot.Decrypt(aad, oldEnc); err != nil || got != "reflexión histórica" {
		t.Fatalf("descifrado con llave anterior = (%q, %v)", got, err)
	}

	newEnc, err := cRot.Encrypt(aad, "reflexión nueva")
	if err != nil {
		t.Fatal(err)
	}
	keyID, _, ok := ParseEnvelope(newEnc)
	if !ok || keyID != "k2" {
		t.Fatalf("nuevo ciphertext usa keyID=%q, se esperaba k2", keyID)
	}
	if got, err := cRot.Decrypt(aad, newEnc); err != nil || got != "reflexión nueva" {
		t.Fatalf("descifrado con llave nueva = (%q, %v)", got, err)
	}
}

func TestParseKeyRingValidationAndNoKeyLeak(t *testing.T) {
	secretShort := base64.StdEncoding.EncodeToString([]byte("secreto-muy-sensible"))
	secretBadB64 := "NO_ES_BASE64_SECRETO_XYZ!!!"

	cases := []struct {
		name      string
		spec      string
		active    string
		forbidden string
	}{
		{"vacío", "", "", ""},
		{"sin dos puntos", "solo-texto-secreto", "", "solo-texto-secreto"},
		{"key_id vacío", ":" + testKey(1), "", testKey(1)},
		{"key_id con caracteres inválidos", "k/1:" + testKey(1), "", testKey(1)},
		{"key_id muy largo", strings.Repeat("a", MaxKeyIDLength+1) + ":" + testKey(1), "", testKey(1)},
		{"entrada vacía por coma final", "k1:" + testKey(1) + ",", "", testKey(1)},
		{"duplicada", "k1:" + testKey(1) + ",k1:" + testKey(2), "k1", testKey(1)},
		{"llave corta", "k1:" + secretShort, "k1", secretShort},
		{"base64 inválido", "k1:" + secretBadB64, "k1", secretBadB64},
		{"múltiples llaves sin active", "k1:" + testKey(1) + ",k2:" + testKey(2), "", testKey(1)},
		{"active inexistente", "k1:" + testKey(1), "k9", testKey(1)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseKeyRing(tc.spec, tc.active)
			if err == nil {
				t.Fatalf("se esperaba error para %s", tc.name)
			}
			if tc.forbidden != "" && strings.Contains(err.Error(), tc.forbidden) {
				t.Errorf("el error filtró material secreto: %v", err)
			}
		})
	}
}

func TestNilCipherFailsClosed(t *testing.T) {
	var c *Cipher
	aad := FieldContext("persona", "nombre", 1)
	if _, err := c.Encrypt(aad, "Ana"); !errors.Is(err, ErrCipherNotConfigured) {
		t.Errorf("Encrypt nil = %v", err)
	}
	if _, err := c.Decrypt(aad, "enc:v1:k1:abc"); !errors.Is(err, ErrCipherNotConfigured) {
		t.Errorf("Decrypt nil = %v", err)
	}
	if _, err := c.EncryptOptional(aad, ""); !errors.Is(err, ErrCipherNotConfigured) {
		t.Errorf("EncryptOptional nil = %v", err)
	}
	if _, err := c.DecryptOptional(aad, ""); !errors.Is(err, ErrCipherNotConfigured) {
		t.Errorf("DecryptOptional nil = %v", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("sin entropía") }

func TestEntropyFailureNeverReturnsPlaintext(t *testing.T) {
	c, err := ParseKeyRing("k1:"+testKey(0x55), "k1")
	if err != nil {
		t.Fatal(err)
	}
	c.randReader = failingReader{}
	enc, err := c.Encrypt(FieldContext("persona", "nombre", 1), "dato secreto")
	if err == nil {
		t.Fatal("se esperaba error cuando falla la entropía")
	}
	if enc != "" || strings.Contains(err.Error(), "dato secreto") {
		t.Errorf("fallo de entropía filtró datos: enc=%q err=%v", enc, err)
	}
}

func TestGenerateKeyBase64(t *testing.T) {
	k1, err := GenerateKeyBase64()
	if err != nil {
		t.Fatal(err)
	}
	k2, err := GenerateKeyBase64()
	if err != nil {
		t.Fatal(err)
	}
	if k1 == k2 {
		t.Fatal("dos llaves generadas fueron iguales")
	}
	if _, err := ParseKeyRing("k1:"+k1, "k1"); err != nil {
		t.Fatalf("llave generada no es aceptada por ParseKeyRing: %v", err)
	}
}
