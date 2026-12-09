package ids

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
)

func New() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("ids: crypto/rand failed: " + err.Error())
	}
	return hex.EncodeToString(b[:])
}

var re = regexp.MustCompile(`^[0-9a-f]{32}$`)

func Valid(id string) bool { return re.MatchString(id) }
