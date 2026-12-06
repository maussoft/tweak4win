//go:build windows

package ui

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/maussoft/tweak4win/internal/tweak"
)

// backend is what the window does to Windows. The demo has one that only
// pretends.
type backend interface {
	Read(t *tweak.Tweak) tweak.State
	Set(t *tweak.Tweak, on bool) error
	RestorePoint(ctx context.Context) error
}

// real changes Windows.
type real struct{}

func (real) Read(t *tweak.Tweak) tweak.State        { return tweak.Read(t) }
func (real) Set(t *tweak.Tweak, on bool) error      { return tweak.Set(t, on) }
func (real) RestorePoint(ctx context.Context) error { return tweak.RestorePoint(ctx) }

// demo shows a Windows 11 that was used for a while, and touches nothing.
type demo struct {
	mu     sync.Mutex
	states map[string]tweak.State
}

func newDemo() *demo {
	return &demo{states: map[string]tweak.State{
		"transparency": tweak.On, "game-dvr": tweak.Partly, "power-plan": tweak.Unavailable,
		"telemetry": tweak.On, "web-search": tweak.On, "tips": tweak.Partly, "recall": tweak.Unavailable,
		"dark-apps": tweak.On, "file-extensions": tweak.On, "hidden-files": tweak.Other,
		"system-responsiveness": tweak.Other,
	}}
}

func (d *demo) Read(t *tweak.Tweak) tweak.State {
	time.Sleep(10 * time.Millisecond)
	d.mu.Lock()
	defer d.mu.Unlock()
	if s, ok := d.states[t.ID]; ok {
		return s
	}
	return tweak.Off
}

func (d *demo) Set(t *tweak.Tweak, on bool) error {
	time.Sleep(200 * time.Millisecond)
	if t.ID == "maps-broker" && on {
		return errors.New("service MapsBroker: Access is denied. (demo)")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if on {
		d.states[t.ID] = tweak.On
	} else {
		d.states[t.ID] = tweak.Off
	}
	return nil
}

func (d *demo) RestorePoint(ctx context.Context) error {
	time.Sleep(1500 * time.Millisecond)
	return nil
}
