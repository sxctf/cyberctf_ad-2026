package sign

import (
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"math/big"
)

var curve = elliptic.P256()

type PublicKey struct {
	X, Y *big.Int
}

type PrivateKey struct {
	D *big.Int
	PublicKey
}

type Signature struct {
	R, S *big.Int
}

type NonceSource interface {
	Nonce(d, z *big.Int, meta string) (*big.Int, error)
}

func GenerateKey() (*PrivateKey, error) {
	dBytes, x, y, err := elliptic.GenerateKey(curve, rand.Reader)
	if err != nil {
		return nil, err
	}
	return &PrivateKey{
		D:         new(big.Int).SetBytes(dBytes),
		PublicKey: PublicKey{X: x, Y: y},
	}, nil
}

func HashToInt(hash []byte) *big.Int {
	n := curve.Params().N
	orderBits := n.BitLen()
	orderBytes := (orderBits + 7) / 8
	if len(hash) > orderBytes {
		hash = hash[:orderBytes]
	}
	z := new(big.Int).SetBytes(hash)
	if excess := len(hash)*8 - orderBits; excess > 0 {
		z.Rsh(z, uint(excess))
	}
	return z
}

func (priv *PrivateKey) Sign(hash []byte, meta string, ns NonceSource) (Signature, error) {
	n := curve.Params().N
	z := HashToInt(hash)
	for {
		k, err := ns.Nonce(priv.D, z, meta)
		if err != nil {
			return Signature{}, err
		}
		k = new(big.Int).Mod(k, n)
		if k.Sign() == 0 {
			continue
		}
		rx, _ := curve.ScalarBaseMult(k.Bytes())
		r := new(big.Int).Mod(rx, n)
		if r.Sign() == 0 {
			continue
		}
		kInv := new(big.Int).ModInverse(k, n)
		if kInv == nil {
			continue
		}
		s := new(big.Int).Mul(r, priv.D)
		s.Add(s, z)
		s.Mul(s, kInv)
		s.Mod(s, n)
		if s.Sign() == 0 {
			continue
		}
		return Signature{R: r, S: s}, nil
	}
}

func (pub *PublicKey) Verify(hash []byte, sig Signature) bool {
	n := curve.Params().N
	if sig.R == nil || sig.S == nil {
		return false
	}
	if sig.R.Sign() <= 0 || sig.S.Sign() <= 0 || sig.R.Cmp(n) >= 0 || sig.S.Cmp(n) >= 0 {
		return false
	}
	z := HashToInt(hash)
	w := new(big.Int).ModInverse(sig.S, n)
	if w == nil {
		return false
	}
	u1 := new(big.Int).Mul(z, w)
	u1.Mod(u1, n)
	u2 := new(big.Int).Mul(sig.R, w)
	u2.Mod(u2, n)
	x1, y1 := curve.ScalarBaseMult(u1.Bytes())
	x2, y2 := curve.ScalarMult(pub.X, pub.Y, u2.Bytes())
	x, _ := curve.Add(x1, y1, x2, y2)
	if x.Sign() == 0 {
		return false
	}
	x.Mod(x, n)
	return x.Cmp(sig.R) == 0
}

func RecoverPrivateKey(r, s1, s2, z1, z2 *big.Int) *big.Int {
	n := curve.Params().N
	sDiff := new(big.Int).Sub(s1, s2)
	sDiff.Mod(sDiff, n)
	sInv := new(big.Int).ModInverse(sDiff, n)
	if sInv == nil {
		return nil
	}
	zDiff := new(big.Int).Sub(z1, z2)
	zDiff.Mod(zDiff, n)
	k := new(big.Int).Mul(zDiff, sInv)
	k.Mod(k, n)

	rInv := new(big.Int).ModInverse(r, n)
	if rInv == nil {
		return nil
	}
	num := new(big.Int).Mul(s1, k)
	num.Sub(num, z1)
	num.Mod(num, n)
	d := new(big.Int).Mul(num, rInv)
	d.Mod(d, n)
	return d
}

func PrivFromD(d *big.Int) *PrivateKey {
	x, y := curve.ScalarBaseMult(d.Bytes())
	return &PrivateKey{D: d, PublicKey: PublicKey{X: x, Y: y}}
}

type BuggyNonceSource struct {
	Secret []byte
}

func (b BuggyNonceSource) Nonce(_, _ *big.Int, meta string) (*big.Int, error) {
	h := sha256.Sum256(append([]byte(meta), b.Secret...))
	return new(big.Int).SetBytes(h[:]), nil
}

type SecureNonceSource struct{}

func (SecureNonceSource) Nonce(_, _ *big.Int, _ string) (*big.Int, error) {
	n := curve.Params().N
	k, err := rand.Int(rand.Reader, new(big.Int).Sub(n, big.NewInt(1)))
	if err != nil {
		return nil, err
	}
	return k.Add(k, big.NewInt(1)), nil
}

type sigJSON struct {
	R string `json:"r"`
	S string `json:"s"`
}

func (s Signature) MarshalJSON() ([]byte, error) {
	return json.Marshal(sigJSON{R: s.R.String(), S: s.S.String()})
}

func (s *Signature) UnmarshalJSON(b []byte) error {
	var j sigJSON
	if err := json.Unmarshal(b, &j); err != nil {
		return err
	}
	s.R, _ = new(big.Int).SetString(j.R, 10)
	s.S, _ = new(big.Int).SetString(j.S, 10)
	return nil
}

type pubJSON struct {
	X string `json:"x"`
	Y string `json:"y"`
}

func (p PublicKey) MarshalJSON() ([]byte, error) {
	return json.Marshal(pubJSON{X: p.X.String(), Y: p.Y.String()})
}

func (p *PublicKey) UnmarshalJSON(b []byte) error {
	var j pubJSON
	if err := json.Unmarshal(b, &j); err != nil {
		return err
	}
	p.X, _ = new(big.Int).SetString(j.X, 10)
	p.Y, _ = new(big.Int).SetString(j.Y, 10)
	return nil
}
