package main

import (
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

func TestBrandIconGeometryAndSkillConsistency(t *testing.T) {
	root := filepath.Join("..", "..")
	b, e := os.ReadFile(filepath.Join(root, "site/assets/icon.svg"))
	if e != nil {
		t.Fatal(e)
	}
	other, e := os.ReadFile(filepath.Join(root, "skills/skiptodeck/assets/icon.svg"))
	if e != nil || string(b) != string(other) {
		t.Fatal("skill/site icons differ")
	}
	dec := xml.NewDecoder(bytes.NewReader(b))
	var rects []map[string]float64
	var points []float64
	for {
		token, e := dec.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if start.Name.Local == "rect" {
			attrs := map[string]float64{}
			for _, a := range start.Attr {
				v, _ := strconv.ParseFloat(a.Value, 64)
				attrs[a.Name.Local] = v
			}
			rects = append(rects, attrs)
		}
		if start.Name.Local == "path" {
			for _, a := range start.Attr {
				if a.Name.Local == "d" {
					for _, n := range regexp.MustCompile(`-?[0-9.]+`).FindAllString(a.Value, -1) {
						v, _ := strconv.ParseFloat(n, 64)
						points = append(points, v)
					}
				}
			}
		}
	}
	if len(rects) != 2 || len(points) != 6 {
		t.Fatal("expected two squares and a plain triangle")
	}
	a, c := rects[0], rects[1]
	if a["width"] != a["height"] || a["width"] != c["width"] || c["width"] != c["height"] {
		t.Fatal("squares not equal")
	}
	if c["x"]-a["x"] != .2*a["width"] || c["y"]-a["y"] != .2*a["height"] {
		t.Fatal("offset not twenty percent")
	}
	centerX := (c["x"] + a["x"] + a["width"]) / 2
	centerY := (c["y"] + a["y"] + a["height"]) / 2
	if (points[0]+points[2]+points[4])/3 != centerX || (points[1]+points[3]+points[5])/3 != centerY {
		t.Fatal("triangle centroid not at overlap center")
	}
}
