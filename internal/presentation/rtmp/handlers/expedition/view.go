// What the panels read. This server is side 1, alone in its alliance: ids of servers and alliances are the same number.
package expedition

import (
	"strconv"

	appexpedition "mcgame-server/internal/application/expedition"
	domain "mcgame-server/internal/domain/expedition"
)

const (
	side          = 1
	fortsPerArea  = 10000
	anyLevel      = 4
	bossStanding  = 1
	bossDead      = 2
	battlesShown  = 50
	fortOccupied  = 1
	restedAlready = 1
)

type dict = map[string]interface{}

func members(holders []appexpedition.Hold) interface{} {
	if len(holders) == 0 {
		return nil
	}
	var head interface{}
	for i := len(holders) - 1; i >= 0; i-- {
		m := holders[i]
		head = dict{"obj": m.CharID, "cname": m.Name, "level": m.Level, "iconCode": m.IconCode, "next": head}
	}
	return dict{"head": head, "tail": nil, "len": len(holders)}
}

func boss(war *appexpedition.War, area int) dict {
	state := dict{"state": bossStanding}
	if killers := war.Holders(area, domain.BossFort); len(killers) > 0 {
		state = dict{"state": bossDead, "osid": side, "members": members(killers)}
	}
	return dict{"bIndex": 0, "data": []interface{}{state}}
}

func flag(a appexpedition.Attempts) dict {
	rested := 0
	if a.Rested {
		rested = restedAlready
	}
	return dict{
		"PVE": dict{"timenow": a.Day, "timestr": a.Day, "validnum": a.Limit, "fightnum": a.Used, "cdnum": rested, "fighttime": float64(a.LastAt)},
		"PVP": dict{"timenow": a.Day, "timestr": a.Day, "validnum": appexpedition.DailySpars, "fightnum": 0, "cdnum": restedAlready, "fighttime": float64(0)},
	}
}

func overview(war *appexpedition.War, charID int64, open bool, attempts appexpedition.Attempts) dict {
	own, counts, mine, bosses := dict{}, dict{}, dict{}, dict{}
	for area := 1; area <= domain.LastArea; area++ {
		key := strconv.Itoa(area)
		if n := war.Count(area); n > 0 {
			counts[key] = dict{strconv.Itoa(side): n}
		}
		if war.Owned(area) {
			own[key] = side
		}
		bosses[key] = boss(war, area)
	}
	for _, h := range war.Holds {
		if h.CharID == charID && h.LeftAt == nil && h.Fort != domain.BossFort {
			mine[strconv.Itoa(h.Area*fortsPerArea+h.Fort)] = dict{"state": fortOccupied}
		}
	}
	return dict{
		"originalServerId": side,
		"born":             dict{strconv.Itoa(war.HomeArea()): []interface{}{side}},
		"unit":             dict{strconv.Itoa(side): side},
		"own":              own,
		"ownInfo":          counts,
		"my":               mine,
		"boss":             bosses,
		"lvlType":          anyLevel,
		"open":             open,
		"giveup":           open,
		"flag":             flag(attempts),
	}
}

func areaState(war *appexpedition.War, area int) dict {
	forts := dict{}
	for fort := 1; fort <= domain.Forts; fort++ {
		if holders := war.Holders(area, fort); len(holders) > 0 {
			forts[strconv.Itoa(fort)] = dict{"state1": fortOccupied, "osid": side, "members": members(holders)}
		}
	}
	out := dict{"mid": area, "lvlType": anyLevel, "original_server_id": side, "osid": 0, "boss": boss(war, area), "mData": forts}
	if war.Owned(area) {
		out["osid"] = side
	}
	if war.Owned(area) || len(war.Holders(area, domain.BossFort)) > 0 {
		forts["fosid"] = side
	}
	return out
}

func battle(h appexpedition.Hold) dict {
	return dict{"om": dict{"leader": h.Name}, "bm": dict{"leader": h.Name}, "t": float64(h.TakenAt.UnixMilli()), "mid": h.Area, "rid": h.Fort, "bosid": side}
}

func battles(war *appexpedition.War) []interface{} {
	out := []interface{}{}
	for i := len(war.Holds) - 1; i >= 0 && len(out) < battlesShown; i-- {
		if h := war.Holds[i]; h.Leader && h.Fort != domain.BossFort {
			out = append(out, battle(h))
		}
	}
	return out
}

func firstAward(t appexpedition.Tally) dict {
	out := dict{}
	for area, colours := range t.First {
		points := dict{}
		for colour, n := range colours {
			points[strconv.Itoa(colour)] = n
		}
		out[strconv.Itoa(area*fortsPerArea)] = points
	}
	return out
}

func timeAward(t appexpedition.Tally) dict {
	held := dict{}
	for colour, d := range t.Held {
		if d > 0 {
			held[strconv.Itoa(colour)] = float64(d.Milliseconds())
		}
	}
	return dict{"time": held}
}

func scoreAward(t appexpedition.Tally) dict {
	out := dict{}
	for _, s := range t.Scores {
		out[strconv.Itoa(s.Area)] = dict{"win": s.Wins, "loss": s.Losses}
	}
	return out
}
