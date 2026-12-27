package object

import (
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/xujintao/balgass/src/server-game/game/buff"
	"github.com/xujintao/balgass/src/server-game/game/class"
	"github.com/xujintao/balgass/src/server-game/game/formula"
	"github.com/xujintao/balgass/src/server-game/game/item"
	"github.com/xujintao/balgass/src/server-game/game/maps"
	"github.com/xujintao/balgass/src/server-game/game/model"
	"github.com/xujintao/balgass/src/server-game/game/skill"
)

type skillTestActor struct {
	obj                *Object
	baseAttackMin      int
	baseAttackMax      int
	baseDefense        int
	baseDefenseRate    int
	baseMaxHP          int
	baseMaxMP          int
	messages           []any
	magicAttackMin     int
	magicAttackMax     int
	strength           int
	dexterity          int
	energy             int
	vitality           int
	leadership         int
	knightRate         float64
	impaleRate         float64
	returnDamage       int
	armorReflectDamage int
	ammoDenied         bool
	ammoUsed           int
	skillAttackBonus   int
	pvpAttackBonus     int
	pvpDefenseBonus    int
	harmonyDecreaseSD  int
	harmonyIgnoreSD    int
	harmonyAddSD       int
}

func (*skillTestActor) Addr() string { return "test" }
func (a *skillTestActor) Calc() {
	if a.obj == nil {
		return
	}
	obj := a.obj
	obj.AttackMin, obj.AttackMax = a.baseAttackMin, a.baseAttackMax
	obj.Defense, obj.DefenseRate = a.baseDefense, a.baseDefenseRate
	obj.MaxHP, obj.MaxMP = a.baseMaxHP, a.baseMaxMP
	obj.BuffDefenseReduction = 0
	obj.BuffAttackReduction = 0
	obj.BuffReflect = 0
	obj.delayLevel = 0
	obj.Buffs().ApplyBuffEffect(func(option buff.BuffEffect) {
		obj.AttackMin += option.Attack + option.AttackMin
		obj.AttackMax += option.Attack + option.AttackMax
		obj.Defense += option.Defense
		obj.DefenseRate += option.DefenseRate
		obj.MaxHP += int(float64(obj.MaxHP) * option.IncMaxHP / 100)
		obj.MaxMP += int(float64(obj.MaxMP) * option.IncMaxMP / 100)
		obj.BuffDefenseReduction += option.DefenseReduction
		obj.BuffAttackReduction += option.AttackReduction
		obj.BuffReflect += option.Reflect
	})
	for _, active := range obj.Buffs() {
		if active.Effect.Slow {
			obj.delayLevel++
		}
	}
	if obj.HP > obj.MaxHP {
		obj.HP = obj.MaxHP
	}
	if obj.MP > obj.MaxMP {
		obj.MP = obj.MaxMP
	}
}
func (*skillTestActor) Offline()                               {}
func (a *skillTestActor) Push(msg any)                         { a.messages = append(a.messages, msg) }
func (*skillTestActor) ProcessAction()                         {}
func (*skillTestActor) Process1000ms()                         {}
func (*skillTestActor) Die(*Object, int)                       {}
func (*skillTestActor) LevelUp(int) bool                       { return false }
func (*skillTestActor) DieDropItem(*Object)                    {}
func (*skillTestActor) Regen()                                 {}
func (*skillTestActor) GetPKLevel() int                        { return 0 }
func (*skillTestActor) GetMasterLevel() int                    { return 0 }
func (*skillTestActor) IsMasterLevel() bool                    { return false }
func (*skillTestActor) GetSkillMPAG(s *skill.Skill) (int, int) { return s.ManaUsage, s.BPUsage }
func (a *skillTestActor) GetSkillAttackBonus() int             { return a.skillAttackBonus }
func (a *skillTestActor) GetMagicAttackMin() int               { return a.magicAttackMin }
func (a *skillTestActor) GetMagicAttackMax() int               { return a.magicAttackMax }
func (*skillTestActor) GetCurseAttackMin() int                 { return 0 }
func (*skillTestActor) GetCurseAttackMax() int                 { return 0 }
func (*skillTestActor) GetCurse() int                          { return 0 }
func (*skillTestActor) GetActivePetCode() int                  { return -1 }
func (a *skillTestActor) UseSkillAmmo(_ *skill.Skill, consume bool) bool {
	if a.ammoDenied {
		return false
	}
	if consume {
		a.ammoUsed++
	}
	return true
}
func (a *skillTestActor) GetStrength() int              { return a.strength }
func (a *skillTestActor) GetDexterity() int             { return a.dexterity }
func (a *skillTestActor) GetEnergy() int                { return a.energy }
func (a *skillTestActor) GetVitality() int              { return a.vitality }
func (a *skillTestActor) GetLeadership() int            { return a.leadership }
func (*skillTestActor) GetChangeUp() int                { return 0 }
func (*skillTestActor) GetInventory() *item.Inventory   { return nil }
func (*skillTestActor) GetInventoryItem(int) *item.Item { return nil }
func (*skillTestActor) SetDelayRecoverHP(int, int)      {}
func (*skillTestActor) SetDelayRecoverSD(int, int)      {}
func (*skillTestActor) GetAttackRatePVP() int           { return 1000 }
func (*skillTestActor) GetDefenseRatePVP() int          { return 1 }
func (a *skillTestActor) GetAttackBonusPVP() int        { return a.pvpAttackBonus }
func (a *skillTestActor) GetDefenseBonusPVP() int       { return a.pvpDefenseBonus }
func (a *skillTestActor) GetHarmonyIncSDRate() int      { return a.harmonyAddSD }
func (a *skillTestActor) GetHarmonyDecSDRate() int      { return a.harmonyDecreaseSD }
func (a *skillTestActor) GetHarmonyIgnoreSDRate() int   { return a.harmonyIgnoreSD }
func (*skillTestActor) GetIgnoreDefenseRate() int       { return 0 }
func (*skillTestActor) GetCriticalAttackRate() int      { return 0 }
func (*skillTestActor) GetCriticalAttackDamage() int    { return 0 }
func (*skillTestActor) GetExcellentAttackRate() int     { return 0 }
func (*skillTestActor) GetExcellentAttackDamage() int   { return 0 }
func (*skillTestActor) GetMonsterDieGetHP() float64     { return 0 }
func (*skillTestActor) GetMonsterDieGetMP() float64     { return 0 }
func (*skillTestActor) GetAddDamage() int               { return 0 }
func (*skillTestActor) GetArmorReduceDamage() int       { return 0 }
func (a *skillTestActor) GetArmorReflectDamage() int    { return a.armorReflectDamage }
func (*skillTestActor) GetWingIncreaseDamage() int      { return 0 }
func (*skillTestActor) GetWingReduceDamage() int        { return 0 }
func (*skillTestActor) GetHelperReduceDamage() int      { return 0 }
func (*skillTestActor) GetPetIncreaseDamage() int       { return 0 }
func (*skillTestActor) GetPetReduceDamage() int         { return 0 }
func (*skillTestActor) GetAttackSpeedForDelay() int     { return 0 }
func (*skillTestActor) GetDoubleDamageRate() int        { return 0 }
func (a *skillTestActor) GetReturnDamageRate() int      { return a.returnDamage }
func (*skillTestActor) GetFullHPRecoveryRate() float64  { return 0 }
func (*skillTestActor) GetFullMPRecoveryRate() float64  { return 0 }
func (*skillTestActor) GetFullSDRecoveryRate() float64  { return 0 }
func (*skillTestActor) CanMaceStun() bool               { return false }
func (*skillTestActor) GetMonsterDieGetMoney() float64  { return 0 }
func (a *skillTestActor) GetKnightGladiatorCalcSkillBonus() float64 {
	if a.knightRate != 0 {
		return a.knightRate
	}
	return 1
}
func (a *skillTestActor) GetImpaleSkillCalc() float64 {
	if a.impaleRate != 0 {
		return a.impaleRate
	}
	return 1
}
func (*skillTestActor) OnDamageTaken()                                                {}
func (*skillTestActor) PickItem(*model.MsgPickItem)                                   {}
func (*skillTestActor) DropItem(*model.MsgDropItem)                                   {}
func (*skillTestActor) BuyItem(*model.MsgBuyItem)                                     {}
func (*skillTestActor) SellItem(*model.MsgSellItem)                                   {}
func (*skillTestActor) MoveItem(*model.MsgMoveItem)                                   {}
func (*skillTestActor) MixItems(*model.MsgMixItems)                                   {}
func (*skillTestActor) CloseChaosBox(*model.MsgEmpty)                                 {}
func (*skillTestActor) UseItem(*model.MsgUseItem)                                     {}
func (*skillTestActor) RepairItem(*model.MsgRepairItem)                               {}
func (*skillTestActor) Move(*model.MsgMove)                                           {}
func (*skillTestActor) Teleport(*model.MsgTeleport)                                   {}
func (*skillTestActor) MapMove(*model.MsgMapMove)                                     {}
func (*skillTestActor) SetPosition(*model.MsgSetPosition)                             {}
func (*skillTestActor) Action(*model.MsgAction)                                       {}
func (*skillTestActor) UseSkill(*model.MsgUseSkill)                                   {}
func (*skillTestActor) UseSkillDuration(*model.MsgUseSkillDuration)                   {}
func (*skillTestActor) UseSkillAttackMultiTarget(*model.MsgUseSkillAttackMultiTarget) {}
func (*skillTestActor) Attack(*model.MsgAttack)                                       {}
func (*skillTestActor) Chat(*model.MsgChat)                                           {}
func (*skillTestActor) Whisper(*model.MsgWhisper)                                     {}
func (*skillTestActor) AccountID() int                                                { return 0 }
func (*skillTestActor) Login(*model.MsgLogin)                                         {}
func (*skillTestActor) LoginWithTicket(*model.MsgLoginWithTicket)                     {}
func (*skillTestActor) Logout(*model.MsgLogout)                                       {}
func (*skillTestActor) GetCharacterList(*model.MsgEmpty)                              {}
func (*skillTestActor) CreateCharacter(*model.MsgCreateCharacter)                     {}
func (*skillTestActor) DeleteCharacter(*model.MsgDeleteCharacter)                     {}
func (*skillTestActor) CheckCharacter(*model.MsgCheckCharacter)                       {}
func (*skillTestActor) LoadCharacter(*model.MsgLoadCharacter)                         {}
func (*skillTestActor) Talk(*model.MsgTalk)                                           {}
func (*skillTestActor) AddShadowPhantomBuff(*model.MsgEmpty)                          {}
func (*skillTestActor) CloseTalkWindow(*model.MsgEmpty)                               {}
func (*skillTestActor) CloseWarehouseWindow(*model.MsgEmpty)                          {}
func (*skillTestActor) KeepLive(*model.MsgKeepLive)                                   {}
func (*skillTestActor) Hack(*model.MsgHack)                                           {}
func (*skillTestActor) BattleCoreNotice(*model.MsgEmpty)                              {}
func (*skillTestActor) MapDataLoadingOK(*model.MsgEmpty)                              {}
func (*skillTestActor) AddLevelPoint(*model.MsgAddLevelPoint)                         {}
func (*skillTestActor) LearnMasterSkill(*model.MsgLearnMasterSkill)                   {}
func (*skillTestActor) DefineMuKey(*model.MsgDefineMuKey)                             {}
func (*skillTestActor) DefineMuBot(*model.MsgDefineMuBot)                             {}
func (*skillTestActor) EnableMuBot(*model.MsgEnableMuBot)                             {}
func (*skillTestActor) UsePet(*model.MsgUsePet)                                       {}
func (*skillTestActor) MuunSystem(*model.MsgMuunSystem)                               {}
func (*skillTestActor) StartPartyNumberPosition(*model.MsgEmpty)                      {}
func (*skillTestActor) StopPartyNumberPosition(*model.MsgEmpty)                       {}

