// Copyright (c) 2024 KantaHasegawa
// https://github.com/KantaHasegawa/multi_format_time/blob/main/LICENSE
package types

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type MultiFormatTime struct {
	time.Time
	Format string
}

const DEFAULT_FORMAT = time.RFC3339

var formats = []string{
	time.Layout,
	time.ANSIC,
	time.RubyDate,
	time.UnixDate,
	time.RFC822Z,
	time.RFC822,
	time.RFC850,
	time.RFC1123Z,
	time.RFC1123,
	time.RFC3339,
	time.RFC3339Nano,
	time.Kitchen,
	time.StampNano,
	time.StampMicro,
	time.StampMilli,
	time.Stamp,
	time.DateTime,
	time.DateOnly,
	time.TimeOnly,
	"2006-01-02T15:04:05.9999999Z",
	"2006-01-02T15:04:05.9999999",
	"2006-01-02T15:04:05.9999999+00:00",
}

func (mt *MultiFormatTime) UnmarshalJSON(b []byte) error {
	s := string(b)
	var err error
	var t time.Time
	for _, format := range formats {
		t, err = time.Parse(`"`+format+`"`, s)
		if err == nil {
			// RFC3339 and RFC3339Nano can be parsed with the same format, so we check if nanoseconds are included to determine which one to use
			if format == time.RFC3339 {
				if strings.Contains(s, ".") {
					t, err = time.Parse(`"`+time.RFC3339Nano+`"`, s)
					if err != nil {
						return fmt.Errorf("time.Parse(): %w", err)
					}
					format = time.RFC3339Nano
				}
			}
			mt.Time = t
			mt.Format = format
			return nil
		}
	}

	return fmt.Errorf("time.Parse(): %w", err)
}

func (mt MultiFormatTime) MarshalJSON() ([]byte, error) {
	if mt.Format != "" {
		return json.Marshal(mt.Time.Format(mt.Format))
	}
	return json.Marshal(mt.Time.Format(DEFAULT_FORMAT))
}
