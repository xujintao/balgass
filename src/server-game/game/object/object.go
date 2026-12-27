package object

import (
	"fmt"
	"log/slog"
	"math/rand"
	"time"

	"github.com/xujintao/balgass/src/server-game/conf"
	"github.com/xujintao/balgass/src/server-game/game/buff"
	"github.com/xujintao/balgass/src/server-game/game/formula"
	"github.com/xujintao/balgass/src/server-game/game/item"
	"github.com/xujintao/balgass/src/server-game/game/maps"
	"github.com/xujintao/balgass/src/server-game/game/model"
	"github.com/xujintao/balgass/src/server-game/game/skill"
)

func init() {
	ObjectManager.init()
}

var ObjectManager objectManager

type objectManager struct {
	// monster
	maxMonsterCount   int
	monsterStartIndex int
	lastMonsterIndex  int
	monsterCount      int

	// call monster
	maxCallMonsterCount   int
	callMonsterStartIndex int
	lastCallMonsterIndex  int
	callMonsterCount      int

	// player
	maxPlayerCount   int
	playerStartIndex int
	lastPlayerIndex  int
	playerCount      int

	// objects
	maxObjectCount int
	objects        []*Object

	// users
	maxUserCount      int
	userStartIndex    int
	lastUserIndex     int
	userCount         int
	users             []*user
	mapSubscribeTable map[int]map[*user]struct{}
}

func (m *objectManager) init() {
	// monster
	m.maxMonsterCount = conf.Server.MaxMonsterCount
	m.monsterStartIndex = 0
	m.lastMonsterIndex = m.monsterStartIndex - 1

	// call monster
	m.maxCallMonsterCount = conf.Server.MaxSummonMonsterCount
	m.callMonsterStartIndex = m.maxMonsterCount
	m.lastCallMonsterIndex = m.callMonsterStartIndex - 1

	// player
	m.maxPlayerCount = conf.Server.MaxPlayerCount
	m.playerStartIndex = m.maxMonsterCount + m.maxCallMonsterCount
	m.lastPlayerIndex = m.playerStartIndex - 1

	// objects
	m.maxObjectCount = m.maxMonsterCount + m.maxCallMonsterCount + m.maxPlayerCount
	m.objects = make([]*Object, m.maxObjectCount)

	// users
	m.maxUserCount = 10
	m.userStartIndex = 0
	m.lastUserIndex = m.userStartIndex - 1
	m.users = make([]*user, m.maxUserCount)
	m.mapSubscribeTable = make(map[int]map[*user]struct{})
}

func (om *objectManager) AddMonster(newMonster func() *Object) (*Object, error) {
	if om.monsterCount >= om.maxMonsterCount {
		return nil, fmt.Errorf("over max monster count")
	}
	index := om.lastMonsterIndex
	cnt := om.maxMonsterCount
	for cnt > 0 {
		index++
		if index >= om.maxMonsterCount {
			index = om.monsterStartIndex
		}
		if om.objects[index] == nil {
			break
		}
		cnt--
	}
	if cnt == 0 {
		return nil, fmt.Errorf("have no free monster index")
	}
	om.lastMonsterIndex = index
	om.monsterCount++
	m := newMonster()
	m.Index = index
	om.objects[index] = m
	return m, nil
}

func (m *objectManager) BroadcastSystemMsg(message string) {
	for _, obj := range m.objects {
		if obj != nil && obj.Type == ObjectTypePlayer && obj.ConnectState == ConnectStatePlaying {
			obj.PushSystemMsg(message)
		}
	}
}

func (m *objectManager) BroadcastMapEventState(mapNumber, state, event int) {
	for _, obj := range m.objects[m.playerStartIndex:] {
		if obj != nil && obj.Type == ObjectTypePlayer && obj.ConnectState == ConnectStatePlaying && obj.MapNumber == mapNumber {
			obj.Push(&model.MsgEventStateReply{State: state, Event: event})
		}
	}
}

type NewCallMonster func(class, mapNumber, x, y int) *Object

var newCallMonster NewCallMonster

func RegisterNewCallMonster(fn NewCallMonster) {
	newCallMonster = fn
}

func (m *objectManager) AddCallMonster(owner *Object, class int) (*Object, error) {
	if owner == nil || newCallMonster == nil {
		return nil, fmt.Errorf("new call monster is not ready")
	}
	if owner.MapNumber == maps.Icarus ||
		owner.MapNumber >= maps.ChaosCastle1 && owner.MapNumber <= maps.ChaosCastle6 ||
		owner.MapNumber == maps.ChaosCastle7 ||
		owner.MapNumber == maps.ChaosCastleSurvival {
		return nil, fmt.Errorf("summon is not allowed on map %d", owner.MapNumber)
	}
	if owner.summonIndex >= 0 {
		m.DeleteCallMonster(owner.summonIndex)
	}
	if m.callMonsterCount >= m.maxCallMonsterCount {
		return nil, fmt.Errorf("over max call monster count")
	}
	index := m.lastCallMonsterIndex
	cnt := m.maxCallMonsterCount
	for cnt > 0 {
		index++
		if index >= m.playerStartIndex {
			index = m.callMonsterStartIndex
		}
		if m.objects[index] == nil {
			break
		}
		cnt--
	}
	if cnt == 0 {
		return nil, fmt.Errorf("have no free call monster index")
	}
	x, y := maps.MapManager.GetMapRandomPos(owner.MapNumber, owner.X-1, owner.Y-1, owner.X+2, owner.Y+2)
	monster := newCallMonster(class, owner.MapNumber, x, y)
	if monster == nil {
		return nil, fmt.Errorf("failed to create call monster %d", class)
	}
	m.lastCallMonsterIndex = index
	m.callMonsterCount++
	monster.Index = index
	monster.summonOwner = owner.Index
	monster.MaxRegenTime = 0
	owner.summonIndex = index
	m.objects[index] = monster
	return monster, nil
}

