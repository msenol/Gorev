// Package secret seals a secret so that a database can hold it without showing it.
// The key which seals is kept in a file which only its owner can read, outside the
// database: a database which is copied or committed alone gives no secret away
package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/msenol/gorev/internal/atomicfile"
	"github.com/msenol/gorev/internal/homedir"
)

const (
	// EnvKeyFile names another file for the key, for a server which keeps its
	// data outside the home directory: in a container, where nothing under the
	// home directory outlives the container
	EnvKeyFile = "GOREV_SECRET_KEY_FILE"
	// keyLength is the length of the key which seals, in bytes: AES-256
	keyLength = 32
	// nonceLength is the length of the nonce of every sealing, in bytes: the standard
	// one of AES-GCM
	nonceLength = 12
	// prefix tells a sealed value from one in clear. The digit is the version of the form
	prefix = "v1:"
	// keyFile is the name of the file which holds the key, in the directory of the daemon
	keyFile = "ai.key"
)

// Key seals secrets and opens what it sealed
type Key struct {
	key []byte
}

// DefaultPath is where the key lives: ai.key, in the directory of the daemon under
// the home directory of the user, or in the file GOREV_SECRET_KEY_FILE names
func DefaultPath() string {
	if named := os.Getenv(EnvKeyFile); named != "" {
		return named
	}
	return filepath.Join(homedir.DaemonDir(), keyFile)
}

// Load reads the key at path. No file there is an error which wraps os.ErrNotExist:
// opening a secret makes no key
func Load(path string) (*Key, error) {
	stored, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(stored) != keyLength {
		return nil, fmt.Errorf("key file %s holds %d bytes, not %d", path, len(stored), keyLength)
	}
	return &Key{key: stored}, nil
}

// LoadOrCreate reads the key at path, and makes it when no file is there: keyLength
// random bytes, in a file which only its owner can read. Of two processes which
// make the key at once the file of the first is kept, and the other reads it
func LoadOrCreate(path string) (*Key, error) {
	key, err := Load(path)
	if !errors.Is(err, os.ErrNotExist) {
		return key, err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, fmt.Errorf("directory of the key file %s: %w", path, err)
	}
	made := make([]byte, keyLength)
	if _, err := rand.Read(made); err != nil {
		return nil, fmt.Errorf("key for %s: %w", path, err)
	}
	if err := atomicfile.CreateExclusive(path, made, 0600); err != nil {
		if errors.Is(err, os.ErrExist) {
			// Another process made the key a moment ago
			return Load(path)
		}
		return nil, fmt.Errorf("key file %s: %w", path, err)
	}
	return &Key{key: made}, nil
}

// Sealed says whether a value is one which Seal gave
func Sealed(value string) bool {
	return len(value) > len(prefix) && value[:len(prefix)] == prefix
}

// Seal gives secret sealed with the key: the prefix, then a random nonce and the
// secret encrypted with AES-256-GCM, in base64. The same secret is sealed
// differently every time
func (k *Key) Seal(secret string) (string, error) {
	gcm, err := k.gcm()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, nonceLength)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("nonce: %w", err)
	}
	sealed := gcm.Seal(nonce, nonce, []byte(secret), nil)
	return prefix + base64.RawURLEncoding.EncodeToString(sealed), nil
}

// Open gives the secret which Seal gave for sealed. A value sealed with another
// key, or changed since, is refused
func (k *Key) Open(sealed string) (string, error) {
	if !Sealed(sealed) {
		return "", errors.New("not a sealed value")
	}
	data, err := base64.RawURLEncoding.DecodeString(sealed[len(prefix):])
	if err != nil || len(data) < nonceLength {
		return "", errors.New("a sealed value in a form this version does not know")
	}
	gcm, err := k.gcm()
	if err != nil {
		return "", err
	}
	plain, err := gcm.Open(nil, data[:nonceLength], data[nonceLength:], nil)
	if err != nil {
		return "", errors.New("sealed with another key, or changed since")
	}
	return string(plain), nil
}

// gcm is the cipher of the key: AES-256 in the mode GCM
func (k *Key) gcm() (cipher.AEAD, error) {
	block, err := aes.NewCipher(k.key)
	if err != nil {
		return nil, fmt.Errorf("key: %w", err)
	}
	return cipher.NewGCM(block)
}
