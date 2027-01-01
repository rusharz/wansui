package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/appstate"
)

func TestABadCollectionWaitsForThePhone(t *testing.T) {
	a := &app{askedPhone: map[appstate.WAPatchName]time.Time{}, syncs: map[appstate.WAPatchName]chan struct{}{}}
	name := appstate.WAPatchRegularHigh
	bad := fmt.Errorf("failed to verify snapshot: %w", appstate.ErrMismatchingLTHash)
	over, cancel := context.WithCancel(context.Background())
	cancel()

	if err := waitState(over, nil, a.nextSync(name)); err != nil {
		t.Errorf("a good one: %v", err)
	}
	offline := errors.New("offline")
	if err := waitState(context.Background(), offline, a.nextSync(name)); err != offline {
		t.Errorf("no connection: %v", err)
	}
	if err := waitState(over, bad, a.nextSync(name)); err != errPhoneSilent {
		t.Errorf("no answer: %v", err)
	}
	synced := a.nextSync(name)
	a.onStateSynced(appstate.WAPatchRegular)
	select {
	case <-synced:
		t.Error("another collection is not an answer")
	default:
	}
	a.onStateSynced(name)
	a.onStateSynced(name)
	if err := waitState(context.Background(), bad, synced); err != nil {
		t.Errorf("answered: %v", err)
	}
}

func TestThePhoneIsNotAskedAllTheTime(t *testing.T) {
	a := &app{askedPhone: map[appstate.WAPatchName]time.Time{}}
	now := time.Now()
	for i, c := range []struct {
		name  appstate.WAPatchName
		after time.Duration
		want  bool
	}{
		{appstate.WAPatchRegularHigh, 0, true},
		{appstate.WAPatchRegularHigh, time.Second, false},
		{appstate.WAPatchRegularLow, time.Second, true},
		{appstate.WAPatchRegularHigh, askPhoneEvery, true},
	} {
		if got := a.askPhoneNow(c.name, now.Add(c.after)); got != c.want {
			t.Errorf("%d: %v", i, got)
		}
	}
}
