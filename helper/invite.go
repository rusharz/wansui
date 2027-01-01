// invite: what a group's invite link leads to, and joining by it.
package main

import (
	"errors"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

// inviteEvent: what WhatsApp says of a group to who has its link.
func inviteEvent(code string, g *types.GroupInfo) map[string]any {
	return map[string]any{"ev": "invite", "code": code, "title": g.Name, "about": g.Topic,
		"members": max(g.ParticipantCount, len(g.Participants)), "asks": g.IsJoinApprovalRequired}
}

func inviteError(err error) string {
	switch {
	case errors.Is(err, whatsmeow.ErrInviteLinkRevoked):
		return "this invite link was taken back"
	case errors.Is(err, whatsmeow.ErrInviteLinkInvalid):
		return "this invite link is not valid"
	}
	return "the invite link could not be opened: " + err.Error()
}

// inGroup: whether we are among a group's members.
func (a *app) inGroup(g *types.GroupInfo) bool {
	for _, p := range g.Participants {
		for _, j := range []types.JID{p.JID, p.PhoneNumber, p.LID} {
			if !j.IsEmpty() && a.isMe(j.ToNonAD().String()) {
				return true
			}
		}
	}
	return false
}

func (a *app) cmdInvite(code, id string) {
	cli := a.client()
	if cli == nil || code == "" {
		emitErrFor(id, "the invite link could not be opened")
		return
	}
	ctx, cancel := ctx15()
	defer cancel()
	g, err := cli.GetGroupInfoFromLink(ctx, code)
	if err != nil {
		emitErrFor(id, "%s", inviteError(err))
		return
	}
	ev := inviteEvent(code, g)
	// the link names only some of the members; the group itself, all
	if own, err := cli.GetGroupInfo(ctx, g.JID); err == nil && a.inGroup(own) {
		jid := g.JID.String()
		a.store.upsertChat(jid, own.Name, 0, -1, a.archived(jid))
		a.emitChat(jid)
		ev["chat"] = jid
	}
	emit(answer(id, ev))
}

func (a *app) cmdJoin(code, id string) {
	cli := a.client()
	if cli == nil || code == "" {
		emitErrFor(id, "not joined")
		return
	}
	ctx, cancel := ctx15()
	defer cancel()
	j, err := cli.JoinGroupWithLink(ctx, code)
	if err != nil {
		emitErrFor(id, "not joined: %s", inviteError(err))
		return
	}
	name := ""
	g, err := cli.GetGroupInfo(ctx, j)
	if j.Server != types.GroupServer || errors.Is(err, whatsmeow.ErrNotInGroup) || err == nil && !a.inGroup(g) {
		// an admin has to agree first
		emit(answer(id, map[string]any{"ev": "joined"}))
		return
	}
	if err == nil {
		name = g.Name
	}
	jid := j.String()
	a.store.upsertChat(jid, name, time.Now().Unix(), -1, false)
	a.emitChat(jid)
	emit(answer(id, map[string]any{"ev": "joined", "chat": jid}))
}
