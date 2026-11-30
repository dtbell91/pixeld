package cards

import (
	"fmt"
	"math"
	"strings"
	"time"

	"pixeld/panel"
)

// The festive card: Christmas and New Year scenes drawn live, like the weather. Nothing is a fixed animation:
// every scene is drawn from the light's clock, the date and hashes of the two, so each day of December looks a
// little different (the tree's lights, decorations and presents, the town Santa flies over, which advent door
// opens) and each showing has something new (the elf has moved, a different sleigh run, other fireworks).

// FestiveSpec configures the festive card (JSON from Home Assistant).
type FestiveSpec struct {
	TZ  string   `json:"tz"`
	Lat *float64 `json:"lat"` // for the moon (which way it is lit)
	Lon *float64 `json:"lon"`
	// Scenes: which, in this order (see festiveScenes). Left out: the date's own, shuffled each day.
	Scenes       []string `json:"scenes"`
	SceneSeconds *float64 `json:"scene_seconds"` // how long each scene shows before the next (default 15)
	// Message scrolls along the bottom of every scene but the advent calendar (which has its own words).
	// Left out: the day's greeting, on the days that have one.
	Message      string `json:"message"`
	MessageColor *RGB   `json:"message_color"`
	Stockings    *int   `json:"stockings"` // stockings on the mantel (default 4, 0-6)
}

// festiveScenes are the scenes the card can draw, by name.
var festiveScenes = map[string]func(c *canvas, s *scene){
	"tree":      treeScene,
	"advent":    adventScene,
	"sleigh":    sleighScene,
	"fireplace": fireplaceScene,
	"elf":       elfScene,
	"fireworks": fireworksScene,
}

// FestiveScenes lists the scene names (for px/info and documentation).
var FestiveScenes = []string{"tree", "advent", "sleigh", "fireplace", "elf", "fireworks"}

const defaultSceneSeconds = 15.0

// scene is what a scene draws from.
type scene struct {
	t      float64   // seconds, from the clock (continuous across scenes)
	el     float64   // seconds since this scene came on screen
	now    time.Time // local time
	year   int
	month  time.Month
	day    int
	seed   int // the date: changes every day
	sleeps int // nights until Christmas (0 on Christmas Day)
	visit  int // how many times this scene has come on screen
	south  bool
	spec   *FestiveSpec
}

type Festive struct {
	spec     FestiveSpec
	loc      *time.Location
	dwell    float64
	order    []string
	orderFor int // the day seed the order was made for
	idx      int
	sceneAt  time.Time
	visits   map[string]int
	start    time.Time
	last     time.Time
	cv       canvas
}

func NewFestive(spec FestiveSpec) (*Festive, error) {
	f := &Festive{spec: spec, loc: time.UTC, visits: map[string]int{}, orderFor: -1}
	if spec.TZ != "" {
		l, err := time.LoadLocation(spec.TZ)
		if err != nil {
			return nil, fmt.Errorf("festive: %w", err)
		}
		f.loc = l
	}
	f.dwell = seconds(spec.SceneSeconds, defaultSceneSeconds, 3, 3600)
	return f, nil
}

func daySeed(t time.Time) int { return t.Year()*400 + t.YearDay() }

// sleepsUntilChristmas counts the nights until the next Christmas Day (0 on the day).
func sleepsUntilChristmas(t time.Time) int {
	today := time.Date(t.Year(), t.Month(), t.Day(), 12, 0, 0, 0, time.UTC)
	xmas := time.Date(t.Year(), 12, 25, 12, 0, 0, 0, time.UTC)
	if today.After(xmas) {
		xmas = xmas.AddDate(1, 0, 0)
	}
	return int(math.Round(xmas.Sub(today).Hours() / 24))
}

// defaultScenes are the scenes for the date: the elf and the advent calendar until Christmas, Santa every night
// up to and on Christmas, fireworks for New Year.
func defaultScenes(t time.Time) []string {
	m, d := t.Month(), t.Day()
	switch {
	case m == 12 && d <= 23:
		return []string{"tree", "advent", "sleigh", "fireplace", "elf"}
	case m == 12 && d == 24:
		return []string{"sleigh", "tree", "advent", "fireplace", "elf", "sleigh"}
	case m == 12 && d == 25:
		return []string{"tree", "fireplace", "sleigh", "advent"}
	case m == 12 && d <= 30:
		return []string{"tree", "fireplace", "sleigh"}
	case (m == 12 && d == 31) || (m == 1 && d == 1):
		return []string{"fireworks", "tree", "fireworks", "fireplace"}
	}
	return []string{"tree", "advent", "sleigh", "fireplace", "elf", "fireworks"}
}

