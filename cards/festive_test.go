package cards

import (
	"encoding/json"
	"testing"
	"time"
)

func TestSleepsUntilChristmas(t *testing.T) {
	syd, _ := time.LoadLocation("Australia/Sydney")
	for _, c := range []struct {
		at   time.Time
		want int
	}{
		{time.Date(2026, 12, 1, 7, 0, 0, 0, syd), 24},
		{time.Date(2026, 12, 24, 23, 59, 0, 0, syd), 1},
		{time.Date(2026, 12, 25, 0, 1, 0, 0, syd), 0},
		{time.Date(2026, 12, 26, 9, 0, 0, 0, syd), 364},
		{time.Date(2026, 11, 30, 9, 0, 0, 0, syd), 25},
	} {
		if got := sleepsUntilChristmas(c.at); got != c.want {
			t.Errorf("%v: %d sleeps, want %d", c.at, got, c.want)
		}
	}
}

func TestFestiveScenesRender(t *testing.T) {
	days := []time.Time{
		time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC), time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 24, 21, 0, 0, 0, time.UTC), time.Date(2026, 12, 25, 6, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 31, 23, 59, 0, 0, time.UTC), time.Date(2027, 1, 1, 0, 30, 0, 0, time.UTC),
	}
	for d := 1; d <= 31; d++ { // every day of December (the hashes change with the date)
		days = append(days, time.Date(2026, 12, d, 19, 0, 0, 0, time.UTC))
	}
	for _, name := range FestiveScenes {
		if festiveScenes[name] == nil {
			t.Fatalf("%s: not drawn", name)
		}
		for _, day := range days {
			spec := `{"type":"festive","lat":-33.9,"lon":151.2,"stockings":3,"scenes":["` + name + `"]}`
			c, err := New(json.RawMessage(spec), Env{})
			if err != nil {
				t.Fatal(err)
			}
			prev, _ := c.Render(day)
			changed := false
			for i := 1; i < 120; i++ {
				f, next := c.Render(day.Add(time.Duration(i) * 100 * time.Millisecond))
				if !next.After(day) {
					t.Fatalf("%s %v: frame %d not scheduled", name, day, i)
				}
				changed = changed || *f != *prev
				prev = f
			}
			if !changed {
				t.Fatalf("%s %v: never changes", name, day)
			}
		}
	}
}

func TestFestiveRotation(t *testing.T) {
	c, err := New(json.RawMessage(`{"type":"festive","tz":"Australia/Sydney","scene_seconds":5}`), Env{})
	if err != nil {
		t.Fatal(err)
	}
	f, _ := NewFestive(FestiveSpec{TZ: "Australia/Sydney", SceneSeconds: ptr(5)})
	now := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	seen := map[string]bool{}
	for i := 0; i < 400; i++ { // 40 s on screen: through every scene
		f.Render(now.Add(time.Duration(i) * 100 * time.Millisecond))
		seen[f.order[f.idx]] = true
	}
	if len(seen) != 5 {
		t.Fatalf("on screen, showed %v", seen)
	}
	first := f.order[f.idx]
	f.Render(now.Add(time.Minute)) // back on screen: the next scene
	if f.order[f.idx] == first {
		t.Fatalf("came back on screen still on %s", first)
	}
	if _, err := New(json.RawMessage(`{"type":"festive","scenes":["nope","elf"]}`), Env{}); err != nil {
		t.Fatal(err)
	}
	if c == nil {
		t.Fatal("no card")
	}
	// the elf is somewhere new each time it comes back
	spots := map[int]bool{}
	for v := 1; v <= 4; v++ {
		spots[(int(mix(daySeed(now), 91)%4)+v*(1+2*int(mix(daySeed(now), 92)%2)))%4] = true
	}
	if len(spots) != 4 {
		t.Fatalf("elf spots %v", spots)
	}
}

func BenchmarkFestive(b *testing.B) {
	for _, name := range FestiveScenes {
		b.Run(name, func(b *testing.B) {
			f, _ := NewFestive(FestiveSpec{Scenes: []string{name}})
			now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
			for i := 0; i < b.N; i++ {
				f.Render(now.Add(time.Duration(i) * 50 * time.Millisecond))
			}
		})
	}
}

func TestCardPanicIsContained(t *testing.T) {
	c, err := New(json.RawMessage(`{"type":"festive","scenes":["tree"]}`), Env{})
	if err != nil {
		t.Fatal(err)
	}
	festiveScenes["tree"] = func(*canvas, *scene) { panic("boom") }
	defer func() { festiveScenes["tree"] = treeScene }()
	f, next := c.Render(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	if f == nil || !next.After(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("no frame after a panic")
	}
}
