package geometry

import (
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func gjWall(id string, a, b [2]float64, base float64) PlanWall {
	return PlanWall{ID: id, Edge: [2][2]float64{a, b}, Base: base, Height: 3, Thickness: 0.2, Side: SideLeft}
}

// gjGrid is an n×n grid of cells of 5 m walls, shortened by gap at each end,
// shifted by off.
func gjGrid(n int, gap float64, off [2]float64, base float64) []PlanWall {
	var ws []PlanWall
	for r := 0; r <= n; r++ {
		for c := range n {
			x0, x1, y := float64(c)*5+gap+off[0], float64(c+1)*5-gap+off[0], float64(r)*5+off[1]
			ws = append(ws, gjWall(fmt.Sprint("h", r, "-", c, ":", base), [2]float64{x0, y}, [2]float64{x1, y}, base))
			ws = append(ws, gjWall(fmt.Sprint("v", r, "-", c, ":", base), [2]float64{y - off[1] + off[0], x0 - off[0] + off[1]}, [2]float64{y - off[1] + off[0], x1 - off[0] + off[1]}, base))
		}
	}
	return ws
}

func fjGridPlans() map[string][]PlanWall {
	far := gjGrid(6, 0, [2]float64{1e7, -1e7}, 0)
	mixed := gjGrid(4, 0, [2]float64{}, 0)
	mixed = append(mixed,
		gjWall("nan", [2]float64{math.NaN(), 0}, [2]float64{1, 1}, 0),
		gjWall("tiny", [2]float64{5, 5}, [2]float64{5.0001, 5}, 0),
	)
	return map[string][]PlanWall{
		"joined grid": gjGrid(20, 0, [2]float64{}, 0),
		"loose grid":  gjGrid(20, 0.1, [2]float64{}, 0),
		"T ends": {
			gjWall("through", [2]float64{0, 0}, [2]float64{20, 0}, 0),
			gjWall("t1", [2]float64{5, 0.1}, [2]float64{5, 6}, 0),
			gjWall("t2", [2]float64{12, -0.1}, [2]float64{12, -6}, 0),
			gjWall("t3", [2]float64{19.9, 0.1}, [2]float64{19.9, 4}, 0),
		},
		"three ends": {
			gjWall("a", [2]float64{0, 0}, [2]float64{5, 0}, 0),
			gjWall("b", [2]float64{5, 0}, [2]float64{10, 0}, 0),
			gjWall("c", [2]float64{5, 0}, [2]float64{5, 5}, 0),
			gjWall("d", [2]float64{0, 10}, [2]float64{5, 10}, 0),
			gjWall("e", [2]float64{5, 10}, [2]float64{5, 15}, 0),
			gjWall("f", [2]float64{5, 10}, [2]float64{8, 13}, 0),
		},
		"at the tolerance": {
			gjWall("a", [2]float64{0, 0}, [2]float64{5, 0}, 0),
			gjWall("b", [2]float64{5 + joinTol - 1e-12, 0}, [2]float64{5, 5}, 0),
			gjWall("c", [2]float64{10, 0}, [2]float64{15, 0}, 0),
			gjWall("d", [2]float64{15 + joinTol + 1e-12, 0}, [2]float64{15, 5}, 0),
			gjWall("e", [2]float64{0, 20}, [2]float64{10, 20}, 0),
			gjWall("f", [2]float64{4, 20.1 + joinTol - 1e-12}, [2]float64{4, 25}, 0),
			gjWall("g", [2]float64{6, 20.1 + joinTol + 1e-12}, [2]float64{6, 25}, 0),
		},
		"two faces catch one end": {
			gjWall("lower", [2]float64{0, 0}, [2]float64{10, 0}, 0),
			gjWall("upper", [2]float64{0, 0.2 + joinTol/2}, [2]float64{10, 0.2 + joinTol/2}, 0),
			gjWall("end", [2]float64{5, 0.1 + 0.0005}, [2]float64{5, 6}, 0),
		},
		"long diagonal": append(gjGrid(10, 0, [2]float64{}, 0),
			gjWall("diag", [2]float64{-500, -500}, [2]float64{500, 500}, 0)),
		// p - q across cell edge 0 rounds down onto joinTol (#189 review).
		"zero edge x": {
			gjWall("a", [2]float64{joinTol, 0}, [2]float64{joinTol, 5}, 0),
			gjWall("b", [2]float64{-1e-20, 0}, [2]float64{-5, 0}, 0),
		},
		"zero edge y": {
			gjWall("a", [2]float64{0, joinTol}, [2]float64{5, joinTol}, 0),
			gjWall("b", [2]float64{0, -1e-20}, [2]float64{0, -5}, 0),
		},
		"far away":    far,
		"unusable":    mixed,
		"two storeys": append(gjGrid(6, 0.05, [2]float64{}, 0), gjGrid(6, 0.05, [2]float64{}, 3)...),
	}
}

type fjResult struct {
	Snapped []PlanWall
	Corners []corner
	Checks  []PlanCheck
	Seams   map[[2]int]string
	Runs    [][2]int
}

func fjRun(ws []PlanWall, wideCells int) fjResult {
	s, c, ch, se, r := findJoinsWith(ws, wideCells)
	return fjResult{s, c, ch, se, r}
}

// fjSame reports the first field where the grid and the full search differ.
func fjSame(ws []PlanWall) error {
	brute, grid := fjRun(ws, 0), fjRun(ws, gridWideCells)
	b, g := reflect.ValueOf(brute), reflect.ValueOf(grid)
	for k := range b.NumField() {
		// Printed values, not DeepEqual: an input NaN must equal itself.
		if fmt.Sprintf("%#v", b.Field(k).Interface()) != fmt.Sprintf("%#v", g.Field(k).Interface()) {
			return fmt.Errorf("%s differ:\nfull search %v\ngrid        %v", b.Type().Field(k).Name, b.Field(k).Interface(), g.Field(k).Interface())
		}
	}
	return nil
}

func TestFindJoinsGridMatchesBrute(t *testing.T) {
	for name, ws := range fjGridPlans() {
		if err := fjSame(ws); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

const fjFuzzFloats = 6

func fjEncode(ws []PlanWall) []byte {
	var out []byte
	for _, w := range ws {
		for _, v := range []float64{w.Edge[0][0], w.Edge[0][1], w.Edge[1][0], w.Edge[1][1], w.Base, w.Thickness} {
			out = binary.LittleEndian.AppendUint64(out, math.Float64bits(v))
		}
	}
	return out
}

func FuzzFindJoinsGrid(f *testing.F) {
	for _, ws := range fjGridPlans() {
		if len(ws) <= 64 {
			f.Add(fjEncode(ws))
		}
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		var ws []PlanWall
		for len(data) >= 8*fjFuzzFloats && len(ws) < 64 {
			var v [fjFuzzFloats]float64
			for k := range v {
				v[k] = math.Float64frombits(binary.LittleEndian.Uint64(data[8*k:]))
			}
			data = data[8*fjFuzzFloats:]
			w := gjWall(fmt.Sprint("w", len(ws)), [2]float64{v[0], v[1]}, [2]float64{v[2], v[3]}, v[4])
			w.Thickness = v[5]
			ws = append(ws, w)
		}
		if err := fjSame(ws); err != nil {
			t.Fatal(err)
		}
	})
}

// BenchmarkFindJoins builds about 2,000 walls on one level, with ends that
// meet (joined) and with every end 0.1 m short (loose, all ends open).
func BenchmarkFindJoins(b *testing.B) {
	for name, gap := range map[string]float64{"joined": 0, "loose": 0.1} {
		ws := gjGrid(31, gap, [2]float64{}, 0) // 2×32×31 = 1,984 walls
		for _, fj := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/findJoins=%v", name, fj), func(b *testing.B) {
				for b.Loop() {
					if _, err := BuildPlan(Plan{Walls: ws, FindJoins: fj}); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