func (m *objectManager) DeleteCallMonster(index int) {
	if index < m.callMonsterStartIndex || index >= m.playerStartIndex {
		return
	}
	monster := m.objects[index]
	if monster == nil {
		return
	}
	if owner := m.GetObject(monster.summonOwner); owner != nil {
		owner.summonIndex = -1
		owner.Push(&model.MsgSummonHPReply{Percent: 0})
	}
	maps.MapManager.ClearMapAttrStand(monster.MapNumber, monster.TX, monster.TY)
	monster.Reset()
	m.objects[index] = nil
	m.callMonsterCount--
}

// DeleteEventMonster retires an event-owned object on the game loop. False
// means its death settlement is still pending. Identity checks protect reused
// slots. Living monsters are removed without executing any death rewards.
func (m *objectManager) DeleteEventMonster(monster *Object, now time.Time) bool {
	if monster == nil || monster.Index < m.monsterStartIndex || monster.Index >= m.maxMonsterCount ||
		m.objects[monster.Index] != monster {
		return true
	}
	if !monster.NoRegen {
		return false
	}
	if !monster.Live {
		if now.Before(monster.dieTime.Add(5 * time.Second)) {
			return false
		}
		for _, msg := range monster.msgs {
			if msg.code != -1 {
				return false
			}
		}
	} else {
		// Death already releases this tile; clearing it again could release a
		// tile now occupied by another object.
		maps.MapManager.ClearMapAttrStand(monster.MapNumber, monster.TX, monster.TY)
	}
	for _, obj := range m.objects {
		if obj == nil || obj == monster {
			continue
		}
		if obj.TargetNumber == monster.Index {
			obj.TargetNumber = -1
		}
		for _, msg := range obj.msgs {
			if msg.code != -1 && msg.sender == monster.Index {
				msg.code = -1
			}
		}
		removed := false
		for _, vp := range obj.Viewports {
			if vp.State != 0 && vp.Type != 5 && vp.Number == monster.Index {
				vp.reset()
				obj.ViewportsNum--
				removed = true
			}
		}
		for _, vp := range obj.ViewportsPassive {
			if vp.State != 0 && vp.Number == monster.Index {
				vp.reset()
				obj.ViewportsPassiveNum--
			}
		}
		if removed && obj.Type == ObjectTypePlayer {
			obj.Push(&model.MsgDestroyViewportObjectReply{Objects: []*model.DestroyViewport{{Index: monster.Index}}})
		}
	}
	monster.Reset()
	monster.initMessage()
	m.objects[monster.Index] = nil
	m.monsterCount--
	return true
}

type Conn interface {
	Addr() string
	Write(any) error
	Close() error
}
type Actioner interface {
	PlayerAction(int, string, any)
}

func (m *objectManager) AddPlayer(conn Conn, newPlayer func() *Object) (int, error) {
	// limit max player count
	if m.playerCount >= m.maxPlayerCount {
		// reply
		msg := model.MsgLoginReply{Result: 4}
		conn.Write(&msg)
		return -1, fmt.Errorf("over max player count")
	}

	// get unified object index
	index := m.lastPlayerIndex
	cnt := m.maxPlayerCount
	for cnt > 0 {
		index++
		if index >= m.maxObjectCount {
			index = m.playerStartIndex
		}
		if m.objects[index] == nil {
			break
		}
		cnt--
	}
	if cnt == 0 {
		panic(fmt.Errorf("have no free player index"))
	}
	m.lastPlayerIndex = index
	m.playerCount++
	p := newPlayer()
	p.Index = index
	m.objects[index] = p

	// reply
	msg := model.MsgConnectReply{
		Result:  1,
		ID:      index,
		Version: conf.MapServers.ServerInfo.Version,
	}
	p.Push(&msg)
	slog.Info("player online", "id", p.Index, "addr", p.Addr())
	return index, nil
}

func (m *objectManager) DeletePlayer(id int) {
	if id < m.playerStartIndex {
		slog.Error("DeletePlayer id < m.playerStartIndex", "id", id)
		return
	}
	p := m.objects[id]
	if p == nil {
		return
	}
	if p.summonIndex >= 0 {
		m.DeleteCallMonster(p.summonIndex)
	}
	p.Offline()
	slog.Info("player offline", "id", p.Index, "addr", p.Addr())

	// unregister player from object manager
	p.Reset()
	m.objects[id] = nil
	m.playerCount--
}

func (m *objectManager) IsAccountOnline(accountID int) bool {
	if accountID <= 0 {
		return false
	}
	for _, obj := range m.objects[m.playerStartIndex:] {
		if obj != nil && obj.ConnectState >= ConnectStateLogged && obj.AccountID() == accountID {
			return true
		}
	}
	return false
}

func (m *objectManager) GetObject(id int) *Object {
	if id < 0 || id >= m.maxObjectCount {
		return nil
	}
	return m.objects[id]
}

func (obj *Object) IsSummon() bool {
	return obj.summonOwner >= 0
}

func (obj *Object) SummonOwner() int {
	return obj.summonOwner
}

func (obj *Object) HasBuff(index buff.BuffType) bool {
	return obj.Buff(index) != nil
}

func (m *objectManager) GetPlayerByName(name string) *Object {
	for _, tobj := range m.objects[m.playerStartIndex:] {
		if tobj == nil {
			continue
		}
		if tobj.Name == name {
			return tobj
		}
	}
	return nil
}

// SendWeather sends weather change message to players.
// Later we can refer to viewport player to use
// subscribe/publish mechanism to send weather change message,
// but currently we just send to all players in the same map.
func (m *objectManager) SendWeather(number, weather int) {
	for _, tobj := range m.objects[m.playerStartIndex:] {
		if tobj == nil {
			continue
		}
		if tobj.MapNumber != number {
			continue
		}
		tobj.PushWeather(weather)
	}
}

