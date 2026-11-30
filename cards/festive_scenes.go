package cards

import (
	"fmt"
	"math"

	"pixeld/panel"
)

var white = col{240, 242, 250}

// ---------- the tree ----------

// Fairy light colours (nil: a rainbow that moves along the string).
var lightSets = [][]col{
	{{255, 40, 40}, {40, 220, 60}, {60, 120, 255}, {255, 190, 40}, {220, 70, 255}},
	{{255, 215, 150}},
	{{255, 40, 40}, {40, 220, 60}},
	{{90, 150, 255}, {220, 235, 255}},
	{{255, 190, 40}, {255, 50, 40}},
	nil,
}

var baubleCols = []col{{220, 30, 40}, {230, 180, 50}, {60, 110, 230}, {200, 205, 220}, {170, 50, 200}}

var paperCols = []col{{200, 30, 40}, {30, 150, 60}, {40, 90, 200}, {220, 170, 40}, {150, 40, 170}, {220, 220, 230}}

// treeScene: a tree with fairy lights in the day's colours, running through their patterns, baubles, a star,
// and one more present under it every few days of December (all of them on Christmas Day).
func treeScene(c *canvas, s *scene) {
	c.gradient(col{2, 3, 14}, col{14, 16, 44})
	for i := 0; i < 9; i++ {
		c.twinkle(int(mix(s.seed+11, i)%32), int(mix(s.seed+12, i)%12), 0.2+unit(13, i)*0.3, unit(14, i), s.t,
			0.3+0.4*unit(15, i))
	}
	c.snow(s.t, snowOpts{x0: 0, x1: 32, y0: 0, y1: 27, n: 8, speed: 2, drift: 0.4, sway: 1, seed: s.seed, wrap: true})
	c.snowGround(28, s.t)

	const cx, y0, y1 = 16.0, 5.0, 25.0
	tiers := 3 + int(mix(s.seed, 1)%2)
	green := []col{{24, 104, 46}, {16, 88, 64}, {34, 112, 34}}[mix(s.seed, 2)%3]
	snowy := mix(s.seed, 3)%3 == 0
	hw := func(y float64) (float64, float64) { // half width, and how far down its tier (0..1)
		p := clamp01((y - y0) / (y1 - y0))
		q := frac(p * float64(tiers))
		if p >= 1 {
			q = 1
		}
		return (1.0 + 10*p) * (0.55 + 0.45*q), q
	}
	for y := int(y1) + 1; y <= int(y1)+2; y++ {
		for x := 15; x <= 17; x++ {
			c.blend(x, y, scalec(col{90, 52, 26}, 1.15-0.2*float64(x-15)), 1)
		}
	}
	for y := int(y0); y <= int(y1); y++ {
		w, q := hw(float64(y))
		for x := 0; x < panel.Size; x++ {
			dx := float64(x) - cx
			cov := clamp01(w + 0.5 - math.Abs(dx))
			if cov <= 0 {
				continue
			}
			shade := 0.55 + 0.35*q - 0.25*dx/math.Max(w, 1) + 0.35*(unit(x*31+y, s.seed)-0.5)
			k := scalec(green, shade)
			if snowy && q > 0.8 && unit(x+y*32, s.seed+9) > 0.35 {
				k = col{200, 215, 235}
			}
			c.blend(x, y, k, cov)
		}
	}

	// baubles, each with a glint that comes and goes
	nb := 4 + int(mix(s.seed, 6)%4)
	for i := 0; i < nb; i++ {
		y := y0 + 6 + unit(s.seed+20, i)*(y1-y0-8)
		w, _ := hw(y)
		x := cx + (unit(s.seed+21, i)*2-1)*math.Max(0, w-2)
		k := baubleCols[(pick(mix(s.seed, 22), len(baubleCols))+i)%len(baubleCols)]
		bx, by := int(math.Round(x)), int(math.Round(y))
		c.blend(bx, by, lerpc(k, white, 0.45), 1)
		c.blend(bx+1, by, k, 1)
		c.blend(bx, by+1, k, 1)
		c.blend(bx+1, by+1, scalec(k, 0.55), 1)
		if g := math.Sin(tau * (s.t*0.25 + unit(s.seed+23, i))); g > 0.9 {
			c.glow(bx, by, col{255, 255, 255}, (g-0.9)*8)
		}
	}

	// the lights spiral round the tree; only the ones in front show
	set := lightSets[(pick(mix(s.seed, 5), len(lightSets))+s.visit)%len(lightSets)]
	pattern := (pick(mix(s.seed, 4), 5) + int(s.t/10)) % 5
	turns := 3.0 + float64(mix(s.seed, 3)%2)
	const nl = 46
	for k := 0; k < nl; k++ {
		f := (float64(k) + 0.5) / nl
		y := y0 + 2.5 + f*(y1-y0-3)
		w, _ := hw(y)
		ang := f*turns*tau + 0.6
		if math.Cos(ang) < -0.25 {
			continue
		}
		x := cx + math.Sin(ang)*math.Max(0, w-0.8)
		var b float64
		switch pattern {
		case 0: // twinkle
			b = 0.3 + 0.7*math.Pow(math.Max(0, math.Sin(tau*(s.t*(0.3+unit(k, s.seed)*0.5)+unit(k, s.seed+1)))), 2)
		case 1: // chase down the tree
			b = 0.15 + 0.85*math.Pow(0.5+0.5*math.Cos(tau*(f*4-s.t*0.7)), 4)
		case 2: // every other light
			b = 0.2
			if (k+int(s.t/0.9))%2 == 0 {
				b = 1
			}
		case 3: // breathing together
			b = 0.35 + 0.65*(0.5+0.5*math.Sin(s.t*1.6))
		default: // steady, with sparkles
			b = 0.6
			if unit(k, int(s.t/0.15)+s.seed) > 0.9 {
				b = 1
			}
		}
		k2 := hue(f*2 - s.t*0.15)
		if set != nil {
			k2 = set[k%len(set)]
		}
		c.bulb(int(math.Round(x)), int(math.Round(y)), k2, 0.3+0.7*b)
	}

	// presents: the same ones each day, and more of them as Christmas comes
	n := 3
	switch {
	case s.month == 12 && s.day <= 24:
		n = 1 + (s.day-1)/3
	case s.month == 12 && s.day <= 26:
		n = 10
	}
	slots := []int{10, 22, 6, 25, 13, 19, 2, 29, 16, 8}
	for i := 0; i < n && i < len(slots); i++ {
		h := mix(s.year, i)
		w, ht := 3+int(h%3), 2+int(h>>4%3)
		paper := paperCols[h>>8%uint32(len(paperCols))]
		ribbon := col{255, 215, 90}
		if h>>12%2 == 0 {
			ribbon = white
		}
		if paper == paperCols[5] || paper == paperCols[3] {
			ribbon = col{210, 30, 40}
		}
		c.present(slots[i]-w/2, 27, w, ht, paper, ribbon)
	}

	// the star on top, glowing, with a glint now and then
	pulse := 0.5 + 0.5*math.Sin(s.t*2.2)
	for y := 0; y < 7; y++ {
		for x := 11; x <= 21; x++ {
			d := math.Hypot(float64(x)-16, float64(y)-2.5)
			c.glow(x, y, col{255, 170, 40}, (0.12+0.1*pulse)*math.Exp(-d/1.8))
		}
	}
	star := lerpc(col{255, 205, 60}, col{255, 245, 190}, pulse*0.6)
	c.sprite([]string{"..#..", "#####", ".###.", ".#.#."}, 14, 1, map[byte]col{'#': star}, false, 1)
	if g := frac(s.t / 5.5); g < 0.12 {
		a := math.Sin(math.Pi * g / 0.12)
		for _, d := range [][2]int{{0, -2}, {0, 4}, {-4, 1}, {4, 1}, {0, -3}, {-5, 1}, {5, 1}} {
			c.glow(16+d[0], 1+d[1], col{255, 240, 200}, a*0.6)
		}
	}
}

