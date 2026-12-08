package calling

import "testing"

func TestIsCurrentSessionUsesObjectIdentity(t *testing.T) {
	oldSession := &CallSession{ID: "same-call-id"}
	currentSession := &CallSession{ID: "same-call-id"}
	m := &Manager{sessions: map[string]*CallSession{"same-call-id": currentSession}}

	if m.isCurrentSession(oldSession) {
		t.Fatal("stale session with reused call ID must not be current")
	}
	if !m.isCurrentSession(currentSession) {
		t.Fatal("registered session should be current")
	}
}

func TestRegisterIncomingSessionKeepsFirstDelivery(t *testing.T) {
	manager := &Manager{sessions: make(map[string]*CallSession)}
	first := &CallSession{ID: "retry-call"}
	duplicate := &CallSession{ID: first.ID}

	if !manager.registerIncomingSession(first) {
		t.Fatal("first delivery should register")
	}
	if manager.registerIncomingSession(duplicate) {
		t.Fatal("duplicate delivery should not register")
	}
	if manager.GetSession(first.ID) != first {
		t.Fatal("duplicate delivery replaced the active call")
	}
}
