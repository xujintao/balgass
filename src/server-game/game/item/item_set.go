package item

import (
	"fmt"
	"math/rand"

	"github.com/xujintao/balgass/src/server-game/conf"
)

type SetOptionType int

const (
	SetOptionIncStrength        SetOptionType = iota // 力量增加
	SetOptionIncAgility                              // 敏捷增加
	SetOptionIncEnergy                               // 智力增加
	SetOptionIncVitality                             // 体力增加
	SetOptionIncLeadership                           // 统力增加
	SetOptionIncAttackMin                            // 最小攻击力增加
	SetOptionIncAttackMax                            // 最大攻击力增加
	SetOptionIncMagicAttack                          // 魔法攻击力增加
	SetOptionIncDamage                               // 伤害增加
	SetOptionIncAttackRate                           // 攻击率增加
	SetOptionIncDefense                              // 防御力增加
	SetOptionIncMaxHP                                // 最大生命值增加
	SetOptionIncMaxMP                                // 最大魔法值增加
	SetOptionIncMaxAG                                // 最大AG增加
	SetOptionIncAG                                   // AG增加
	SetOptionIncCritiDamageRate                      // 幸运一击伤害几率增加
	SetOptionIncCritiDamage                          // 幸运一击伤害增加
	SetOptionIncExcelDamageRate                      // 卓越一击伤害几率增加
	SetOptionIncExcelDamage                          // 卓越一击伤害增加
	SetOptionIncSkillAttack                          // 技能攻击力增加
	SetOptionDoubleDamage                            // 双倍伤害几率
	SetOptionIgnoreDefense                           // 无视目标防御
	SetOptionIncShieldDefense
	SetOptionIncTwoHandSwordDamage
)

type ItemSetOption struct {
	Strength              int
	Dexterity             int
	Energy                int
	Vitality              int
	Leadership            int
	AttackMin             int
	AttackMax             int
	MagicAttack           int
	Damage                int
	AttackRate            int
	Defense               int
	MaxHP                 int
	MaxMP                 int
	MaxAG                 int
	CriticalAttackRate    int
	CriticalAttackDamage  int
	ExcellentAttackRate   int
	ExcellentAttackDamage int
	SkillAttack           int
	DoubleDamageRate      int
	IgnoreDefenseRate     int
	MaxSD                 int
	TwoHandWeaponDamage   int
}

var SetManager setManager

type setItem struct {
	sets     map[int]int
	tiers    map[int]int
	mixLevel [2]int
}

type setManager struct {
	items     []map[int]*setItem
	dropRates []int
	sets      []*set
}

type set struct {
	name        string
	count       int
	options     [6]SetOption
	fullOptions [5]SetOption
	// class       [8]bool
}

type SetOption struct {
	Index SetOptionType
	Value int
}