// sceneOrder is the order the scenes show in today: the spec's, or the day's shuffled.
func (f *Festive) sceneOrder(t time.Time) []string {
	var names []string
	for _, n := range f.spec.Scenes {
		n = strings.ToLower(strings.TrimSpace(n))
		if _, ok := festiveScenes[n]; ok { // unknown names (a newer Home Assistant) are left out
			names = append(names, n)
		}
	}
	if len(names) > 0 {
		return names
	}
	names = defaultScenes(t)
	seed := daySeed(t)
	for i := len(names) - 1; i > 0; i-- {
		j := int(mix(seed, i) % uint32(i+1))
		names[i], names[j] = names[j], names[i]
	}
	for i := 1; i < len(names); i++ { // not the same scene twice running
		if names[i] == names[i-1] {
			k := (i + 1) % len(names)
			names[i], names[k] = names[k], names[i]
		}
	}
	return names
}

// Render draws the scene showing; each time the card comes back on screen it shows the next one, and on screen
// it moves on every scene_seconds, fading through black.
func (f *Festive) Render(now time.Time) (*panel.Frame, time.Time) {
	local := now.In(f.loc)
	if seed := daySeed(local); seed != f.orderFor {
		f.order, f.orderFor = f.sceneOrder(local), seed
		f.idx %= len(f.order)
	}
	n := len(f.order)
	if f.start.IsZero() || now.Sub(f.last) > 2*time.Second || now.Before(f.last) {
		if !f.start.IsZero() {
			f.idx = (f.idx + 1) % n
		}
		f.start, f.sceneAt = now, now
		f.visits[f.order[f.idx]]++
	}
	f.last = now
	el := now.Sub(f.sceneAt).Seconds()
	if n > 1 && el >= f.dwell {
		f.idx = (f.idx + 1) % n
		f.sceneAt, el = now, 0
		f.visits[f.order[f.idx]]++
	}
	name := f.order[f.idx]
	s := &scene{t: float64(now.UnixMilli()%(1<<40)) / 1000, el: el, now: local, year: local.Year(),
		month: local.Month(), day: local.Day(), seed: daySeed(local), sleeps: sleepsUntilChristmas(local),
		visit: f.visits[name], south: f.spec.Lat != nil && *f.spec.Lat < 0, spec: &f.spec}
	c := &f.cv
	*c = canvas{}
	festiveScenes[name](c, s)
	if name != "advent" {
		msg := f.spec.Message
		if msg == "" {
			msg = greeting(name, s)
		}
		k := col{255, 225, 160}
		if f.spec.MessageColor != nil {
			k = rgbc(*f.spec.MessageColor)
		}
		c.message(Printable(msg), el, k)
	}
	if n > 1 {
		if fade := clamp01(math.Min(el/0.4, (f.dwell-el)/0.4)); fade < 1 {
			for y := range c {
				for x := range c[y] {
					c[y][x] = scalec(c[y][x], fade)
				}
			}
		}
	}
	return c.frame(), now.Add(50 * time.Millisecond)
}

// greeting is the day's message for a scene, if it has one.
func greeting(name string, s *scene) string {
	switch {
	case s.month == 12 && s.day == 25 && (name == "tree" || name == "fireplace"):
		return "MERRY CHRISTMAS!"
	case s.month == 12 && s.day == 24 && name == "sleigh":
		return "SANTA IS ON HIS WAY!"
	case s.month == 1 && s.day == 1 && name == "fireworks":
		return fmt.Sprintf("HAPPY NEW YEAR %d!", s.year)
	}
	return ""
}

// message draws s along the bottom (scrolling if it doesn't fit), each letter outlined in the darkened scene.
func (c *canvas) message(s string, el float64, k col) {
	if s == "" {
		return
	}
	const y = 26
	w := TextWidth(s, 1)
	x := (panel.Size - w) / 2
	if w > panel.Size-2 {
		period := float64(w + panel.Size + 6)
		x = panel.Size - int(math.Mod(el*13, period))
	}
	var ink [panel.Size][panel.Size]bool
	for _, r := range s {
		g := glyph(r)
		for i := 0; i < 15; i++ {
			if px, py := x+i%3, y+i/3; g>>(14-i)&1 == 1 && inside(px, py) {
				ink[py][px] = true
			}
		}
		x += 4
	}
	for py := y - 1; py <= y+5 && py < panel.Size; py++ {
		for px := 0; px < panel.Size; px++ {
			if ink[py][px] {
				continue
			}
			for d := 0; d < 9; d++ {
				if qx, qy := px+d%3-1, py+d/3-1; inside(qx, qy) && ink[qy][qx] {
					c[py][px] = scalec(c[py][px], 0.25)
					break
				}
			}
		}
	}
	for py := range ink {
		for px := range ink[py] {
			if ink[py][px] {
				c[py][px] = k
			}
		}
	}
}