func newSkillTestObject(index int, typ ObjectType) (*Object, *skillTestActor) {
	actor := &skillTestActor{}
	obj := &Object{
		Objecter:     actor,
		Index:        index,
		Type:         typ,
		MapNumber:    0,
		X:            10,
		Y:            10,
		Level:        100,
		ConnectState: ConnectStatePlaying,
		Live:         true,
		State:        2,
		HP:           100,
		MaxHP:        100,
		MP:           100,
		MaxMP:        100,
		AG:           100,
		MaxAG:        100,
		AttackMin:    30,
		AttackMax:    30,
		AttackRate:   1000,
		DefenseRate:  1,
	}
	obj.Init()
	actor.obj = obj
	actor.baseAttackMin, actor.baseAttackMax = obj.AttackMin, obj.AttackMax
	actor.baseDefense, actor.baseDefenseRate = obj.Defense, obj.DefenseRate
	actor.baseMaxHP, actor.baseMaxMP = obj.MaxHP, obj.MaxMP
	return obj, actor
}

func learnSkillForTest(t *testing.T, obj *Object, index int) *skill.Skill {
	t.Helper()
	s, ok := obj.LearnSkill(index)
	if !ok {
		t.Fatalf("LearnSkill(%d) = false", index)
	}
	return s
}

func assertResourceUnchanged(t *testing.T, obj *Object, mp, ag int) {
	t.Helper()
	if obj.MP != mp || obj.AG != ag {
		t.Fatalf("resources = %d/%d, want %d/%d", obj.MP, obj.AG, mp, ag)
	}
}

func hasMessage[T any](messages []any) bool {
	for _, msg := range messages {
		if _, ok := msg.(*T); ok {
			return true
		}
	}
	return false
}

func countMessages[T any](messages []any) int {
	count := 0
	for _, msg := range messages {
		if _, ok := msg.(*T); ok {
			count++
		}
	}
	return count
}

func TestUseSkillRejectsInvalidRequestsWithoutResourceCost(t *testing.T) {
	for _, tt := range []struct {
		name  string
		setup func(caster, target *Object)
		msg   model.MsgUseSkill
	}{
		{
			name: "unlearned skill",
			msg:  model.MsgUseSkill{Target: 2, Skill: skill.SkillIndexFireBall},
		},
		{
			name: "missing target",
			setup: func(caster, target *Object) {
				learnSkillForTest(t, caster, skill.SkillIndexFireBall)
			},
			msg: model.MsgUseSkill{Target: 99, Skill: skill.SkillIndexFireBall},
		},
		{
			name: "dead target",
			setup: func(caster, target *Object) {
				learnSkillForTest(t, caster, skill.SkillIndexFireBall)
				target.Live = false
			},
			msg: model.MsgUseSkill{Target: 2, Skill: skill.SkillIndexFireBall},
		},
		{
			name: "cross map",
			setup: func(caster, target *Object) {
				learnSkillForTest(t, caster, skill.SkillIndexFireBall)
				target.MapNumber = caster.MapNumber + 1
			},
			msg: model.MsgUseSkill{Target: 2, Skill: skill.SkillIndexFireBall},
		},
		{
			name: "out of distance",
			setup: func(caster, target *Object) {
				learnSkillForTest(t, caster, skill.SkillIndexFireBall)
				target.X = caster.X + 20
			},
			msg: model.MsgUseSkill{Target: 2, Skill: skill.SkillIndexFireBall},
		},
		{
			name: "insufficient resources",
			setup: func(caster, target *Object) {
				learnSkillForTest(t, caster, skill.SkillIndexFireBall)
				caster.MP = 0
			},
			msg: model.MsgUseSkill{Target: 2, Skill: skill.SkillIndexFireBall},
		},
		{
			name: "delay not elapsed",
			setup: func(caster, target *Object) {
				s := learnSkillForTest(t, caster, skill.SkillIndexFireBall)
				s.Delay = 1000
				caster.skillUseTimes[s.Index] = time.Now()
			},
			msg: model.MsgUseSkill{Target: 2, Skill: skill.SkillIndexFireBall},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			caster, actor := newSkillTestObject(1, ObjectTypePlayer)
			target, _ := newSkillTestObject(2, ObjectTypeMonster)
			withTestObjectManager(t, caster, target)
			if tt.setup != nil {
				tt.setup(caster, target)
			}
			mp, ag := caster.MP, caster.AG

			caster.UseSkill(&tt.msg)

			assertResourceUnchanged(t, caster, mp, ag)
			if hasMessage[model.MsgMPReply](actor.messages) {
				t.Fatal("resource reply was sent for rejected skill use")
			}
		})
	}
}

