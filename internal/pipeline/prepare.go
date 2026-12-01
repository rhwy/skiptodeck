package pipeline

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const Instructions = `Rewrite faithfully, not as a summary. Keep important examples, qualifications, numbers and technical terms. Remove accidental filler and caption repetition; mark uncertain words rather than guessing. Read the slide image if available. Context is for understanding only and must not be copied as new primary coverage. Return a WrittenUnit JSON object with id, paragraphs [{text,source_ids}], coverage [{segment_id,status,reason}], and optional uncertainties. Every primary segment must occur once in coverage as rewritten, non-speech, or unresolved. Non-speech/unresolved need a reason. Every rewritten segment must be referenced by a paragraph; paragraphs may reference only primary IDs in this unit.`

func Align(slides []Slide, segments []Segment) []Link {
	var out []Link
	for _, seg := range segments {
		link := Link{SegmentID: seg.ID, Overlaps: map[string]int64{}}
		best := int64(-1)
		for _, s := range slides {
			overlap := min(s.EndMS, seg.EndMS) - max(s.StartMS, seg.StartMS)
			if seg.StartMS == seg.EndMS && seg.StartMS >= s.StartMS && seg.StartMS < s.EndMS {
				overlap = 0
			} else if overlap <= 0 {
				continue
			}
			link.Overlaps[s.ID] = overlap
			if overlap > best {
				best = overlap
				link.Owner = s.ID
			}
		}
		out = append(out, link)
	}
	return out
}
func revision(root string, m *Manifest, c PrepConfig) (string, error) {
	var parts []any
	for _, rel := range []string{"slides.json", "transcript/segments.json"} {
		a, e := hashFile(filepath.Join(root, rel))
		if e != nil {
			if rel == "slides.json" && os.IsNotExist(e) {
				continue
			}
			return "", e
		}
		parts = append(parts, rel, a)
	}
	var slides []Slide
	if e := readJSON(filepath.Join(root, "slides.json"), &slides); e != nil && !os.IsNotExist(e) {
		return "", e
	}
	for _, s := range slides {
		p, e := bundlePath(root, s.Image)
		if e != nil {
			return "", e
		}
		a, e := hashFile(p)
		if e != nil {
			return "", e
		}
		if a.SHA256 != s.ImageSHA {
			return "", fmt.Errorf("image changed: %s", s.Image)
		}
		parts = append(parts, s.ID, a)
	}
	parts = append(parts, c, m.SourceID, m.DurationMS)
	if m.Settings.Skip > 0 {
		parts = append(parts, "skip-v1", m.Settings.Skip)
	}
	return key(parts), nil
}
func Prepare(root string, c PrepConfig) error {
	if c.ContextMS < 0 || c.MaxWords < 20 {
		return fmt.Errorf("invalid preparation context or unit size")
	}
	m, e := Load(root)
	if e != nil {
		return e
	}
	var tr Transcript
	if e = readJSON(filepath.Join(root, "transcript/segments.json"), &tr); e != nil {
		return e
	}
	m.DurationMS = m.MetadataDurationMS
	for _, info := range m.Media {
		m.DurationMS = max(m.DurationMS, info.DurationMS)
	}
	seenSegments := map[string]bool{}
	for _, s := range tr.Segments {
		if s.ID == "" || seenSegments[s.ID] || s.StartMS < 0 || s.EndMS < s.StartMS {
			return fmt.Errorf("invalid or duplicate transcript segment %s", s.ID)
		}
		seenSegments[s.ID] = true
		m.DurationMS = max(m.DurationMS, s.EndMS)
	}
	if len(tr.Segments) == 0 {
		return fmt.Errorf("empty transcript")
	}
	if m.Settings.Skip > 0 {
		eligible := []Segment{}
		for _, s := range tr.Segments {
			if s.StartMS >= int64(m.Settings.Skip*1000) {
				eligible = append(eligible, s)
			}
		}
		tr.Segments = eligible
		if len(tr.Segments) == 0 {
			return fmt.Errorf("no transcript cues remain after --skip")
		}
	}
	var slides []Slide
	if e = readJSON(filepath.Join(root, "slides.json"), &slides); e != nil && !os.IsNotExist(e) {
		return e
	}
	for i, s := range slides {
		if s.StartMS < 0 || (i > 0 && s.StartMS <= slides[i-1].StartMS) {
			return fmt.Errorf("invalid slide ordering")
		}
	}
	if len(slides) > 0 {
		closeSlides(slides, m.DurationMS)
		if e = writeJSON(filepath.Join(root, "slides.json"), slides); e != nil {
			return e
		}
		register(root, m, "slides.json")
		writeTSV(root, slides)
	}
	rev, e := revision(root, m, c)
	if e != nil {
		return e
	}
	links := Align(slides, tr.Segments)
	byOwner := map[string][]Segment{}
	for i, l := range links {
		byOwner[l.Owner] = append(byOwner[l.Owner], tr.Segments[i])
	}
	owners := []string{""}
	for _, s := range slides {
		owners = append(owners, s.ID)
	}
	index := Index{SchemaVersion: Schema, Revision: rev, Title: m.Title, Language: tr.Language, Instructions: Instructions, Units: []string{}}
	for _, owner := range owners {
		primary := byOwner[owner]
		for len(primary) > 0 {
			n, words := 0, 0
			for n < len(primary) {
				w := len(strings.Fields(primary[n].Text))
				if n > 0 && words+w > c.MaxWords {
					break
				}
				words += w
				n++
			}
			group := primary[:n]
			primary = primary[n:]
			u := Unit{ID: fmt.Sprintf("unit-%04d", len(index.Units)+1), Primary: group, Context: []Segment{}, StartMS: group[0].StartMS, EndMS: group[len(group)-1].EndMS}
			if owner != "" {
				v := owner
				u.OccurrenceID = &v
				for _, s := range slides {
					if s.ID == owner {
						image := s.Image
						u.Image = &image
					}
				}
			}
			ids := map[string]bool{}
			for _, s := range group {
				ids[s.ID] = true
			}
			for _, s := range tr.Segments {
				if !ids[s.ID] && s.EndMS >= u.StartMS-c.ContextMS && s.StartMS <= u.EndMS+c.ContextMS {
					u.Context = append(u.Context, s)
				}
			}
			rel := "assistant/units/" + u.ID + ".json"
			if e = writeJSON(filepath.Join(root, rel), u); e != nil {
				return e
			}
			if e = register(root, m, rel); e != nil {
				return e
			}
			index.Units = append(index.Units, rel)
		}
	}
	if e = writeJSON(filepath.Join(root, "alignment.json"), Alignment{rev, links}); e != nil {
		return e
	}
	if e = writeJSON(filepath.Join(root, "assistant/index.json"), index); e != nil {
		return e
	}
	for _, rel := range []string{"assistant/index.json", "alignment.json"} {
		if e = register(root, m, rel); e != nil {
			return e
		}
	}
	if m.Revision != "" && m.Revision != rev {
		m.Stages["rewrite"] = "stale"
		m.Stages["render"] = "stale"
	}
	m.Revision = rev
	m.Preparation = c
	m.Stages["prepare"] = "complete"
	return save(root, m)
}
func ReadUnits(root string) (*Manifest, Index, []Unit, error) {
	m, e := Load(root)
	var index Index
	if e != nil {
		return nil, index, nil, e
	}
	if e = readJSON(filepath.Join(root, "assistant/index.json"), &index); e != nil {
		return m, index, nil, e
	}
	if index.SchemaVersion != Schema || !valid(root, m, "assistant/index.json") {
		return m, index, nil, fmt.Errorf("preparation index changed; run prepare again")
	}
	rev, e := revision(root, m, m.Preparation)
	if e != nil {
		return m, index, nil, e
	}
	if rev != index.Revision || rev != m.Revision {
		return m, index, nil, fmt.Errorf("stale preparation; run prepare again")
	}
	var units []Unit
	for _, rel := range index.Units {
		if !valid(root, m, rel) {
			return m, index, nil, fmt.Errorf("prepared unit changed: %s", rel)
		}
		p, e := bundlePath(root, rel)
		if e != nil {
			return m, index, nil, e
		}
		var u Unit
		if e = readJSON(p, &u); e != nil {
			return m, index, nil, e
		}
		units = append(units, u)
	}
	return m, index, units, nil
}
