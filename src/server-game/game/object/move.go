package object

import (
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"time"

	"github.com/xujintao/balgass/src/server-game/conf"
	"github.com/xujintao/balgass/src/server-game/game/maps"
	"github.com/xujintao/balgass/src/server-game/game/model"
	"github.com/xujintao/balgass/src/server-game/game/skill"
)

func (obj *Object) CalcDistance(tobj *Object) int {
	x := obj.X - tobj.X
	y := obj.Y - tobj.Y
	if x == 0 && y == 0 {
		return 0
	}
	return int(math.Sqrt(float64(x*x + y*y)))
}

func (obj *Object) processMove() {
	if obj.cannotAct() {
		obj.PathMoving = false
		return
	}
	if obj.ConnectState < ConnectStatePlaying ||
		!obj.Live ||
		obj.State != 2 ||
		!obj.PathMoving {
		return
	}
	moveTime := 400
	if obj.delayLevel != 0 {
		moveTime += 300
	}
	if obj.pathDir[obj.pathCur]%2 == 0 {
		moveTime = int(float64(moveTime) * 1.3)
	}
	now := time.Now()
	if now.Before(obj.pathTime.Add(time.Duration(moveTime) * time.Millisecond)) {
		return
	}
	obj.pathTime = now
	x := obj.pathX[obj.pathCur]
	y := obj.pathY[obj.pathCur]
	dir := obj.pathDir[obj.pathCur]
	attr := maps.MapManager.GetMapAttr(obj.MapNumber, x, y)
	if attr&4 != 0 && attr&8 != 0 {
		slog.Warn("processMove maps.MapManager.GetMapAttr",
			"index", obj.Index, "map", obj.MapNumber, "position", fmt.Sprintf("(%d,%d)", x, y))
		for i := 0; i < len(obj.pathDir); i++ {
			obj.pathX[i] = 0
			obj.pathY[i] = 0
			obj.pathDir[i] = 0
		}
		obj.pathCount = 0
		obj.pathCur = 0
		obj.PathMoving = false
		return
	}
	obj.X = x
	obj.Y = y
	obj.Dir = dir
	obj.CreateFrustum()
	obj.pathCur++
	if obj.pathCur >= obj.pathCount {
		for i := 0; i < len(obj.pathDir); i++ {
			obj.pathX[i] = 0
			obj.pathY[i] = 0
			obj.pathDir[i] = 0
		}
		obj.pathCount = 0
		obj.pathCur = 0
		obj.PathMoving = false
	}
}

func (obj *Object) Move(msg *model.MsgMove) {
	if msg == nil || obj.cannotAct() {
		return
	}
	if msg.X < 0 || msg.X > 255 || msg.Y < 0 || msg.Y > 255 || msg.Dir < 0 || msg.Dir > 7 {
		slog.Warn("Move invalid coordinates",
			"index", obj.Index, "name", obj.Name, "map", obj.MapNumber,
			"x", msg.X, "y", msg.Y, "dir", msg.Dir)
		return
	}
	n := len(msg.Path)
	if n > 15 || len(msg.Dirs) != n {
		slog.Warn("Move object check",
			"index", obj.Index, "name", obj.Name, "map", obj.MapNumber,
			"path_count", n, "dirs_count", len(msg.Dirs))
		return
	}
	for i := 0; i < n; i++ {
		if msg.Path[i] == nil ||
			msg.Path[i].X < 0 || msg.Path[i].X > 255 ||
			msg.Path[i].Y < 0 || msg.Path[i].Y > 255 ||
			msg.Dirs[i] < 0 || msg.Dirs[i] > 7 {
			slog.Warn("Move invalid path step",
				"index", obj.Index, "name", obj.Name, "step", i)
			return
		}
	}
	// debug
	if conf.Server.Debug {
		if obj.Type == ObjectTypePlayer {
			slog.Debug("Move",
				"index", obj.Index, "object", obj.Name, "map", obj.MapNumber,
				"client_position", fmt.Sprintf("(%d,%d)", msg.X, msg.Y),
				"server_position", fmt.Sprintf("(%d,%d)", obj.X, obj.Y),
			)
		}
	}
	// set move state machine
	obj.X = msg.X
	obj.Y = msg.Y
	obj.Dir = msg.Dir
	for i := 0; i < n; i++ {
		obj.pathX[i] = msg.Path[i].X
		obj.pathY[i] = msg.Path[i].Y
		obj.pathDir[i] = msg.Dirs[i]
	}
	obj.pathCount = n
	obj.pathCur = 0
	if n == 0 {
		obj.PathMoving = false
		obj.TX = msg.X
		obj.TY = msg.Y
	} else {
		obj.PathMoving = true
		maps.MapManager.ClearMapAttrStand(obj.MapNumber, obj.TX, obj.TY)
		obj.TX = msg.Path[n-1].X
		obj.TY = msg.Path[n-1].Y
		maps.MapManager.ClearMapAttrStand(obj.MapNumber, obj.X, obj.Y)
		maps.MapManager.SetMapAttrStand(obj.MapNumber, obj.TX, obj.TY)
	}
	// reply
	msgRelpy := model.MsgMoveReply{
		Number: obj.Index,
		X:      obj.TX,
		Y:      obj.TY,
		Dir:    obj.Dir << 4,
	}
	obj.PushViewport(&msgRelpy)
}

