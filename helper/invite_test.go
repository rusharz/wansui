package main

import (
	"fmt"
	"testing"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
)

func TestInviteSaysWhatTheGroupIs(t *testing.T) {
	g := &types.GroupInfo{ParticipantCount: 120, Participants: make([]types.GroupParticipant, 3)}
	g.Name, g.Topic, g.IsJoinApprovalRequired = "Readers", "books", true
	ev := inviteEvent("CODE", g)
	if ev["title"] != "Readers" || ev["about"] != "books" || ev["members"] != 120 || ev["asks"] != true || ev["code"] != "CODE" {
		t.Fatalf("%v", ev)
	}
}

func TestInviteErrorsAreNamed(t *testing.T) {
	if s := inviteError(fmt.Errorf("x: %w", whatsmeow.ErrInviteLinkRevoked)); s != "this invite link was taken back" {
		t.Fatal(s)
	}
	if s := inviteError(fmt.Errorf("x: %w", whatsmeow.ErrInviteLinkInvalid)); s != "this invite link is not valid" {
		t.Fatal(s)
	}
}

func TestInGroupKnowsUsByNumberAndHiddenID(t *testing.T) {
	a := testApp(t)
	me, lid := types.NewJID("15550100009", types.DefaultUserServer), types.NewJID("777", types.HiddenUserServer)
	a.cli = &whatsmeow.Client{Store: &store.Device{ID: &me, LID: lid}}
	other := types.GroupParticipant{JID: types.NewJID("15550100001", types.DefaultUserServer)}
	if a.inGroup(&types.GroupInfo{Participants: []types.GroupParticipant{other}}) {
		t.Fatal("not a member")
	}
	for _, p := range []types.GroupParticipant{{JID: me}, {JID: lid}, {JID: types.NewJID("8", types.HiddenUserServer), PhoneNumber: me}} {
		if !a.inGroup(&types.GroupInfo{Participants: []types.GroupParticipant{other, p}}) {
			t.Fatalf("a member as %+v", p)
		}
	}
}
