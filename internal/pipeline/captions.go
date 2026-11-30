package pipeline

import (
	"bufio"
	"bytes"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var tags = regexp.MustCompile(`<[^>]+>`)

func cleanText(s string) string {
	s = tags.ReplaceAllStringFunc(s, func(tag string) string {
		if strings.EqualFold(tag, "<unk>") {
			return tag
		}
		return ""
	})
	return strings.Join(strings.Fields(html.UnescapeString(s)), " ")
}
func timestamp(s string) (int64, error) {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	p := strings.Split(s, ":")
	if len(p) < 2 || len(p) > 3 {
		return 0, fmt.Errorf("invalid timestamp %q", s)
	}
	v := 0.0
	for _, part := range p {
		n, e := strconv.ParseFloat(part, 64)
		if e != nil || n < 0 || math.IsNaN(n) || math.IsInf(n, 0) {
			return 0, fmt.Errorf("invalid timestamp %q", s)
		}
		v = v*60 + n
	}
	return int64(v*1000 + 0.5), nil
}
func ParseTimed(b []byte, offset int64) ([]Segment, error) {
	scanner := bufio.NewScanner(bytes.NewReader(b))
	scanner.Buffer(make([]byte, 4096), 4<<20)
	var result []Segment
	var start, end int64
	var lines []string
	active := false
	flush := func() error {
		if !active {
			return nil
		}
		text := cleanText(strings.Join(lines, " "))
		if end < start || start+offset < 0 {
			return fmt.Errorf("invalid cue interval")
		}
		if text != "" {
			result = append(result, Segment{StartMS: start + offset, EndMS: end + offset, Text: text})
		}
		active = false
		lines = nil
		return nil
	}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "-->") {
			if e := flush(); e != nil {
				return nil, e
			}
			p := strings.SplitN(line, "-->", 2)
			var e error
			start, e = timestamp(p[0])
			if e != nil {
				return nil, e
			}
			fields := strings.Fields(p[1])
			if len(fields) == 0 {
				return nil, fmt.Errorf("missing cue end")
			}
			end, e = timestamp(fields[0])
			if e != nil {
				return nil, e
			}
			active = true
		} else if line == "" {
			if e := flush(); e != nil {
				return nil, e
			}
		} else if active {
			lines = append(lines, line)
		}
	}
	if e := scanner.Err(); e != nil {
		return nil, e
	}
	if e := flush(); e != nil {
		return nil, e
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("no timed cues found")
	}
	return result, nil
}
func ParseXML(b []byte) ([]Segment, error) {
	d := xml.NewDecoder(bytes.NewReader(b))
	var result []Segment
	for {
		tok, e := d.Token()
		if e != nil {
			if e == io.EOF {
				break
			}
			return nil, e
		}
		s, ok := tok.(xml.StartElement)
		if !ok || (s.Name.Local != "p" && s.Name.Local != "text") {
			continue
		}
		attrs := map[string]string{}
		for _, a := range s.Attr {
			attrs[a.Name.Local] = a.Value
		}
		var start, dur float64
		var err error
		if s.Name.Local == "p" {
			start, err = strconv.ParseFloat(attrs["t"], 64)
			if err != nil {
				return nil, err
			}
			if attrs["d"] != "" {
				dur, err = strconv.ParseFloat(attrs["d"], 64)
			}
		} else {
			start, err = strconv.ParseFloat(attrs["start"], 64)
			if err == nil {
				dur, err = strconv.ParseFloat(attrs["dur"], 64)
			}
			start *= 1000
			dur *= 1000
		}
		if err != nil {
			return nil, err
		}
		var text strings.Builder
		depth := 1
		for depth > 0 {
			t, e := d.Token()
			if e != nil {
				return nil, e
			}
			switch x := t.(type) {
			case xml.StartElement:
				depth++
			case xml.EndElement:
				depth--
			case xml.CharData:
				text.Write(x)
			}
		}
		v := cleanText(text.String())
		if v != "" {
			result = append(result, Segment{StartMS: int64(start), EndMS: int64(start + dur), Text: v})
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("empty caption track")
	}
	return result, nil
}
func normalize(segments []Segment, raw string) ([]Segment, error) {
	sort.SliceStable(segments, func(i, j int) bool { return segments[i].StartMS < segments[j].StartMS })
	result := make([]Segment, 0, len(segments))
	for _, s := range segments {
		if s.StartMS < 0 || s.EndMS < s.StartMS {
			return nil, fmt.Errorf("invalid segment timing")
		}
		s.Text = cleanText(s.Text)
		if s.Text == "" {
			continue
		}
		if len(result) > 0 {
			p := result[len(result)-1]
			if p.Text == s.Text && s.StartMS < p.EndMS {
				if s.EndMS > p.EndMS {
					result[len(result)-1].EndMS = s.EndMS
				}
				continue
			}
		}
		s.ID = fmt.Sprintf("seg-%05d", len(result)+1)
		s.RawRef = raw
		result = append(result, s)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("empty transcript")
	}
	return result, nil
}