func (m *setManager) init() {
	type SetItemXml struct {
		DropRate struct {
			Sections []struct {
				Index    int `xml:"Index,attr"`
				DropRate int `xml:"DropRate,attr"`
			} `xml:"Section"`
		} `xml:"DropRate"`
		Sections []struct {
			Index int    `xml:"Index,attr"`
			Name  string `xml:"Name,attr"`
			Items []struct {
				Index     int `xml:"Index,attr"`
				TierI     int `xml:"TierI,attr"`
				TierII    int `xml:"TierII,attr"`
				TierIII   int `xml:"TierIII,attr"`
				TierIV    int `xml:"TierIV,attr"`
				MixLevelA int `xml:"MixLevelA,attr"`
				MixLevelB int `xml:"MixLevelB,attr"`
			} `xml:"Item"`
		} `xml:"Section"`
	}
	var setItemXml SetItemXml
	conf.XML(conf.PathCommon, "Items/IGC_ItemSetType.xml", &setItemXml)
	// convert
	m.items = make([]map[int]*setItem, len(setItemXml.Sections))
	m.dropRates = make([]int, len(m.items))
	for _, section := range setItemXml.DropRate.Sections {
		if section.Index < 0 || section.Index >= len(m.dropRates) {
			panic(fmt.Errorf("Items/IGC_ItemSetType.xml: invalid drop rate section %d", section.Index))
		}
		m.dropRates[section.Index] = section.DropRate
	}
	for _, section := range setItemXml.Sections {
		items := make(map[int]*setItem)
		for _, item := range section.Items {
			if _, err := ItemTable.GetItemBase(section.Index, item.Index); err != nil {
				panic(fmt.Errorf("Items/IGC_ItemSetType.xml: section %d index %d: %w", section.Index, item.Index, err))
			}
			sItem := setItem{
				sets:  make(map[int]int),
				tiers: make(map[int]int),
			}
			sItem.sets[0x01] = item.TierI   // 0x01=tier0=TierI
			sItem.sets[0x02] = item.TierII  // 0x02=tier1=TierII
			sItem.sets[0x10] = item.TierIII // 0x10=tier2=TierIII
			sItem.sets[0x20] = item.TierIV  // 0x20=tier3=TierIV
			if item.TierI > 0 {
				sItem.tiers[item.TierI] = 0x01
			}
			if item.TierII > 0 {
				sItem.tiers[item.TierII] = 0x02
			}
			if item.TierIII > 0 {
				sItem.tiers[item.TierIII] = 0x10
			}
			if item.TierIV > 0 {
				sItem.tiers[item.TierIV] = 0x20
			}

			sItem.mixLevel[0] = item.MixLevelA
			sItem.mixLevel[1] = item.MixLevelB
			items[item.Index] = &sItem
		}
		m.items[section.Index] = items
	}

	type SetXml struct {
		Sets []struct {
			Index          int           `xml:"Index,attr"`
			Name           string        `xml:"Name,attr"`
			OptIdx11       SetOptionType `xml:"OptIdx1_1,attr"`
			OptVal11       int           `xml:"OptVal1_1,attr"`
			OptIdx21       SetOptionType `xml:"OptIdx2_1,attr"`
			OptVal21       int           `xml:"OptVal2_1,attr"`
			OptIdx12       SetOptionType `xml:"OptIdx1_2,attr"`
			OptVal12       int           `xml:"OptVal1_2,attr"`
			OptIdx22       SetOptionType `xml:"OptIdx2_2,attr"`
			OptVal22       int           `xml:"OptVal2_2,attr"`
			OptIdx13       SetOptionType `xml:"OptIdx1_3,attr"`
			OptVal13       int           `xml:"OptVal1_3,attr"`
			OptIdx23       SetOptionType `xml:"OptIdx2_3,attr"`
			OptVal23       int           `xml:"OptVal2_3,attr"`
			OptIdx14       SetOptionType `xml:"OptIdx1_4,attr"`
			OptVal14       int           `xml:"OptVal1_4,attr"`
			OptIdx24       SetOptionType `xml:"OptIdx2_4,attr"`
			OptVal24       int           `xml:"OptVal2_4,attr"`
			OptIdx15       SetOptionType `xml:"OptIdx1_5,attr"`
			OptVal15       int           `xml:"OptVal1_5,attr"`
			OptIdx25       SetOptionType `xml:"OptIdx2_5,attr"`
			OptVal25       int           `xml:"OptVal2_5,attr"`
			OptIdx16       SetOptionType `xml:"OptIdx1_6,attr"`
			OptVal16       int           `xml:"OptVal1_6,attr"`
			OptIdx26       SetOptionType `xml:"OptIdx2_6,attr"`
			OptVal26       int           `xml:"OptVal2_6,attr"`
			SpecialOptIdx1 SetOptionType `xml:"SpecialOptIdx1,attr"`
			SpecialOptVal1 int           `xml:"SpecialOptVal1,attr"`
			SpecialOptIdx2 SetOptionType `xml:"SpecialOptIdx2,attr"`
			SpecialOptVal2 int           `xml:"SpecialOptVal2,attr"`
			FullOptIdx1    SetOptionType `xml:"FullOptIdx1,attr"`
			FullOptVal1    int           `xml:"FullOptVal1,attr"`
			FullOptIdx2    SetOptionType `xml:"FullOptIdx2,attr"`
			FullOptVal2    int           `xml:"FullOptVal2,attr"`
			FullOptIdx3    SetOptionType `xml:"FullOptIdx3,attr"`
			FullOptVal3    int           `xml:"FullOptVal3,attr"`
			FullOptIdx4    SetOptionType `xml:"FullOptIdx4,attr"`
			FullOptVal4    int           `xml:"FullOptVal4,attr"`
			FullOptIdx5    SetOptionType `xml:"FullOptIdx5,attr"`
			FullOptVal5    int           `xml:"FullOptVal5,attr"`
			DarkWizard     bool          `xml:"DarkWizard,attr"`
			DarkKnight     bool          `xml:"DarkKnight,attr"`
			FairyElf       bool          `xml:"FairyElf,attr"`
			MagicGladiator bool          `xml:"MagicGladiator,attr"`
			DarkLord       bool          `xml:"DarkLord,attr"`
			Summoner       bool          `xml:"Summoner,attr"`
			RageFighter    bool          `xml:"RageFighter,attr"`
		} `xml:"SetItem"`
	}
	var setXml SetXml
	conf.XML(conf.PathCommon, "Items/IGC_ItemSetOption.xml", &setXml)
	// convert
	m.sets = make([]*set, 64)
	for _, s := range setXml.Sets {
		var set set
		set.name = s.Name
		set.options[0].Index = s.OptIdx11
		set.options[0].Value = s.OptVal11
		if s.OptIdx11 != -1 {
			set.count++
		}
		set.options[1].Index = s.OptIdx12
		set.options[1].Value = s.OptVal12
		if s.OptIdx12 != -1 {
			set.count++
		}
		set.options[2].Index = s.OptIdx13
		set.options[2].Value = s.OptVal13
		if s.OptIdx13 != -1 {
			set.count++
		}
		set.options[3].Index = s.OptIdx14
		set.options[3].Value = s.OptVal14
		if s.OptIdx14 != -1 {
			set.count++
		}
		set.options[4].Index = s.OptIdx15
		set.options[4].Value = s.OptVal15
		if s.OptIdx15 != -1 {
			set.count++
		}
		set.options[5].Index = s.OptIdx16
		set.options[5].Value = s.OptVal16
		if s.OptIdx16 != -1 {
			set.count++
		}

		set.fullOptions[0].Index = s.FullOptIdx1
		set.fullOptions[0].Value = s.FullOptVal1
		set.fullOptions[1].Index = s.FullOptIdx2
		set.fullOptions[1].Value = s.FullOptVal2
		set.fullOptions[2].Index = s.FullOptIdx3
		set.fullOptions[2].Value = s.FullOptVal3
		set.fullOptions[3].Index = s.FullOptIdx4
		set.fullOptions[3].Value = s.FullOptVal4
		set.fullOptions[4].Index = s.FullOptIdx5
		set.fullOptions[4].Value = s.FullOptVal5

		m.sets[s.Index] = &set
	}
}

