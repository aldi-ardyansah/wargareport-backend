package a2id

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"strings"

	"golang.org/x/crypto/argon2"
)

type HashConfig struct {
	threads uint8
	time    uint32
	memory  uint32
	keyLen  uint32
	saltLen uint32
}

func NewHashConfig(threads uint8, time, memory, keyLen, saltLen uint32) *HashConfig {
	return &HashConfig{
		threads: threads,
		time:    time,
		memory:  memory,
		keyLen:  keyLen,
		saltLen: saltLen,
	}
}

func NewRecommendedHashConfig() *HashConfig {
	return &HashConfig{
		threads: 1,
		time:    2,
		memory:  65536,
		keyLen:  32,
		saltLen: 16,
	}
}

func (h *HashConfig) GenHash(pwd string) string {
	salt := h.genSalt()
	hash := argon2.IDKey([]byte(pwd), salt, h.time, h.memory, h.threads, h.keyLen)

	base64Salt := base64.RawStdEncoding.EncodeToString(salt)
	base64Hash := base64.RawStdEncoding.EncodeToString(hash)

	// $argon2id$v=19$m=65536,t=3,p=4$<22-char-salt>$<43-char-hash>
	version := argon2.Version
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", version, h.memory, h.time, h.threads, base64Salt, base64Hash)
}

func (h *HashConfig) genSalt() []byte {
	salt := make([]byte, h.saltLen)
	rand.Read(salt)
	return salt
}

func (h *HashConfig) ComparePwd(hashedPwd string, password string) error {
	// ambil config
	// $argon2id$v=19$m=65536,t=3,p=4$<22-char-salt>$<43-char-hash>
	// fmt.Sscanf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s")

	slHash := strings.Split(hashedPwd, "$")
	if len(slHash) != 6 {
		return ErrInvalidFormat
	}
	if slHash[1] != "argon2id" {
		return ErrWrongAlgorithm
	}
	var v int
	fmt.Sscanf(slHash[2], "v=%d", &v)
	if v != argon2.Version {
		return ErrMismatchedVersion
	}
	if _, err := fmt.Sscanf(slHash[3], "m=%d,t=%d,p=%d", &h.memory, &h.time, &h.threads); err != nil {
		log.Println(err.Error())
		return ErrInvalidConfig
	}

	salt, err := base64.RawStdEncoding.DecodeString(slHash[4])
	if err != nil {
		return ErrInvalidEncoding
	}
	hash, err := base64.RawStdEncoding.DecodeString(slHash[5])
	if err != nil {
		return ErrInvalidEncoding
	}
	// h.saltLen = uint32(len(salt))
	// h.keyLen = uint32(len(hash))

	newPwdHash := argon2.IDKey([]byte(password), salt, h.time, h.memory, h.threads, uint32(len(hash)))
	if subtle.ConstantTimeCompare(hash, newPwdHash) == 0 {
		return ErrMismatchedHash
	}
	return nil
}

var ErrInvalidFormat = errors.New("invalid hash format")
var ErrWrongAlgorithm = errors.New("wrong algorithm used")
var ErrMismatchedVersion = errors.New("mismatched argon2id version")
var ErrInvalidConfig = errors.New("invalid config")
var ErrInvalidEncoding = errors.New("invalid encoding")
var ErrMismatchedHash = errors.New("mismatched hash")
