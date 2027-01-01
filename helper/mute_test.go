package main

import (
	"slices"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
)

func TestMuteGoesWhereThePhoneKeepsTheChat(t *testing.T) {
	now := time.Now()
	pn, lid, grp := types.NewJID("15550100001", types.DefaultUserServer), types.NewJID("777", types.HiddenUserServer), types.NewJID("1203630", types.GroupServer)
	none, kept := types.LocalChatSettings{}, types.LocalChatSettings{Found: true}
	muted, over := types.LocalChatSettings{Found: true, MutedUntil: store.MutedForever}, types.LocalChatSettings{Found: true, MutedUntil: now.Add(-time.Hour)}
	for name, c := range map[string]struct {
		ids        []chatID
		on, hidden bool
		want       []types.JID
	}{
		"a group":                     {[]chatID{{grp, none}}, true, true, []types.JID{grp}},
		"by number":                   {[]chatID{{pn, none}, {lid, none}}, true, false, []types.JID{pn}},
		"by hidden id":                {[]chatID{{pn, none}, {lid, none}}, true, true, []types.JID{lid}},
		"hidden id not known":         {[]chatID{{pn, none}}, true, true, []types.JID{pn}},
		"where settings are":          {[]chatID{{pn, kept}, {lid, none}}, true, true, []types.JID{pn}},
		"unmute where it is muted":    {[]chatID{{pn, kept}, {lid, muted}}, false, false, []types.JID{lid}},
		"unmute both":                 {[]chatID{{pn, muted}, {lid, muted}}, false, true, []types.JID{pn, lid}},
		"unmute what is over already": {[]chatID{{pn, over}, {lid, none}}, false, true, nil},
	} {
		if got := muteTargets(c.ids, c.on, c.hidden, now); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, not %v", name, got, c.want)
		}
	}
}