func (m *objectManager) GetPlayerPercent() int {
	return m.playerCount / m.maxPlayerCount * 100
}

func (m *objectManager) OfflineAllObjects() {
	for _, obj := range m.objects[m.playerStartIndex:] {
		if obj == nil {
			continue
		}
		obj.Offline()
	}
	for _, u := range m.users[m.userStartIndex:] {
		if u == nil {
			continue
		}
		u.Offline()
	}
}

func (m *objectManager) GetOnlineObjectsNumber() *model.MsgGetOnlineObjectNumberReply {
	msg := model.MsgGetOnlineObjectNumberReply{
		PlayerNumber: m.playerCount,
		UserNumber:   m.userCount,
	}
	return &msg
}

func (m *objectManager) AddUser(conn Conn) (int, error) {
	if m.userCount >= m.maxUserCount {
		s := "over max user count"
		msg := model.MsgHandleErrorReply{
			Err: s,
		}
		conn.Write(&msg)
		return -1, fmt.Errorf(s)
	}
	index := m.lastUserIndex
	cnt := m.maxUserCount
	for cnt > 0 {
		cnt--
		index++
		if index >= m.maxUserCount {
			index = m.userStartIndex
		}
		if m.users[index] == nil {
			break
		}
	}
	if cnt == 0 {
		panic(fmt.Errorf("have no free user index"))
	}
	m.lastUserIndex = index
	m.userCount++
	u := NewUser(conn)
	u.index = index
	m.users[index] = u
	slog.Info("user online", "id", u.index, "addr", u.conn.Addr())
	return index, nil
}

func (m *objectManager) DeleteUser(id int) {
	u := m.users[id]
	if u == nil {
		return
	}
	u.Offline()
	slog.Info("user offline", "id", u.index, "addr", u.conn.Addr())

	// unregister user from object manager
	m.users[id] = nil
	m.userCount--
}

func (m *objectManager) GetUser(id int) *user {
	return m.users[id]
}

func (m *objectManager) Process100ms() {
	for _, obj := range m.objects {
		if obj == nil {
			continue
		}
		obj.processMove()
		obj.processDelayMsg()
		obj.processNovaSkill()
		obj.ProcessAction()
	}
}

func (m *objectManager) Process1000ms() {
	for _, obj := range m.objects {
		if obj == nil {
			continue
		}
		obj.Process1000ms()
		obj.processBuffs()
		obj.processViewport() // 1->2
		obj.processRegen()    // 4->1
	}
	m.ProcessUserSubscribe()
}

func (m *objectManager) ProcessUserSubscribe() {
	type objects struct {
		Players  []*maps.Pot `json:"players"`
		Monsters []*maps.Pot `json:"monsters"`
		Npcs     []*maps.Pot `json:"npcs"`
		Stands   []*maps.Pot `json:"stands"`
	}
	table := make(map[int]*objects)
	for i := range m.mapSubscribeTable {
		table[i] = &objects{Stands: maps.MapManager.GetMapStands(i)}
	}
	for _, obj := range m.objects {
		if obj == nil {
			continue
		}
		// process map subscripion
		if _, ok := m.mapSubscribeTable[obj.MapNumber]; ok {
			if !obj.Live {
				continue
			}
			p := maps.Pot{X: obj.X, Y: obj.Y}
			switch obj.Type {
			case ObjectTypePlayer:
				table[obj.MapNumber].Players = append(table[obj.MapNumber].Players, &p)
			case ObjectTypeMonster:
				table[obj.MapNumber].Monsters = append(table[obj.MapNumber].Monsters, &p)
			case ObjectTypeNPC:
				table[obj.MapNumber].Npcs = append(table[obj.MapNumber].Npcs, &p)
			}
		}
	}
	for i, users := range m.mapSubscribeTable {
		for u := range users {
			u.publishMap(table[i])
		}
	}
}

const (
	MaxMonsterSendMsg       = 20
	MaxMonsterSendAttackMsg = 100
	MaxMonsterType          = 1024
	MaxGuildLen             = 8
	MaxAccountIDLen         = 10
	MaxCharacterNameLen     = 10
	TradeBoxSize            = 32
	MagicSize               = 150
	InventoryWearSize       = 12
	InventoryBagStart       = InventoryWearSize
	TradeBoxMapSize         = 32
	PShopSize               = 32
	PShopMapSize            = 32
	PShopRangeStart         = 204
	PShopRangeEnd           = 236
	MaxSelfDefense          = 5
	MaxBuffEffect           = 32
	// MaxResistanceType = 7
	MaxViewport     = 75
	MaxArrayFrustum = 4
	MaxZen          = 2000000000
)

type EffectList struct {
	BuffIndex      byte
	EffectCategory byte
	EffectType1    byte
	EffectType2    byte
	EffectValue1   int
	EffectValue2   int
	EffectSetTime  uint
	EffectDuration int
}

type HitDamage struct {
	Number      uint16
	HitDamage   int
	LastHitTime time.Time
}

type InterfaceState struct {
	Use   uint8
	State uint8
	Type  uint16
}

type ObjectType int

const (
	ObjectTypeEmpty ObjectType = iota
	ObjectTypePlayer
	ObjectTypeMonster
	ObjectTypeNPC
)

type NpcType int

const (
	NpcTypeNone NpcType = iota
	NpcTypeShop
	NpcTypeWarehouse
	NpcTypeChaosMix
	NpcTypeGoldarcher
	NpcTypePentagramMix
	NpcTypeSanta
	NpcTypeShadowPhantom
)

type ConnectState int

