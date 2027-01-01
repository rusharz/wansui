// appstate: the account's settings (muted, pinned and archived chats, and
// more), which WhatsApp keeps in collections that each device checks and builds
// on. The server's copy of one may not pass the check. Nothing of it is known
// then and no change to it is taken ("409 conflict"), until the phone sends its
// own copy.
package main

import (
	"context"
	"errors"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/appstate"
)

// The phone is not asked for the same collection again sooner than this.
const askPhoneEvery = time.Minute

var errPhoneSilent = errors.New("your phone has to send its chat settings first; open WhatsApp on it, then try again")

// badCopy: whether a collection from the server did not pass the check.
func badCopy(err error) bool {
	for _, e := range []error{appstate.ErrMismatchingLTHash, appstate.ErrMismatchingPatchMAC, appstate.ErrMismatchingContentMAC, appstate.ErrMismatchingIndexMAC} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}

// syncMissing gets the collections that are not here yet, as after a sync that
// failed when the account was linked. One that is bad goes to onStateError.
func (a *app) syncMissing(cli *whatsmeow.Client) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	// Just linked: whatsmeow does it when the keys come.
	if key, err := cli.Store.AppStateKeys.GetLatestAppStateSyncKeyID(ctx); err != nil || key == nil {
		return
	}
	for _, name := range appstate.AllPatchNames {
		if err := cli.FetchAppState(ctx, name, false, true); err != nil {
			a.log.Warnf("app state: %v", err)
		}
	}
}

// onStateError asks the phone for its copy of a bad collection. whatsmeow takes
// the answer, and tells of it with AppStateSyncComplete.
func (a *app) onStateError(name appstate.WAPatchName, err error) {
	cli := a.client()
	if cli == nil || !badCopy(err) || !a.askPhoneNow(name, time.Now()) {
		return
	}
	a.log.Infof("app state %s: asking the phone for its copy", name)
	ctx, cancel := ctx15()
	defer cancel()
	if _, err := cli.SendPeerMessage(ctx, whatsmeow.BuildAppStateRecoveryRequest(name)); err != nil {
		a.log.Warnf("app state %s: asking the phone: %v", name, err)
		a.mu.Lock()
		delete(a.askedPhone, name)
		a.mu.Unlock()
	}
}

// askPhoneNow: whether to ask now; if so, it counts as asked.
func (a *app) askPhoneNow(name appstate.WAPatchName, now time.Time) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if last, ok := a.askedPhone[name]; ok && now.Sub(last) < askPhoneEvery {
		return false
	}
	a.askedPhone[name] = now
	return true
}

// nextSync: closed when the collection has next been synced whole.
func (a *app) nextSync(name appstate.WAPatchName) <-chan struct{} {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.syncs[name] == nil {
		a.syncs[name] = make(chan struct{})
	}
	return a.syncs[name]
}

func (a *app) onStateSynced(name appstate.WAPatchName) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if c := a.syncs[name]; c != nil {
		close(c)
		delete(a.syncs, name)
	}
}

// needState returns once the collection is here and can be changed.
func (a *app) needState(cli *whatsmeow.Client, name appstate.WAPatchName) error {
	ctx, cancel := ctx15()
	defer cancel()
	synced := a.nextSync(name)
	return waitState(ctx, cli.FetchAppState(ctx, name, false, true), synced)
}

// waitState: after a fetch that gave err, waits for the phone if it can help:
// with its copy, or with a key that whatsmeow has asked it for.
func waitState(ctx context.Context, err error, synced <-chan struct{}) error {
	if !badCopy(err) && !errors.Is(err, appstate.ErrKeyNotFound) {
		return err
	}
	select {
	case <-synced:
		return nil
	case <-ctx.Done():
		return errPhoneSilent
	}
}
