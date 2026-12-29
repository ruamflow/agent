// Package card reads Thai national ID cards while a site is listening.
package card

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/somprasongd/go-thai-smartcard/v6/pkg/model"
	"github.com/somprasongd/go-thai-smartcard/v6/pkg/smc"
	"github.com/somprasongd/go-thai-smartcard/v6/pkg/transport"

	"github.com/ruamflow/agent/internal/fault"
)

// Card holds the fields a site asked for. The rest stay empty.
type Card struct {
	CID        string   `json:"cid,omitempty"`
	NameTH     *Name    `json:"nameTh,omitempty"`
	NameEN     *Name    `json:"nameEn,omitempty"`
	BirthDate  string   `json:"birthDate,omitempty"`
	Sex        string   `json:"sex,omitempty"`
	Address    *Address `json:"address,omitempty"`
	IssueDate  string   `json:"issueDate,omitempty"`
	ExpireDate string   `json:"expireDate,omitempty"`
	Photo      string   `json:"photo,omitempty"`
}

// Lifetime is the expiry date of a card that never expires.
const Lifetime = "9999-12-31"

type Name struct {
	Prefix string `json:"prefix"`
	First  string `json:"first"`
	Middle string `json:"middle"`
	Last   string `json:"last"`
}

type Address struct {
	HouseNo     string `json:"houseNo"`
	Moo         string `json:"moo"`
	Soi         string `json:"soi"`
	Road        string `json:"road"`
	Subdistrict string `json:"subdistrict"`
	District    string `json:"district"`
	Province    string `json:"province"`
}

// Event is one thing that happened at the reader.
type Event struct {
	Type  string // "waiting", "reading", "card", "removed" or "error"
	Card  *Card
	Error *fault.Error
}

// Service runs the reader only while someone listens, so another card program
// can use it the rest of the time.
type Service struct {
	open func() (transport.Transport, error)

	mu      sync.Mutex
	subs    map[*sub]struct{}
	stop    context.CancelFunc
	stopped chan struct{}
	options *smc.OptionsStore
	control chan smc.Control
	last    Event
	warned  string          // used by run only
	data    *model.Personal // kept only while the card is in and someone listens
}

type sub struct {
	fields []string
	ch     chan Event
}

// New returns a service for the PC/SC readers of this machine.
func New() *Service { return NewWith(smc.NewTransport) }

// NewWith returns a service on another transport, for tests.
func NewWith(open func() (transport.Transport, error)) *Service {
	return &Service{open: open, subs: map[*sub]struct{}{}}
}

// Listen sends events with only the given fields until cancel is called.
func (s *Service) Listen(fields []string) (<-chan Event, func()) {
	me := &sub{fields: fields, ch: make(chan Event, 16)}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subs[me] = struct{}{}
	photo := s.wantsPhoto()
	if s.stop == nil {
		ctx, stop := context.WithCancel(context.Background())
		previous := s.stopped
		s.stop, s.stopped = stop, make(chan struct{})
		s.options = smc.NewOptionsStore(smc.Options{ShowFaceImage: photo})
		s.control = make(chan smc.Control, 4)
		s.last, s.data = Event{Type: "waiting"}, nil
		go s.run(ctx, previous, s.stopped)
	} else {
		s.options.Set(smc.Options{ShowFaceImage: photo})
		if s.data != nil && s.data.FaceImage == "" && slices.Contains(fields, "photo") {
			select {
			case s.control <- smc.Control{Kind: smc.ControlReadNow}:
			default:
			}
		}
	}
	me.send(s.last, s.data)
	return me.ch, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if _, ok := s.subs[me]; !ok {
			return
		}
		delete(s.subs, me)
		if len(s.subs) == 0 {
			s.stop()
			s.stop, s.data = nil, nil
		} else {
			s.options.Set(smc.Options{ShowFaceImage: s.wantsPhoto()})
		}
	}
}

func (s *Service) wantsPhoto() bool {
	for x := range s.subs {
		if slices.Contains(x.fields, "photo") {
			return true
		}
	}
	return false
}

func (x *sub) send(e Event, data *model.Personal) {
	if e.Type == "card" {
		e.Card = pick(data, x.fields)
	}
	select {
	case x.ch <- e:
	default: // a stuck page must not stop the others
	}
}