// present is a wrapped box w×h standing on row bottom, with a ribbon both ways and a bow.
func (c *canvas) present(x, bottom, w, h int, paper, ribbon col) {
	top := bottom - h + 1
	for y := top; y <= bottom; y++ {
		for i := x; i < x+w; i++ {
			k := paper
			if i == x+w/2 || (h >= 3 && y == top+h/2) {
				k = ribbon
			}
			switch {
			case y == top:
				k = lerpc(k, white, 0.2)
			case i == x+w-1:
				k = scalec(k, 0.65)
			}
			c.blend(i, y, k, 1)
		}
	}
	c.blend(x+w/2-1, top-1, ribbon, 1)
	c.blend(x+w/2+1, top-1, ribbon, 1)
}

// ---------- the advent calendar ----------

var doorCols = []col{{170, 30, 40}, {30, 120, 60}, {190, 150, 50}, {200, 200, 215}}

var treatCols = []col{{255, 200, 60}, {230, 40, 50}, {60, 200, 80}, {200, 210, 235}, {150, 85, 40}, {255, 120, 180}}

// perm is a shuffle of 0..n-1.
func perm(n, seed int) []int {
	p := make([]int, n)
	for i := range p {
		p[i] = i
	}
	for i := n - 1; i > 0; i-- {
		j := int(mix(seed, i) % uint32(i+1))
		p[i], p[j] = p[j], p[i]
	}
	return p
}

// adventScene: 24 doors in a different order each year, a door opened for every day so far and today's
// swinging open as the scene starts, and the sleeps left until Christmas.
func adventScene(c *canvas, s *scene) {
	c.gradient(col{46, 6, 12}, col{18, 3, 8})
	for i := 0; i < 6; i++ { // gold flecks on the board
		p := frac(s.t/2.3 + unit(41, i))
		x, y := int(mix(42+int(s.t/2.3+unit(41, i)), i)%32), int(mix(43+int(s.t/2.3+unit(41, i)), i)%21)
		c.glow(x, y, col{255, 200, 90}, 0.35*math.Sin(math.Pi*p))
	}
	order := perm(24, s.year*7+1)
	opened, today := 0, 0
	switch {
	case s.month == 12 && s.day <= 24:
		opened, today = s.day-1, s.day
	case s.month == 12 || s.month == 1:
		opened = 24
	}
	for pos := 0; pos < 24; pos++ {
		n := order[pos] + 1
		x, y := 1+(pos%6)*5, 1+(pos/6)*5
		dk := doorCols[n%len(doorCols)]
		switch {
		case n <= opened:
			c.openDoor(x, y, n, dk, 1, s.month == 12 && s.day == 25, s.t)
		case n == today:
			if prog := clamp01((s.el - 0.9) / 0.9); prog > 0 {
				c.openDoor(x, y, n, dk, prog, true, s.t)
			} else {
				c.closedDoor(x, y, dk, 0.25+0.25*math.Sin(s.t*8))
			}
		default:
			c.closedDoor(x, y, dk, 0)
		}
	}
	gold := lerpc(col{255, 180, 50}, col{255, 240, 170}, 0.5+0.5*math.Sin(s.t*3))
	l1, l2 := fmt.Sprint(s.sleeps), "SLEEPS"
	switch {
	case s.sleeps == 1:
		l1, l2 = "XMAS", "EVE!"
	case s.sleeps == 0:
		l1, l2 = "MERRY", "XMAS!"
	}
	c.centred(l1, 21, gold)
	c.centred(l2, 27, col{220, 210, 200})
}

