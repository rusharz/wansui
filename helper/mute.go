// mute: a chat's notifications off and on again, on all of the user's devices.
package main

import (
	"time"

	"go.mau.fi/whatsmeow/appstate"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
)

// A person's chat may have its settings under the number or the hidden id.
type chatID struct {
	jid types.JID
	set types.LocalChatSettings
}

// muteTargets: the ids to change. To mute, the one the phone uses for the
// chat: where it has settings already, else the hidden one (`hidden`) once the
// account was moved to those. To unmute, each that is muted.
func muteTargets(ids []chatID, on, hidden bool, now time.Time) []types.JID {
	var out []types.JID
	if !on {
		for _, c := range ids {
			if c.set.MutedUntil.After(now) {
				out = append(out, c.jid)
			}
		}
		return out
	}
	for _, c := range ids {
		if c.set.Found {
			return []types.JID{c.jid}
		}
	}
	for _, c := range ids {
		if (c.jid.Server == types.HiddenUserServer) == hidden {
			return []types.JID{c.jid}
		}
	}
	return []types.JID{ids[0].jid}
}

func (a *app) cmdMute(chat string, on bool) {
	cli := a.client()
	j, ok := jidOf(chat)
	if cli == nil || !ok {
		emitErr("can't mute that chat")
		return
	}
	// First, as it may bring the settings read below.
	if err := a.needState(cli, appstate.WAPatchRegularHigh); err != nil {
		emitErr("not changed: %v", err)
		return
	}
	ctx, cancel := ctx15()
	defer cancel()
	all := []types.JID{j}
	if alt, err := cli.Store.GetAltJID(ctx, j); err == nil && !alt.IsEmpty() {
		all = append(all, alt.ToNonAD())
	}
	var ids []chatID
	for _, id := range all {
		set, err := cli.Store.ChatSettings.GetChatSettings(ctx, id)
		if err != nil {
			emitErr("the chat's settings could not be read: %v", err)
			return
		}
		ids = append(ids, chatID{id, set})
	}
	for _, id := range muteTargets(ids, on, cli.Store.LIDMigrationTimestamp > 0, time.Now()) {
		if err := cli.SendAppState(ctx, appstate.BuildMute(id, on, 0)); err != nil {
			emitErr("not changed: %v", err)
			return
		}
		// It comes back from WhatsApp too, but a message may come first.
		until := time.Time{}
		if on {
			until = store.MutedForever
		}
		if err := cli.Store.ChatSettings.PutMutedUntil(ctx, id, until); err != nil {
			a.log.Warnf("mute: %v", err)
		}
	}
	emit(map[string]any{"ev": "muted", "chat": chat, "on": on})
}