func (s *Service) emit(ctx context.Context, e Event, data *model.Personal) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() != nil {
		return
	}
	if e.Type == "error" && s.last.Type == "error" && s.last.Error.Is(e.Error) {
		return // the reader loop repeats itself every two seconds
	}
	s.last, s.data = e, data
	for x := range s.subs {
		x.send(e, data)
	}
}

func (s *Service) run(ctx context.Context, previous <-chan struct{}, stopped chan<- struct{}) {
	defer close(stopped)
	if previous != nil {
		<-previous // the old session must release the reader first
	}
	for ctx.Err() == nil {
		s.session(ctx)
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
}

// warn logs a problem once, not on every try.
func (s *Service) warn(err error) {
	if text := fmt.Sprint(err); text != s.warned {
		s.warned = text
		slog.Warn("card reader", "err", text)
	}
}

func (s *Service) session(ctx context.Context) {
	t, err := s.open()
	if err != nil {
		s.warn(err)
		s.emit(ctx, Event{Type: "error", Error: fault.NoCardReader}, nil)
		return
	}
	reader := smc.NewSmartCardWith(t)
	defer reader.Close()
	s.mu.Lock()
	options, control := s.options, s.control
	s.mu.Unlock()
	messages := make(chan model.Message, 16)
	done := make(chan error, 1)
	go func() {
		done <- reader.StartDaemonWith(ctx, smc.DaemonConfig{Broadcast: messages, Options: options, Control: control})
	}()
	for {
		select {
		case m := <-messages:
			s.translate(ctx, m)
		case err := <-done:
			if ctx.Err() == nil {
				s.warn(err)
			}
			return
		}
	}
}

func (s *Service) translate(ctx context.Context, m model.Message) {
	switch m.Event {
	case "smc-inserted":
		s.emit(ctx, Event{Type: "reading"}, nil)
	case "smc-removed":
		s.emit(ctx, Event{Type: "removed"}, nil)
	case "smc-data":
		if d, ok := m.Payload.(*model.Data); ok && d.Personal != nil {
			if d.Personal.Cid == "" {
				s.emit(ctx, Event{Type: "error", Error: fault.CardUnreadable}, nil)
				return
			}
			s.emit(ctx, Event{Type: "card"}, d.Personal)
		}
	case "smc-status":
		var st model.Status
		switch p := m.Payload.(type) {
		case model.Status:
			st = p
		case *model.Status:
			st = *p
		default:
			return
		}
		switch {
		case st.Health == "starting": // sent before the readers are listed
		case st.Health == "reader-busy":
			s.emit(ctx, Event{Type: "error", Error: fault.CardReaderBusy}, nil)
		case st.Health == "read-failed" && st.State == model.StateCardPresent:
			s.emit(ctx, Event{Type: "error", Error: fault.CardUnreadable}, nil)
		case len(st.Readers) == 0:
			s.emit(ctx, Event{Type: "error", Error: fault.NoCardReader}, nil)
		case st.State == model.StateWaiting:
			s.mu.Lock()
			recovered := s.last.Type == "error"
			s.mu.Unlock()
			if recovered {
				s.emit(ctx, Event{Type: "waiting"}, nil)
			}
		}
	}
}

func pick(p *model.Personal, fields []string) *Card {
	c := &Card{}
	for _, f := range fields {
		switch f {
		case "cid":
			c.CID = p.Cid
		case "nameTh":
			c.NameTH = name(p.Name)
		case "nameEn":
			c.NameEN = name(p.NameEng)
		case "birthDate":
			c.BirthDate = date(p.Dob)
		case "sex":
			c.Sex = map[string]string{"1": "male", "2": "female"}[p.Gender]
		case "address":
			a := p.Address
			c.Address = &Address{a.HouseNo, a.Moo, a.Soi, a.Street, a.Subdistrict, a.District, a.Province}
		case "issueDate":
			c.IssueDate = date(p.IssueDate)
		case "expireDate":
			c.ExpireDate = date(p.ExpireDate)
			if c.ExpireDate > "9000" { // the card says 9999 in the Buddhist era: valid for life
				c.ExpireDate = Lifetime
			}
		case "photo":
			c.Photo = p.FaceImage
		}
	}
	return c
}

func name(n model.Name) *Name { return &Name{n.Prefix, n.FirstName, n.MiddleName, n.LastName} }

// date drops the parts the card leaves as 00, for people who do not know their
// day or month of birth.
func date(d model.FormatedDate) string {
	return strings.TrimSuffix(strings.TrimSuffix(string(d), "-00"), "-00")
}