func (c *canvas) closedDoor(x, y int, k col, hl float64) {
	for j := 0; j < 4; j++ {
		for i := 0; i < 4; i++ {
			d := k
			switch {
			case i == 0 || j == 0:
				d = lerpc(k, white, 0.25)
			case i == 3 || j == 3:
				d = scalec(k, 0.6)
			}
			c.blend(x+i, y+j, lerpc(d, white, hl), 1)
		}
	}
}

// openDoor: the treat inside, and the door swung open on its left hinge (prog 0 shut .. 1 open).
func (c *canvas) openDoor(x, y, n int, k col, prog float64, sparkle bool, t float64) {
	for j := 0; j < 4; j++ {
		for i := 0; i < 4; i++ {
			c.blend(x+i, y+j, col{12, 4, 6}, 1)
		}
	}
	tk := treatCols[n%len(treatCols)]
	c.blend(x+1, y+1, lerpc(tk, white, 0.4), 1)
	c.blend(x+2, y+1, tk, 1)
	c.blend(x+1, y+2, tk, 1)
	c.blend(x+2, y+2, scalec(tk, 0.6), 1)
	if sparkle {
		if g := math.Sin(tau * (t*0.4 + float64(n)*0.37)); g > 0.6 {
			c.glow(x+1, y+1, col{255, 255, 255}, (g-0.6)*1.5)
		}
	}
	if prog < 1 { // still swinging: narrower as it turns, catching the light
		w := int(math.Round(4 * (1 - prog)))
		lit := lerpc(k, white, 0.4*math.Sin(math.Pi*prog))
		for j := 0; j < 4; j++ {
			for i := 0; i < max(1, w); i++ {
				c.blend(x+i, y+j, lit, 1)
			}
		}
		return
	}
	for j := 0; j < 4; j++ {
		c.blend(x-1, y+j, scalec(k, 0.8), 1)
	}
}

// ---------- Santa's sleigh ----------

var sleighRows = []string{
	".w.......",
	"rrr......",
	".fw..kk..",
	"RwwRkkkRR",
	"RRRRRRRR.",
	".G....G..",
	"GGGGGGGGG",
}

var reindeerA = []string{
	"...a.a.",
	"....a..",
	"....bbn",
	"wbbbbb.",
	".bbbb..",
	".b..b..",
}

var reindeerB = []string{
	"...a.a.",
	"....a..",
	"....bbn",
	"wbbbbb.",
	".bbbb..",
	"b....b.",
}

// sleighScene: Santa and his reindeer over a snowy town (a different one each day), the moon at its real phase,
// a new run every few seconds: either way, high or low, Rudolph's nose lighting the way.
func sleighScene(c *canvas, s *scene) {
	c.gradient(col{2, 3, 16}, col{34, 38, 88})
	for i := 0; i < 16; i++ {
		c.twinkle(int(mix(s.seed+51, i)%32), int(mix(s.seed+52, i)%20), 0.15+unit(53, i)*0.35, unit(54, i), s.t,
			0.35+0.5*unit(55, i))
	}
	mx := 6.0
	if mix(s.seed, 56)%2 == 1 {
		mx = 25
	}
	c.moon(mx, 6, 3.2, moonAge(s.now), s.south, 1)

	// the flight: a new pass every 10 s, 6.5 s across
	const period, across = 10.0, 6.5
	k := int(math.Floor(s.t / period))
	ph := (s.t - float64(k)*period) / across
	dir := 1.0
	if unit(s.seed+57, k) < 0.5 {
		dir = -1
	}
	base := 6 + unit(s.seed+58, k)*7
	pathY := func(xp float64) float64 { return base + 2.2*math.Sin(xp*0.14+float64(k)*1.7) }
	const length = 34.0
	head := -4 + ph*(40+length)
	at := func(o float64) (float64, float64) { // where the part o px behind the head is
		xp := head - o
		x := xp
		if dir < 0 {
			x = 31 - xp
		}
		return x, pathY(xp)
	}
	flying := ph >= 0 && ph <= 1
	if flying { // a trail of sparkles from the sleigh
		for j := 1; j <= 16; j++ {
			x, y := at(26 + float64(j)*1.1)
			tw := unit(j, int(s.t*8))
			c.dot(x, y+4, col{255, 215, 130}, (1-float64(j)/17)*(0.3+0.7*tw), true, false)
		}
	}

	c.town(s)

	if !flying {
		return
	}
	legs := reindeerA
	if int(s.t*7)%2 == 1 {
		legs = reindeerB
	}
	deer := map[byte]col{'b': {165, 105, 55}, 'a': {225, 195, 140}, 'n': {50, 25, 15}, 'w': {230, 225, 215}}
	for i, o := range []float64{0, 8, 16} {
		x, y := at(o + 6)
		y += 0.6 * math.Sin(s.t*7+float64(i))
		ix, iy := int(math.Round(x)), int(math.Round(y))
		if dir < 0 {
			ix -= 0
		} else {
			ix -= 6
		}
		pal := deer
		c.sprite(legs, ix, iy-1, pal, dir < 0, 1)
		if i == 0 { // Rudolph
			nx := ix + 6
			if dir < 0 {
				nx = ix
			}
			glow := 0.6 + 0.4*math.Sin(s.t*5)
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					c.glow(nx+dx, iy+1+dy, col{255, 30, 20}, glow*0.35*math.Exp(-math.Hypot(float64(dx), float64(dy))/1.1))
				}
			}
			c.blend(nx, iy+1, col{255, 50, 40}, 1)
			c.glow(nx, iy+1, col{255, 200, 180}, 0.3*glow)
		}
	}
	// reins from the sleigh to the reindeer
	for o := 18.0; o <= 24; o += 0.5 {
		x, y := at(o)
		c.dot(x, y+2.5, col{200, 160, 80}, 0.6, false, true)
	}
	x, y := at(25)
	ix, iy := int(math.Round(x)), int(math.Round(y))
	if dir > 0 {
		ix -= 8
	}
	c.sprite(sleighRows, ix, iy-1, map[byte]col{'w': white, 'r': {220, 30, 40}, 'f': {245, 190, 160},
		'R': {175, 22, 32}, 'k': {150, 100, 50}, 'G': {230, 180, 60}}, dir < 0, 1)
}