// HasSetItem reports whether the configured item has an ancient set variant.
func (m *setManager) HasSetItem(section, index int) bool {
	if section < 0 || section >= len(m.items) {
		return false
	}
	si := m.items[section][index]
	if si == nil {
		return false
	}
	for _, tier := range []int{0x01, 0x02, 0x10, 0x20} {
		if si.sets[tier] > 0 {
			return true
		}
	}
	return false
}

// RandomSetIndex selects a set variant without changing the base item.
func (m *setManager) RandomSetIndex(section, index int) int {
	if !m.HasSetItem(section, index) {
		return 0
	}
	si := m.items[section][index]
	var options [4]int
	count := 0
	for _, tier := range []int{0x01, 0x02, 0x10, 0x20} {
		if si.sets[tier] > 0 {
			options[count] = si.sets[tier]
			count++
		}
	}
	return options[rand.Intn(count)]
}

func (m *setManager) GetSetIndex(section, index, tierIndex int) int {
	if _, ok := m.items[section][index]; !ok {
		return 0
	}
	// 0x01=tier0=TierI
	// 0x02=tier1=TierII
	// 0x10=tier2=TierIII
	// 0x20=tier3=TierIV
	return m.items[section][index].sets[tierIndex]
}

func (m *setManager) GetTierIndex(section, index, setIndex int) int {
	if setIndex <= 0 {
		return 0
	}
	si, ok := m.items[section][index]
	if !ok {
		return 0
	}
	return si.tiers[setIndex]
}

func (m *setManager) getSetOption(setIndex, optionIndex int) SetOption {
	set := m.sets[setIndex]
	if set == nil {
		return SetOption{}
	}
	return set.options[optionIndex]
}

type setItemCounts struct {
	sets       []setItemCount
	sameWeapon int
	sameRing   int
}

type setItemCount struct {
	index int
	count int
}

func (m *setManager) ApplySetItemOption(inventory *Inventory, apply func(ItemSetOption)) {
	if inventory == nil || apply == nil {
		return
	}
	var option ItemSetOption
	for _, setItem := range m.countWearingSets(inventory) {
		if setItem.count < 2 {
			continue
		}
		for i := 0; i < setItem.count-1; i++ {
			setOption := m.getSetOption(setItem.index, i)
			m.applySetItemOption(setOption, &option)
		}
		if set := m.fullSet(setItem); set != nil {
			for _, setOption := range set.fullOptions {
				m.applySetItemOption(setOption, &option)
			}
		}
	}
	apply(option)
}