func TestUseSkillRejectsDurationSkillWithoutResourceCost(t *testing.T) {
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypeMonster)
	withTestObjectManager(t, caster, target)
	learnSkillForTest(t, caster, skill.SkillIndexHellFire)
	mp, ag := caster.MP, caster.AG

	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: skill.SkillIndexHellFire})

	assertResourceUnchanged(t, caster, mp, ag)
	if hasMessage[model.MsgMPReply](actor.messages) {
		t.Fatal("resource reply was sent for unimplemented skill")
	}
}

func TestUseSkillRejectsDurationSummonerSkillsWithoutResourceCost(t *testing.T) {
	for _, index := range []int{
		skill.SkillIndexDrainLife,
		skill.SkillIndexSummonerExplosion,
	} {
		t.Run(fmt.Sprintf("skill_%d", index), func(t *testing.T) {
			caster, actor := newSkillTestObject(1, ObjectTypePlayer)
			target, _ := newSkillTestObject(2, ObjectTypeMonster)
			withTestObjectManager(t, caster, target)
			learnSkillForTest(t, caster, index)
			mp, ag := caster.MP, caster.AG

			caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: index})

			assertResourceUnchanged(t, caster, mp, ag)
			if hasMessage[model.MsgMPReply](actor.messages) {
				t.Fatal("resource reply was sent for deferred summoner skill")
			}
		})
	}
}

func TestSkillEffectConflictAndExpiration(t *testing.T) {
	target, _ := newSkillTestObject(1, ObjectTypePlayer)
	if !target.AddBuff(buff.BuffTypeIncreaseAttackPower, 60, buff.BuffEffect{Slow: true}) {
		t.Fatal("AddBuff(first) = false")
	}
	if target.delayLevel != 1 {
		t.Fatalf("delay level = %d, want 1", target.delayLevel)
	}

	if !target.AddBuff(buff.BuffTypeBerserker81, 60, buff.BuffEffect{Defense: 10}) {
		t.Fatal("AddBuff(second) = false")
	}
	second := target.Buff(buff.BuffTypeBerserker81)
	if target.delayLevel != 0 || target.Defense != 10 || len(target.buffs) != 1 {
		t.Fatalf("replaced effect state = delay:%d defense:%d count:%d", target.delayLevel, target.Defense, len(target.buffs))
	}

	second.Expire = time.Now().Add(-time.Second)
	target.processBuffs()
	if target.Defense != 0 || len(target.buffs) != 0 {
		t.Fatalf("expired effect state = defense:%d count:%d", target.Defense, len(target.buffs))
	}
}

func TestAddBuffUsesDuration(t *testing.T) {
	target, _ := newSkillTestObject(1, ObjectTypePlayer)
	duration := 60
	start := time.Now()
	if !target.AddBuff(buff.BuffTypeLightningShock, duration, buff.BuffEffect{}) {
		t.Fatal("AddBuff() = false")
	}
	addedAt := time.Now()
	expire := target.Buff(buff.BuffTypeLightningShock).Expire
	if expire.Before(start.Add(time.Duration(duration)*time.Second)) || expire.After(addedAt.Add(time.Duration(duration)*time.Second)) {
		t.Fatalf("buff expiration = %v, want between %v and %v", expire, start.Add(time.Duration(duration)*time.Second), addedAt.Add(time.Duration(duration)*time.Second))
	}

	for _, test := range []struct {
		index    buff.BuffType
		duration int
	}{
		{index: buff.BuffTypeFlameStrike, duration: 0},
		{index: buff.BuffTypeGiganticStorm, duration: -1},
	} {
		if !target.AddBuff(test.index, test.duration, buff.BuffEffect{}) {
			t.Fatalf("AddBuff(%d, %d seconds) = false", test.index, test.duration)
		}
		if target.Buff(test.index).Expire.After(time.Now()) {
			t.Fatalf("buff %d with duration %d seconds expires in the future", test.index, test.duration)
		}
		target.processBuffs()
		if target.HasBuff(test.index) {
			t.Fatalf("buff %d with duration %d seconds remained after expiration processing", test.index, test.duration)
		}
	}
}

func TestDamageReflectionIsDelayed(t *testing.T) {
	attacker, _ := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypeMonster)
	withTestObjectManager(t, attacker, target)
	if !target.AddBuff(buff.BuffTypeDamageReflection, 60, buff.BuffEffect{Reflect: 100}) {
		t.Fatal("AddBuff() = false")
	}

	attacker.attack(target, attackRequest{
		mode:   attackModeFixed,
		damage: 20,
	})
	if attacker.HP != attacker.MaxHP {
		t.Fatalf("attacker HP before delay = %d, want %d", attacker.HP, attacker.MaxHP)
	}
	for _, msg := range target.msgs {
		if msg.code == 9 {
			msg.time = time.Now().Add(-time.Millisecond)
		}
	}
	target.processDelayMsg()
	if attacker.HP != attacker.MaxHP-20 {
		t.Fatalf("attacker HP after delay = %d, want %d", attacker.HP, attacker.MaxHP-20)
	}
}

func TestUseSkillSoulBarrierAddsDamageReduction(t *testing.T) {
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypePlayer)
	withTestObjectManager(t, caster, target)
	caster.Class = int(class.Wizard)
	caster.MP, caster.MaxMP = 1000, 1000
	actor.dexterity = 100
	actor.energy = 200
	s := learnSkillForTest(t, caster, skill.SkillIndexSoulBarrier)

	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: s.Index})

	barrier := target.Buff(buff.BuffTypeSoulBarrier4)
	if barrier == nil || barrier.Effect.DamageReduction <= 0 || barrier.Effect.ManaRate <= 0 {
		t.Fatalf("soul barrier effect = %#v", barrier)
	}
	if caster.MP != 1000-s.ManaUsage {
		t.Fatalf("MP = %d, want %d", caster.MP, 1000-s.ManaUsage)
	}
}

func TestUseSkillHealRestoresHPAndCostsResources(t *testing.T) {
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	target, targetActor := newSkillTestObject(2, ObjectTypePlayer)
	withTestObjectManager(t, caster, target)
	caster.Class = int(class.Elf)
	actor.energy = 100
	target.HP = 80
	target.MaxHP = 100
	s := learnSkillForTest(t, caster, skill.SkillIndexHeal)

	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: skill.SkillIndexHeal})

	if target.HP != target.MaxHP {
		t.Fatalf("target HP = %d, want %d", target.HP, target.MaxHP)
	}
	if caster.MP != 100-s.ManaUsage || caster.AG != 100-s.BPUsage {
		t.Fatalf("resources = %d/%d, want %d/%d", caster.MP, caster.AG, 100-s.ManaUsage, 100-s.BPUsage)
	}
	if !hasMessage[model.MsgUseSkillReply](actor.messages) {
		t.Fatal("skill success reply was not sent")
	}
	if !hasMessage[model.MsgHPReply](targetActor.messages) {
		t.Fatal("target HP reply was not sent")
	}
}

