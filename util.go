package aria2c

import (
	"bufio"
	"regexp"
	"strconv"
	"strings"
)

func readEntryLine(r *bufio.Reader) (line string, err error) {
	data := []byte{}
	for {
		b, e := r.ReadByte()
		if e != nil {
			err = e
			return
		}
		if b == '\n' || b == '\r' {
			line = string(data)
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			return
		} else {
			data = append(data, b)
		}
	}
}

var xyReg = regexp.MustCompile(`(\d+)B/(\d+)B`)

func parseTime(tm string) int64 {
	s := ""
	m := ""
	h := ""
	unit := ' '
	for i := len(tm) - 1; i >= 0; i-- {
		v := tm[i]
		switch v {
		case 's':
			unit = 's'
			continue
		case 'm':
			unit = 'm'
			continue
		case 'h':
			unit = 'h'
			continue
		}
		switch unit {
		case 's':
			s = string(v) + s
		case 'm':
			m = string(v) + m
		case 'h':
			h = string(v) + h
		}
	}
	if s == "" {
		s = "0"
	}
	if m == "" {
		m = "0"
	}
	if h == "" {
		h = "0"
	}
	is, _ := strconv.ParseInt(s, 0, 63)
	im, _ := strconv.ParseInt(m, 0, 63)
	ih, _ := strconv.ParseInt(h, 0, 63)
	return is + im*60 + ih*3600
}

func parseProcess(s string, sink ProcessSink) (success bool) {
	if s == "(OK):download completed." {
		success = true
		return
	}

	if !strings.HasPrefix(s, "[") || !strings.HasSuffix(s, "]") {
		return
	}

	s = s[1 : len(s)-1]
	splits := strings.Split(s, " ")
	if len(splits) < 2 {
		return
	}

	xy := xyReg.FindStringSubmatch(splits[1])
	if len(xy) != 3 {
		return
	}

	size := int64(-1)
	downed := int64(-1)
	speed := int64(-1)
	eta := int64(-1)

	downed, err := strconv.ParseInt(xy[1], 0, 63)
	if err != nil {
		return
	}
	size, err = strconv.ParseInt(xy[2], 0, 63)
	if err != nil {
		return
	}
	if downed == 0 && size == 0 {
		return
	}

	defer func() {
		if sink != nil {
			sink(size, downed, speed, eta)
		}
	}()

	if len(splits) < 3 {
		return
	}

	for _, v := range splits[2:] {
		if strings.HasPrefix(v, "DL:") {
			speed, _ = strconv.ParseInt(v[3:len(v)-1], 0, 63)
		} else if strings.HasPrefix(v, "ETA:") {
			eta = parseTime(v[4:])
		}
	}
	return
}