func (obj *Object) LoadMiniMap() {
	maps.MiniManager.ForEachMapNpc(obj.MapNumber, func(id, display, x, y int, name string) {
		reply := model.MsgMiniMapReply{
			ID:          id,
			IsNpc:       1,
			DisplayType: display,
			Type:        0,
			X:           x,
			Y:           y,
			Name:        name,
		}
		obj.Push(&reply)
	})
	maps.MiniManager.ForEachMapEntrance(obj.MapNumber, func(id, display, x, y int, name string) {
		reply := model.MsgMiniMapReply{
			ID:          id,
			IsNpc:       0,
			DisplayType: 1,
			Type:        0,
			X:           x,
			Y:           y,
			Name:        name,
		}
		obj.Push(&reply)
	})
}

func (obj *Object) gateMove(gateNumber int) bool {
	success := false
	maps.GateManager.Handle(gateNumber, func(mapNumber, x, y, dir int) {
		slog.Debug("teleport",
			"object", obj.Name,
			"from", fmt.Sprintf("[%d](%d,%d)", obj.MapNumber, obj.X, obj.Y),
			"to", fmt.Sprintf("[%d](%d,%d)", mapNumber, x, y))
		reply := model.MsgTeleportReply{
			GateNumber: gateNumber,
			MapNumber:  mapNumber,
			X:          x,
			Y:          y,
			Dir:        dir,
		}
		obj.Push(&reply)
		maps.MapManager.ClearMapAttrStand(obj.MapNumber, obj.TX, obj.TY)
		if obj.MapNumber != mapNumber {
			if obj.summonIndex >= 0 {
				ObjectManager.DeleteCallMonster(obj.summonIndex)
			}
			obj.MapNumber = mapNumber
			obj.LoadMiniMap()
		}
		obj.X, obj.Y = x, y
		obj.TX, obj.TY = x, y
		obj.Dir = dir
		maps.MapManager.SetMapAttrStand(obj.MapNumber, obj.TX, obj.TY)
		obj.CreateFrustum()
		if obj.Type == ObjectTypePlayer {
			obj.PushSelfViewport()
		}
		success = true

	})
	return success
}