// town is a row of snowy roofs along the bottom, windows lit (and now and then one going on or off), smoke from
// the chimneys.
func (c *canvas) town(s *scene) {
	x := -1 - int(mix(s.seed, 60)%3)
	for i := 0; x < panel.Size; i++ {
		h := mix(s.seed+61, i)
		w := 5 + int(h%4)
		ht := 3 + int(h>>3%4)
		top := 30 - ht
		wall := scalec(col{9, 8, 16}, 0.8+0.4*unit(s.seed+62, i))
		pitched := h>>6%3 != 0
		for y := top; y <= 30; y++ {
			for xx := x; xx < x+w; xx++ {
				c.blend(xx, y, wall, 1)
			}
		}
		roofTop := top
		if pitched { // a pitched roof, snow along its slopes
			rh := (w + 1) / 2
			for r := 1; r <= rh; r++ {
				for xx := x + r - 1; xx <= x+w-r; xx++ {
					c.blend(xx, top-r, scalec(wall, 1.4), 1)
				}
				c.blend(x+r-1, top-r, col{200, 210, 232}, 1)
				c.blend(x+w-r, top-r, col{170, 180, 210}, 1)
			}
			roofTop = top - rh
		} else {
			for xx := x; xx < x+w; xx++ {
				c.blend(xx, top-1, col{195, 205, 230}, 1)
			}
			roofTop = top - 1
		}
		if h>>9%3 == 0 { // a chimney, smoking
			cx := x + w - 2
			for y := roofTop + 1; y >= roofTop-1; y-- {
				c.blend(cx, y, col{80, 40, 36}, 1)
			}
			c.blend(cx, roofTop-2, col{200, 210, 232}, 1)
			for j := 0; j < 5; j++ {
				p := frac(s.t*0.22 + float64(j)/5 + unit(i, 63))
				c.dot(float64(cx)+p*3+0.5*math.Sin(s.t+float64(j)), float64(roofTop-3)-p*9, col{120, 120, 140},
					(1-p)*0.35, false, false)
			}
		}
		for wy := top + 1; wy < 30; wy += 2 {
			for wx := x + 1; wx < x+w-1; wx += 2 {
				id := wx*37 + wy
				lit := unit(s.seed+64, id) < 0.55
				if win := int(s.t/17 + unit(65, id)); unit(66+win, id) < 0.08 {
					lit = !lit
				}
				if lit {
					c.blend(wx, wy, scalec(col{255, 190, 90}, 0.75+0.25*unit(s.seed+67, id)), 1)
				}
			}
		}
		x += w + int(h>>11%2)
	}
	for xx := 0; xx < panel.Size; xx++ {
		c.blend(xx, 31, col{170, 180, 210}, 1)
	}
}

// ---------- the fireplace ----------

var stockingRows = []string{
	"wwww",
	".ss.",
	".ss.",
	".sss",
	".sss",
	"..ss",
}

var stockingCols = [][2]col{{{200, 25, 35}, {200, 25, 35}}, {{30, 140, 60}, {30, 140, 60}},
	{{200, 25, 35}, {235, 235, 240}}, {{30, 140, 60}, {200, 25, 35}}, {{60, 90, 200}, {235, 235, 240}}}