const (
	ConnectStateEmpty ConnectState = iota
	ConnectStateConnected
	ConnectStateLogged
	ConnectStatePlaying
)

type skillInfo struct {
	ghostPhantomX        uint8
	ghostPhantomY        uint8
	remedyOfLoveEffect   uint16
	remedyOfLoveTime     uint16
	lordSummonTime       uint16
	lordSummonMapNumber  uint8
	lordSummonX          uint8
	lordSummonY          uint8
	soulBarrierDefence   int
	soulBarrierManaRate  int
	posionType           uint8
	iceType              uint8
	infinityArrowIncRate float32
	circleShieldRate     float32
}

type durationSkillState struct {
	index     int
	startedAt time.Time
	count     int
	x         int
	y         int
	dir       int
	magicKeys [61]time.Time
}

type novaSkillState struct {
	startedAt time.Time
	lastTick  time.Time
	count     int
}

type DelayMsg struct {
	code    int
	subcode int
	sender  int
	time    time.Time
}

type Objecter interface {
	// object actions implemented by derived object:
	Addr() string                              // implemented by Player and Monster
	Offline()                                  // implemented by Player and Monster
	Push(any)                                  // implemented by Player and Monster
	ProcessAction()                            // implemented by Player and Monster
	Process1000ms()                            // implemented by Player and Monster
	Die(*Object, int)                          // implemented by Player and Monster
	LevelUp(int) bool                          // implemented by Player and Monster
	DieDropItem(*Object)                       // implemented by Player and Monster
	Regen()                                    // implemented by Player and Monster
	GetPKLevel() int                           // implemented by Player and Monster
	GetMasterLevel() int                       // implemented by Player and Monster
	IsMasterLevel() bool                       // implemented by Player and Monster
	GetSkillMPAG(s *skill.Skill) (int, int)    // implemented by Player and Monster
	GetSkillAttackBonus() int                  // implemented by Player and Monster
	GetMagicAttackMin() int                    // implemented by Player and Monster
	GetMagicAttackMax() int                    // implemented by Player and Monster
	GetCurseAttackMin() int                    // implemented by Player and Monster
	GetCurseAttackMax() int                    // implemented by Player and Monster
	GetCurse() int                             // implemented by Player and Monster
	GetActivePetCode() int                     // implemented by Player and Monster
	UseSkillAmmo(*skill.Skill, bool) bool      // implemented by Player and Monster
	GetStrength() int                          // implemented by Player and Monster
	GetDexterity() int                         // implemented by Player and Monster
	GetEnergy() int                            // implemented by Player and Monster
	GetVitality() int                          // implemented by Player and Monster
	GetLeadership() int                        // implemented by Player and Monster
	GetChangeUp() int                          // implemented by Player and Monster
	GetInventory() *item.Inventory             // implemented by Player and Monster
	GetInventoryItem(int) *item.Item           // implemented by Player and Monster
	SetDelayRecoverHP(int, int)                // implemented by Player and Monster
	SetDelayRecoverSD(int, int)                // implemented by Player and Monster
	GetAttackRatePVP() int                     // implemented by Player and Monster
	GetDefenseRatePVP() int                    // implemented by Player and Monster
	GetAttackBonusPVP() int                    // implemented by Player and Monster
	GetDefenseBonusPVP() int                   // implemented by Player and Monster
	GetHarmonyIncSDRate() int                  // implemented by Player and Monster
	GetHarmonyDecSDRate() int                  // implemented by Player and Monster
	GetHarmonyIgnoreSDRate() int               // implemented by Player and Monster
	GetIgnoreDefenseRate() int                 // implemented by Player and Monster
	GetCriticalAttackRate() int                // implemented by Player and Monster
	GetCriticalAttackDamage() int              // implemented by Player and Monster
	GetExcellentAttackRate() int               // implemented by Player and Monster
	GetExcellentAttackDamage() int             // implemented by Player and Monster
	GetMonsterDieGetHP() float64               // implemented by Player and Monster
	GetMonsterDieGetMP() float64               // implemented by Player and Monster
	GetAddDamage() int                         // implemented by Player and Monster
	GetArmorReduceDamage() int                 // implemented by Player and Monster
	GetArmorReflectDamage() int                // implemented by Player and Monster
	GetWingIncreaseDamage() int                // implemented by Player and Monster
	GetWingReduceDamage() int                  // implemented by Player and Monster
	GetHelperReduceDamage() int                // implemented by Player and Monster
	GetPetIncreaseDamage() int                 // implemented by Player and Monster
	GetPetReduceDamage() int                   // implemented by Player and Monster
	GetAttackSpeedForDelay() int               // implemented by Player and Monster
	GetDoubleDamageRate() int                  // implemented by Player and Monster
	GetReturnDamageRate() int                  // implemented by Player and Monster
	GetFullHPRecoveryRate() float64            // implemented by Player and Monster
	GetFullMPRecoveryRate() float64            // implemented by Player and Monster
	GetFullSDRecoveryRate() float64            // implemented by Player and Monster
	CanMaceStun() bool                         // implemented by Player and Monster
	GetMonsterDieGetMoney() float64            // implemented by Player and Monster
	GetKnightGladiatorCalcSkillBonus() float64 // implemented by Player and Monster
	GetImpaleSkillCalc() float64               // implemented by Player and Monster
	OnDamageTaken()                            // implemented by Player and Monster
	Calc()                                     // implemented by Player and Monster

	// object actions:
	// 1. Move
	Move(*model.MsgMove)               // implemented by Object
	Teleport(*model.MsgTeleport)       // implemented by Object
	MapMove(*model.MsgMapMove)         // implemented by Object
	SetPosition(*model.MsgSetPosition) // implemented by Object
	Action(*model.MsgAction)           // implemented by Object
	// 2. Skill and Attack
	UseSkill(*model.MsgUseSkill)                                   // implemented by Object
	UseSkillDuration(*model.MsgUseSkillDuration)                   // implemented by Object
	UseSkillAttackMultiTarget(*model.MsgUseSkillAttackMultiTarget) // implemented by Object
	Attack(*model.MsgAttack)                                       // implemented by Object
	// 3. chat
	Chat(*model.MsgChat)       // implemented by Object
	Whisper(*model.MsgWhisper) // implemented by Object
	// 4. player related
	AccountID() int                                // implemented by Player
	Login(*model.MsgLogin)                         // implemented by Player
	LoginWithTicket(*model.MsgLoginWithTicket)     // implemented by Player
	Logout(*model.MsgLogout)                       // implemented by Player
	GetCharacterList(*model.MsgEmpty)            // implemented by Player
	CreateCharacter(*model.MsgCreateCharacter)   // implemented by Player
	DeleteCharacter(*model.MsgDeleteCharacter)   // implemented by Player
	CheckCharacter(*model.MsgCheckCharacter)     // implemented by Player
	LoadCharacter(*model.MsgLoadCharacter)       // implemented by Player
	Talk(*model.MsgTalk)                         // implemented by Player
	AddShadowPhantomBuff(*model.MsgEmpty)        // implemented by Player
	CloseTalkWindow(*model.MsgEmpty)             // implemented by Player
	CloseWarehouseWindow(*model.MsgEmpty)        // implemented by Player
	KeepLive(*model.MsgKeepLive)                 // implemented by Player
	Hack(*model.MsgHack)                         // implemented by Player
	BattleCoreNotice(*model.MsgEmpty)            // implemented by Player
	MapDataLoadingOK(*model.MsgEmpty)            // implemented by Player
	AddLevelPoint(*model.MsgAddLevelPoint)       // implemented by Player
	LearnMasterSkill(*model.MsgLearnMasterSkill) // implemented by Player
	DefineMuKey(*model.MsgDefineMuKey)           // implemented by Player
	DefineMuBot(*model.MsgDefineMuBot)           // implemented by Player
	EnableMuBot(*model.MsgEnableMuBot)           // implemented by Player
	UsePet(*model.MsgUsePet)                     // implemented by Player
	MuunSystem(*model.MsgMuunSystem)             // implemented by Player
	StartPartyNumberPosition(*model.MsgEmpty)    // implemented by Player
	StopPartyNumberPosition(*model.MsgEmpty)     // implemented by Player
	PickItem(*model.MsgPickItem)                 // implemented by Player
	DropItem(*model.MsgDropItem)                 // implemented by Player
	BuyItem(*model.MsgBuyItem)                   // implemented by Player
	SellItem(*model.MsgSellItem)                 // implemented by Player
	MoveItem(*model.MsgMoveItem)                 // implemented by Player
	MixItems(*model.MsgMixItems)                 // implemented by Player
	CloseChaosBox(*model.MsgEmpty)               // implemented by Player
	UseItem(*model.MsgUseItem)                   // implemented by Player
	RepairItem(*model.MsgRepairItem)             // implemented by Player
}

