package tz

import "time"

var MSK = time.FixedZone("UTC+3", 3*60*60)

const Minute = "2006-01-02T15:04"

func FmtMinute(t time.Time) string { return t.In(MSK).Format(Minute) }

func FmtRFC3339(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(MSK).Format(time.RFC3339)
}