func TestUseSkillSupportSkillFailureDoesNotCostResources(t *testing.T) {
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypePlayer)
	withTestObjectManager(t, caster, target)
	caster.Class = int(class.Wizard)
	learnSkillForTest(t, caster, skill.SkillIndexHeal)
	mp, ag := caster.MP, caster.AG

	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: skill.SkillIndexHeal})

	assertResourceUnchanged(t, caster, mp, ag)
	if hasMessage[model.MsgMPReply](actor.messages) {
		t.Fatal("resource reply was sent for rejected support skill")
	}
}

func TestUseSkillGreaterAttackExpires(t *testing.T) {
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypePlayer)
	withTestObjectManager(t, caster, target)
	caster.Class = int(class.Elf)
	actor.energy = 100
	target.AttackMin = 10
	target.AttackMax = 10
	learnSkillForTest(t, caster, skill.SkillIndexGreaterAttack)

	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: skill.SkillIndexGreaterAttack})

	if damage := target.getDamage(skill.Skill0, 0, nil); damage <= 10 {
		t.Fatalf("damage = %d, want above 10", damage)
	}
	target.buffs[buff.BuffTypeIncreaseAttackPower].Expire = time.Now().Add(-time.Second)
	target.processBuffs()
	if damage := target.getDamage(skill.Skill0, 0, nil); damage != 10 {
		t.Fatalf("expired damage = %d, want 10", damage)
	}
}

func TestUseSkillGreaterDefenseExpires(t *testing.T) {
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypePlayer)
	withTestObjectManager(t, caster, target)
	caster.Class = int(class.Elf)
	actor.energy = 100
	target.Defense = 10
	learnSkillForTest(t, caster, skill.SkillIndexGreaterDefense)

	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: skill.SkillIndexGreaterDefense})

	if target.Defense <= 10 {
		t.Fatalf("target defense = %d, want above 10", target.Defense)
	}
	target.buffs[buff.BuffTypeIncreaseDefense].Expire = time.Now().Add(-time.Second)
	target.processBuffs()
	if target.Defense != 10 {
		t.Fatalf("expired target defense = %d, want 10", target.Defense)
	}
}

func TestUseSkillSwellHPExpiresAndClampsHP(t *testing.T) {
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypePlayer)
	withTestObjectManager(t, caster, target)
	caster.Class = int(class.Knight)
	actor.energy = 100
	actor.vitality = 200
	target.HP = 100
	target.MaxHP = 100
	learnSkillForTest(t, caster, skill.SkillIndexSwellHP)

	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: skill.SkillIndexSwellHP})

	if target.MaxHP <= 100 {
		t.Fatalf("target MaxHP = %d, want above base 100", target.MaxHP)
	}
	target.HP = target.MaxHP
	target.buffs[buff.BuffTypeSwellLife8].Expire = time.Now().Add(-time.Second)
	target.processBuffs()
	if target.MaxHP != 100 || target.HP != 100 {
		t.Fatalf("expired HP/MaxHP = %d/%d, want 100/100", target.HP, target.MaxHP)
	}
}

func TestUseSkillSwellHPRefreshPreservesMaxAndCurrentHP(t *testing.T) {
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	withTestObjectManager(t, caster)
	caster.Class = int(class.Knight)
	actor.energy = 100
	actor.vitality = 200
	s := learnSkillForTest(t, caster, skill.SkillIndexSwellHP)
	addLifeRate, duration := 0.0, 0
	formula.KnightSkillAddLife(actor.vitality, actor.energy, 0, &addLifeRate, &duration)
	if !caster.useSkillSwellHP(caster, s) {
		t.Fatal("initial cast failed")
	}
	if got := caster.Buff(buff.BuffTypeSwellLife8).Effect.IncMaxHP; got != addLifeRate {
		t.Fatalf("Swell Life IncMaxHP = %g, want rate %g", got, addLifeRate)
	}
	maxHP := caster.MaxHP
	if maxHP <= 100 {
		t.Fatalf("MaxHP = %d, want above 100", maxHP)
	}
	wantMaxHP := actor.baseMaxHP + int(float64(actor.baseMaxHP)*addLifeRate/100)
	if maxHP != wantMaxHP {
		t.Fatalf("MaxHP = %d, want %d from %g%%", maxHP, wantMaxHP, addLifeRate)
	}
	caster.HP = maxHP
	for i := 0; i < 3; i++ {
		if !caster.useSkillSwellHP(caster, s) {
			t.Fatal("refresh failed")
		}
		if caster.MaxHP != maxHP || caster.HP != maxHP {
			t.Fatalf("refresh HP/MaxHP = %d/%d, want %d/%d", caster.HP, caster.MaxHP, maxHP, maxHP)
		}
	}
	actor.energy = 0
	actor.vitality = 0
	if !caster.useSkillSwellHP(caster, s) {
		t.Fatal("weaker refresh failed")
	}
	if caster.MaxHP >= maxHP || caster.HP != caster.MaxHP {
		t.Fatalf("weaker refresh HP/MaxHP = %d/%d, want clamped below %d", caster.HP, caster.MaxHP, maxHP)
	}
}

func TestTemporaryResourceEffectUpdatesMaxValues(t *testing.T) {
	obj, _ := newSkillTestObject(1, ObjectTypePlayer)
	if !obj.AddBuff(buff.BuffTypeBerserker81, 60, buff.BuffEffect{IncMaxHP: -40, IncMaxMP: 40}) {
		t.Fatal("adding negative HP effect failed")
	}
	if obj.MaxHP != 60 || obj.HP != 60 || obj.MaxMP != 140 || obj.MP != 100 {
		t.Fatalf("buff resources = HP %d/%d, MP %d/%d", obj.HP, obj.MaxHP, obj.MP, obj.MaxMP)
	}
	obj.MP = obj.MaxMP
	obj.RemoveBuff(buff.BuffTypeBerserker81)
	if obj.MaxHP != 100 || obj.HP != 60 || obj.MaxMP != 100 || obj.MP != 100 {
		t.Fatalf("removed resources = HP %d/%d, MP %d/%d", obj.HP, obj.MaxHP, obj.MP, obj.MaxMP)
	}
}

func TestUseSkillExpandedAttackSkills(t *testing.T) {
	for _, index := range []int{
		skill.SkillIndexPowerWave,
		skill.SkillIndexDecay,
		skill.SkillIndexIceStorm,
		skill.SkillIndexCrescentMoonSlash,
		skill.SkillIndexStarfall,
		skill.SkillIndexIceArrow,
		skill.SkillIndexSpiralSlash,
		skill.SkillIndexForce,
		skill.SkillIndexFireBurst,
		skill.SkillIndexElectricSpike,
		skill.SkillIndexForceWave,
		skill.SkillIndexChainLightning,
		skill.SkillIndexLightningShock,
		skill.SkillIndexMultiShot,
		skill.SkillIndexKillingBlow,
	} {
		t.Run(fmt.Sprintf("skill_%d", index), func(t *testing.T) {
			rand.Seed(1)
			caster, actor := newSkillTestObject(1, ObjectTypePlayer)
			target, _ := newSkillTestObject(2, ObjectTypeMonster)
			withTestObjectManager(t, caster, target)
			caster.MP = 1000
			caster.MaxMP = 1000
			caster.AG = 1000
			caster.MaxAG = 1000
			caster.AttackRate = 1000000
			target.HP = 10000
			target.MaxHP = 10000
			s := learnSkillForTest(t, caster, index)
			targetHP := target.HP

			caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: index})

			if caster.MP != 1000-s.ManaUsage || caster.AG != 1000-s.BPUsage {
				t.Fatalf("resources = %d/%d, want %d/%d",
					caster.MP, caster.AG, 1000-s.ManaUsage, 1000-s.BPUsage)
			}
			if target.HP >= targetHP {
				t.Fatalf("target HP = %d, want below %d", target.HP, targetHP)
			}
			if !hasMessage[model.MsgUseSkillReply](actor.messages) {
				t.Fatal("skill success reply was not sent")
			}
			if !hasMessage[model.MsgMPReply](actor.messages) {
				t.Fatal("resource reply was not sent")
			}
		})
	}
}