type Object struct {
	Objecter
	Index                     int
	Name                      string
	Type                      ObjectType // 1=Player 2=Monster 3=NPC
	Class                     int
	MapNumber                 int
	X                         int
	Y                         int
	Dir                       int
	Money                     int
	NpcType                   NpcType
	Level                     int
	ConnectState              ConnectState // 1=Connected 2=Logged 3=Playing
	Live                      bool
	State                     int // 1:初始 2:视野 4:死亡 8:清理
	StartX                    int
	StartY                    int
	TX                        int
	TY                        int
	pathX                     [15]int
	pathY                     [15]int
	pathDir                   [15]int
	pathCount                 int
	pathCur                   int
	pathTime                  time.Time
	PathMoving                bool
	delayLevel                int
	HP                        int // HP
	MaxHP                     int // MaxHP
	MP                        int // MP
	MaxMP                     int // MaxMP
	SD                        int // SD
	MaxSD                     int
	AG                        int // AG
	MaxAG                     int
	TargetNumber              int
	AttackMin                 int // 物攻min
	AttackMax                 int // 物攻max
	AttackSpeed               int // 物攻速度
	AttackRate                int // 攻击率
	Defense                   int // 防御力
	DefenseRate               int // 防御率
	MagicDefense              int // 魔法防御率
	MoveSpeed                 int // 移动速度
	AttackRange               int // 攻击范围
	AttackType                int // 攻击类型
	BuffDefenseReduction      int
	BuffAttackReduction       int
	BuffReflect               int
	ViewRange                 int // 视野范围
	ItemDropRate              int // 道具掉落率
	MoneyDropRate             int // 金钱掉落率
	MoneyDrop                 int
	Attribute                 int // 怪物行为属性，不能用作对象可见性标记
	Hidden                    bool
	dieTime                   time.Time
	lastBasicAttackTime       time.Time
	dieRegen                  bool
	MaxRegenTime              time.Duration // 最大重生时间
	NoRegen                   bool          // Event-owned monsters retire after death.
	PentagramMainAttribute    int
	PentagramAttributePattern int
	PentagramAttackMin        int
	PentagramAttackMax        int
	PentagramAttackRate       int
	PentagramDefense          int
	Skills                    skill.Skills
	skillUseTimes             map[int]time.Time
	buffs                     buff.Buffs
	durationSkill             durationSkillState
	novaSkill                 novaSkillState
	chainLightningTarget      int
	summonIndex               int
	summonOwner               int
	FrustumX                  [MaxArrayFrustum]int
	FrustumY                  [MaxArrayFrustum]int
	SkillFrustumX             [MaxArrayFrustum]int
	SkillFrustumY             [MaxArrayFrustum]int
	Viewports                 [MaxViewportNum]*Viewport // for attack
	ViewportsNum              int
	ViewportsPassive          [MaxViewportNum]*Viewport // for push
	ViewportsPassiveNum       int
	msgs                      [20]*DelayMsg

	// groupNumber     int
	// subGroupNumber  int
	// groupMemberGUID int
	// regenType       int
	// // argo                    *monster.MonsterAIAgro
	// lastAutoRunTime            time.Time
	// lastAutoDelay              time.Duration
	// expType                    int
	// LoginMsgSend               bool
	// LoginMsgCount              byte
	// CloseCount                 byte
	// CloseType                  byte
	// EnableCharacterDel         bool
	// UserNumber                 int
	// DBNumber                   int
	// EnableCharacterCreate      bool
	// AutoSaveTime               time.Time
	// ConnectCheckTime           time.Time
	// CheckTick                  uint
	// CheckSpeedHack             bool
	// CheckTick2                 uint
	// CheckTickCount             byte
	// PintTime                   int
	// TimeCount                  byte
	// PKTimer                    *time.Timer
	// CheckSumTableNum           uint16
	// CheckSumTime               uint
	// ChatLimitTime              uint16
	// ChatLimitTimeSec           byte
	// FillLifeCount              byte
	// VitalityToLife             float32
	// EnergyToMana               float32
	// XSave                      uint16
	// YSave                      uint16
	// MapNumberSave              byte
	// XDie                       uint16
	// YDie                       uint16
	// MapNumberDie               byte
	// IFillShieldMax             int
	// IFillShield                int
	// IFillShieldCount           int
	// ShieldAutoRefillTimer      *time.Timer
	// AutoHPRecovery             byte // 自动生命恢复
	// Authority                  uint
	// AuthorityCode              uint
	// Penalty                    uint
	// GameMaster                 uint
	// PenaltyMask                uint
	// ChatBlockTime              time.Time
	// AccountItemBlock           byte
	// ActionNumber               byte
	// ActionTime                 uint
	// ActionCount                byte
	// ChatFloodTime              uint
	// ChatFloodCount             byte
	// Rest                       byte
	// viewState                  byte
	// buffEffectCount            byte
	// buffEffectList             [MaxBuffEffect]EffectList
	// lastMoveTime               uint
	// lastAttackTime             uint
	// friendServerOnline         byte
	// detectSpeedHackTime        time.Duration
	// sumLastAttackTime          time.Duration
	// detectCount                uint
	// detectHackKickCount        uint
	// speedHackPenalty           int
	// attackSpeedHackDetectCount uint
	// packetCheckTime            time.Duration
	// ShopTime                   time.Duration
	// totalAttackTime            time.Duration
	// totalAttackCount           uint
	// TeleportTIme               time.Duration
	// Teleport                   byte
	// KillerType                 byte
	// MapNumberRegen             byte
	// XRegen                     byte
	// YRegen                     byte
	// posNum                     uint16
	// LifeRefillTimer            *time.Timer
	// ActionTimeCur              time.Time
	// ActionTimeNext             time.Time
	// ActionTimeDelay            time.Duration
	// monsterBattleDelay         byte
	// kalimaGateExist            byte
	// kalimaGateIndex            int
	// kalimaGateEnterCount       byte
	// AttackObj                  *object
	// skillNumber                uint16
	// skillTime                  time.Duration
	// attackerKilled             bool
	// manaFillCount              byte
	// lifeFillCount              byte
	// SelfDefense                [MaxSelfDefense]int
	// SelfDefenseTime            time.Duration
	// PartyNumber                int
	// PartyTargetUser            int
	// Married                    byte
	// MarryName                  string
	// MarryRequested             byte
	// WinDuels                   int
	// LoseDuels                  int
	// MarryRequestIndex          uint16
	// MarryRequestTime           time.Duration
	// RecallMon                  int
	// change                     int
	// TargetNpcNumber            int
	// LastAttackerID             int
	// magicBack                   *skill.MagicInfo
	// Magic                       *skill.MagicInfo
	// UseMagicNumber  byte
	// UseMagicTime    time.Duration
	// UseMagicCount   byte
	// OSAttackSerial  uint16
	// SASCount        byte
	// UseSkillTime time.Duration
	// CharSet         string
	// resistance               [MaxResistanceType]byte
	// addResistance            [MaxResistanceType]byte
	// HD                       *HitDamage
	// HDCount                  uint16
	// ifState                  InterfaceState
	// iterfaceTime             time.Duration
	// InventoryMap             *uint8
	// InventoryCount           *uint8
	// Transaction              uint8
	// Inventory1               *item.Item
	// InventoryMap1            *uint8
	// InventoryCount1          uint8
	// Inventory2               *item.Item
	// InventoryMap2            *uint8
	// InventoryCount2          uint8
	// Trade                    *item.Item
	// TradeMap                 *uint8
	// TradeMoney               int
	// TradeOK                  bool
	// Warehouse                *item.Item
	// WarehouseID              uint8
	// WarehouseTick            time.Time
	// WarehouseMap             *uint8
	// WarehouseCount           uint8
	// WarehousePW              uint16
	// WarehouseLock            uint8
	// WarehouseUnfailLock      uint8
	// WarehouseMoney           int
	// ChaosBox                 *item.Item
	// ChaosBoxMap              *uint8
	// ChaosMoney               int
	// ChaosSuccessRate         int
	// ChaosMassMixCurItem      uint8
	// ChaosMassMixSuccessCount uint8
	// ChaosLock                bool
	// Option                   uint
	// eventScore               int
	// eventExp                 int
	// eventMoney               int
	// devilSquareIndex         uint8
	// devilSquareAuth          bool
	// BloodCastlIndex          uint8
	// BloodCastleSubIndex      uint8
	// BloodCastleExp           int
	// BloodCastleComplete      bool
	// ChaosCastleIndex         uint8
	// ChaosCastleSubIndex      uint8
	// ChaosCastleBlowTime      time.Duration
	// isCCFUIUsing             bool
	// CCFCanEnter              uint8
	// CCFCertiTick             time.Time
	// CCFUserIndex             int
	// CCFBlowTime              time.Time
	// killUserCount            uint8
	// killMobCount             uint8
	// isCCFQuitMsg             bool
	// illusionTempleIndex      uint8
	// zoneIndex                uint8
	// ckillUserCount           uint8
	// cKillMonsterCount        uint8
	// duelUserReserved         int
	// duelUserRequested        int
	// duelUser                 int
	// duelRoom                 int
	// duelScore                uint8
	// duelTickCount            time.Duration
	// IsInBattleGround         bool
	// HaveWeaponInHand         bool
	// EventChipCount           uint16
	// LuckyCoinCount           int
	// MutoNumber               int
	// UseEventServer           bool
	// LoadWarehouseInfo        bool
	// StoneCount               int
	// maxLifePower             int
	// checkLifeTime            int
	// moveToOtherServer        uint8
	// BackName                 string
	// isPShopOpen              bool
	// isPShopTransaction       bool
	// isPShopItemChange        bool
	// isPShopRedrawABS         bool
	// PShopText                string
	// isPShopWantDeal          bool
	// PShopDealerIndex         int
	// PShopDealerName          string
	// muPShopTrade             sync.Mutex
	// VPPShopPlayer            [MaxViewport]int
	// VPPShopPlayerCount       uint16
	// BossGoldDerconMapNumber  uint8
	// lastTeleportTime         time.Time
	// clientHackLogCount       uint8
	// isInMonsterHerd      bool
	// isMonsterAttackFirst bool
	// monsterHerd          *monster.MonsterHerd
	// skillFrustumX      [MaxArrayFrustum]int
	// skillFrustumY      [MaxArrayFrustum]int
	// // durMagicKeyChecker          *skill.DurMagicKeyChecker
	// IsChaosMixCompleted         bool
	// SkillLongSpearChange        bool
	// objectSecTimer              time.Timer
	// mapSvrMoveQuit              bool
	// mapSvrMoveReq               bool
	// mapSvrMoveReq2              bool
	// mapSvrQuitTick              time.Time
	// prevMapSvrCode              uint16
	// destMapNumber               uint16
	// destX                       uint8
	// destY                       uint8
	// csNpcExistVal               int
	// csNpcType                   uint8
	// csGateOPen                  uint8
	// csGateLeverLinkIndex        int
	// csNpcDfLevel                uint8
	// csNpcRgLevel                uint8
	// csJoinSide                  uint8
	// csGuildInvolved             bool
	// IsCastleNPCUpgradeCompleted bool
	// weaponState                 uint8
	// weaponUser                  int
	// killCount                   uint8
	// accumulatedDamage           int
	// lifeStoneCount              uint8
	// creationState               uint8
	// createdActiviationTime      int
	// accumulatedCrownAccessTime  int
	// monsterSkillElementInfo     monster.MonsterSkillElementInfo
	// crywolfMVPScore             int
	// lastCheckTick               time.Time
	// autoRecuperationTime        time.Time
	// skillDistanceErrorCount     int
	// skillDistanceErrorTick      time.Time
	// skillInfo                   skillInfo
	// bufferIndex                 int
	// buffID                      int
	// buffPlayerIndex             int
	// agiCheckTime                time.Time
	// warehouseSaveLock           uint8
	// crcCheckTime                time.Time
	// off                         bool
	// offLevel                    bool
	// offLevelTime                int
}