// fireplaceScene: a fire burning in a brick fireplace and lighting the room, stockings on the mantel (full on
// Christmas morning), a wreath with lights and candles.
func fireplaceScene(c *canvas, s *scene) {
	g := 0.82 + 0.1*math.Sin(s.t*7.3) + 0.08*math.Sin(s.t*13.1+1) // the fire's light
	lit := func(x, y int) float64 {
		return 0.6 + 0.75*g*math.Exp(-math.Hypot(float64(x)-16, float64(y)-25)/13)
	}
	for y := 0; y < panel.Size; y++ { // wallpaper
		for x := 0; x < panel.Size; x++ {
			k := col{44, 24, 34}
			if x%4 == 1 {
				k = col{58, 32, 42}
			}
			c[y][x] = scalec(k, lit(x, y))
		}
	}
	for y := 14; y <= 29; y++ { // the brick surround
		for x := 3; x <= 28; x++ {
			row := (y - 14) / 3
			k := col{150, 62, 42}
			id := ((x + (row%2)*2) / 4) + row*10
			k = scalec(k, 0.75+0.35*unit(id, 81))
			if (y-14)%3 == 2 || (x+(row%2)*2)%4 == 0 {
				k = col{62, 44, 40}
			}
			c[y][x] = scalec(k, lit(x, y))
		}
	}
	for y := 19; y <= 29; y++ { // the opening
		for x := 9; x <= 22; x++ {
			if y == 19 && (x == 9 || x == 22) {
				continue
			}
			c[y][x] = col{8, 4, 4}
		}
	}
	// logs, then the flames over them
	for x := 11; x <= 20; x++ {
		c.blend(x, 28, col{70, 40, 20}, 1)
		c.blend(x, 27, col{95, 55, 28}, 1)
	}
	c.blend(11, 27, col{150, 110, 70}, 1)
	c.blend(20, 28, col{150, 110, 70}, 1)
	for x := 10; x <= 21; x++ {
		env := math.Sin(math.Pi * (float64(x) - 9.2) / 12.6)
		h := (2 + 8*env) * (0.7 + 0.2*math.Sin(s.t*6.3+float64(x)*1.7) + 0.15*math.Sin(s.t*11.1+float64(x)*0.7))
		if tongue := frac(s.t*1.3 + unit(x, 86)); unit(x, int(s.t*1.3+unit(x, 86))) < 0.35 { // a tongue licking up
			h += 3 * math.Sin(math.Pi*tongue) * env
		}
		for y := 19; y <= 27; y++ {
			d := 27.5 - float64(y)
			v := clamp01(1-d/h) * (0.85 + 0.15*math.Sin(s.t*13+float64(x)*2.1+float64(y)))
			if v <= 0 {
				continue
			}
			c.blend(x, y, fireRamp(v), clamp01(v*2.5))
		}
	}
	for i := 0; i < 4; i++ { // embers
		p := frac(s.t*0.55 + float64(i)/4)
		life := int(s.t*0.55 + float64(i)/4)
		x := 12 + unit(i, life)*8 + 0.8*math.Sin(s.t*3+float64(i))
		y := 25 - p*7
		c.dot(x, y, col{255, 140, 40}, (1-p)*0.9, true, true)
	}
	for x := 3; x <= 28; x++ { // hearth
		c.blend(x, 30, scalec(col{110, 100, 105}, lit(x, 30)), 1)
		c.blend(x, 31, scalec(col{70, 64, 70}, lit(x, 31)), 1)
	}
	for x := 1; x <= 30; x++ { // mantel
		c.blend(x, 12, scalec(col{135, 85, 45}, lit(x, 12)), 1)
		c.blend(x, 13, scalec(col{90, 54, 28}, lit(x, 13)), 1)
	}

	// the wreath, with its lights twinkling
	for y := 0; y <= 11; y++ {
		for x := 10; x <= 22; x++ {
			d := math.Hypot(float64(x)-16, float64(y)-5.5)
			if cov := clamp01(1.4 - math.Abs(d-3.6)); cov > 0 {
				k := scalec(col{40, 140, 55}, 0.65+0.5*unit(x*13+y, 82)-0.2*(float64(y)-5.5)/4)
				c.blend(x, y, scalec(k, lit(x, y)), cov)
			}
		}
	}
	set := lightSets[mix(s.seed, 83)%uint32(len(lightSets))]
	for i := 0; i < 8; i++ {
		a := tau*float64(i)/8 + 0.2
		x, y := int(math.Round(16+3.6*math.Cos(a))), int(math.Round(5.5+3.6*math.Sin(a)))
		k := hue(float64(i)/8 + s.t*0.1)
		if set != nil {
			k = set[i%len(set)]
		}
		c.bulb(x, y, k, 0.3+0.7*math.Pow(math.Max(0, math.Sin(tau*(s.t*0.4+unit(i, s.seed+84)))), 2))
	}
	c.sprite([]string{"r.r", ".r.", "r.r"}, 15, 9, map[byte]col{'r': {210, 30, 40}}, false, 1)

	// candles on the mantel
	for _, x := range []int{3, 28} {
		for y := 9; y <= 11; y++ {
			c.blend(x, y, scalec(col{235, 225, 195}, lit(x, y)), 1)
		}
		fl := 0.75 + 0.25*math.Sin(s.t*17+float64(x))
		c.blend(x, 8, lerpc(col{255, 140, 40}, col{255, 235, 160}, fl), 1)
		c.glow(x, 7, col{255, 170, 60}, 0.35*fl)
		for _, d := range [][2]int{{-1, 8}, {1, 8}, {0, 6}} {
			c.glow(x+d[0], d[1], col{255, 150, 50}, 0.18*fl)
		}
	}

	// stockings
	n := 4
	if s.spec.Stockings != nil {
		n = max(0, min(6, *s.spec.Stockings))
	}
	full := s.month == 12 && s.day >= 25 && s.day <= 26
	for i := 0; i < n; i++ {
		x := 3 + int(math.Round((float64(i)+0.5)*26/float64(n))) - 2
		pair := stockingCols[(pick(mix(s.year, 85), len(stockingCols))+i)%len(stockingCols)]
		for j, r := range stockingRows {
			k := pair[0]
			if j%2 == 0 {
				k = pair[1]
			}
			c.sprite([]string{r}, x, 14+j, map[byte]col{'w': scalec(white, lit(x, 14)),
				's': scalec(k, lit(x, 14+j))}, false, 1)
		}
		if full { // presents poking out of the top
			k := paperCols[(i+2)%len(paperCols)]
			c.blend(x+1, 13, k, 1)
			c.blend(x+2, 13, scalec(k, 0.7), 1)
			c.blend(x+2, 12, col{255, 215, 90}, 1)
		}
	}
}

