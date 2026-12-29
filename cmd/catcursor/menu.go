package main

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"catcursor/internal/cat"
)

const (
	toggle         = 1
	nap            = 2
	still          = 3
	reset          = 4
	quit           = 5
	settingsWindow = 6
	nextAnimal     = 7
	prevAnimal     = 8
	placeToy       = 9
	sizeFirst      = 20
	gapFirst       = 30
	speedFirst     = 40
	coatFirst      = 100 // last, with room for every animal
)

type option struct {
	id      int
	label   string
	checked bool
}
type group struct {
	title          string
	base, selected int
	labels         []string
}

// lang is the language used by the tray menu and the pause title.
func (a *app) lang() string { return EffectiveLanguage(a.settings.Language) }

func (a *app) groups() []group {
	s := a.settings
	lang := a.lang()
	names := make([]string, cat.Coats)
	for i := range names {
		names[i] = AnimalName(lang, cat.Coat(i))
	}
	return []group{
		{T(lang, "animal"), coatFirst, int(s.Coat), names},
		{T(lang, "size"), sizeFirst, slices.Index(cat.Heights[:], s.Size), []string{T(lang, "size_small"), T(lang, "size_medium"), T(lang, "size_large"), T(lang, "size_xl")}},
		{T(lang, "gap"), gapFirst, slices.Index(cat.Gaps[:], s.Gap), []string{T(lang, "gap_close"), T(lang, "gap_normal"), T(lang, "gap_wide")}},
		{T(lang, "speed"), speedFirst, slices.Index(cat.Speeds[:], s.Speed), []string{T(lang, "speed_slow"), T(lang, "speed_quick"), T(lang, "speed_instant")}},
	}
}

func (a *app) pauseTitle() string {
	lang := a.lang()
	name := T(lang, "cat")
	if a.settings.Coat.ZooIndex() >= 0 {
		name = strings.ToLower(AnimalName(lang, a.settings.Coat))
	}
	if a.paused {
		return fmt.Sprintf(T(lang, "resume"), name)
	}
	return fmt.Sprintf(T(lang, "pause"), name)
}

func (a *app) options() []option {
	lang := a.lang()
	return []option{{nap, T(lang, "opt_sleep"), !a.settings.NoSleep}, {still, T(lang, "opt_still"), a.settings.Still}}
}

func (a *app) choose(id int) bool {
	s := &a.settings
	switch {
	case id == quit:
		return true
	case id == settingsWindow:
		a.openPanel = true
		return false
	case id == nextAnimal:
		s.Coat = cat.Coat((int(s.Coat) + 1) % cat.Coats)
	case id == prevAnimal:
		s.Coat = cat.Coat((int(s.Coat) + cat.Coats - 1) % cat.Coats)
	case id == toggle:
		a.paused = !a.paused
		return false
	case id == placeToy:
		a.placingToy = !a.placingToy
		if a.placingToy {
			a.statusKey = "placing"
		} else {
			a.statusKey = "active"
		}
		return false
	case id == nap:
		s.NoSleep = !s.NoSleep
	case id == still:
		s.Still = !s.Still
	case id == reset:
		*s = cat.Defaults()
	case id >= coatFirst && id < coatFirst+cat.Coats:
		s.Coat = cat.Coat(id - coatFirst)
	case id >= sizeFirst && id < sizeFirst+4:
		s.Size = cat.Heights[id-sizeFirst]
	case id >= gapFirst && id < gapFirst+3:
		s.Gap = cat.Gaps[id-gapFirst]
	case id >= speedFirst && id < speedFirst+3:
		s.Speed = cat.Speeds[id-speedFirst]
	default:
		return false
	}
	a.commit()
	return false
}

func (a *app) commit() {
	a.follower = cat.Follower{}
	if err := save(a.settings, a.config); err != nil {
		logError("preferences: %v", err)
		fmt.Fprintln(os.Stderr, "Could not save preferences:", err)
	}
	if a.refresh != nil {
		a.refresh()
	}
}
