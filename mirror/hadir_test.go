package mirror

import "testing"

func setup(t *testing.T) (*Pool, int) {
	t.Helper()
	p := NewPool()
	p.Height = 100
	for _, w := range []string{"org", "ana", "budi", "citra", "dedi"} {
		p.Fund(w, 10_000_000)
	}
	id, err := p.CreateEvent("org", "Jakarta Gno Meetup", 1_000_000, 3, 100, 100)
	if err != nil {
		t.Fatal(err)
	}
	return p, id
}

func TestHappyPathNoShowPaysAttendees(t *testing.T) {
	p, id := setup(t)
	// capacity 3: ana, budi, citra RSVP; dedi is turned away (full)
	for _, w := range []string{"ana", "budi", "citra"} {
		if err := p.RSVP(w, id, w, 1_000_000); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.RSVP("dedi", id, "dedi", 1_000_000); err == nil {
		t.Fatal("full event accepted a 4th RSVP")
	}
	if p.Held != 3_000_000 {
		t.Fatalf("held=%d want 3000000", p.Held)
	}
	// ana + budi show up, citra no-shows
	p.Height = 250 // past RSVP (200), inside check-in (<=300)
	if err := p.CheckIn("org", id, "ana"); err != nil {
		t.Fatal(err)
	}
	if err := p.CheckIn("org", id, "budi"); err != nil {
		t.Fatal(err)
	}
	if err := p.Settle(id); err == nil {
		t.Fatal("settle allowed during check-in window")
	}
	p.Height = 301
	if err := p.Settle(id); err != nil {
		t.Fatal(err)
	}
	// each attendee: 10M - 1M deposit + 1M back + 500k share = 10.5M
	if p.Balances["ana"] != 10_500_000 || p.Balances["budi"] != 10_500_000 {
		t.Fatalf("ana=%d budi=%d want 10500000 each", p.Balances["ana"], p.Balances["budi"])
	}
	if p.Balances["citra"] != 9_000_000 {
		t.Fatalf("citra=%d want 9000000 (deposit forfeited)", p.Balances["citra"])
	}
	if p.Held != 0 {
		t.Fatalf("held=%d want 0 after settle", p.Held)
	}
	if err := p.Settle(id); err == nil {
		t.Fatal("double settle allowed")
	}
}

func TestDustGoesToOrganizer(t *testing.T) {
	p := NewPool()
	p.Height = 0
	for _, w := range []string{"org", "a", "b", "c", "d"} {
		p.Fund(w, 10_000_000)
	}
	// deposit 1,000,001 with 1 no-show split among 3 -> share 333,333 dust 2... use exact math below
	id, _ := p.CreateEvent("org", "Dust", 1_000_000, 10, 10, 10)
	for _, w := range []string{"a", "b", "c", "d"} {
		if err := p.RSVP(w, id, w, 1_000_000); err != nil {
			t.Fatal(err)
		}
	}
	for _, w := range []string{"a", "b", "c"} {
		if err := p.CheckIn("org", id, w); err != nil {
			t.Fatal(err)
		}
	}
	p.Height = 21
	if err := p.Settle(id); err != nil {
		t.Fatal(err)
	}
	// share = 1,000,000/3 = 333,333; dust = 1 to organizer
	if p.Balances["a"] != 10_333_333 {
		t.Fatalf("a=%d want 10333333", p.Balances["a"])
	}
	if p.Balances["org"] != 10_000_001 {
		t.Fatalf("org=%d want 10000001 (dust)", p.Balances["org"])
	}
	if p.Held != 0 {
		t.Fatalf("held=%d want 0", p.Held)
	}
}

func TestNobodyCheckedInRefundsEveryone(t *testing.T) {
	p, id := setup(t)
	_ = p.RSVP("ana", id, "ana", 1_000_000)
	_ = p.RSVP("budi", id, "budi", 1_000_000)
	p.Height = 301
	if err := p.Settle(id); err != nil {
		t.Fatal(err)
	}
	if p.Balances["ana"] != 10_000_000 || p.Balances["budi"] != 10_000_000 || p.Held != 0 {
		t.Fatalf("ana=%d budi=%d held=%d", p.Balances["ana"], p.Balances["budi"], p.Held)
	}
}

func TestCancelRSVPAndCancelEvent(t *testing.T) {
	p, id := setup(t)
	_ = p.RSVP("ana", id, "ana", 1_000_000)
	_ = p.RSVP("budi", id, "budi", 1_000_000)
	if err := p.CancelRSVP("ana", id); err != nil {
		t.Fatal(err)
	}
	if p.Balances["ana"] != 10_000_000 {
		t.Fatalf("ana=%d want full refund", p.Balances["ana"])
	}
	// ana may RSVP again after cancelling
	if err := p.RSVP("ana", id, "ana", 1_000_000); err != nil {
		t.Fatal(err)
	}
	if err := p.CancelEvent("ana", id); err == nil {
		t.Fatal("non-organizer cancelled the event")
	}
	if err := p.CancelEvent("org", id); err != nil {
		t.Fatal(err)
	}
	if p.Balances["ana"] != 10_000_000 || p.Balances["budi"] != 10_000_000 || p.Held != 0 {
		t.Fatalf("ana=%d budi=%d held=%d", p.Balances["ana"], p.Balances["budi"], p.Held)
	}
}

func TestGuards(t *testing.T) {
	p, id := setup(t)
	if err := p.RSVP("ana", id, "ana", 999_999); err == nil {
		t.Fatal("wrong deposit accepted")
	}
	_ = p.RSVP("ana", id, "ana", 1_000_000)
	if err := p.RSVP("ana", id, "ana", 1_000_000); err == nil {
		t.Fatal("duplicate RSVP accepted")
	}
	if err := p.CheckIn("ana", id, "ana"); err == nil {
		t.Fatal("non-organizer checked in")
	}
	if err := p.CheckIn("org", id, "dedi"); err == nil {
		t.Fatal("checked in someone who never RSVP'd")
	}
	p.Height = 201 // RSVP closed
	if err := p.RSVP("budi", id, "budi", 1_000_000); err == nil {
		t.Fatal("late RSVP accepted")
	}
	if err := p.CancelRSVP("ana", id); err == nil {
		t.Fatal("late cancel accepted")
	}
	if err := p.CancelEvent("org", id); err == nil {
		t.Fatal("late event cancel accepted")
	}
	if _, err := p.CreateEvent("org", "", 1_000_000, 3, 1, 1); err == nil {
		t.Fatal("empty title accepted")
	}
	if _, err := p.CreateEvent("org", "x", 1, 3, 1, 1); err == nil {
		t.Fatal("tiny deposit accepted")
	}
}

func TestSplitPoolConserves(t *testing.T) {
	for _, tc := range []struct {
		total   int64
		checked int
	}{{0, 3}, {1, 3}, {1_000_000, 3}, {5_000_000, 0}, {7, 7}, {100, 1}} {
		share, dust := SplitPool(tc.total, tc.checked)
		if tc.checked > 0 && share*int64(tc.checked)+dust != tc.total {
			t.Fatalf("split %d/%d does not conserve", tc.total, tc.checked)
		}
		if dust < 0 {
			t.Fatalf("negative dust")
		}
	}
}