func TestAttackSkillRequiresAmmo(t *testing.T) {
	for _, index := range []int{skill.SkillIndexIceArrow} {
		t.Run(fmt.Sprintf("skill_%d", index), func(t *testing.T) {
			caster, actor := newSkillTestObject(1, ObjectTypePlayer)
			target, _ := newSkillTestObject(2, ObjectTypeMonster)
			withTestObjectManager(t, caster, target)
			actor.ammoDenied = true
			learnSkillForTest(t, caster, index)
			caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: index})
			if caster.MP != 100 || caster.AG != 100 || target.HP != 100 || actor.ammoUsed != 0 {
				t.Fatal("skill used resources or damaged target without ammo")
			}
		})
	}
}

func TestDefenseDownSkill(t *testing.T) {
	rand.Seed(1)
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypeMonster)
	withTestObjectManager(t, caster, target)
	if caster.useSkillDefenseDown(target) {
		t.Fatal("non-Magumsa used defense down")
	}
	caster.Class = int(class.Magumsa)
	for i := 0; i < 100 && !target.HasBuff(buff.BuffTypeDefensibilityReduction); i++ {
		caster.useSkillDefenseDown(target)
	}
	if !target.HasBuff(buff.BuffTypeDefensibilityReduction) || target.HP != 100 {
		t.Fatal("defense down did not apply without direct damage")
	}
	if target.buffs[buff.BuffTypeDefensibilityReduction].Effect.DefenseReduction != 10 ||
		hasMessage[model.MsgUseSkillReply](actor.messages) {
		t.Fatal("defense down value or direct helper reply is wrong")
	}
}

func TestMonsterFireSlash(t *testing.T) {
	rand.Seed(1)
	caster, actor := newSkillTestObject(1, ObjectTypeMonster)
	target, _ := newSkillTestObject(2, ObjectTypePlayer)
	withTestObjectManager(t, caster, target)
	s := learnSkillForTest(t, caster, skill.SkillIndexFireSlash)
	caster.MP, caster.AG = 1000, 1000
	for i := 0; i < 100 && !target.HasBuff(buff.BuffTypeDefensibilityReduction); i++ {
		delete(caster.skillUseTimes, s.Index)
		caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: s.Index})
	}
	if !target.HasBuff(buff.BuffTypeDefensibilityReduction) {
		t.Fatal("monster Fire Slash did not apply defense reduction")
	}
	if target.HP != 100 || hasMessage[model.MsgAttackDamageReply](actor.messages) {
		t.Fatal("monster Fire Slash caused direct damage")
	}
}

func TestFireSlashDurationHit(t *testing.T) {
	rand.Seed(1)
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	caster.Class = int(class.Magumsa)
	target, _ := newSkillTestObject(2, ObjectTypeMonster)
	outside, _ := newSkillTestObject(3, ObjectTypeMonster)
	withTestObjectManager(t, caster, target, outside)
	caster.MP, caster.MaxMP = 1000, 1000
	caster.AG, caster.MaxAG = 1000, 1000
	caster.AttackRate = 1_000_000
	target.X, target.Y = 11, 10
	outside.X, outside.Y = 10, 12
	for _, obj := range []*Object{target, outside} {
		obj.HP, obj.MaxHP = 1000, 1000
		if !caster.addViewportObject(obj) {
			t.Fatal("addViewportObject failed")
		}
	}
	s := learnSkillForTest(t, caster, skill.SkillIndexFireSlash)
	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: s.Index})
	assertResourceUnchanged(t, caster, 1000, 1000)
	if target.HP != 1000 || !caster.durationSkill.startedAt.IsZero() {
		t.Fatal("regular skill message was accepted")
	}
	hit := &model.MsgUseSkillAttackMultiTarget{Skill: s.Index, Targets: []model.MultiTarget{{Target: target.Index}}}
	caster.UseSkillAttackMultiTarget(hit)
	if target.HP != 1000 {
		t.Fatal("hit was accepted without duration cast")
	}

	rand.Seed(3) // The first roll would trigger defense reduction.
	caster.UseSkillDuration(&model.MsgUseSkillDuration{Target: target.Index, Skill: s.Index})
	if caster.durationSkill.index != s.Index || caster.durationSkill.startedAt.IsZero() {
		t.Fatal("duration cast did not establish hit state")
	}
	wantMP, wantAG := 1000-s.ManaUsage, 1000-s.BPUsage
	if caster.MP != wantMP || caster.AG != wantAG || target.HP != 1000 {
		t.Fatal("duration cast resources or target HP are wrong")
	}
	if target.HasBuff(buff.BuffTypeDefensibilityReduction) {
		t.Fatal("defense reduction unexpectedly applied during cast")
	}
	rand.Seed(1) // The first roll does not trigger defense reduction.
	caster.UseSkillAttackMultiTarget(&model.MsgUseSkillAttackMultiTarget{
		Skill: s.Index,
		Targets: []model.MultiTarget{
			{Target: target.Index},
			{Target: outside.Index},
		},
	})
	if target.HP >= 1000 || outside.HP != 1000 {
		t.Fatalf("target HP = %d, outside HP = %d", target.HP, outside.HP)
	}
	if target.HasBuff(buff.BuffTypeDefensibilityReduction) || outside.HasBuff(buff.BuffTypeDefensibilityReduction) {
		t.Fatal("defense reduction unexpectedly applied during hit")
	}
	hp := target.HP
	rand.Seed(3)
	caster.UseSkillAttackMultiTarget(hit)
	if !target.HasBuff(buff.BuffTypeDefensibilityReduction) || target.HP >= hp {
		t.Fatal("successful defense reduction did not accompany hit damage")
	}
	if caster.MP != wantMP || caster.AG != wantAG {
		t.Fatal("hit consumed resources again")
	}
	if got := countMessages[model.MsgAttackDamageReply](actor.messages); got != 2 {
		t.Fatalf("damage replies = %d, want 2", got)
	}
}

func TestMonkBarrageHitCounts(t *testing.T) {
	rand.Seed(1)
	for _, tt := range []struct {
		index int
		hits  int
		buff  buff.BuffType
	}{
		{skill.SkillIndexKillingBlow, 4, buff.BuffTypeWeakness},
		{skill.SkillIndexBeastUppercut, 2, buff.BuffTypeDefensibilityReduction},
		{skill.SkillIndexChainDrive, 8, buff.BuffTypeCold},
	} {
		t.Run(fmt.Sprintf("skill_%d", tt.index), func(t *testing.T) {
			caster, actor := newSkillTestObject(1, ObjectTypePlayer)
			target, _ := newSkillTestObject(2, ObjectTypeMonster)
			withTestObjectManager(t, caster, target)
			caster.AttackRate = 1000000
			target.HP, target.MaxHP = 1000000, 1000000
			s := learnSkillForTest(t, caster, tt.index)
			caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: tt.index})
			if got := countMessages[model.MsgAttackDamageReply](actor.messages); got != tt.hits {
				t.Fatalf("hits = %d, want %d", got, tt.hits)
			}
			modulus := 4
			if tt.index == skill.SkillIndexBeastUppercut {
				modulus = 2
			}
			hit := 0
			for _, message := range actor.messages {
				reply, ok := message.(*model.MsgAttackDamageReply)
				if !ok {
					continue
				}
				hit++
				flag := 0x10
				if hit%modulus == 0 {
					flag = 0x20
				}
				if reply.DamageType&0x30 != flag {
					t.Fatalf("hit %d flag = %#x, want %#x", hit, reply.DamageType&0x30, flag)
				}
			}
			if got := countMessages[model.MsgUseSkillReply](actor.messages); got != 1 {
				t.Fatalf("skill replies = %d, want 1", got)
			}
			if caster.MP != 100-s.ManaUsage || caster.AG != 100-s.BPUsage {
				t.Fatal("barrage did not consume resources once")
			}
			if tt.buff == buff.BuffTypeCold {
				found := false
				for y := 0; y < 256 && !found; y++ {
					for x := 0; x < 256; x++ {
						if maps.MapManager.GetMapAttr(target.MapNumber, x, y)&5 == 0 {
							target.X, target.Y = x, y
							found = true
							break
						}
					}
				}
				if !found {
					t.Fatal("no walkable non-safe map tile found")
				}
			}
			for i := 0; i < 100 && !target.HasBuff(tt.buff); i++ {
				caster.useSkillMonkBarrage(target, s)
			}
			if !target.HasBuff(tt.buff) {
				t.Fatal("barrage did not apply its secondary effect")
			}
			if tt.buff == buff.BuffTypeCold && !target.buffs[tt.buff].Effect.Slow ||
				tt.buff == buff.BuffTypeWeakness && target.buffs[tt.buff].Effect.AttackReduction != 5 ||
				tt.buff == buff.BuffTypeDefensibilityReduction && target.buffs[tt.buff].Effect.DefenseReduction != 10 {
				t.Fatal("barrage secondary effect has the wrong value")
			}
		})
	}
}