func (obj *Object) Teleport(msg *model.MsgTeleport) {
	obj.PathMoving = false
	if msg.GateNumber != 0 {
		obj.gateMove(msg.GateNumber)
		return
	}
	if obj.Type != ObjectTypePlayer || !obj.Live || obj.cannotAct() {
		return
	}
	s, ok := obj.Skills[skill.SkillIndexTeleport]
	if !ok || !obj.checkSkillDelay(s) {
		return
	}
	mp, ag := obj.GetSkillMPAG(s)
	if obj.MP < mp || obj.AG < ag {
		return
	}
	dx := obj.X - msg.X
	dy := obj.Y - msg.Y
	if int(math.Sqrt(float64(dx*dx+dy*dy))) > s.Distance ||
		!maps.MapManager.CheckMapAttrStand(obj.MapNumber, msg.X, msg.Y) ||
		!maps.MapManager.CheckMapNoWall(obj.MapNumber, obj.X, obj.Y, msg.X, msg.Y) {
		return
	}
	maps.MapManager.ClearMapAttrStand(obj.MapNumber, obj.TX, obj.TY)
	obj.X, obj.Y = msg.X, msg.Y
	obj.TX, obj.TY = msg.X, msg.Y
	obj.CreateFrustum()
	maps.MapManager.SetMapAttrStand(obj.MapNumber, obj.TX, obj.TY)
	obj.useSkillReply(obj, s, true)
	obj.Push(&model.MsgTeleportReply{
		MapNumber: obj.MapNumber,
		X:         obj.X,
		Y:         obj.Y,
		Dir:       obj.Dir,
	})
	obj.MP -= mp
	obj.AG -= ag
	obj.skillUseTimes[s.Index] = time.Now()
	obj.PushMPAG(obj.MP, obj.AG)
}

func (obj *Object) MapMove(msg *model.MsgMapMove) {
	obj.PathMoving = false
	reply := model.MsgMapMoveReply{
		Result: 0,
	}
	defer obj.Push(&reply)
	maps.MapMoveManager.Move(msg.MoveIndex, func(gateNumber, level, money int) {
		if obj.Level < level || obj.Money < money {
			return
		}
		ok := obj.gateMove(gateNumber)
		if ok {
			obj.Money -= money
			obj.PushMoney()
		}
	})
}

func (obj *Object) SetPosition(msg *model.MsgSetPosition) {
	// debug
	if conf.Server.Debug {
		slog.Debug("SetPosition",
			"index", obj.Index, "name", obj.Name, "map", obj.MapNumber,
			"from", fmt.Sprintf("(%d,%d)", obj.X, obj.Y),
			"to", fmt.Sprintf("(%d,%d)", msg.X, msg.Y),
		)
	}
	obj.PathMoving = false
	maps.MapManager.ClearMapAttrStand(obj.MapNumber, obj.TX, obj.TY)
	obj.X, obj.Y = msg.X, msg.Y
	obj.TX, obj.TY = msg.X, msg.Y
	maps.MapManager.SetMapAttrStand(obj.MapNumber, obj.TX, obj.TY)
	reply := model.MsgSetPositionReply{
		Number: obj.Index,
		X:      msg.X,
		Y:      msg.Y,
	}
	obj.CreateFrustum()
	obj.PushViewport(&reply)
}

func (obj *Object) Knockback(tobj *Object) {
	dir := (tobj.Dir + 4) % 8 // backward direction
	if rand.Intn(3) == 0 {
		dir = tobj.Dir // forward direction
	}
	dirPot := maps.Dirs[dir]
	x := tobj.X + dirPot.X
	y := tobj.Y + dirPot.Y
	attr := maps.MapManager.GetMapAttr(tobj.MapNumber, x, y)
	if attr&1 != 0 ||
		attr&2 != 0 ||
		attr&4 != 0 ||
		attr&8 != 0 ||
		attr&16 != 0 {
		return
	}
	tobj.SetPosition(&model.MsgSetPosition{
		X: x,
		Y: y,
	})
}

func (obj *Object) Action(msg *model.MsgAction) {
	reply := model.MsgActionReply{
		Index:  obj.Index,
		Action: msg.Action,
		Dir:    msg.Dir,
	}
	defer obj.PushViewport(&reply)
	obj.Dir = msg.Dir
}
