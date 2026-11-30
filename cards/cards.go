package cards

import (
	"encoding/json"
	"fmt"
	"log"
	"runtime/debug"
	"time"

	"pixeld/panel"
)

// Badge is something the light is keeping track of that a card can make room for, e.g. a running timer.
type Badge struct {
	Text   string // short, e.g. "4:59"
	Color  RGB
	Paused bool // drawn blinking
}

// Env is what cards can draw on besides their spec.
type Env struct {
	// Badge reports the badge to show now, if any (nil: never).
	Badge func(now time.Time) (Badge, bool)
}

// Card draws a playlist item on the light.
type Card struct {
	Render func(now time.Time) (*panel.Frame, time.Time)
	// ShowsBadges: the card shows Env.Badge itself, so nothing needs drawing over it.
	ShowsBadges bool
}

// Types are the card types this build draws (announced to Home Assistant in px/info).
var Types = []string{"clock", "weather", "forecast", "festive"}

// New builds a card from its JSON spec: {"type": "clock", ...}. A card that panics while drawing shows a blank
// frame (and is logged) rather than taking pixeld down with it.
func New(spec json.RawMessage, env Env) (*Card, error) {
	c, err := newCard(spec, env)
	if err != nil {
		return nil, err
	}
	render, logged := c.Render, false
	c.Render = func(now time.Time) (f *panel.Frame, next time.Time) {
		defer func() {
			if r := recover(); r != nil {
				if !logged {
					log.Printf("cards: drawing %s: %v\n%s", spec, r, debug.Stack())
					logged = true
				}
				f, next = &panel.Frame{}, now.Add(time.Second)
			}
		}()
		return render(now)
	}
	return c, nil
}

func newCard(spec json.RawMessage, env Env) (*Card, error) {
	var head struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(spec, &head); err != nil {
		return nil, err
	}
	switch head.Type {
	case "clock":
		var s ClockSpec
		if err := json.Unmarshal(spec, &s); err != nil {
			return nil, err
		}
		c, err := NewClock(s)
		if err != nil {
			return nil, err
		}
		c.SetBadge(env.Badge)
		return &Card{Render: c.Render, ShowsBadges: c.badge != nil}, nil
	case "weather":
		var s WeatherSpec
		if err := json.Unmarshal(spec, &s); err != nil {
			return nil, err
		}
		w, err := NewWeather(s)
		if err != nil {
			return nil, err
		}
		return &Card{Render: w.Render}, nil
	case "forecast":
		var s ForecastSpec
		if err := json.Unmarshal(spec, &s); err != nil {
			return nil, err
		}
		f, err := NewForecast(s)
		if err != nil {
			return nil, err
		}
		return &Card{Render: f.Render}, nil
	case "festive":
		var s FestiveSpec
		if err := json.Unmarshal(spec, &s); err != nil {
			return nil, err
		}
		f, err := NewFestive(s)
		if err != nil {
			return nil, err
		}
		return &Card{Render: f.Render}, nil
	}
	return nil, fmt.Errorf("unknown card type %q", head.Type)
}
