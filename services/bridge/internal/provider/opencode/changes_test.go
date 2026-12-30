package opencode

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
)

func recorder(changes *[]Change) *observation {
	return &observation{project: "prj_fixture", instance: "local", revisions: make(map[string]uint64), emit: func(c Change) error {
		*changes = append(*changes, c)
		return nil
	}}
}

func types(changes []Change) []string {
	var result []string
	for _, c := range changes {
		result = append(result, c.Type)
	}
	return result
}

func TestReconcileRequests(t *testing.T) {
	var changes []Change
	o := recorder(&changes)
	a := snapshot{"ses_private": {busy: 1, active: true, pending: map[string]string{"frm_secret": "form", "per_secret": "permission"}}}
	b := snapshot{"ses_private": {busy: 1, active: true, pending: map[string]string{"frm_secret": "form"}}}
	for _, s := range []snapshot{a, a, b, b, {"ses_private": {busy: 1, result: "completed"}}} {
		if err := o.reconcile(s); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"SessionDiscovered", "AgentStarted", "QuestionOpened", "PermissionOpened", "RequestResolved", "RunFinished", "RequestResolved"}
	if !slices.Equal(types(changes), want) || changes[4].RequestID != changes[3].RequestID || changes[6].RequestID != changes[2].RequestID {
		t.Fatal("request replay or incorrect resolution", types(changes))
	}
	if changes[4].State != "waiting_input" || changes[2].Revision != 1 || changes[4].Revision != 2 || changes[6].State != "completed" {
		t.Fatal("state revision mismatch")
	}
	output, err := json.Marshal(changes)
	if err != nil || strings.Contains(string(output), "private") || strings.Contains(string(output), "secret") {
		t.Fatal("native content escaped")
	}
}

func TestLostRunIsNotSuccess(t *testing.T) {
	var changes []Change
	o := recorder(&changes)
	for _, s := range []snapshot{{"a": {active: true}}, {"a": {}}, {"a": {}}, {}} {
		if err := o.reconcile(s); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(types(changes), []string{"SessionDiscovered", "AgentStarted", "RunStateChanged", "SessionUnavailable"}) || changes[2].State != "unknown" {
		t.Fatal("unverified run completion")
	}
}

func TestReadScopedSnapshot(t *testing.T) {
	dir := t.TempDir()
	catalog, id := approved(t, dir)
	bound, err := catalog.Resolve(id)
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/session?archived=false&directory=" + url.QueryEscape(dir) + "&limit=1&order=desc&parentID=null"
	c := mockClient(t,
		reply{path, 200, strings.ReplaceAll(fixture(t, "second"), "/example/Store API", dir)},
		reply{strings.Replace(path, "&directory", "&cursor=page-3&directory", 1), 200, fixture(t, "end")},
		reply{"/api/session/active", 200, fixture(t, "active")},
		reply{"/api/session/ses_second/form", 200, fixture(t, "form")},
		reply{"/api/session/ses_second/permission", 200, fixture(t, "permission")})
	next, err := c.snapshot(t.Context(), bound, ServerInfo{Version: "2.3.2"})
	if err != nil || len(next) != 1 || next["ses_second"].state() != "waiting_approval" || !next["ses_second"].active {
		t.Fatalf("bad snapshot: %v", err)
	}
	var changes []Change
	if err := recorder(&changes).reconcile(next); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(changes)
	for _, secret := range []string{"private", "ses_second", "other", "frm_", "per_", dir} {
		if strings.Contains(string(raw), secret) {
			t.Fatal("unfiltered event")
		}
	}
}

func TestRejectForeignRequests(t *testing.T) {
	for _, body := range []string{fixture(t, "form"), fixture(t, "permission")} {
		c := mockClient(t, reply{"/api/session/ses_first/form", 200, body})
		if err := c.requests(t.Context(), "ses_first", "form", map[string]string{}); err != ErrAmbiguous {
			t.Fatal("foreign request accepted")
		}
	}
}

func TestExecutionOutcomes(t *testing.T) {
	for outcome, want := range map[string]string{"succeeded": "completed", "failed": "failed", "interrupted": "stopped"} {
		catalog, id := approved(t, t.TempDir())
		bound, err := catalog.Resolve(id)
		if err != nil {
			t.Fatal(err)
		}
		c := mockClient(t, reply{"/api/session/a/form", 200, `{"data":[]}`}, reply{"/api/session/a/permission", 200, `{"data":[]}`})
		session := Session{ID: "a", Outcome: outcome}
		session.Time.Busy = 10
		session.Time.Idle = 20
		result, err := c.sessionStatus(t.Context(), bound, session, "")
		if err != nil || result.state() != want {
			t.Fatal("wrong terminal state")
		}
		var events []Change
		o := recorder(&events)
		for _, state := range []status{{active: true, busy: 10}, result, result} {
			if err := o.reconcile(snapshot{"a": state}); err != nil {
				t.Fatal(err)
			}
		}
		if len(events) != 3 || events[2].Type != "RunFinished" || events[2].RunID == "" || events[2].RunID != events[1].RunID {
			t.Fatal("mismatched run identity")
		}
	}
}

func TestProviderInstanceScopesIdentity(t *testing.T) {
	var events []Change
	o := recorder(&events)
	first := o.sessionID("same")
	o.instance = "other"
	if first == o.sessionID("same") {
		t.Fatal("mixed provider instances")
	}
}

func TestRevokeObservationBeforePermissionRead(t *testing.T) {
	dir := t.TempDir()
	catalog, id := approved(t, dir)
	bound, err := catalog.Resolve(id)
	if err != nil {
		t.Fatal(err)
	}
	c := mockClient(t, reply{"/api/session/a/form", 200, `{"data":[]}`})
	transport := c.http.Transport
	c.http.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		revoke(t, catalog)
		return transport.RoundTrip(req)
	})
	if _, err := c.sessionStatus(t.Context(), bound, Session{ID: "a"}, ""); err == nil {
		t.Fatal("continued beyond revocation")
	}
}