func (obj *Object) Init() {
	obj.TargetNumber = -1
	obj.summonIndex = -1
	obj.summonOwner = -1
	obj.initSkill()
	obj.initBuff()
	obj.initViewport()
	obj.initMessage()
}

func (obj *Object) Reset() {
	obj.Name = ""
	obj.TargetNumber = -1
	obj.summonIndex = -1
	obj.summonOwner = -1
	obj.Live = false
	obj.lastBasicAttackTime = time.Time{}
	obj.clearSkill()
	obj.clearBuff()
	obj.clearViewport()
}

func (obj *Object) initMessage() {
	for i := range obj.msgs {
		obj.msgs[i] = &DelayMsg{
			code: -1,
		}
	}
}

func (obj *Object) Test(msg *model.MsgTest) {
	obj.Push(msg)
}

func (obj *Object) RandPosition(number, x1, y1, x2, y2 int) (int, int) {
	w := x2 - x1
	if w <= 0 {
		w = 1
	}
	h := y2 - y1
	if h <= 0 {
		h = 1
	}
	if w == 1 && h == 1 {
		return x1, y1
	}
	for i := 0; i < 100; i++ {
		x := x1 + rand.Intn(w)
		y := y1 + rand.Intn(h)
		attr := maps.MapManager.GetMapAttr(number, x, y)
		if attr&1 == 0 && attr&4 == 0 && attr&8 == 0 {
			return x, y
		}
	}
	slog.Error("RandPosition",
		"index", obj.Index,
		"name", obj.Name,
		"map", number,
		"start", fmt.Sprintf("(%d,%d)", x1, y1),
		"end", fmt.Sprintf("(%d,%d)", x2, y2),
	)
	return x1, y1
}

