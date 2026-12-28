// FIX_82 floors about answers and memory: how each is completed and what does not count.
package sunken

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
)

type enemy = appcombat.NPCTemplateData

const rightChoice = 2

func (d *table) reply(who int64, slot, choice int) Result {
	d.Helper()
	run, _ := d.runs.GetRun(d.runID)
	q, ok := d.s.Ask(run, d.city(), who, slot)
	if !ok || len(q.Choices) != 4 {
		d.Fatalf("question %+v", q)
	}
	res, err := d.s.Answer(context.Background(), d.runID, who, q.Token, choice, d.ids)
	if err != nil {
		d.Fatal(err)
	}
	if _, err := d.s.Answer(context.Background(), d.runID, who, q.Token, choice, d.ids); !errors.Is(err, ErrGone) {
		d.Fatal("the same question was answered twice")
	}
	return res
}

func TestFix82_MazeDoors(t *testing.T) {
	d := onFloor(t, 3)
	for room := range MazeRooms {
		door := d.city().Floor.Key[0]
		if f := d.touch(2655, (door+1)%MazeDoors).Fight; f == nil || f.NPC != npcAmbush {
			t.Fatal("wrong door is not an ambush")
		}
		d.goal(room, false)
		if !d.touch(2654, -1).Ask {
			t.Fatal("the ghost does not ask")
		}
		if res := d.reply(2, MazeDoors, 0); len(res.Say) != 0 || d.city().Floor.Step != 0 {
			t.Fatal("wrong answer gave the clue")
		}
		if res := d.reply(2, MazeDoors, rightChoice); !strings.Contains(strings.Join(res.Say, ""), "Cửa Đá "+strconv.Itoa(door+1)) {
			t.Fatalf("clue %v for door %d", res.Say, door+1)
		}
		d.touch(2655, door)
	}
	d.goal(MazeRooms, true)
}

func TestFix82_JellyfishOrder(t *testing.T) {
	d := onFloor(t, 16)
	for i := range JellyFights {
		order := d.city().Floor.Key[i*3 : i*3+3]
		note := d.touch(npcStele, -1).Note
		at := -1
		for _, id := range order {
			next := strings.Index(note, jellyNames[id])
			if next <= at {
				t.Fatalf("stele says %q for %v", note, order)
			}
			at = next
		}
		f := d.touch(2682, -1).Fight
		if !slices.Equal(f.Rules.KillOrder, order) {
			t.Fatalf("battle order %v, stele %v", f.Rules.KillOrder, order)
		}
		enemies, err := d.s.Enemies(d.city(), f, 3)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range order {
			if !slices.ContainsFunc(enemies, func(e enemy) bool { return e.ID == id }) {
				t.Fatalf("jellyfish %d is missing", id)
			}
		}
		if i == 0 {
			d.finish(f, false, 0)
			d.goal(0, false)
		}
		d.beat(2682, -1)
	}
	d.goal(3, true)
}

func TestFix82_WheelsAlwaysSolvable(t *testing.T) {
	for range 60 {
		d := onFloor(t, 17)
		start := slices.Clone(d.city().Floor.Key)
		if litWheels(start) == WheelCount {
			t.Fatal("solved before the first turn")
		}
		solution := -1
		for mask := range 1 << WheelCount {
			on := slices.Clone(start)
			for i := range WheelCount {
				if mask&(1<<i) != 0 {
					turnWheel(on, i)
				}
			}
			if litWheels(on) == WheelCount {
				solution = mask
				break
			}
		}
		if solution < 0 {
			t.Fatalf("%v cannot be solved", start)
		}
		for i := range WheelCount {
			if solution&(1<<i) != 0 {
				if d.city().Cleared {
					t.Fatal("cleared too early")
				}
				d.touch(2683, i)
			}
		}
		d.goal(WheelCount, true)
	}
	d := onFloor(t, 17)
	d.touch(2683, 0)
	d.touch(2683, 0)
	for turn := 3; turn <= WheelAmbush; turn++ {
		on := slices.Clone(d.city().Floor.Key)
		turnWheel(on, 1)
		wheel := 1
		if litWheels(on) == WheelCount {
			wheel = 2
		}
		if got := d.touch(2683, wheel).Fight != nil; got != (turn == WheelAmbush) {
			t.Fatalf("turn %d ambush=%v", turn, got)
		}
	}
}

func TestFix82_CouncilAsksEveryone(t *testing.T) {
	d := onFloor(t, 18)
	if !d.touchBy(1, 2684, -1).Ask {
		t.Fatal("no question")
	}
	if f := d.reply(1, 0, 0).Fight; f == nil || f.NPC != npcAmbush {
		t.Fatal("wrong answer is not a fight")
	}
	d.goal(0, false)
	d.reply(1, 0, rightChoice)
	if res := d.touchBy(1, 2684, -1); res.Ask || res.Note == "" {
		t.Fatal("asked again after a right answer")
	}
	d.reply(2, 0, rightChoice)
	d.goal(2, false)
	d.reply(3, 0, rightChoice)
	d.goal(3, true)
}

func TestFix82_CouncilDoesNotWaitForTheAbsent(t *testing.T) {
	d := onFloor(t, 18)
	d.reply(1, 0, rightChoice)
	d.reply(2, 0, rightChoice)
	d.ids = []int64{1, 2}
	d.tick(0)
	d.goal(2, true)
}

func TestFix82_AnswerOfAnotherPlayerOrStage(t *testing.T) {
	d := onFloor(t, 18)
	run, _ := d.runs.GetRun(d.runID)
	q, _ := d.s.Ask(run, d.city(), 1, 0)
	if _, err := d.s.Answer(context.Background(), d.runID, 2, q.Token, rightChoice, d.ids); !errors.Is(err, ErrGone) {
		t.Fatal("another player answered")
	}
	d.passStage()
	d.next()
	if _, err := d.s.Answer(context.Background(), d.runID, 1, q.Token, rightChoice, d.ids); !errors.Is(err, ErrGone) {
		t.Fatal("answered on another stage")
	}
}

func TestFix82_ShellMemory(t *testing.T) {
	d := onFloor(t, 19)
	for round := range ShellRounds {
		key := slices.Clone(d.city().Floor.Key)
		if len(key) != ShellFirst+round {
			t.Fatalf("round %d has %d shells", round, len(key))
		}
		var want []string
		for _, k := range key {
			want = append(want, strconv.Itoa(k+1))
		}
		if note := d.touch(npcStele, -1).Note; !strings.HasSuffix(note, strings.Join(want, " – ")) {
			t.Fatalf("stele says %q for %v", note, key)
		}
		d.touch(2685, key[0])
		if f := d.touch(2685, (key[1]+1)%ShellCount).Fight; f == nil || f.NPC != 2667 {
			t.Fatal("wrong shell is not a fight")
		}
		d.goal(round, false)
		for _, k := range key {
			d.touch(2685, k)
		}
	}
	d.goal(ShellRounds, true)
}