func TestExpandedSkillDamageSource(t *testing.T) {
	for _, tt := range []struct {
		name       string
		index      int
		setup      func(*Object, *skillTestActor)
		targetType ObjectType
		wantDamage int
	}{
		{
			name:  "magic skill adds magic attack",
			index: skill.SkillIndexEvilSpirit,
			setup: func(caster *Object, actor *skillTestActor) {
				actor.magicAttackMin = 20
				actor.magicAttackMax = 20
			},
			wantDamage: 90,
		},
		{
			name:  "knight skill adds skill damage before bonus",
			index: skill.SkillIndexFallingSlash,
			setup: func(caster *Object, actor *skillTestActor) {
				actor.knightRate = 2
			},
			wantDamage: 200,
		},
		{
			name:       "power slash uses gladiator formula",
			index:      skill.SkillIndexPowerSlash,
			wantDamage: 200,
		},
		{
			name:       "elf skill uses elf formula",
			index:      skill.SkillIndexIceArrow,
			wantDamage: 200,
		},
		{
			name:       "triple shot uses elf formula",
			index:      skill.SkillIndexTripleShot,
			wantDamage: 200,
		},
		{
			name:       "multi shot uses elf formula",
			index:      skill.SkillIndexMultiShot,
			wantDamage: 200,
		},
		{
			name:  "dark lord skill uses lord formula",
			index: skill.SkillIndexFireBurst,
			setup: func(caster *Object, actor *skillTestActor) {
				actor.energy = 100
			},
			wantDamage: 205,
		},
		{
			name:  "force wave uses lord formula",
			index: skill.SkillIndexForceWave,
			setup: func(caster *Object, actor *skillTestActor) {
				actor.energy = 100
			},
			wantDamage: 205,
		},
		{
			name:  "summoner magic skill adds magic attack",
			index: skill.SkillIndexLightningShock,
			setup: func(caster *Object, actor *skillTestActor) {
				actor.magicAttackMin = 20
				actor.magicAttackMax = 20
			},
			wantDamage: 90,
		},
		{
			name:  "strike of destruction uses strike formula",
			index: skill.SkillIndexStrikeDestruction,
			setup: func(caster *Object, actor *skillTestActor) {
				actor.energy = 100
			},
			wantDamage: 210,
		},
		{
			name:       "flame strike uses flame formula",
			index:      skill.SkillIndexFlameStrike,
			wantDamage: 200,
		},
		{
			name:  "chain lightning uses single target formula",
			index: skill.SkillIndexChainLightning,
			setup: func(caster *Object, actor *skillTestActor) {
				actor.magicAttackMin = 20
				actor.magicAttackMax = 20
			},
			wantDamage: 90,
		},
		{
			name:  "rage fighter vitality skill uses vitality formula",
			index: skill.SkillIndexKillingBlow,
			setup: func(caster *Object, actor *skillTestActor) {
				actor.vitality = 100
			},
			wantDamage: 60,
		},
		{
			name:  "dark side uses dexterity and energy formula",
			index: skill.SkillIndexDarkSide,
			setup: func(caster *Object, actor *skillTestActor) {
				actor.dexterity = 80
				actor.energy = 100
			},
			wantDamage: 144,
		},
		{
			name:       "dragon slasher uses player target formula",
			index:      skill.SkillIndexDragonSlasher,
			setup:      func(caster *Object, actor *skillTestActor) { actor.energy = 100 },
			targetType: ObjectTypePlayer,
			wantDamage: 60,
		},
		{
			name:       "dragon slasher uses monster target formula",
			index:      skill.SkillIndexDragonSlasher,
			setup:      func(caster *Object, actor *skillTestActor) { actor.energy = 100 },
			targetType: ObjectTypeMonster,
			wantDamage: 480,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			caster, actor := newSkillTestObject(1, ObjectTypePlayer)
			targetType := tt.targetType
			if targetType == ObjectTypeEmpty {
				targetType = ObjectTypeMonster
			}
			target, _ := newSkillTestObject(2, targetType)
			caster.AttackMin = 30
			caster.AttackMax = 30
			s := learnSkillForTest(t, caster, tt.index)
			s.DamageMin = 70
			s.DamageMax = 70
			if tt.setup != nil {
				tt.setup(caster, actor)
			}

			if damage := caster.getDamage(s, 0, target); damage != tt.wantDamage {
				t.Fatalf("damage = %d, want %d", damage, tt.wantDamage)
			}
		})
	}
}

func TestUseSkillAttackSuccessCostsResourcesAndDamagesTarget(t *testing.T) {
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypeMonster)
	withTestObjectManager(t, caster, target)
	s := learnSkillForTest(t, caster, skill.SkillIndexFireBall)
	targetHP := target.HP

	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: skill.SkillIndexFireBall})

	if caster.MP != 100-s.ManaUsage || caster.AG != 100-s.BPUsage {
		t.Fatalf("resources = %d/%d, want %d/%d", caster.MP, caster.AG, 100-s.ManaUsage, 100-s.BPUsage)
	}
	if target.HP >= targetHP {
		t.Fatalf("target HP = %d, want below %d", target.HP, targetHP)
	}
	if !hasMessage[model.MsgUseSkillReply](actor.messages) {
		t.Fatal("skill success reply was not sent")
	}
	if !hasMessage[model.MsgMPReply](actor.messages) {
		t.Fatal("resource reply was not sent")
	}
}