func fireRamp(v float64) col {
	stops := []struct {
		v float64
		k col
	}{{0, col{110, 10, 0}}, {0.3, col{220, 40, 0}}, {0.55, col{255, 115, 0}}, {0.8, col{255, 200, 40}},
		{1, col{255, 245, 180}}}
	for i := 1; i < len(stops); i++ {
		if v <= stops[i].v {
			return lerpc(stops[i-1].k, stops[i].k, (v-stops[i-1].v)/(stops[i].v-stops[i-1].v))
		}
	}
	return stops[len(stops)-1].k
}

// ---------- the elf ----------

var elfSitting = []string{
	"....r..",
	"...rr..",
	"..rrr..",
	".rrrrr.",
	".fffff.",
	".fffff.",
	".pfffp.",
	"wwwwwww",
	"hrrrrrh",
	".rrrrr.",
	".rr.rr.",
	".rr.rr.",
	".ww.ww.",
}

var elfHanging = []string{
	"h.....h",
	"d...r.d",
	"d..rr.d",
	"d.rrr.d",
	"drrrrrd",
	"dfffffd",
	"dfffffd",
	".pfffp.",
	"wwwwwww",
	".rrrrr.",
	".rr.rr.",
	".rr.rr.",
	".ww.ww.",
}

var elfPal = map[byte]col{'r': {210, 25, 35}, 'd': {165, 18, 28}, 'f': {245, 195, 165}, 'p': {245, 150, 150},
	'w': {240, 240, 245}, 'h': {235, 185, 155}}

// elfScene: the elf in a new spot every time the scene comes back (never seen moving, of course: just settling
// as you look), glancing about and blinking.
func elfScene(c *canvas, s *scene) {
	for y := 0; y < panel.Size; y++ {
		for x := 0; x < panel.Size; x++ {
			k := lerpc(col{30, 32, 50}, col{20, 22, 36}, float64(y)/31)
			if (x+y/4*2)%4 == 0 && y%4 == 1 {
				k = lerpc(k, col{70, 60, 90}, 0.4)
			}
			c[y][x] = k
		}
	}
	// a picture on the wall: a snowy hill and a little tree
	for y := 1; y <= 9; y++ {
		for x := 1; x <= 10; x++ {
			k := col{170, 130, 50}
			if x > 1 && x < 10 && y > 1 && y < 9 {
				k = lerpc(col{20, 30, 80}, col{50, 60, 120}, float64(y-2)/6)
				if float64(y) > 6.5+0.6*math.Sin(float64(x)*0.9) {
					k = col{200, 210, 230}
				}
			}
			if x == 1 || y == 1 {
				k = lerpc(k, white, 0.15)
			}
			c.blend(x, y, k, 1)
		}
	}
	c.sprite([]string{".g.", ".g.", "ggg", ".b."}, 6, 3, map[byte]col{'g': {40, 120, 60}, 'b': {100, 60, 30}}, false, 1)
	c.glow(3, 3, col{255, 255, 220}, 0.6) // a star in the picture

	spot := (int(mix(s.seed, 91)%4) + s.visit*(1+2*int(mix(s.seed, 92)%2))) % 4
	settle := 0.0
	if s.el < 0.35 {
		settle = -2 * (1 - ease(s.el/0.35))
	}
	eyes := int(mix(s.seed+93, int(s.t/1.7))%3) - 1
	blink := frac(s.t/3.7+unit(s.seed, 94)) < 0.05

	// the shelf, and a garland of lights swagged under it
	for x := 1; x <= 30; x++ {
		c.blend(x, 18, col{140, 90, 50}, 1)
		c.blend(x, 19, col{95, 58, 30}, 1)
	}
	for x := 1; x <= 30; x++ {
		u := frac((float64(x) - 1) / 9.67)
		y := 20 + 2.2*math.Sin(math.Pi*u)
		c.dot(float64(x), y, col{30, 100, 45}, 1, false, false)
		c.dot(float64(x), y+0.6, col{20, 70, 30}, 0.6, false, false)
	}
	set := lightSets[pick(mix(s.seed, 95), len(lightSets))]
	for i := 0; i < 9; i++ {
		x := 2 + i*3 + i/3
		u := frac((float64(x) - 1) / 9.67)
		k := hue(float64(i)/9 - s.t*0.1)
		if set != nil {
			k = set[i%len(set)]
		}
		c.bulb(x, int(math.Round(21+2.2*math.Sin(math.Pi*u))), k,
			0.35+0.65*math.Pow(math.Max(0, math.Sin(tau*(s.t*0.35+unit(i, s.seed+96)))), 2))
	}

	elf := func(rows []string, x, y int) {
		y += int(math.Round(settle))
		c.sprite(rows, x, y, elfPal, false, 1)
		ey := y + 5
		if rows[0][0] == 'h' { // hanging: the face is a row lower
			ey++
		}
		if blink {
			c.blend(x+2, ey, scalec(elfPal['f'], 0.7), 1)
			c.blend(x+4, ey, scalec(elfPal['f'], 0.7), 1)
		} else {
			c.blend(x+2+eyes, ey, col{25, 35, 70}, 1)
			c.blend(x+4+eyes, ey, col{25, 35, 70}, 1)
		}
		if s.el < 0.8 { // a little magic as it lands
			for i := 0; i < 6; i++ {
				a := tau * float64(i) / 6
				r := 2 + s.el*6
				c.glow(x+3+int(math.Round(math.Cos(a)*r)), y+6+int(math.Round(math.Sin(a)*r)), col{255, 220, 120},
					0.8*(1-s.el/0.8))
			}
		}
	}
	books := func() {
		for i, b := range [][2]int{{18, 7}, {20, 6}, {22, 5}, {24, 6}, {26, 7}} {
			k := []col{{150, 40, 50}, {40, 90, 140}, {170, 140, 50}, {50, 120, 70}, {120, 60, 130}}[i]
			for y := 18 - b[1]; y < 18; y++ {
				c.blend(b[0], y, k, 1)
				c.blend(b[0]+1, y, scalec(k, 0.7), 1)
			}
			c.blend(b[0], 18-b[1]+1, lerpc(k, white, 0.5), 1)
		}
	}
	mug := func() {
		for y := 12; y <= 17; y++ {
			for x := 3; x <= 9; x++ {
				k := white
				if y == 14 || y == 15 {
					k = col{200, 30, 40}
				}
				if x == 9 {
					k = scalec(k, 0.7)
				}
				c.blend(x, y, k, 1)
			}
		}
		c.blend(10, 13, scalec(white, 0.8), 1)
		c.blend(11, 14, scalec(white, 0.8), 1)
		c.blend(11, 15, scalec(white, 0.8), 1)
		c.blend(10, 16, scalec(white, 0.8), 1)
	}
	c.floorAndTrain(s)
	switch spot {
	case 0: // sitting on the edge of the shelf
		books()
		mug()
		elf(elfSitting, 11, 8)
	case 1: // peeking over the books
		mug()
		elf(elfSitting, 20, 3)
		books()
	case 2: // in the mug
		books()
		elf(elfSitting, 3, 6)
		mug()
	default: // hanging from the shelf
		books()
		mug()
		elf(elfHanging, 12, 19)
	}
}

