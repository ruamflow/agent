// Package ipp is a small Internet Printing Protocol client (RFC 8010, RFC 8011),
// with only what CUPS needs.
package ipp

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// Operations used by the agent.
const (
	PrintJob             = 0x0002
	CancelJob            = 0x0008
	GetJobAttributes     = 0x0009
	GetPrinterAttributes = 0x000B
	CUPSGetDefault       = 0x4001
	CUPSGetPrinters      = 0x4002
)

// Delimiter and value tags.
const (
	tagOperation = 0x01
	tagJob       = 0x02
	tagEnd       = 0x03
	tagPrinter   = 0x04

	TagInteger    = 0x21
	TagBoolean    = 0x22
	TagEnum       = 0x23
	tagResolution = 0x32
	tagRange      = 0x33
	tagBegin      = 0x34
	tagEndColl    = 0x37
	TagName       = 0x42
	TagKeyword    = 0x44
	TagURI        = 0x45
	tagCharset    = 0x47
	tagLanguage   = 0x48
	TagMime       = 0x49
	tagMember     = 0x4a
)

// Attr is one attribute of a request. Values are string, int or bool.
type Attr struct {
	Tag    byte
	Name   string
	Values []any
}

// A is shorthand for an attribute.
func A(tag byte, name string, values ...any) Attr { return Attr{tag, name, values} }

// Range is a rangeOfInteger value.
type Range struct{ Low, High int }

// Resolution is a resolution value. Units is 3 for dots per inch.
type Resolution struct{ X, Y, Units int }

// Group is a set of attributes. Values are string, int, bool, Range,
// Resolution, or Group for a collection.
type Group map[string][]any

// Str returns the first value as text.
func (g Group) Str(name string) string {
	if v := g[name]; len(v) > 0 {
		s, _ := v[0].(string)
		return s
	}
	return ""
}

// Int returns the first value as a number.
func (g Group) Int(name string) int {
	if v := g[name]; len(v) > 0 {
		n, _ := v[0].(int)
		return n
	}
	return 0
}

// Status is an IPP status code of 0x0400 or above.
type Status int

const NotFound Status = 0x0406

func (s Status) Error() string { return fmt.Sprintf("ipp: status 0x%04x", int(s)) }

// Client sends requests to one print server.
type Client struct {
	HTTP *http.Client
	Base string // for example "http://localhost"
}

// Do sends one request and returns the printer and job groups of the answer.
func (c *Client) Do(ctx context.Context, op int, path string, operation, job []Attr, doc []byte) ([]Group, error) {
	var b bytes.Buffer
	b.Write([]byte{2, 0})
	binary.Write(&b, binary.BigEndian, uint16(op))
	binary.Write(&b, binary.BigEndian, uint32(1))
	b.WriteByte(tagOperation)
	writeAttr(&b, A(tagCharset, "attributes-charset", "utf-8"))
	writeAttr(&b, A(tagLanguage, "attributes-natural-language", "en"))
	for _, a := range operation {
		writeAttr(&b, a)
	}
	if len(job) > 0 {
		b.WriteByte(tagJob)
		for _, a := range job {
			writeAttr(&b, a)
		}
	}
	b.WriteByte(tagEnd)
	size := int64(b.Len() + len(doc))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+path, io.MultiReader(&b, bytes.NewReader(doc)))
	if err != nil {
		return nil, err
	}
	req.ContentLength = size
	req.Header.Set("Content-Type", "application/ipp")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ipp: http status %d", res.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	return decode(raw)
}

func writeAttr(b *bytes.Buffer, a Attr) {
	name := a.Name
	for _, v := range a.Values {
		b.WriteByte(a.Tag)
		writeString(b, name)
		name = "" // further values of the same attribute have an empty name
		switch v := v.(type) {
		case string:
			writeString(b, v)
		case int:
			binary.Write(b, binary.BigEndian, uint16(4))
			binary.Write(b, binary.BigEndian, int32(v))
		case bool:
			n := byte(0)
			if v {
				n = 1
			}
			b.Write([]byte{0, 1, n})
		default:
			panic(fmt.Sprintf("ipp: cannot encode %T", v))
		}
	}
}

func writeString(b *bytes.Buffer, s string) {
	binary.Write(b, binary.BigEndian, uint16(len(s)))
	b.WriteString(s)
}

var errShort = errors.New("ipp: answer is cut short")

type reader struct{ b []byte }

func (r *reader) take(n int) ([]byte, error) {
	if n < 0 || n > len(r.b) {
		return nil, errShort
	}
	out := r.b[:n]
	r.b = r.b[n:]
	return out, nil
}

func (r *reader) field() ([]byte, error) {
	n, err := r.take(2)
	if err != nil {
		return nil, err
	}
	return r.take(int(binary.BigEndian.Uint16(n)))
}

// value reads the name and value that follow a value tag.
func (r *reader) value(tag byte, depth int) (name string, v any, err error) {
	n, err := r.field()
	if err != nil {
		return "", nil, err
	}
	raw, err := r.field()
	if err != nil {
		return "", nil, err
	}
	be := binary.BigEndian
	switch {
	case tag == tagBegin:
		v, err = r.collection(depth + 1)
	case (tag == TagInteger || tag == TagEnum) && len(raw) == 4:
		v = int(int32(be.Uint32(raw)))
	case tag == TagBoolean && len(raw) == 1:
		v = raw[0] == 1
	case tag == tagRange && len(raw) == 8:
		v = Range{int(int32(be.Uint32(raw))), int(int32(be.Uint32(raw[4:])))}
	case tag == tagResolution && len(raw) == 9:
		v = Resolution{int(int32(be.Uint32(raw))), int(int32(be.Uint32(raw[4:]))), int(raw[8])}
	default:
		v = string(raw)
	}
	return string(n), v, err
}

func (r *reader) collection(depth int) (Group, error) {
	if depth > 8 {
		return nil, errors.New("ipp: collections nested too deep")
	}
	g, member := Group{}, ""
	for {
		t, err := r.take(1)
		if err != nil {
			return nil, err
		}
		_, v, err := r.value(t[0], depth)
		if err != nil {
			return nil, err
		}
		switch t[0] {
		case tagEndColl:
			return g, nil
		case tagMember:
			member, _ = v.(string)
		default:
			g[member] = append(g[member], v)
		}
	}
}

func decode(raw []byte) ([]Group, error) {
	r := &reader{raw}
	head, err := r.take(8)
	if err != nil {
		return nil, err
	}
	status := Status(binary.BigEndian.Uint16(head[2:]))
	var groups []Group
	var group Group
	last := ""
	for {
		t, err := r.take(1)
		if err != nil {
			return nil, err
		}
		if t[0] == tagEnd {
			break
		}
		if t[0] < 0x10 {
			group = nil
			if t[0] == tagPrinter || t[0] == tagJob {
				group = Group{}
				groups = append(groups, group)
			}
			continue
		}
		name, v, err := r.value(t[0], 0)
		if err != nil {
			return nil, err
		}
		if name != "" {
			last = name
		}
		if group != nil {
			group[last] = append(group[last], v)
		}
	}
	if status >= 0x0400 {
		return groups, status
	}
	return groups, nil
}
