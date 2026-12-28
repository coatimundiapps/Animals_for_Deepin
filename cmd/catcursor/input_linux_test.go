//go:build linux

package main

import (
	"testing"
	"time"
)

func TestInputWheel(t *testing.T) {
	d := &inputDevice{}
	if got := d.handleEvent(inputEvent{Type: evRel, Code: relWheel, Value: 1}, time.Now()); got != 1 {
		t.Fatalf("wheel up = %d", got)
	}
	if got := d.handleEvent(inputEvent{Type: evRel, Code: relWheel, Value: -2}, time.Now()); got != -2 {
		t.Fatalf("wheel down = %d", got)
	}
	if got := d.handleEvent(inputEvent{Type: evRel, Code: relWheel, Value: 0}, time.Now()); got != 0 {
		t.Fatalf("zero wheel = %d", got)
	}
}

func TestInputTouchpadTwoFingers(t *testing.T) {
	d := &inputDevice{touchpad: true}
	now := time.Now()
	// Two fingers moving by 60 units each: one step after 100 units.
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTSlot, Value: 0}, now)
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTTouchingID, Value: 1}, now)
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTPositionY, Value: 500}, now)
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTSlot, Value: 1}, now)
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTTouchingID, Value: 2}, now)
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTPositionY, Value: 500}, now)
	if got := d.handleEvent(inputEvent{Type: evSyn, Code: synReport}, now); got != 0 {
		t.Fatalf("first frame = %d", got)
	}
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTSlot, Value: 0}, now)
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTPositionY, Value: 620}, now)
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTSlot, Value: 1}, now)
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTPositionY, Value: 620}, now)
	if got := d.handleEvent(inputEvent{Type: evSyn, Code: synReport}, now.Add(10*time.Millisecond)); got != 1 {
		t.Fatalf("scroll step = %d, want 1", got)
	}
	// Lifting one finger cancels two-finger scrolling.
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTSlot, Value: 1}, now)
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTTouchingID, Value: -1}, now)
	d.handleEvent(inputEvent{Type: evSyn, Code: synReport}, now.Add(20*time.Millisecond))
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTSlot, Value: 0}, now)
	d.handleEvent(inputEvent{Type: evAbs, Code: absMTPositionY, Value: 900}, now)
	if got := d.handleEvent(inputEvent{Type: evSyn, Code: synReport}, now.Add(30*time.Millisecond)); got != 0 {
		t.Fatalf("one finger produced scroll %d", got)
	}
}