// ---------- fireworks ----------

var fireworkCols = []col{{255, 60, 60}, {60, 255, 100}, {255, 200, 60}, {80, 140, 255}, {200, 80, 255},
	{255, 255, 255}, {255, 110, 190}, {60, 230, 255}}

// fireworksScene: rockets over a city by the water, bursting as peonies, rings, gold willows and glitter, the
// show reflected in the water.
func fireworksScene(c *canvas, s *scene) {
	c.gradient(col{1, 2, 12}, col{48, 28, 70})
	for i := 0; i < 8; i++ {
		c.twinkle(int(mix(101, i)%32), int(mix(102, i)%14), 0.2+unit(103, i)*0.3, unit(104, i), s.t, 0.3)
	}
	for i := 0; i < 5; i++ {
		c.firework(s, i)
	}
	// the skyline
	x := 0
	for i := 0; x < panel.Size; i++ {
		h := mix(s.seed+110, i)
		w := 3 + int(h%4)
		top := 27 - (1 + int(h>>3%8))
		for y := top; y <= 27; y++ {
			for xx := x; xx < x+w; xx++ {
				c.blend(xx, y, col{5, 5, 11}, 1)
				if y > top && (xx-x)%2 == 1 && (y-top)%2 == 1 && unit(xx*31+y, s.seed+111) < 0.4 {
					c.blend(xx, y, col{200, 170, 90}, 0.7)
				}
			}
		}
		if h>>7%4 == 0 && top > 20 {
			for y := top - 2; y < top; y++ {
				c.blend(x+w/2, y, col{5, 5, 11}, 1)
			}
			if int(s.t)%2 == 0 {
				c.blend(x+w/2, top-3, col{255, 40, 40}, 0.8)
			}
		}
		x += w + int(h>>10%2)
	}
	// the water: the sky above, rippling
	for y := 28; y < panel.Size; y++ {
		src := 27 - (y-27)*3
		for x := 0; x < panel.Size; x++ {
			sx := x + int(math.Round(0.9*math.Sin(s.t*3+float64(y)*1.9+float64(x)*0.3)))
			sx = max(0, min(panel.Size-1, sx))
			c[y][x] = lerpc(col{2, 4, 14}, c[src][sx], 0.45)
		}
	}
}