func TestUseSkillAttackAreaTargetsNearbyMonsters(t *testing.T) {
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypeMonster)
	nearby, _ := newSkillTestObject(3, ObjectTypeMonster)
	far, _ := newSkillTestObject(4, ObjectTypeMonster)
	player, _ := newSkillTestObject(5, ObjectTypePlayer)
	npc, _ := newSkillTestObject(6, ObjectTypeNPC)
	withTestObjectManager(t, caster, target, nearby, far, player, npc)

	caster.MP, caster.MaxMP = 1000, 1000
	caster.AG, caster.MaxAG = 1000, 1000
	caster.AttackRate = 1_000_000
	target.X, target.Y = 11, 10
	nearby.X, nearby.Y = 12, 10
	far.X, far.Y = 16, 10
	player.X, player.Y = 12, 11
	npc.X, npc.Y = 12, 9
	for _, obj := range []*Object{target, nearby, far, player, npc} {
		obj.HP = 1000
		obj.MaxHP = 1000
		if !caster.addViewportObject(obj) {
			t.Fatalf("addViewportObject(%d) = false", obj.Index)
		}
	}
	s := learnSkillForTest(t, caster, skill.SkillIndexDecay)

	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: s.Index})

	if target.HP >= target.MaxHP || nearby.HP >= nearby.MaxHP {
		t.Fatalf("area targets HP = %d/%d, want both damaged", target.HP, nearby.HP)
	}
	if far.HP != far.MaxHP || player.HP != player.MaxHP || npc.HP != npc.MaxHP {
		t.Fatalf("excluded targets HP = %d/%d/%d, want unchanged", far.HP, player.HP, npc.HP)
	}
	if caster.MP != 1000-s.ManaUsage || caster.AG != 1000-s.BPUsage {
		t.Fatalf("resources = %d/%d, want %d/%d", caster.MP, caster.AG, 1000-s.ManaUsage, 1000-s.BPUsage)
	}
	if got := countMessages[model.MsgUseSkillReply](actor.messages); got != 1 {
		t.Fatalf("skill success replies = %d, want 1", got)
	}
	if got := countMessages[model.MsgMPReply](actor.messages); got != 1 {
		t.Fatalf("resource replies = %d, want 1", got)
	}
}

func TestUseSkillAttackFrustumTargetsFrontMonsters(t *testing.T) {
	caster, _ := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypeMonster)
	front, _ := newSkillTestObject(3, ObjectTypeMonster)
	behind, _ := newSkillTestObject(4, ObjectTypeMonster)
	withTestObjectManager(t, caster, target, front, behind)

	caster.AttackRate = 1_000_000
	target.X, target.Y = 10, 13
	front.X, front.Y = 11, 12
	behind.X, behind.Y = 10, 8
	for _, obj := range []*Object{target, front, behind} {
		obj.HP = 1000
		obj.MaxHP = 1000
		if !caster.addViewportObject(obj) {
			t.Fatalf("addViewportObject(%d) = false", obj.Index)
		}
	}
	s := learnSkillForTest(t, caster, skill.SkillIndexPowerSlash)

	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: s.Index})

	if target.HP >= target.MaxHP || front.HP >= front.MaxHP {
		t.Fatalf("front targets HP = %d/%d, want both damaged", target.HP, front.HP)
	}
	if behind.HP != behind.MaxHP {
		t.Fatalf("behind target HP = %d, want %d", behind.HP, behind.MaxHP)
	}
}

func TestUseSkillAttackAreaSelfUsesCasterPosition(t *testing.T) {
	caster, _ := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypeMonster)
	nearCaster, _ := newSkillTestObject(3, ObjectTypeMonster)
	nearTarget, _ := newSkillTestObject(4, ObjectTypeMonster)
	withTestObjectManager(t, caster, target, nearCaster, nearTarget)

	caster.AttackRate = 1_000_000
	target.X, target.Y = 12, 10
	nearCaster.X, nearCaster.Y = 10, 12
	nearTarget.X, nearTarget.Y = 14, 10
	for _, obj := range []*Object{target, nearCaster, nearTarget} {
		obj.HP, obj.MaxHP = 1000, 1000
		if !caster.addViewportObject(obj) {
			t.Fatalf("addViewportObject(%d) = false", obj.Index)
		}
	}
	s := learnSkillForTest(t, caster, skill.SkillIndexTwistingSlash)

	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: s.Index})

	if target.HP >= target.MaxHP || nearCaster.HP >= nearCaster.MaxHP {
		t.Fatalf("caster area targets HP = %d/%d, want both damaged", target.HP, nearCaster.HP)
	}
	if nearTarget.HP != nearTarget.MaxHP {
		t.Fatalf("target-centered monster HP = %d, want %d", nearTarget.HP, nearTarget.MaxHP)
	}
}

func TestUseSkillAttackHitBoxes(t *testing.T) {
	for _, tt := range []struct {
		name  string
		index int
	}{
		{name: "spear", index: skill.SkillIndexForce},
		{name: "electric", index: skill.SkillIndexElectricSpike},
	} {
		t.Run(tt.name, func(t *testing.T) {
			caster, _ := newSkillTestObject(1, ObjectTypePlayer)
			target, _ := newSkillTestObject(2, ObjectTypeMonster)
			front, _ := newSkillTestObject(3, ObjectTypeMonster)
			behind, _ := newSkillTestObject(4, ObjectTypeMonster)
			withTestObjectManager(t, caster, target, front, behind)

			caster.AttackRate = 1_000_000
			target.X, target.Y = 10, 12
			front.X, front.Y = 10, 13
			behind.X, behind.Y = 10, 7
			for _, obj := range []*Object{target, front, behind} {
				obj.HP, obj.MaxHP = 1000, 1000
				if !caster.addViewportObject(obj) {
					t.Fatalf("addViewportObject(%d) = false", obj.Index)
				}
			}
			s := learnSkillForTest(t, caster, tt.index)

			caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: s.Index})

			if target.HP >= target.MaxHP || front.HP >= front.MaxHP {
				t.Fatalf("hitbox targets HP = %d/%d, want both damaged", target.HP, front.HP)
			}
			if behind.HP != behind.MaxHP {
				t.Fatalf("behind target HP = %d, want %d", behind.HP, behind.MaxHP)
			}
		})
	}
}

func TestUseSkillChainLightningSelectsThreeTargets(t *testing.T) {
	caster, _ := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypeMonster)
	near1, _ := newSkillTestObject(3, ObjectTypeMonster)
	near2, _ := newSkillTestObject(4, ObjectTypeMonster)
	extra, _ := newSkillTestObject(5, ObjectTypeMonster)
	withTestObjectManager(t, caster, target, near1, near2, extra)

	caster.AttackRate = 1_000_000
	target.X, target.Y = 11, 10
	near1.X, near1.Y = 12, 10
	near2.X, near2.Y = 13, 10
	extra.X, extra.Y = 14, 10
	for _, obj := range []*Object{target, near1, near2, extra} {
		obj.HP, obj.MaxHP = 1000, 1000
		if !caster.addViewportObject(obj) {
			t.Fatalf("addViewportObject(%d) = false", obj.Index)
		}
	}
	s := learnSkillForTest(t, caster, skill.SkillIndexChainLightning)

	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: s.Index})

	if target.HP >= target.MaxHP || near1.HP >= near1.MaxHP || near2.HP >= near2.MaxHP {
		t.Fatalf("chain targets HP = %d/%d/%d, want all damaged", target.HP, near1.HP, near2.HP)
	}
	if extra.HP != extra.MaxHP {
		t.Fatalf("fourth target HP = %d, want %d", extra.HP, extra.MaxHP)
	}
}

func TestUseSkillDarkSideSelectsFiveTargets(t *testing.T) {
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	target, _ := newSkillTestObject(2, ObjectTypeMonster)
	withTestObjectManager(t, caster, target)

	caster.AttackRate = 1_000_000
	actor.dexterity = 80
	actor.energy = 100
	target.X, target.Y = 11, 10
	target.HP, target.MaxHP = 1000, 1000
	targets := []*Object{target}
	for i, position := range [][2]int{{10, 11}, {11, 11}, {9, 11}, {10, 12}, {10, 13}} {
		obj, _ := newSkillTestObject(i+3, ObjectTypeMonster)
		obj.X, obj.Y = position[0], position[1]
		obj.HP, obj.MaxHP = 1000, 1000
		ObjectManager.objects[obj.Index] = obj
		targets = append(targets, obj)
	}
	for _, obj := range targets {
		if !caster.addViewportObject(obj) {
			t.Fatalf("addViewportObject(%d) = false", obj.Index)
		}
	}
	s := learnSkillForTest(t, caster, skill.SkillIndexDarkSide)

	caster.UseSkill(&model.MsgUseSkill{Target: target.Index, Skill: s.Index})

	for _, obj := range targets[:5] {
		if obj.HP >= obj.MaxHP {
			t.Fatalf("target %d HP = %d, want damaged", obj.Index, obj.HP)
		}
	}
	if extra := targets[5]; extra.HP != extra.MaxHP {
		t.Fatalf("sixth target HP = %d, want %d", extra.HP, extra.MaxHP)
	}
}