// ---------- drawing helpers shared by the scenes ----------

// sprite draws pixel art: one string per row, each byte a colour from pal ('.' and unknown bytes are clear);
// flip mirrors it left to right.
func (c *canvas) sprite(rows []string, x, y int, pal map[byte]col, flip bool, a float64) {
	for j, r := range rows {
		for i := 0; i < len(r); i++ {
			k, ok := pal[r[i]]
			if !ok {
				continue
			}
			xi := i
			if flip {
				xi = len(r) - 1 - i
			}
			c.blend(x+xi, y+j, k, a)
		}
	}
}

// pick is a hash as an index 0..n-1. Take the remainder before converting: on the light (armv7) int is 32 bits,
// and int(h) of a hash is negative half the time.
func pick(h uint32, n int) int { return int(h % uint32(n)) }

// gradient fills the panel from top to bottom.
func (c *canvas) gradient(top, bottom col) {
	for y := range c {
		k := lerpc(top, bottom, float64(y)/float64(panel.Size-1))
		for x := range c[y] {
			c[y][x] = k
		}
	}
}

// hue is a fully saturated colour around the colour wheel (0..1).
func hue(h float64) col {
	h = frac(h) * 6
	f := h - math.Floor(h)
	switch int(h) {
	case 0:
		return col{255, 255 * f, 0}
	case 1:
		return col{255 * (1 - f), 255, 0}
	case 2:
		return col{0, 255, 255 * f}
	case 3:
		return col{0, 255 * (1 - f), 255}
	case 4:
		return col{255 * f, 0, 255}
	}
	return col{255, 0, 255 * (1 - f)}
}

// bulb is a fairy light at brightness b (0..1): the bulb itself, and its light on the pixels around it.
func (c *canvas) bulb(x, y int, k col, b float64) {
	c.blend(x, y, lerpc(scalec(k, 0.4), k, b), 1)
	if b > 0.85 {
		c.blend(x, y, lerpc(k, col{255, 255, 255}, 0.55), (b-0.85)/0.15)
	}
	for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		c.glow(x+d[0], y+d[1], k, 0.28*b)
	}
}

// snowGround is snow from row y0 down, with glints.
func (c *canvas) snowGround(y0 int, t float64) {
	for y := y0; y < panel.Size; y++ {
		k := lerpc(col{185, 195, 222}, col{105, 115, 150}, float64(y-y0)/math.Max(1, float64(panel.Size-1-y0)))
		for x := 0; x < panel.Size; x++ {
			c[y][x] = k
		}
	}
	for i := 0; i < 3; i++ {
		life := int(math.Floor(t/1.1 + float64(i)/3))
		p := frac(t/1.1 + float64(i)/3)
		c.glow(int(mix(161+i, life)%32), y0+int(mix(171+i, life)%2), col{255, 255, 255}, math.Sin(math.Pi*p)*0.7)
	}
}

func (c *canvas) centred(s string, y int, k col) {
	c.text(s, (panel.Size-TextWidth(s, 1))/2, y, k, 1)
}

// fairyLights is a string of lights swagged across the top of the panel in the day's colours, twinkling.
func (c *canvas) fairyLights(t float64, seed int) {
	const swag = 32.0 / 3
	sag := func(x float64) float64 { return 0.2 + 2.6*math.Sin(math.Pi*frac(x/swag)) }
	for x := 0; x < panel.Size; x++ {
		c.dot(float64(x), sag(float64(x)), col{30, 55, 35}, 0.9, false, false)
	}
	set := lightSets[mix(seed, 5)%uint32(len(lightSets))]
	for i := 0; i < 12; i++ {
		x := swag/8 + float64(i)*swag/4
		k := hue(float64(i)/12 - t*0.1)
		if set != nil {
			k = set[i%len(set)]
		}
		b := 0.35 + 0.65*math.Pow(math.Max(0, math.Sin(tau*(t*(0.25+unit(i, seed)*0.35)+unit(i, seed+1)))), 2)
		c.bulb(int(math.Round(x)), int(math.Round(sag(x)+0.9)), k, b)
	}
}