// firework is one launch slot: a rocket climbing, then a burst falling and fading, then the next.
func (c *canvas) firework(s *scene, i int) {
	cycle := 2.6 + unit(i, 120)*1.8
	tt := s.t + unit(i, 121)*cycle
	k := int(math.Floor(tt / cycle))
	tau0 := tt - float64(k)*cycle
	id := int(mix(i*131+k, s.seed) & 0xFFFFFF)
	x0 := 3 + unit(id, 1)*26
	bx := x0 + (unit(id, 2)-0.5)*6
	by := 4 + unit(id, 3)*9
	const climb = 0.75
	if tau0 < climb {
		f := tau0 / climb
		e := 1 - (1-f)*(1-f)
		x, y := x0+(bx-x0)*f, 27-(27-by)*e
		c.dot(x, y, col{255, 230, 180}, 1, true, false)
		for j := 1; j <= 3; j++ {
			c.dot(x-(bx-x0)/climb*0.03*float64(j), y+float64(j)*0.9, col{255, 150, 60}, 0.5/float64(j), true, false)
		}
		return
	}
	a := tau0 - climb
	kind := int(mix(id, 4) % 5)
	k1 := fireworkCols[mix(id, 5)%uint32(len(fireworkCols))]
	k2 := fireworkCols[mix(id, 6)%uint32(len(fireworkCols))]
	life, speed, grav, drag := 1.6, 15.0, 3.2, 2.2
	n := 18 + int(mix(id, 7)%8)
	switch kind {
	case 2: // willow: gold, slow to fade, drooping
		k1, k2 = col{255, 190, 80}, col{255, 150, 40}
		life, grav, drag = 2.4, 2.4, 2.8
	case 1: // ring
		speed = 13
	}
	if a > life {
		return
	}
	if a < 0.15 { // the flash lights the sky
		for y := int(by) - 6; y <= int(by)+6; y++ {
			for x := int(bx) - 6; x <= int(bx)+6; x++ {
				d := math.Hypot(float64(x)-bx, float64(y)-by)
				c.glow(x, y, k1, 0.25*(1-a/0.15)*math.Exp(-d/3))
			}
		}
	}
	fade := math.Pow(1-a/life, 1.4)
	for j := 0; j < n; j++ {
		ang := tau*float64(j)/float64(n) + unit(id, 8)
		sp := speed
		if kind != 1 {
			sp *= 0.5 + 0.5*unit(id+j, 9)
		}
		k := k1
		if kind == 4 && j%2 == 1 {
			k = k2
		}
		for tr := 0; tr < 3; tr++ { // the spark and its trail
			at := a - float64(tr)*0.06
			if at < 0 {
				continue
			}
			disp := sp * (1 - math.Exp(-drag*at)) / drag
			x := bx + math.Cos(ang)*disp
			y := by + math.Sin(ang)*disp + grav*at*at
			al := fade / float64(1+tr*2)
			if kind == 3 && unit(j, int(s.t*15)) < 0.5 { // glitter
				al *= 0.15
			}
			kk := lerpc(col{255, 255, 255}, k, clamp01(at*3))
			c.dot(x, y, kk, al*1.6, true, false)
			if tr == 0 && at < 0.5 {
				c.glow(int(math.Round(x)), int(math.Round(y)), kk, al*0.6)
			}
		}
	}
}

var trainRows = []string{
	"..s......",
	".kk....cc",
	"rrrrr..cc",
	"rrrrrrrrr",
	".o.o..o..",
}

// floorAndTrain: floorboards with a rug, and now and then a toy train puffing across.
func (c *canvas) floorAndTrain(s *scene) {
	for y := 27; y < panel.Size; y++ {
		for x := 0; x < panel.Size; x++ {
			k := scalec(col{90, 58, 34}, 0.8+0.2*unit((x+(y%2)*5)/7, y))
			if y == 27 {
				k = col{60, 40, 26}
			}
			if y >= 29 && x >= 4 && x <= 27 { // the rug
				k = col{130, 30, 40}
				if y == 29 || x == 4 || x == 27 {
					k = col{200, 170, 80}
				}
			}
			c[y][x] = k
		}
	}
	const period = 14.0
	k := int(s.t / period)
	p := (s.t - float64(k)*period) / 7
	if p > 1 || unit(s.seed+97, k) < 0.3 {
		return
	}
	dir := unit(s.seed+98, k) < 0.5
	x := -20 + p*54
	if !dir {
		x = 32 - p*54 + 2
	}
	pal := map[byte]col{'r': {200, 30, 40}, 'k': {40, 40, 50}, 'c': {40, 120, 60}, 'o': {200, 200, 210},
		's': {180, 180, 190}}
	pal2 := map[byte]col{'r': {40, 90, 200}, 'k': {40, 90, 200}, 'c': {40, 90, 200}, 'o': {200, 200, 210}}
	bob := int(s.t*8) % 2
	for i := 0; i < 2; i++ { // the carriages behind the engine
		cx := int(math.Round(x)) - (i+1)*7
		if !dir {
			cx = int(math.Round(x)) + 9 + i*7
		}
		c.sprite([]string{"rrrrrr", "rrrrrr", ".o..o."}, cx, 25, pal2, false, 1)
		c.blend(cx+2, 24, paperCols[(i+3)%len(paperCols)], 1) // a present aboard
		c.blend(cx+3, 24, paperCols[(i+3)%len(paperCols)], 1)
	}
	c.sprite(trainRows, int(math.Round(x)), 23+bob*0, pal, !dir, 1)
	for j := 0; j < 3; j++ { // puffs of steam
		q := frac(s.t*1.5 + float64(j)/3)
		sx := x + 2 - float64(j)*0 - q*4
		if !dir {
			sx = x + 6 + q*4
		}
		c.dot(sx, 22-q*5, col{200, 200, 215}, (1-q)*0.6, false, false)
	}
	_ = bob
}
