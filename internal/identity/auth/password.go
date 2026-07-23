package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"

	"github.com/a-aleesshin/gophermart/internal/identity"
)

// Ошибки разбора сохранённого хеша пароля.
var (
	ErrHashMalformed = errors.New("некорректный формат хеша пароля")
	ErrHashVersion   = errors.New("неподдерживаемая версия argon2")
	ErrHashAlgorithm = errors.New("неподдерживаемый алгоритм хеша")
)

// Argon2idParams — параметры argon2id; кодируются в PHC-строку вместе
// с хешем, поэтому их смена не ломает уже сохранённые пароли.
type Argon2idParams struct {
	Memory      uint32 // KiB
	Iterations  uint32
	Parallelism uint8
	SaltLength  uint32
	KeyLength   uint32
}

// DefaultArgon2idParams — рекомендованные параметры: 64 MiB, 3 итерации.
func DefaultArgon2idParams() Argon2idParams {
	return Argon2idParams{
		Memory:      64 * 1024,
		Iterations:  3,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	}
}

// Hasher хеширует и проверяет пароли алгоритмом argon2id.
type Hasher struct {
	params Argon2idParams
}

// NewHasher собирает хешер с заданными параметрами argon2id.
func NewHasher(params Argon2idParams) Hasher {
	return Hasher{params: params}
}

// Hash хеширует пароль со случайной солью и возвращает PHC-строку вида
// $argon2id$v=19$m=...,t=...,p=...$salt$key.
func (h Hasher) Hash(password string) (identity.PasswordHash, error) {
	salt := make([]byte, h.params.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return identity.PasswordHash{}, fmt.Errorf("генерация соли: %w", err)
	}

	key := argon2.IDKey(
		[]byte(password), salt,
		h.params.Iterations, h.params.Memory, h.params.Parallelism, h.params.KeyLength,
	)

	encoded := fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		h.params.Memory, h.params.Iterations, h.params.Parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	)

	return identity.NewPasswordHash(encoded)
}

// Verify сверяет пароль с сохранённым хешем за константное время; параметры
// argon2id берутся из самой PHC-строки.
func (h Hasher) Verify(password string, hash identity.PasswordHash) (bool, error) {
	params, salt, key, err := decodeHash(hash.String())
	if err != nil {
		return false, err
	}

	candidate := argon2.IDKey(
		[]byte(password), salt,
		params.Iterations, params.Memory, params.Parallelism, params.KeyLength,
	)

	return subtle.ConstantTimeCompare(candidate, key) == 1, nil
}

func decodeHash(encoded string) (Argon2idParams, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")

	if len(parts) != 6 || parts[0] != "" {
		return Argon2idParams{}, nil, nil, ErrHashMalformed
	}
	if parts[1] != "argon2id" {
		return Argon2idParams{}, nil, nil, ErrHashAlgorithm
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return Argon2idParams{}, nil, nil, ErrHashMalformed
	}
	if version != argon2.Version {
		return Argon2idParams{}, nil, nil, ErrHashVersion
	}

	var p Argon2idParams
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.Memory, &p.Iterations, &p.Parallelism); err != nil {
		return Argon2idParams{}, nil, nil, ErrHashMalformed
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return Argon2idParams{}, nil, nil, ErrHashMalformed
	}
	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return Argon2idParams{}, nil, nil, ErrHashMalformed
	}

	p.SaltLength = uint32(len(salt))
	p.KeyLength = uint32(len(key))

	return p, salt, key, nil
}
