package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	argonAlgorithm = "argon2id"
	saltSize       = 16
)

// Params controls Argon2id cost. Tests inject low values.
type Params struct {
	Time    uint32
	Memory  uint32
	Threads uint8
	KeyLen  uint32
}

// DefaultParams returns production-oriented Argon2id parameters.
// Exact product costs are not locked in docs; these are engineering defaults.
func DefaultParams() Params {
	return Params{
		Time:    3,
		Memory:  64 * 1024,
		Threads: 2,
		KeyLen:  32,
	}
}

// TestParams returns fast parameters for unit tests.
func TestParams() Params {
	return Params{
		Time:    1,
		Memory:  8 * 1024,
		Threads: 1,
		KeyLen:  32,
	}
}

// maxConcurrentHashes bounds simultaneous Argon2id computations. Each one
// allocates Params.Memory KiB (64 MiB by default), so unbounded parallel
// logins/registrations would multiply that across the heap.
const maxConcurrentHashes = 4

// Hasher hashes and verifies passwords with Argon2id.
type Hasher struct {
	params Params
	slots  chan struct{}
}

func (h *Hasher) acquire() func() {
	if h.slots == nil {
		return func() {}
	}
	h.slots <- struct{}{}
	return func() { <-h.slots }
}

// Argon2 allocates Params.Memory per call and drops it immediately. The Go
// runtime keeps those pages (RSS stays high while idle) until a later GC cycle
// lowers the heap goal, which can take minutes. After a quiet period following
// the last large hash, return the memory to the OS explicitly.
const (
	releaseThresholdKiB = 16 * 1024
	releaseQuietPeriod  = 5 * time.Second
)

var (
	lastLargeHash  atomic.Int64
	releasePending atomic.Bool
)

func scheduleMemoryRelease(memoryKiB uint32) {
	if memoryKiB < releaseThresholdKiB {
		return
	}
	lastLargeHash.Store(time.Now().UnixNano())
	if !releasePending.CompareAndSwap(false, true) {
		return
	}
	go func() {
		for {
			time.Sleep(releaseQuietPeriod)
			if time.Since(time.Unix(0, lastLargeHash.Load())) >= releaseQuietPeriod {
				break
			}
		}
		releasePending.Store(false)
		debug.FreeOSMemory()
	}()
}

// NewHasher constructs a Hasher.
func NewHasher(params Params) (*Hasher, error) {
	if params.Time == 0 || params.Memory == 0 || params.Threads == 0 || params.KeyLen == 0 {
		return nil, fmt.Errorf("password hasher params must be positive")
	}
	return &Hasher{params: params, slots: make(chan struct{}, maxConcurrentHashes)}, nil
}

// Hash returns an encoded Argon2id password hash. Plaintext is never retained.
func (h *Hasher) Hash(password string) (string, error) {
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}
	release := h.acquire()
	hash := argon2.IDKey([]byte(password), salt, h.params.Time, h.params.Memory, h.params.Threads, h.params.KeyLen)
	release()
	scheduleMemoryRelease(h.params.Memory)
	return encodeHash(h.params, salt, hash), nil
}

// Verify compares password against an encoded hash using constant-time compare.
func (h *Hasher) Verify(encodedHash, password string) (bool, error) {
	params, salt, hash, err := decodeHash(encodedHash)
	if err != nil {
		return false, err
	}
	release := h.acquire()
	other := argon2.IDKey([]byte(password), salt, params.Time, params.Memory, params.Threads, params.KeyLen)
	release()
	scheduleMemoryRelease(params.Memory)
	if subtle.ConstantTimeCompare(hash, other) == 1 {
		return true, nil
	}
	return false, nil
}

func encodeHash(p Params, salt, hash []byte) string {
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)
	return fmt.Sprintf("$%s$v=19$m=%d,t=%d,p=%d$%s$%s",
		argonAlgorithm, p.Memory, p.Time, p.Threads, b64Salt, b64Hash)
}

func decodeHash(encoded string) (Params, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != argonAlgorithm {
		return Params{}, nil, nil, errors.New("invalid password hash encoding")
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != 19 {
		return Params{}, nil, nil, errors.New("unsupported argon2 version")
	}
	var p Params
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.Memory, &p.Time, &p.Threads); err != nil {
		return Params{}, nil, nil, errors.New("invalid argon2 params")
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return Params{}, nil, nil, errors.New("invalid salt encoding")
	}
	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return Params{}, nil, nil, errors.New("invalid hash encoding")
	}
	p.KeyLen = uint32(len(hash))
	if p.KeyLen == 0 {
		return Params{}, nil, nil, errors.New("empty password hash")
	}
	return p, salt, hash, nil
}

// DummyHash is a valid encoded hash used to equalize timing when a user is missing.
// Verify cost depends only on the encoded params, not on the stored digest, so
// a random salt/digest with the hasher's params gives identical timing without
// running Argon2 (which would allocate Params.Memory at process start).
func DummyHash(h *Hasher) string {
	salt := make([]byte, saltSize)
	digest := make([]byte, h.params.KeyLen)
	if _, err := rand.Read(salt); err != nil {
		return "$argon2id$v=19$m=8192,t=1,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	}
	if _, err := rand.Read(digest); err != nil {
		return "$argon2id$v=19$m=8192,t=1,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	}
	return encodeHash(h.params, salt, digest)
}
