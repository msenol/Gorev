package secret

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// storedKey gives the key of a file as the file holds it
func storedKey(t *testing.T, path string) []byte {
	t.Helper()
	stored, err := os.ReadFile(path)
	require.NoError(t, err)
	return stored
}

func TestSealAndOpen(t *testing.T) {
	key := &Key{key: make([]byte, keyLength)}
	for _, plain := range []string{"sk-or-v1-0123456789abcdef", "", "anahtar üıişöç", "a key long enough to need more than one block of the cipher: 0123456789012345678901234567890123456789"} {
		sealed, err := key.Seal(plain)
		require.NoError(t, err)
		opened, err := key.Open(sealed)
		require.NoError(t, err)
		assert.Equal(t, plain, opened)
		if plain != "" {
			assert.NotContains(t, sealed, plain, "the sealed value does not hold the secret")
		}
	}
}

// TestTheSameSecretIsSealedDifferentlyEveryTime pins the nonce: two sealings of
// one secret give two values, so that two equal secrets cannot be told apart in
// the database
func TestTheSameSecretIsSealedDifferentlyEveryTime(t *testing.T) {
	key := &Key{key: make([]byte, keyLength)}
	first, err := key.Seal("sk-or-v1-the-same")
	require.NoError(t, err)
	second, err := key.Seal("sk-or-v1-the-same")
	require.NoError(t, err)

	assert.NotEqual(t, first, second)
	for _, sealed := range []string{first, second} {
		opened, err := key.Open(sealed)
		require.NoError(t, err)
		assert.Equal(t, "sk-or-v1-the-same", opened)
	}
}

// TestOpenRefusesWhatAnotherKeySealed pins that the key file is what protects a
// database which is copied alone: without the key which sealed, there is no secret
func TestOpenRefusesWhatAnotherKeySealed(t *testing.T) {
	// The key file of this machine, and the one of the machine the database is copied to
	path := filepath.Join(t.TempDir(), "ai.key")
	otherPath := filepath.Join(t.TempDir(), "ai.key")
	sealing, err := LoadOrCreate(path)
	require.NoError(t, err)
	sealed, err := sealing.Seal("sk-or-v1-mine")
	require.NoError(t, err)

	// Without the key which sealed, there is no secret; a key made there is another one
	_, err = Load(otherPath)
	require.ErrorIs(t, err, os.ErrNotExist, "the key is not in the database")
	other, err := LoadOrCreate(otherPath)
	require.NoError(t, err)

	_, err = other.Open(sealed)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "sealed with another key")
}

// TestOpenRefusesWhatWasNotSealed pins that only a value which Seal gave is opened
func TestOpenRefusesWhatWasNotSealed(t *testing.T) {
	key := &Key{key: make([]byte, keyLength)}
	sealed, err := key.Seal("sk-or-v1-mine")
	require.NoError(t, err)
	// The first byte of the nonce is turned around
	data, err := base64.RawURLEncoding.DecodeString(sealed[len(prefix):])
	require.NoError(t, err)
	data[0] ^= 0xff
	changed := prefix + base64.RawURLEncoding.EncodeToString(data)

	for name, value := range map[string]string{
		"nothing":              "",
		"a value in clear":     "sk-or-v1-mine",
		"the prefix alone":     "v1:",
		"not base64":           "v1:not base64",
		"shorter than a nonce": "v1:AAAA",
		"changed since":        changed,
	} {
		t.Run(name, func(t *testing.T) {
			opened, err := key.Open(value)
			require.Error(t, err)
			assert.Empty(t, opened)
		})
	}
}

func TestSealed(t *testing.T) {
	key := &Key{key: make([]byte, keyLength)}
	sealed, err := key.Seal("sk-or-v1-mine")
	require.NoError(t, err)

	assert.True(t, Sealed(sealed))
	for _, value := range []string{"", "sk-or-v1-mine", "v1:", "xv1:abc", "clear v1:abc"} {
		assert.False(t, Sealed(value), "%q", value)
	}
}

// TestDefaultPath pins where the key lives: in the directory of the daemon under
// the home directory, under /tmp when the home directory is not known, or in the
// file the environment names
func TestDefaultPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	assert.Equal(t, filepath.Join(home, ".gorev-daemon", "ai.key"), DefaultPath())

	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	assert.Equal(t, filepath.Join("/tmp", ".gorev-daemon", keyFile), DefaultPath())

	t.Setenv(EnvKeyFile, filepath.Join(home, "data", "ai.key"))
	assert.Equal(t, filepath.Join(home, "data", "ai.key"), DefaultPath(), "a container keeps its key where its data is")
}

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ai.key")

	_, err := Load(path)
	require.ErrorIs(t, err, os.ErrNotExist, "opening a secret makes no key")
	assert.NoFileExists(t, path)

	for _, size := range []int{0, keyLength - 1, keyLength + 1} {
		require.NoError(t, os.WriteFile(path, make([]byte, size), 0600))
		_, err := Load(path)
		require.Error(t, err)
		assert.Contains(t, err.Error(), path)
		assert.Contains(t, err.Error(), "bytes, not 32")
	}

	_, err = Load(t.TempDir())
	require.Error(t, err)
}

// TestLoadOrCreateMakesTheKeyOnce pins that the key is made where it is not, in a
// file which only its owner can read, and that a key which is there is read and
// left as it is
func TestLoadOrCreateMakesTheKeyOnce(t *testing.T) {
	// The directory of the daemon is not there yet: it is made with the key
	path := filepath.Join(t.TempDir(), ".gorev-daemon", "ai.key")

	key, err := LoadOrCreate(path)
	require.NoError(t, err)
	stored := storedKey(t, path)
	assert.Equal(t, stored, key.key, "the key in memory is the key of the file")
	assert.Len(t, stored, keyLength)

	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0600), info.Mode().Perm(), "only the owner reads the key")
		dir, err := os.Stat(filepath.Dir(path))
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0700), dir.Mode().Perm(), "only the owner lists the directory")
	}

	again, err := LoadOrCreate(path)
	require.NoError(t, err)
	assert.Equal(t, stored, again.key, "a key which is there is not made again")
	assert.Equal(t, stored, storedKey(t, path))
}

// TestLoadOrCreateGivesOneKeyToManyProcesses pins the claim among processes,
// here goroutines, which make the key at once: one file, and every one of them
// holds the key of that file
func TestLoadOrCreateGivesOneKeyToManyProcesses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ai.key")
	const processes = 16

	keys := make(chan []byte, processes)
	start := make(chan struct{})
	for process := 0; process < processes; process++ {
		go func() {
			<-start
			key, err := LoadOrCreate(path)
			if err == nil {
				keys <- key.key
			} else {
				keys <- nil
			}
		}()
	}
	close(start)

	var held [][]byte
	for process := 0; process < processes; process++ {
		held = append(held, <-keys)
	}
	stored := storedKey(t, path)
	assert.Len(t, stored, keyLength)
	for _, key := range held {
		assert.Equal(t, stored, key)
	}
}

// TestLoadOrCreateNamesAFileWhichCannotBeMade pins that a key cannot be made
// under a path which is a file already, and that the error names the path
func TestLoadOrCreateNamesAFileWhichCannotBeMade(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "not-a-directory")
	require.NoError(t, os.WriteFile(blocker, []byte("a file, not the directory of the key"), 0600))
	path := filepath.Join(blocker, "ai.key")

	_, err := LoadOrCreate(path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), path)
}