func TestDurationSkillTargetTypes(t *testing.T) {
	for _, typ := range []ObjectType{ObjectTypePlayer, ObjectTypeMonster, ObjectTypeNPC} {
		t.Run(fmt.Sprintf("type_%d", typ), func(t *testing.T) {
			rand.Seed(1)
			caster, actor := newSkillTestObject(1, ObjectTypePlayer)
			target, _ := newSkillTestObject(2, typ)
			withTestObjectManager(t, caster, target)
			caster.Level = 1000
			target.X, target.Y = 11, 10
			target.HP, target.MaxHP = 1000, 1000
			if !caster.addViewportObject(target) {
				t.Fatal("addViewportObject failed")
			}
			s := learnSkillForTest(t, caster, skill.SkillIndexTwister)
			caster.UseSkillDuration(&model.MsgUseSkillDuration{Target: target.Index, Skill: s.Index})
			for i := 0; i < durationSkillMaxPackets; i++ {
				caster.UseSkillAttackMultiTarget(&model.MsgUseSkillAttackMultiTarget{
					Skill: s.Index, Targets: []model.MultiTarget{{Target: target.Index}},
				})
			}
			if typ == ObjectTypeNPC {
				if target.HP != 1000 || hasMessage[model.MsgAttackDamageReply](actor.messages) {
					t.Fatal("duration skill attacked NPC")
				}
			} else if target.HP >= 1000 {
				t.Fatal("duration skill did not damage target")
			}
		})
	}
}

func TestUseSkillDurationMultiTargetCostsOnceAndDamagesTargets(t *testing.T) {
	caster, actor := newSkillTestObject(1, ObjectTypePlayer)
	target1, _ := newSkillTestObject(2, ObjectTypeMonster)
	target2, _ := newSkillTestObject(3, ObjectTypeMonster)
	withTestObjectManager(t, caster, target1, target2)

	caster.MP, caster.MaxMP = 1000, 1000
	caster.AG, caster.MaxAG = 1000, 1000
	caster.AttackRate = 1_000_000
	target1.X, target1.Y = 11, 10
	target2.X, target2.Y = 12, 10
	for _, target := range []*Object{target1, target2} {
		target.HP, target.MaxHP = 1000, 1000
		if !caster.addViewportObject(target) {
			t.Fatalf("addViewportObject(%d) = false", target.Index)
		}
	}
	s := learnSkillForTest(t, caster, skill.SkillIndexTwister)

	caster.UseSkill(&model.MsgUseSkill{Target: target1.Index, Skill: s.Index})
	assertResourceUnchanged(t, caster, 1000, 1000)
	if target1.HP != target1.MaxHP {
		t.Fatalf("legacy use target HP = %d, want %d", target1.HP, target1.MaxHP)
	}

	caster.UseSkillDuration(&model.MsgUseSkillDuration{
		Target: target1.Index,
		Skill:  s.Index,
		Dir:    3,
	})
	wantMP, wantAG := 1000-s.ManaUsage, 1000-s.BPUsage
	if caster.MP != wantMP || caster.AG != wantAG {
		t.Fatalf("resources = %d/%d, want %d/%d", caster.MP, caster.AG, wantMP, wantAG)
	}
	if target1.HP != target1.MaxHP || target2.HP != target2.MaxHP {
		t.Fatalf("duration cast damaged targets: %d/%d", target1.HP, target2.HP)
	}
	if got := countMessages[model.MsgUseSkillDurationReply](actor.messages); got != 1 {
		t.Fatalf("duration replies = %d, want 1", got)
	}

	caster.UseSkillAttackMultiTarget(&model.MsgUseSkillAttackMultiTarget{
		Skill: s.Index,
		Targets: []model.MultiTarget{
			{Target: target1.Index},
			{Target: target2.Index},
		},
	})

	if target1.HP >= target1.MaxHP || target2.HP >= target2.MaxHP {
		t.Fatalf("multi targets HP = %d/%d, want both damaged", target1.HP, target2.HP)
	}
	if caster.MP != wantMP || caster.AG != wantAG {
		t.Fatalf("resources after hits = %d/%d, want %d/%d", caster.MP, caster.AG, wantMP, wantAG)
	}
	if got := countMessages[model.MsgMPReply](actor.messages); got != 1 {
		t.Fatalf("resource replies = %d, want 1", got)
	}
	if got := countMessages[model.MsgUseSkillReply](actor.messages); got != 0 {
		t.Fatalf("regular skill replies = %d, want 0", got)
	}
}

func TestUseSkillAttackMultiTargetRejectsInvalidState(t *testing.T) {
	for _, tt := range []struct {
		name       string
		skillIndex int
		setup      func(caster, target *Object)
		msg        model.MsgUseSkillAttackMultiTarget
	}{
		{
			name:       "not cast",
			skillIndex: skill.SkillIndexTwister,
			msg: model.MsgUseSkillAttackMultiTarget{
				Skill: skill.SkillIndexTwister,
				Targets: []model.MultiTarget{{
					Target: 2,
				}},
			},
		},
		{
			name:       "skill mismatch",
			skillIndex: skill.SkillIndexTwister,
			setup: func(caster, target *Object) {
				caster.UseSkillDuration(&model.MsgUseSkillDuration{
					Target: target.Index,
					Skill:  skill.SkillIndexTwister,
				})
			},
			msg: model.MsgUseSkillAttackMultiTarget{
				Skill: skill.SkillIndexFlame,
				Targets: []model.MultiTarget{{
					Target: 2,
				}},
			},
		},
		{
			name:       "expired cast",
			skillIndex: skill.SkillIndexTwister,
			setup: func(caster, target *Object) {
				caster.UseSkillDuration(&model.MsgUseSkillDuration{
					Target: target.Index,
					Skill:  skill.SkillIndexTwister,
				})
				caster.durationSkill.startedAt = time.Now().Add(-9 * time.Second)
			},
			msg: model.MsgUseSkillAttackMultiTarget{
				Skill: skill.SkillIndexTwister,
				Targets: []model.MultiTarget{{
					Target: 2,
				}},
			},
		},
		{
			name:       "invalid evil spirit key",
			skillIndex: skill.SkillIndexEvilSpirit,
			setup: func(caster, target *Object) {
				caster.UseSkillDuration(&model.MsgUseSkillDuration{
					Target:   target.Index,
					Skill:    skill.SkillIndexEvilSpirit,
					MagicKey: 1,
				})
			},
			msg: model.MsgUseSkillAttackMultiTarget{
				Skill: skill.SkillIndexEvilSpirit,
				Targets: []model.MultiTarget{{
					Target:   2,
					MagicKey: 2,
				}},
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			caster, _ := newSkillTestObject(1, ObjectTypePlayer)
			target, _ := newSkillTestObject(2, ObjectTypeMonster)
			withTestObjectManager(t, caster, target)
			caster.MP, caster.MaxMP = 1000, 1000
			caster.AG, caster.MaxAG = 1000, 1000
			caster.AttackRate = 1_000_000
			target.X = caster.X + 1
			target.HP, target.MaxHP = 1000, 1000
			if !caster.addViewportObject(target) {
				t.Fatal("addViewportObject() = false")
			}
			learnSkillForTest(t, caster, tt.skillIndex)
			if tt.setup != nil {
				tt.setup(caster, target)
			}
			mp, ag := caster.MP, caster.AG

			caster.UseSkillAttackMultiTarget(&tt.msg)

			if target.HP != target.MaxHP {
				t.Fatalf("target HP = %d, want %d", target.HP, target.MaxHP)
			}
			assertResourceUnchanged(t, caster, mp, ag)
		})
	}
}
