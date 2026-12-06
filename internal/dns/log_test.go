package dns

import "testing"

func TestRingLogAfterAndTop(t *testing.T) {
	r := NewRingLog(8)
	r.Record(QueryEvent{QName: "ads.one.test", Action: ActionBlockedDomain})
	r.Record(QueryEvent{QName: "ok.example.com", Action: ActionForwarded})
	r.Record(QueryEvent{QName: "ads.one.test", Action: ActionBlockedDomain})
	r.Record(QueryEvent{QName: "tracker.test", Action: ActionBlockedIP, Detail: "203.0.113.9"})

	if r.LastID() != 4 {
		t.Fatalf("last id %d", r.LastID())
	}
	blocked := r.After(0, 10, true)
	if len(blocked) != 3 {
		t.Fatalf("blocked %d", len(blocked))
	}
	delta := r.After(2, 10, false)
	if len(delta) != 2 {
		t.Fatalf("after 2: %d", len(delta))
	}
	top := r.Top(1)
	if len(top) != 1 || top[0].Name != "ads.one.test" || top[0].Count != 2 {
		t.Fatalf("top %+v", top)
	}
}