func (m *setManager) IsFullSet(inventory *Inventory) bool {
	if inventory == nil {
		return false
	}
	for _, setItem := range m.countWearingSets(inventory) {
		if m.fullSet(setItem) != nil {
			return true
		}
	}
	return false
}

func (m *setManager) countWearingSets(inventory *Inventory) []setItemCount {
	var counts setItemCounts
	for position, it := range inventory.WearingItems() {
		m.countSetItem(&counts, position, it)
	}
	return counts.sets
}

func (m *setManager) fullSet(setItem setItemCount) *set {
	if setItem.count < 2 || setItem.index < 0 || setItem.index >= len(m.sets) {
		return nil
	}
	set := m.sets[setItem.index]
	if set == nil || setItem.count <= set.count {
		return nil
	}
	return set
}

func (m *setManager) countSetItem(counts *setItemCounts, position int, it *Item) {
	if it == nil || it.Durability == 0 || it.Set <= 0 {
		return
	}
	index := it.Set
	if position == 0 {
		counts.sameWeapon = index
	}
	if position == 1 && counts.sameWeapon > 0 {
		return
	}
	if position == 10 {
		counts.sameRing = index
	}
	if position == 11 && counts.sameRing > 0 {
		return
	}
	for i := range counts.sets {
		if counts.sets[i].index == index {
			counts.sets[i].count++
			return
		}
	}
	counts.sets = append(counts.sets, setItemCount{index, 1})
}

func (m *setManager) applySetItemOption(setOption SetOption, option *ItemSetOption) {
	value := setOption.Value
	switch setOption.Index {
	case SetOptionIncStrength:
		option.Strength += value
	case SetOptionIncAgility:
		option.Dexterity += value
	case SetOptionIncEnergy:
		option.Energy += value
	case SetOptionIncVitality:
		option.Vitality += value
	case SetOptionIncLeadership:
		option.Leadership += value
	case SetOptionIncAttackMin:
		option.AttackMin += value
	case SetOptionIncAttackMax:
		option.AttackMax += value
	case SetOptionIncMagicAttack:
		option.MagicAttack += value
	case SetOptionIncDamage:
		option.Damage += value
	case SetOptionIncAttackRate:
		option.AttackRate += value
	case SetOptionIncDefense:
		option.Defense += value
	case SetOptionIncMaxHP:
		option.MaxHP += value
	case SetOptionIncMaxMP:
		option.MaxMP += value
	case SetOptionIncMaxAG:
		option.MaxAG += value
	case SetOptionIncAG:
		option.MaxAG += value
	case SetOptionIncCritiDamageRate:
		option.CriticalAttackRate += value
	case SetOptionIncCritiDamage:
		option.CriticalAttackDamage += value
	case SetOptionIncExcelDamageRate:
		option.ExcellentAttackRate += value
	case SetOptionIncExcelDamage:
		option.ExcellentAttackDamage += value
	case SetOptionIncSkillAttack:
		option.SkillAttack += value
	case SetOptionDoubleDamage:
		option.DoubleDamageRate += value
	case SetOptionIgnoreDefense:
		option.IgnoreDefenseRate += value
	case SetOptionIncShieldDefense:
		option.MaxSD += value
	case SetOptionIncTwoHandSwordDamage:
		option.TwoHandWeaponDamage += value
	}
}

// RandomItem selects a configured ancient item and one of its available set
// options using the configured section drop rates.
func (m *setManager) RandomItem() (section, index, setIndex int, ok bool) {
	candidates := make([][]int, len(m.items))
	totalRate := 0
	for section, items := range m.items {
		if section >= len(m.dropRates) || m.dropRates[section] <= 0 {
			continue
		}
		for index := range items {
			if m.HasSetItem(section, index) {
				candidates[section] = append(candidates[section], index)
			}
		}
		if len(candidates[section]) > 0 {
			totalRate += m.dropRates[section]
		}
	}
	if totalRate <= 0 {
		return 0, 0, 0, false
	}
	n := rand.Intn(totalRate)
	for section, indexes := range candidates {
		if len(indexes) == 0 {
			continue
		}
		if n < m.dropRates[section] {
			index := indexes[rand.Intn(len(indexes))]
			return section, index, m.RandomSetIndex(section, index), true
		}
		n -= m.dropRates[section]
	}
	return 0, 0, 0, false
}
