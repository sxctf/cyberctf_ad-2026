package page

const (
	DefaultLimit = 50
	MaxLimit     = 100
	MaxOffset    = 10_000
)

func Clamp(limit, offset int32) (int64, int64) {
	l := int64(limit)
	if l <= 0 {
		l = DefaultLimit
	}
	if l > MaxLimit {
		l = MaxLimit
	}
	o := int64(offset)
	if o < 0 {
		o = 0
	}
	if o > MaxOffset {
		o = MaxOffset
	}
	return l, o
}
