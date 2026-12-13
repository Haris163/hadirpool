// Package mirror is a pure-Go mirror of the HadirPool Gno realm's rules
// (../realm/hadirpool.gno), with explicit balances instead of chain coins.
// It exists so the full state machine can be tested with `go test` even
// where the Gno toolchain is unavailable. Rules must stay identical to the
// realm: same windows, same split math, same refund paths.
package mirror

import "errors"

const (
	MinDeposit     = 1000
	MaxDeposit     = 100000000
	MaxCapacity    = 200
	MaxWindowBlock = 2000000
)

func SplitPool(noShowTotal int64, checkedIn int) (share, dust int64) {
	if checkedIn <= 0 || noShowTotal <= 0 {
		return 0, noShowTotal
	}
	share = noShowTotal / int64(checkedIn)
	return share, noShowTotal - share*int64(checkedIn)
}

type RSVP struct {
	Who       string
	Name      string
	CheckedIn bool
	Refunded  bool
}

type Event struct {
	ID          int
	Organizer   string
	Title       string
	Deposit     int64
	Capacity    int
	RSVPUntil   int64
	SettleAfter int64
	Cancelled   bool
	Settled     bool
	Attendees   []*RSVP
}

func (e *Event) find(who string) *RSVP {
	for _, a := range e.Attendees {
		if a.Who == who && !a.Refunded {
			return a
		}
	}
	return nil
}

func (e *Event) ActiveCount() int {
	n := 0
	for _, a := range e.Attendees {
		if !a.Refunded {
			n++
		}
	}
	return n
}

type Pool struct {
	Height   int64
	Events   []*Event
	Balances map[string]int64 // ugnot; realm holdings tracked in Held
	Held     int64
	nextID   int
}

func NewPool() *Pool {
	return &Pool{Balances: map[string]int64{}, nextID: 1}
}

func (p *Pool) Fund(who string, amount int64) { p.Balances[who] += amount }

func (p *Pool) get(id int) (*Event, error) {
	for _, e := range p.Events {
		if e.ID == id {
			return e, nil
		}
	}
	return nil, errors.New("no such event")
}

func (p *Pool) pay(to string, amount int64) {
	if amount <= 0 {
		return
	}
	p.Held -= amount
	p.Balances[to] += amount
}

func (p *Pool) CreateEvent(organizer, title string, deposit int64, capacity int, rsvpBlocks, checkinBlocks int64) (int, error) {
	if title == "" {
		return 0, errors.New("title is empty")
	}
	if deposit < MinDeposit || deposit > MaxDeposit {
		return 0, errors.New("deposit out of range")
	}
	if capacity < 1 || capacity > MaxCapacity {
		return 0, errors.New("capacity out of range")
	}
	if rsvpBlocks < 1 || rsvpBlocks > MaxWindowBlock || checkinBlocks < 1 || checkinBlocks > MaxWindowBlock {
		return 0, errors.New("window out of range")
	}
	e := &Event{
		ID: p.nextID, Organizer: organizer, Title: title, Deposit: deposit,
		Capacity: capacity, RSVPUntil: p.Height + rsvpBlocks,
		SettleAfter: p.Height + rsvpBlocks + checkinBlocks,
	}
	p.nextID++
	p.Events = append(p.Events, e)
	return e.ID, nil
}

// RSVP mirrors the realm: caller attaches exactly the deposit.
func (p *Pool) RSVP(who string, eventID int, name string, attached int64) error {
	e, err := p.get(eventID)
	if err != nil {
		return err
	}
	if e.Cancelled || e.Settled {
		return errors.New("event is closed")
	}
	if p.Height > e.RSVPUntil {
		return errors.New("RSVP window has closed")
	}
	if e.find(who) != nil {
		return errors.New("already RSVP'd")
	}
	if e.ActiveCount() >= e.Capacity {
		return errors.New("event is full")
	}
	if attached != e.Deposit {
		return errors.New("attach exactly the deposit")
	}
	if p.Balances[who] < attached {
		return errors.New("insufficient balance")
	}
	p.Balances[who] -= attached
	p.Held += attached
	e.Attendees = append(e.Attendees, &RSVP{Who: who, Name: name})
	return nil
}

func (p *Pool) CancelRSVP(who string, eventID int) error {
	e, err := p.get(eventID)
	if err != nil {
		return err
	}
	if e.Cancelled || e.Settled {
		return errors.New("event is closed")
	}
	if p.Height > e.RSVPUntil {
		return errors.New("too late to cancel")
	}
	a := e.find(who)
	if a == nil {
		return errors.New("no RSVP")
	}
	a.Refunded = true
	p.pay(a.Who, e.Deposit)
	return nil
}

func (p *Pool) CheckIn(caller string, eventID int, attendee string) error {
	e, err := p.get(eventID)
	if err != nil {
		return err
	}
	if caller != e.Organizer {
		return errors.New("only the organizer can check attendees in")
	}
	if e.Cancelled || e.Settled {
		return errors.New("event is closed")
	}
	if p.Height > e.SettleAfter {
		return errors.New("check-in window has closed")
	}
	a := e.find(attendee)
	if a == nil {
		return errors.New("no active RSVP")
	}
	a.CheckedIn = true
	return nil
}

func (p *Pool) CancelEvent(caller string, eventID int) error {
	e, err := p.get(eventID)
	if err != nil {
		return err
	}
	if caller != e.Organizer {
		return errors.New("only the organizer can cancel")
	}
	if e.Cancelled || e.Settled {
		return errors.New("already closed")
	}
	if p.Height > e.RSVPUntil {
		return errors.New("too late to cancel")
	}
	e.Cancelled = true
	for _, a := range e.Attendees {
		if !a.Refunded {
			a.Refunded = true
			p.pay(a.Who, e.Deposit)
		}
	}
	return nil
}

func (p *Pool) Settle(eventID int) error {
	e, err := p.get(eventID)
	if err != nil {
		return err
	}
	if e.Cancelled || e.Settled {
		return errors.New("already closed")
	}
	if p.Height <= e.SettleAfter {
		return errors.New("check-in window is still open")
	}
	e.Settled = true
	checked, noShow := 0, 0
	for _, a := range e.Attendees {
		if a.Refunded {
			continue
		}
		if a.CheckedIn {
			checked++
		} else {
			noShow++
		}
	}
	if checked == 0 {
		for _, a := range e.Attendees {
			if !a.Refunded {
				a.Refunded = true
				p.pay(a.Who, e.Deposit)
			}
		}
		return nil
	}
	share, dust := SplitPool(int64(noShow)*e.Deposit, checked)
	for _, a := range e.Attendees {
		if a.Refunded {
			continue
		}
		a.Refunded = true
		if a.CheckedIn {
			p.pay(a.Who, e.Deposit+share)
		}
	}
	p.pay(e.Organizer, dust)
	return nil
}