func (obj *Object) processRegen() {
	if !obj.dieRegen {
		return
	}
	if obj.ConnectState < ConnectStatePlaying {
		return
	}
	now := time.Now()
	if now.After(obj.dieTime.Add(5 * time.Second)) {
		if obj.State == 4 {
			obj.State = 8
		}
	}
	if obj.NoRegen {
		return
	}
	if now.Before(obj.dieTime.Add(obj.MaxRegenTime)) {
		return
	}
	obj.Regen()
	obj.dieRegen = false
	obj.State = 1
	obj.Live = true
}

func (obj *Object) AddDelayMsg(code, subcode, delay, sender int) {
	for _, msg := range obj.msgs {
		if msg.code == -1 {
			msg.code = code
			msg.subcode = subcode
			msg.time = time.Now().Add(time.Duration(delay) * time.Millisecond)
			msg.sender = sender
			break
		}
	}
}

func (obj *Object) processDelayMsg() {
	now := time.Now()
	for _, msg := range obj.msgs {
		if msg.code == -1 {
			continue
		}
		if now.Before(msg.time) {
			continue
		}
		switch msg.code {
		case 0: // die give target experience
		case 1: // die drop item
			tobj := ObjectManager.objects[msg.sender]
			if tobj == nil || !tobj.Live {
				break
			}
			obj.DieDropItem(tobj)
		case 2: // skill knockback
			tobj := ObjectManager.objects[msg.sender]
			if tobj == nil || !tobj.Live {
				break
			}
			obj.Knockback(tobj)
		case 3: // die recover target hp/mp
			tobj := ObjectManager.objects[msg.sender]
			if tobj == nil || !tobj.Live {
				break
			}
			obj.DieRecoverHPMP(tobj)
		case 4: // delayed skill attack
			tobj := ObjectManager.GetObject(msg.sender)
			s := obj.Skills[msg.subcode]
			if tobj == nil || s == nil || !obj.Live || !tobj.Live ||
				obj.MapNumber != tobj.MapNumber || tobj.Type != ObjectTypeMonster {
				break
			}
			damage := obj.attack(tobj, attackRequest{
				mode:  attackModeCalculated,
				skill: s,
			})
			if s.Index == skill.SkillIndexDrainLife && damage > 0 {
				addHP := 0
				formula.SummonerDrainLifeMonster(obj.GetEnergy(), tobj.Level, &addHP)
				obj.HP += addHP
				if obj.HP > obj.MaxHP {
					obj.HP = obj.MaxHP
				}
				obj.PushHPSD(obj.HP, obj.SD)
			}
		case 7: // delayed curse debuff
			tobj := ObjectManager.GetObject(msg.sender)
			s := obj.Skills[msg.subcode]
			if tobj != nil && s != nil {
				obj.useSkillCurseDebuffTarget(tobj, s)
			}
		case 8: // Fire Scream delayed explosion
			center := ObjectManager.GetObject(msg.sender)
			s := obj.Skills[msg.subcode]
			if !obj.Live || center == nil || s == nil || !center.Live || obj.MapNumber != center.MapNumber {
				break
			}
			count := 0
			obj.ForEachViewportObject(func(tobj *Object) {
				if count >= skill.Settings.FireScreamMaxAttackCount ||
					!tobj.Live || tobj.Type != ObjectTypeMonster ||
					center.CalcDistance(tobj) > skill.Settings.FireScreamExplosionDistance {
					return
				}
				damage := obj.getDamage(s, 0, tobj) * skill.Settings.FireScreamExplosionDamage / 10000
				if damage < 1 {
					damage = 1
				}
				count++
				obj.attack(tobj, attackRequest{
					mode:   attackModeFixed,
					damage: damage,
				})
			})
		case 9: // delayed reflected damage
			tobj := ObjectManager.GetObject(msg.sender)
			if tobj == nil || !tobj.Live || !obj.Live || obj.MapNumber != tobj.MapNumber {
				break
			}
			obj.attack(tobj, attackRequest{
				mode:   attackModeReflected,
				damage: msg.subcode,
			})
		case 12: // delayed returned damage
			tobj := ObjectManager.GetObject(msg.sender)
			if tobj == nil || !tobj.Live || !obj.Live || obj.MapNumber != tobj.MapNumber {
				break
			}
			obj.attack(tobj, attackRequest{
				mode:   attackModeReturned,
				damage: msg.subcode,
			})
		case 13: // delayed full HP recovery
			if !obj.Live || obj.HP <= 0 {
				break
			}
			obj.HP = obj.MaxHP
			obj.PushHPSD(obj.HP, obj.SD)
		case 14: // delayed full MP recovery
			if !obj.Live || obj.HP <= 0 {
				break
			}
			obj.MP = obj.MaxMP
			obj.PushMPAG(obj.MP, obj.AG)
		case 15: // delayed full SD recovery
			if !obj.Live || obj.HP <= 0 {
				break
			}
			obj.SD = obj.MaxSD
			obj.PushHPSD(obj.HP, obj.SD)
		}
		msg.code = -1
	}
}

func (obj *Object) PushHPSD(hp, sd int) {
	obj.Push(&model.MsgHPReply{Position: -1, HP: hp, SD: sd})
}

func (obj *Object) PushMPAG(mp, ag int) {
	obj.Push(&model.MsgMPReply{Position: -1, MP: mp, AG: ag})
}

func (obj *Object) PushMaxHPSD(hp, sd int) {
	obj.Push(&model.MsgHPReply{Position: -2, HP: hp, SD: sd})
}

func (obj *Object) PushMaxMPAG(mp, ag int) {
	obj.Push(&model.MsgMPReply{Position: -2, MP: mp, AG: ag})
}

func (obj *Object) PushSystemMsg(msg string) {
	reply := model.MsgWhisperReply{}
	reply.Name = "system"
	reply.Msg = msg
	obj.Push(&reply)
}

func (obj *Object) PushMoney() {
	obj.Push(&model.MsgMoneyReply{
		Result: -2,
		Money:  obj.Money,
	})
}

func (obj *Object) PushWeather(weather int) {
	obj.Push(&model.MsgWeatherReply{
		Weather: weather,
	})
}
