package model

import (
	"bytes"
	"database/sql/driver"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/xujintao/balgass/src/server-game/game/item"
	"github.com/xujintao/balgass/src/server-game/game/maps"
	"github.com/xujintao/balgass/src/server-game/game/skill"
	"github.com/xujintao/balgass/src/utils"
	"golang.org/x/text/encoding/simplifiedchinese"
)

type MsgEmpty struct{}

func (*MsgEmpty) Unmarshal([]byte) error {
	return nil
}

type MsgServerRegister struct {
	Code    int
	Percent int
	Type_   int
	Host    string
	Port    int
	URL     string
	Visible bool
	Name    string
}

func (msg *MsgServerRegister) Marshal() ([]byte, error) {
	if msg.Code < 0 || msg.Code > 65535 || msg.Percent < 0 || msg.Percent > 100 || msg.Type_ < 0 || msg.Type_ > 255 ||
		!utils.ValidAddress(msg.Host) || msg.Port < 1 || msg.Port > 65535 ||
		len(msg.Name) == 0 || len(msg.Name) > 64 || strings.TrimSpace(msg.Name) == "" || !utf8.ValidString(msg.Name) ||
		!utils.ValidHTTPURL(msg.URL) {
		return nil, fmt.Errorf("invalid server registration")
	}
	var bw bytes.Buffer

	// code
	bw.WriteByte(0x00)
	err := binary.Write(&bw, binary.LittleEndian, uint16(msg.Code))
	if err != nil {
		return nil, err
	}

	// percent
	err = bw.WriteByte(byte(msg.Percent))
	if err != nil {
		return nil, err
	}

	// type
	err = bw.WriteByte(byte(msg.Type_))
	if err != nil {
		return nil, err
	}
	var host [16]byte
	copy(host[:], msg.Host)
	bw.Write(host[:])
	if err := binary.Write(&bw, binary.LittleEndian, uint16(msg.Port)); err != nil {
		return nil, err
	}
	if msg.Visible {
		bw.WriteByte(1)
	} else {
		bw.WriteByte(0)
	}
	bw.WriteByte(byte(len(msg.Name)))
	bw.WriteString(msg.Name)
	bw.WriteByte(byte(len(msg.URL)))
	bw.WriteString(msg.URL)

	return bw.Bytes(), nil
}

type MsgChat struct {
	Name string `json:"name"`
	Msg  string `json:"msg"`
}

func (msg *MsgChat) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// Name
	var Name [10]byte
	_, err := br.Read(Name[:])
	if err != nil {
		return err
	}
	utf8, err := simplifiedchinese.GBK.NewDecoder().Bytes(Name[:])
	if err != nil {
		return err
	}
	msg.Name = utils.TrimStr(utf8[:])

	// Msg
	var Msg [90]byte
	_, err = br.Read(Msg[:])
	if err != nil {
		return err
	}
	utf8, err = simplifiedchinese.GBK.NewDecoder().Bytes(Msg[:])
	if err != nil {
		return err
	}
	msg.Msg = utils.TrimStr(utf8[:])

	return nil
}

type MsgChatReply struct {
	MsgChat
}

func (msg *MsgChatReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	gbk, err := simplifiedchinese.GBK.NewEncoder().String(msg.Name)
	if err != nil {
		return nil, err
	}
	var Name [10]byte
	copy(Name[:], gbk)
	bw.Write(Name[:])
	gbk, err = simplifiedchinese.GBK.NewEncoder().String(msg.Msg)
	if err != nil {
		return nil, err
	}
	var Msg [90]byte
	copy(Msg[:], gbk)
	bw.Write(Msg[:])
	return bw.Bytes(), nil
}

type MsgWhisper struct {
	MsgChat
}

type MsgWhisperReply struct {
	MsgChatReply
}

type MsgWhisperReplyFailed struct {
	Flag int
}

func (msg *MsgWhisperReplyFailed) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Flag))
	return bw.Bytes(), nil
}

type MsgWeatherReply struct {
	Weather int `json:"weather"`
}

func (msg *MsgWeatherReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Weather))
	return bw.Bytes(), nil
}

type MsgEventStateReply struct {
	State int `json:"state"`
	Event int `json:"event"`
}

func (msg *MsgEventStateReply) Marshal() ([]byte, error) {
	return []byte{byte(msg.State), byte(msg.Event)}, nil
}

type CreateViewportPlayer struct {
	Index                  int           `json:"index"`
	X                      int           `json:"x"`
	Y                      int           `json:"y"`
	Class                  int           `json:"class"`
	ChangeUp               int           `json:"change_up"`
	Inventory              [9]*item.Item `json:"inventory"`
	Name                   string        `json:"name"`
	TX                     int           `json:"tx"`
	TY                     int           `json:"ty"`
	Dir                    int           `json:"dir"`
	PKLevel                int           `json:"pk_level"`
	PentagramMainAttribute int           `json:"pentagram_main_attribute"`
	MuunItem               int           `json:"muun_item"`
	MuunSubItem            int           `json:"muun_sub_item"`
	MuunRideItem           int           `json:"muun_ride_item"`
	Level                  int           `json:"level"`
	MaxHP                  int           `json:"max_hp"`
	HP                     int           `json:"hp"`
	ServerCode             int           `json:"server_code"`
	BuffEffects            []int         `json:"buff_effects"`
	FullSet                bool          `json:"full_set"`
}

type MsgCreateViewportPlayerReply struct {
	Players []*CreateViewportPlayer `json:"players"`
}

func (msg *MsgCreateViewportPlayerReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(len(msg.Players)))
	for _, player := range msg.Players {
		// accourding to c++ server PMSG_VIEWPORTCREATE struct
		// Due to player.ServerCode, we need to padding the player data.
		paddingMark := bw.Len()
		binary.Write(&bw, binary.BigEndian, uint16(player.Index))
		bw.WriteByte(byte(player.X))
		bw.WriteByte(byte(player.Y))
		chars := MakeCharacterFrame(player.Class, player.ChangeUp, player.Inventory)
		if player.FullSet {
			chars[11] |= 0x01
		}
		bw.Write(chars[:])
		gbk, err := simplifiedchinese.GBK.NewEncoder().String(player.Name)
		if err != nil {
			return nil, err
		}
		var name [10]byte
		copy(name[:], gbk)
		bw.Write(name[:])
		bw.WriteByte(byte(player.TX))
		bw.WriteByte(byte(player.TY))
		bw.WriteByte(byte(player.Dir<<4 | player.PKLevel))
		bw.WriteByte(byte(player.PentagramMainAttribute))
		binary.Write(&bw, binary.BigEndian, uint16(player.MuunItem))
		binary.Write(&bw, binary.BigEndian, uint16(player.MuunSubItem))
		binary.Write(&bw, binary.BigEndian, uint16(player.MuunRideItem))
		binary.Write(&bw, binary.BigEndian, uint16(player.Level))
		// binary.Write(&bw, binary.BigEndian, uint32(player.MaxHP))
		bw.WriteByte(byte(player.MaxHP >> 24))
		bw.WriteByte(byte(player.MaxHP >> 8))
		bw.WriteByte(byte(player.MaxHP >> 16))
		bw.WriteByte(byte(player.MaxHP))
		// binary.Write(&bw, binary.BigEndian, uint32(player.HP))
		bw.WriteByte(byte(player.HP >> 24))
		bw.WriteByte(byte(player.HP >> 8))
		bw.WriteByte(byte(player.HP >> 16))
		bw.WriteByte(byte(player.HP))
		binary.Write(&bw, binary.LittleEndian, uint16(player.ServerCode))
		bw.WriteByte(byte(len(player.BuffEffects)))
		for _, buff := range player.BuffEffects {
			bw.WriteByte(byte(buff))
		}
		paddingMark = bw.Len() - paddingMark
		if paddingMark%2 != 0 {
			bw.WriteByte(0) // padding to even length
		}
	}
	return bw.Bytes(), nil
}

type CreateViewportMonster struct {
	Index                  int   `json:"index"`
	Class                  int   `json:"class"`
	X                      int   `json:"x"`
	Y                      int   `json:"y"`
	TX                     int   `json:"tx"`
	TY                     int   `json:"ty"`
	Dir                    int   `json:"dir"`
	PentagramMainAttribute int   `json:"pentagram_main_attribute"`
	Level                  int   `json:"level"`
	MaxHP                  int   `json:"max_hp"`
	HP                     int   `json:"hp"`
	BuffEffects            []int `json:"buff_effects"`
}

// pack(1)
type MsgCreateViewportMonsterReply struct {
	Monsters []*CreateViewportMonster `json:"monsters"`
}

func (msg *MsgCreateViewportMonsterReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(len(msg.Monsters)))
	for _, monster := range msg.Monsters {
		binary.Write(&bw, binary.BigEndian, uint16(monster.Index))
		binary.Write(&bw, binary.BigEndian, uint16(monster.Class))
		bw.WriteByte(byte(monster.X))
		bw.WriteByte(byte(monster.Y))
		bw.WriteByte(byte(monster.TX))
		bw.WriteByte(byte(monster.TY))
		bw.WriteByte(byte(monster.Dir << 4))
		bw.WriteByte(byte(monster.PentagramMainAttribute))
		binary.Write(&bw, binary.BigEndian, uint16(monster.Level))
		// binary.Write(&bw, binary.BigEndian, uint32(monster.MaxHP))
		bw.WriteByte(byte(monster.MaxHP >> 24))
		bw.WriteByte(byte(monster.MaxHP >> 8))
		bw.WriteByte(byte(monster.MaxHP >> 16))
		bw.WriteByte(byte(monster.MaxHP))
		// binary.Write(&bw, binary.BigEndian, uint32(monster.HP))
		bw.WriteByte(byte(monster.HP >> 24))
		bw.WriteByte(byte(monster.HP >> 8))
		bw.WriteByte(byte(monster.HP >> 16))
		bw.WriteByte(byte(monster.HP))
		bw.WriteByte(byte(len(monster.BuffEffects)))
		for _, buff := range monster.BuffEffects {
			bw.WriteByte(byte(buff))
		}
	}
	return bw.Bytes(), nil
}

type DestroyViewport struct {
	Index int `json:"index"`
}

// pack(1)
type MsgDestroyViewportObjectReply struct {
	Objects []*DestroyViewport `json:"objects"`
}

func (msg *MsgDestroyViewportObjectReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(len(msg.Objects)))
	for _, obj := range msg.Objects {
		binary.Write(&bw, binary.BigEndian, uint16(obj.Index))
	}
	return bw.Bytes(), nil
}

type CreateViewportItem struct {
	Index   int        `json:"index"`
	X       int        `json:"x"`
	Y       int        `json:"y"`
	Item    *item.Item `json:"item"`
	NewDrop bool       `json:"new_drop"`
}

// pack(1)
type MsgCreateViewportItemReply struct {
	Items []*CreateViewportItem `json:"items"`
}

func (msg *MsgCreateViewportItemReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(len(msg.Items)))
	for _, item := range msg.Items {
		index := uint16(item.Index)
		if item.NewDrop {
			index |= 0x8000 // Tell the client to play the item drop sound.
		}
		binary.Write(&bw, binary.BigEndian, index)
		bw.WriteByte(byte(item.X))
		bw.WriteByte(byte(item.Y))
		data, err := item.Item.Marshal()
		if err != nil {
			return nil, err
		}
		bw.Write(data)
	}
	return bw.Bytes(), nil
}

// pack(1)
type MsgDestroyViewportItemReply struct {
	Items []*DestroyViewport `json:"items"`
}

func (msg *MsgDestroyViewportItemReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(len(msg.Items)))
	for _, item := range msg.Items {
		binary.Write(&bw, binary.BigEndian, uint16(item.Index))
	}
	return bw.Bytes(), nil
}

// pack(1)
type MsgAttack struct {
	Target int
	Action int
	Dir    int
}

func (msg *MsgAttack) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// target
	var target uint16
	err := binary.Read(br, binary.BigEndian, &target)
	if err != nil {
		return err
	}
	msg.Target = int(target)

	// action
	action, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Action = int(action)

	// dir
	dir, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Dir = int(dir)

	return nil
}

// pack(1)
type MsgAttackDamageReply struct {
	Target     int `json:"target"`
	Damage     int `json:"damage"`
	DamageType int `json:"damage_type"`
	SDDamage   int `json:"sd_damage"`
}

func (msg *MsgAttackDamageReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.BigEndian, uint16(msg.Target))
	binary.Write(&bw, binary.BigEndian, uint16(msg.Damage))
	binary.Write(&bw, binary.BigEndian, uint16(msg.DamageType))
	binary.Write(&bw, binary.BigEndian, uint16(msg.SDDamage))
	return bw.Bytes(), nil
}

// pack(1)
type MsgSetPosition struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func (msg *MsgSetPosition) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// x
	x, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.X = int(x)

	// y
	y, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Y = int(y)

	return nil
}

type MsgSetPositionReply struct {
	Number int `json:"number"`
	X      int `json:"x"`
	Y      int `json:"y"`
}

func (msg *MsgSetPositionReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.BigEndian, uint16(msg.Number))
	bw.WriteByte(byte(msg.X))
	bw.WriteByte(byte(msg.Y))
	return bw.Bytes(), nil
}

// pack(1)
type MsgAttackDieReply struct {
	Target int `json:"target"`
	Skill  int `json:"skill"`
	Killer int `json:"killer"`
}

func (msg *MsgAttackDieReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.BigEndian, uint16(msg.Target))
	bw.WriteByte(byte(msg.Skill))
	binary.Write(&bw, binary.BigEndian, uint16(msg.Killer))
	return bw.Bytes(), nil
}

// pack(1)
type MsgAction struct {
	Dir int `json:"dir"`
	// 122转向
	Action int `json:"action"`
}

func (msg *MsgAction) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// dir
	dir, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Dir = int(dir)

	// action
	action, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Action = int(action)

	return nil
}

// pack(1)
type MsgActionReply struct {
	Index int `json:"index"`
	Dir   int `json:"dir"`
	// 18圣盾防御 120攻击 122转向
	Action int `json:"action"`
	Target int `json:"target"`
}

func (msg *MsgActionReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.BigEndian, uint16(msg.Index))
	bw.WriteByte(byte(msg.Dir))
	bw.WriteByte(byte(msg.Action))
	binary.Write(&bw, binary.BigEndian, uint16(msg.Target))
	return bw.Bytes(), nil
}

// pack(1)
type MsgUseSkill struct {
	Target int
	Skill  int
}

func (msg *MsgUseSkill) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)
	TargetH, err := br.ReadByte()
	if err != nil {
		return err
	}
	SkillH, err := br.ReadByte()
	if err != nil {
		return err
	}
	TargetL, err := br.ReadByte()
	if err != nil {
		return err
	}
	SkillL, err := br.ReadByte()
	if err != nil {
		return err
	}
	Target := binary.BigEndian.Uint16([]byte{TargetH, TargetL})
	msg.Target = int(Target)
	Skill := binary.BigEndian.Uint16([]byte{SkillH, SkillL})
	msg.Skill = int(Skill)
	return nil
}

// pack(1)
type MsgUseSkillDuration struct {
	X         int
	Y         int
	Dir       int
	Skill     int
	Target    int
	Dis       int
	TargetPos int
	MagicKey  int
}

func (msg *MsgUseSkillDuration) Unmarshal(buf []byte) error {
	if len(buf) < 10 {
		return errors.New("MsgUseSkillDuration: invalid size")
	}
	msg.X = int(buf[0])
	msg.Skill = int(binary.BigEndian.Uint16([]byte{buf[1], buf[3]}))
	msg.Y = int(buf[2])
	msg.Dir = int(buf[4])
	msg.Target = int(binary.BigEndian.Uint16([]byte{buf[5], buf[7]}))
	msg.Dis = int(buf[6])
	msg.TargetPos = int(buf[8])
	msg.MagicKey = int(buf[9])
	return nil
}

type MultiTarget struct {
	Target   int
	MagicKey int
}

// pack(1)
type MsgUseSkillAttackMultiTarget struct {
	Skill   int
	X       int
	Y       int
	Serial  int
	Targets []MultiTarget
}

func (msg *MsgUseSkillAttackMultiTarget) Unmarshal(buf []byte) error {
	if len(buf) < 6 {
		return errors.New("MsgUseSkillAttackMultiTarget: invalid size")
	}
	count := int(buf[1])
	if count < 1 {
		return errors.New("MsgUseSkillAttackMultiTarget: invalid target count")
	}
	if len(buf) < 6+count*3 {
		return errors.New("MsgUseSkillAttackMultiTarget: truncated targets")
	}
	msg.Skill = int(binary.BigEndian.Uint16([]byte{buf[0], buf[2]}))
	msg.X = int(buf[3])
	msg.Serial = int(buf[4])
	msg.Y = int(buf[5])
	if count > 5 {
		count = 5
	}
	msg.Targets = make([]MultiTarget, count)
	for i := range msg.Targets {
		offset := 6 + i*3
		msg.Targets[i] = MultiTarget{
			Target:   int(binary.BigEndian.Uint16([]byte{buf[offset], buf[offset+2]})),
			MagicKey: int(buf[offset+1]),
		}
	}
	return nil
}

// pack(1)
type MsgUseSkillReply struct {
	Index  int
	Skill  int
	Target int
}

func (msg *MsgUseSkillReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.BigEndian, uint16(msg.Index))
	binary.Write(&bw, binary.BigEndian, uint16(msg.Skill))
	binary.Write(&bw, binary.BigEndian, uint16(msg.Target))
	return bw.Bytes(), nil
}

// pack(1)
type MsgUseSkillDurationReply struct {
	X     int
	Y     int
	Dir   int
	Skill int
	Index int
}

func (msg *MsgUseSkillDurationReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.X))
	bw.WriteByte(byte(msg.Y))
	bw.WriteByte(byte(msg.Dir))
	bw.WriteByte(byte(msg.Skill >> 8))
	bw.WriteByte(byte(msg.Index >> 8))
	bw.WriteByte(byte(msg.Skill))
	bw.WriteByte(byte(msg.Index))
	return bw.Bytes(), nil
}

type MsgTeleport struct {
	GateNumber int
	X          int
	Y          int
}

func (msg *MsgTeleport) Unmarshal(buf []byte) error {
	if len(buf) < 5 {
		return errors.New("MsgTeleport: invalid size")
	}
	msg.GateNumber = int(binary.LittleEndian.Uint16(buf[1:3]))
	msg.X = int(buf[3])
	msg.Y = int(buf[4])
	return nil
}

type MsgEffectStateReply struct {
	State     int `json:"state"`
	Index     int `json:"index"`
	BuffIndex int `json:"buff_index"`
}

func (msg *MsgEffectStateReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.State))
	binary.Write(&bw, binary.BigEndian, uint16(msg.Index))
	bw.WriteByte(byte(msg.BuffIndex))
	return bw.Bytes(), nil
}

type MsgEffectReply struct {
	OptionType  int
	EffectType  int
	Option      int
	LeftTime    int
	BuffIndex   int
	EffectValue int
}

func (msg *MsgEffectReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(0) // padding 1 byte
	binary.Write(&bw, binary.LittleEndian, uint16(msg.OptionType))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.EffectType))
	bw.WriteByte(byte(msg.Option))
	bw.Write([]byte{0, 0, 0}) // padding 3 bytes
	binary.Write(&bw, binary.LittleEndian, int32(msg.LeftTime))
	bw.WriteByte(byte(msg.BuffIndex))
	bw.Write(make([]byte, 12))
	bw.WriteByte(0) // padding 1 byte
	binary.Write(&bw, binary.LittleEndian, uint16(msg.EffectValue))
	return bw.Bytes(), nil
}

type MsgNovaCountReply struct {
	Index int
	Type  int
	Count int
}

func (msg *MsgNovaCountReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.BigEndian, uint16(msg.Index))
	bw.WriteByte(0) // padding 1 byte
	binary.Write(&bw, binary.LittleEndian, uint16(msg.Type))
	bw.WriteByte(byte(msg.Count))
	bw.WriteByte(0) // padding 1 byte
	return bw.Bytes(), nil
}

type MsgSummonHPReply struct {
	Percent int
}

func (msg *MsgSummonHPReply) Marshal() ([]byte, error) {
	return []byte{byte(msg.Percent)}, nil
}

type MsgTeleportReply struct {
	GateNumber int `json:"gate_number"`
	MapNumber  int `json:"map_number"`
	X          int `json:"x"`
	Y          int `json:"y"`
	Dir        int `json:"dir"`
}

func (msg *MsgTeleportReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(0) // padding 1 byte
	flag := 0
	if msg.GateNumber > 0 {
		flag = 256
	}
	binary.Write(&bw, binary.LittleEndian, uint16(flag))
	bw.WriteByte(byte(msg.MapNumber))
	bw.WriteByte(byte(msg.X))
	bw.WriteByte(byte(msg.Y))
	bw.WriteByte(byte(msg.Dir))
	bw.WriteByte(0) // padding 1 byte
	bw.WriteByte(0) // padding 1 byte
	return bw.Bytes(), nil
}

// pack(1)
type MsgPickItem struct {
	Index int
}

func (msg *MsgPickItem) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	var index uint16
	err := binary.Read(br, binary.BigEndian, &index)
	if err != nil {
		return err
	}
	msg.Index = int(index)

	return nil
}

// pack(1)
type MsgPickItemReply struct {
	Result int // -1=failed -2=money 0~237=postion
	Money  int
	Item   *item.Item
}

func (msg *MsgPickItemReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Result))
	if msg.Money != 0 {
		binary.Write(&bw, binary.BigEndian, uint32(msg.Money))
	} else {
		itemFrame, err := msg.Item.Marshal()
		if err != nil {
			return nil, err
		}
		bw.Write(itemFrame)
	}
	return bw.Bytes(), nil
}

// pack(1)
type MsgMoneyReply struct {
	Result int // -2
	Money  int
}

func (msg *MsgMoneyReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Result))
	var data [12]byte
	binary.BigEndian.PutUint32(data[:], uint32(msg.Money))
	binary.Write(&bw, binary.BigEndian, data[:])
	return bw.Bytes(), nil
}

// pack(1)
type MsgDropItem struct {
	X        int
	Y        int
	Position int
}

func (msg *MsgDropItem) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// x
	x, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.X = int(x)

	// y
	y, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Y = int(y)

	// position
	position, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Position = int(position)

	return nil
}

// pack(1)
type MsgDropItemReply struct {
	Result   int // 0=failed 1=success
	Position int
}

func (msg *MsgDropItemReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Result))
	bw.WriteByte(byte(msg.Position))
	return bw.Bytes(), nil
}

// pack(1)
type MsgMoveItem struct {
	SrcFlag     int
	SrcPosition int
	Item        *item.Item // ItemFrame   [12]byte
	DstFlag     int
	DstPosition int
}

func (msg *MsgMoveItem) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// srcFlag
	srcFlag, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.SrcFlag = int(srcFlag)

	// srcPosition
	srcPosition, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.SrcPosition = int(srcPosition)

	// itemFrame
	var data [12]byte
	n, err := br.Read(data[:])
	if err != nil {
		return err
	}
	if n != len(data) {
		return fmt.Errorf("item frame invalid [frame]%s",
			hex.EncodeToString(data[:n]))
	}
	// msg.ItemFrame = data

	// dstFlag
	dstFlag, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.DstFlag = int(dstFlag)

	// dstPosition
	dstPosition, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.DstPosition = int(dstPosition)

	return nil
}

// pack(1)
type MsgMoveItemReply struct {
	Result   int // -1=failed dstFlag=success
	Position int
	Item     *item.Item // ItemFrame [12]byte
}

func (msg *MsgMoveItemReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Result))
	bw.WriteByte(byte(msg.Position))
	// bw.Write(msg.ItemFrame[:])
	if msg.Item == nil {
		bw.Write(make([]byte, 12))
		return bw.Bytes(), nil
	}
	itemFrame, err := msg.Item.Marshal()
	if err != nil {
		return nil, err
	}
	bw.Write(itemFrame)
	return bw.Bytes(), nil
}

type MsgMixItems struct {
	Type     int
	Position int
	MixCount int
}

func (msg *MsgMixItems) Unmarshal(buf []byte) error {
	if len(buf) < 3 {
		return fmt.Errorf("chaos mix request too short: %d", len(buf))
	}
	msg.Type, msg.Position, msg.MixCount = int(buf[0]), int(buf[1]), int(buf[2])
	return nil
}

type MsgMixItemsReply struct {
	// Result values:
	//
	//     0: failed，合成失败
	//     1: succeeded，合成成功
	//     2: insufficient Zen，金币不足
	//     6: no inventory space，背包空间不足
	//     7: invalid mix，合成请求无效
	//     16: batch results，批量合成结果
	Result     int
	Item       *item.Item
	Position   int
	MixResults []bool
}

func (msg *MsgMixItemsReply) Marshal() ([]byte, error) {
	data := make([]byte, 14)
	data[0], data[13] = byte(msg.Result), byte(msg.Position)
	if msg.Result == 16 {
		for i, success := range msg.MixResults {
			if i >= 96 {
				break
			}
			if success {
				data[1+i/8] |= 1 << (i % 8)
			}
		}
	} else if msg.Item != nil {
		frame, err := msg.Item.Marshal()
		if err != nil {
			return nil, err
		}
		copy(data[1:13], frame)
	}
	return data, nil
}

type MsgCloseChaosBoxReply struct{}

func (*MsgCloseChaosBoxReply) Marshal() ([]byte, error) { return nil, nil }

type MsgChangeEquipmentReply struct {
	Number  int
	Item    *item.Item // ItemFrame   [12]byte
	Element int
}

func (msg *MsgChangeEquipmentReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.BigEndian, uint16(msg.Number))
	itemFrame, err := msg.Item.Marshal()
	if err != nil {
		return nil, err
	}
	bw.Write(itemFrame)
	return bw.Bytes(), nil
}

// pack(1)
type MsgUseItem struct {
	SrcPosition int
	DstPosition int
	UseType     int
}

func (msg *MsgUseItem) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// srcPosition
	srcPosition, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.SrcPosition = int(srcPosition)

	// dstPosition
	dstPosition, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.DstPosition = int(dstPosition)

	// useType
	useType, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.UseType = int(useType)

	return nil
}

// pack(1)
type MsgHPReply struct {
	Position int `json:"position"` // -1=HP -2=maxHP
	HP       int `json:"hp"`
	Flag     int `json:"flag"`
	SD       int `json:"sd"`
}

func (msg *MsgHPReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Position))
	binary.Write(&bw, binary.BigEndian, uint16(msg.HP))
	bw.WriteByte(byte(msg.Flag))
	binary.Write(&bw, binary.BigEndian, uint16(msg.SD))
	return bw.Bytes(), nil
}

// pack(1)
type MsgMPReply struct {
	Position int `json:"position"` // -1=MP -2=maxMP
	MP       int `json:"mp"`
	AG       int `json:"ag"`
}

func (msg *MsgMPReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Position))
	binary.Write(&bw, binary.BigEndian, uint16(msg.MP))
	binary.Write(&bw, binary.BigEndian, uint16(msg.AG))
	return bw.Bytes(), nil
}

// pack(1)
type MsgDeleteInventoryItemReply struct {
	Position int
	Flag     int
}

func (msg *MsgDeleteInventoryItemReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Position))
	bw.WriteByte(byte(msg.Flag))
	return bw.Bytes(), nil
}

// pack(1)
type MsgItemDurabilityReply struct {
	Position   int
	Durability int
	Flag       int
}

func (msg *MsgItemDurabilityReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Position))
	bw.WriteByte(byte(msg.Durability))
	bw.WriteByte(byte(msg.Flag))
	return bw.Bytes(), nil
}

// pack(1)
type MsgTalk struct {
	Target int
}

func (msg *MsgTalk) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)
	// target
	var target uint16
	err := binary.Read(br, binary.BigEndian, &target)
	if err != nil {
		return err
	}
	msg.Target = int(target)
	return nil
}

// pack(1)
type MsgTalkReply struct {
	Result      int
	SuccessRate [7]int
}

func (msg *MsgTalkReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Result))
	for i := range msg.SuccessRate {
		bw.WriteByte(byte(msg.SuccessRate[i]))
	}
	return bw.Bytes(), nil
}

type MsgNpcDialogReply struct {
	Class           int
	ContributePoint int
}

func (msg *MsgNpcDialogReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	if err := binary.Write(&bw, binary.LittleEndian, uint16(msg.Class)); err != nil {
		return nil, err
	}
	if err := binary.Write(&bw, binary.LittleEndian, uint32(msg.ContributePoint)); err != nil {
		return nil, err
	}
	return bw.Bytes(), nil
}

// pack(1)
type MsgTypeItemListReply struct {
	Type int
	MsgItemListReply
}

func (msg *MsgTypeItemListReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Type))
	data, err := msg.MsgItemListReply.Marshal()
	if err != nil {
		return nil, err
	}
	bw.Write(data)
	return bw.Bytes(), nil
}

type MsgBuyItem struct {
	Position int
}

func (msg *MsgBuyItem) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)
	position, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Position = int(position)
	return nil
}

type MsgBuyItemReply struct {
	Result int // -1=failed position=success
	Item   *item.Item
}

func (msg *MsgBuyItemReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Result))
	itemFrame, err := msg.Item.Marshal()
	if err != nil {
		return nil, err
	}
	bw.Write(itemFrame)
	return bw.Bytes(), nil
}

type MsgSellItem struct {
	Position int
}

func (msg *MsgSellItem) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)
	position, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Position = int(position)
	return nil
}

type MsgSellItemReply struct {
	Result int // 0=failed 1=success
	Money  int
}

func (msg *MsgSellItemReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Result))
	binary.Write(&bw, binary.LittleEndian, uint32(msg.Money))
	return bw.Bytes(), nil
}

type MsgRepairItem struct {
	Position int
	Fast     bool
}

func (msg *MsgRepairItem) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)
	position, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Position = int(position)
	fast, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Fast = fast == 1
	return nil
}

type MsgRepairItemReply struct {
	MsgSellItemReply
}

type MsgEffectInfoReply struct {
	Index int
	Type  int
}

func (msg *MsgEffectInfoReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.BigEndian, uint16(msg.Index))
	bw.WriteByte(byte(msg.Type))
	return bw.Bytes(), nil
}

type MsgMuunSystem struct{}

func (msg *MsgMuunSystem) Unmarshal(buf []byte) error {
	return nil
}

type MsgStatSpec struct {
	ID  int
	Min int
	Max int
}

type MsgStatSpecReply struct {
	Options []*MsgStatSpec
}

func (msg *MsgStatSpecReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	for _, v := range msg.Options {
		binary.Write(&bw, binary.LittleEndian, uint16(v.ID))
		binary.Write(&bw, binary.LittleEndian, uint16(v.Min))
		binary.Write(&bw, binary.LittleEndian, uint16(v.Max))
	}
	if len(msg.Options)%2 != 0 {
		bw.Write([]byte{0, 0}) // padding
	}
	return bw.Bytes(), nil
}

type MsgWarehouseMoneyReply struct {
	Result         int
	WarehouseMoney int
	InventoryMoney int
}

func (msg *MsgWarehouseMoneyReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Result))
	binary.Write(&bw, binary.LittleEndian, uint32(msg.WarehouseMoney))
	binary.Write(&bw, binary.LittleEndian, uint32(msg.InventoryMoney))
	return bw.Bytes(), nil
}

type MsgCloseWarehouseWindowReply struct{}

func (msg *MsgCloseWarehouseWindowReply) Marshal() ([]byte, error) {
	return nil, nil
}

// pack(1)
type MsgMapMove struct {
	// RandomNumber int
	MoveIndex int
}

func (msg *MsgMapMove) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// randomNumber
	var randomNumber uint32
	err := binary.Read(br, binary.LittleEndian, &randomNumber)
	if err != nil {
		return err
	}
	// msg.RandomNumber = int(randomNumber)

	// moveIndex
	var moveIndex uint16
	err = binary.Read(br, binary.LittleEndian, &moveIndex)
	if err != nil {
		return err
	}
	msg.MoveIndex = int(moveIndex)

	return nil
}

type MsgMapMoveReply struct {
	// 0=success
	Result int `json:"result"`
}

func (msg *MsgMapMoveReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Result))
	return bw.Bytes(), nil
}

type MsgExperienceReply struct {
	Number     int
	Experience int
	Damage     int
}

func (msg *MsgExperienceReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.BigEndian, uint16(msg.Number))
	bw.WriteByte(0) // padding
	binary.Write(&bw, binary.LittleEndian, uint16(msg.Experience>>16))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.Experience))
	binary.Write(&bw, binary.BigEndian, uint16(msg.Damage))
	return bw.Bytes(), nil
}

type MsgMuBot struct {
	Data [257]byte `json:"data"`
}

func (msg *MsgMuBot) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)
	_, err := br.Read(msg.Data[:])
	return err
}

func (msg *MsgMuBot) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.Write(msg.Data[:])
	return bw.Bytes(), nil
}

func (msg MsgMuBot) Value() (driver.Value, error) {
	return json.Marshal(msg)
}

func (msg *MsgMuBot) Scan(value any) error {
	buf, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to Scan MsgMuBot value:", value))
	}
	return json.Unmarshal(buf, msg)
}

type MsgDefineMuBot struct {
	MsgMuBot
}

type MsgMuBotReply struct {
	MsgMuBot
}

type MsgUsePet struct {
	Position int
	Value    int
}

func (msg *MsgUsePet) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// position
	position, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Position = int(position)

	// value
	value, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Value = int(value)

	return nil
}

type MsgUsePetReply struct {
	Position int
	Result   int
}

func (msg *MsgUsePetReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Position))
	bw.WriteByte(byte(msg.Result))
	return bw.Bytes(), nil
}

type MsgEnableMuBot struct {
	Flag int
}

func (msg *MsgEnableMuBot) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)
	flag, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Flag = int(flag)
	return nil
}

type MsgEnableMuBotReply struct {
	Time          int
	TimeMultipler int
	Money         int
	Flag          int
}

func (msg *MsgEnableMuBotReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Time))
	bw.WriteByte(byte(msg.TimeMultipler))
	bw.Write([]byte{0, 0})
	binary.Write(&bw, binary.LittleEndian, uint32(msg.Money))
	binary.Write(&bw, binary.LittleEndian, uint32(msg.Flag))
	return bw.Bytes(), nil
}

// pack(1)
type MsgMove struct {
	X    int       `json:"x"`
	Y    int       `json:"y"`
	Dir  int       `json:"dir"`
	Dirs []int     `json:"dirs"`
	Path maps.Path `json:"path"`
}

func (msg *MsgMove) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// x
	xx, err := br.ReadByte()
	if err != nil {
		return err
	}
	x := int(xx)
	msg.X = x

	// y
	yy, err := br.ReadByte()
	if err != nil {
		return err
	}
	y := int(yy)
	msg.Y = y

	// meta
	meta, err := br.ReadByte()
	if err != nil {
		return err
	}
	dir := int(meta >> 4 & 0x0F)
	msg.Dir = dir
	size := int(meta & 0x0F)

	// bufDir
	var bufDir [8]byte
	if size != 0 {
		n, err := br.Read(bufDir[:])
		if err != nil {
			return err
		}
		if (size+1)/2 != n {
			return fmt.Errorf("invalid bufDir size: expected %d, got %d", (size+1)/2, n)
		}
	}
	dirs := make([]int, size)
	path := make(maps.Path, size)
	for i := 0; i < int(size); i++ {
		dir := 0
		if i%2 == 0 {
			dir = int(bufDir[i/2] >> 4 & 0x0F)
		} else {
			dir = int(bufDir[i/2] & 0x0F)
		}
		dirs[i] = dir
		dirPot := maps.Dirs[dir]
		x += dirPot.X
		y += dirPot.Y
		path[i] = &maps.Pot{X: x, Y: y}
	}
	msg.Dirs = dirs
	msg.Path = path
	return nil
}

// pack(1)
type MsgMoveReply struct {
	Number int `json:"number"`
	X      int `json:"x"`
	Y      int `json:"y"`
	Dir    int `json:"dir"`
}

func (msg *MsgMoveReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.BigEndian, uint16(msg.Number))
	bw.WriteByte(byte(msg.X))
	bw.WriteByte(byte(msg.Y))
	bw.WriteByte(byte(msg.Dir))
	return bw.Bytes(), nil
}

type MsgEnableCharacterClassReply struct {
	Class int `json:"class"`
}

func (msg *MsgEnableCharacterClassReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Class))
	return bw.Bytes(), nil
}

// pack(1)
type MsgMiniMapReply struct {
	ID          int    `json:"id"`
	IsNpc       int    `json:"is_npc"`
	DisplayType int    `json:"display_type"`
	Type        int    `json:"type"`
	X           int    `json:"x"`
	Y           int    `json:"y"`
	Name        string `json:"name"`
}

func (msg *MsgMiniMapReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.ID))
	bw.WriteByte(byte(msg.IsNpc))
	bw.WriteByte(byte(msg.DisplayType))
	bw.WriteByte(byte(msg.Type))
	bw.WriteByte(byte(msg.X))
	bw.WriteByte(byte(msg.Y))
	gbk, err := simplifiedchinese.GBK.NewEncoder().String(msg.Name)
	if err != nil {
		return nil, err
	}
	var name [31]byte
	copy(name[:], gbk)
	bw.Write(name[:])
	return bw.Bytes(), nil
}

// pack(1)
type MsgAttackHPReply struct {
	Target int `json:"target"`
	MaxHP  int `json:"max_hp"`
	HP     int `json:"hp"`
}

func (msg *MsgAttackHPReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.BigEndian, uint16(msg.Target))
	// binary.Write(&bw, binary.BigEndian, uint32(msg.MaxHP))
	bw.WriteByte(byte(msg.MaxHP >> 24))
	bw.WriteByte(byte(msg.MaxHP >> 8))
	bw.WriteByte(byte(msg.MaxHP >> 16))
	bw.WriteByte(byte(msg.MaxHP))
	// binary.Write(&bw, binary.BigEndian, uint32(msg.HP))
	bw.WriteByte(byte(msg.HP >> 24))
	bw.WriteByte(byte(msg.HP >> 8))
	bw.WriteByte(byte(msg.HP >> 16))
	bw.WriteByte(byte(msg.HP))
	return bw.Bytes(), nil
}

type MsgAttackSpeedReply struct {
	AttackSpeed int `json:"attack_speed"`
	MagicSpeed  int `json:"magic_speed"`
}

func (msg *MsgAttackSpeedReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.LittleEndian, uint32(msg.AttackSpeed))
	binary.Write(&bw, binary.LittleEndian, uint32(msg.MagicSpeed))
	return bw.Bytes(), nil
}

// #pragma pack (1)
// struct PMSG_JOINRESULT
//
//	{
//		PBMSG_HEAD h;	// C1:F1
//		BYTE scode;	// 3
//		BYTE result;	// 4
//		BYTE NumberH;	// 5
//		BYTE NumberL;	// 6
//		BYTE CliVersion[8];	// 7
//	};
//
// #pragma pack ()
type MsgConnectReply struct {
	// 1: success
	// others: failed
	Result  int    `json:"result"`
	ID      int    `json:"id"`
	Version string `json:"version"`
}

func (msg *MsgConnectReply) Marshal() ([]byte, error) {
	var buf bytes.Buffer

	// result
	buf.WriteByte(byte(msg.Result))

	// id
	binary.Write(&buf, binary.BigEndian, uint16(msg.ID))

	// version
	var version [5]byte
	copy(version[:], msg.Version)
	buf.Write(version[:])

	return buf.Bytes(), nil
}

// invalid api [body]f101cdfd98c8faabfccfabfccdfd98c8faabfccfabfccfabfccfabfccfabfccf000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000007dfaa614302e312e350000004d374234564d3443356938424334396240000000
// cdfd98c8faabfccfabfc
// cdfd98c8faabfccfabfccfabfccfabfccfabfccf
// 00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
// 7dfaa614
// 302e312e35000000
// 4d374234564d34433569384243343962
// 40000000
type MsgLogin struct {
	Account   string `json:"account"`
	Password  string `json:"password"`
	HWID      string `json:"hwid"`
	TickCount int    `json:"tick_count"`
	Version   string `json:"version"`
	Serial    string `json:"serial"`
}

func (msg *MsgLogin) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// account
	var account [10]byte
	_, err := br.Read(account[:])
	if err != nil {
		return err
	}
	msg.Account = utils.TrimStr(utils.Xor(account[:]))

	// password
	var password [10]byte
	_, err = br.Read(password[:])
	if err != nil {
		return err
	}
	msg.Password = utils.TrimStr(utils.Xor(password[:]))

	// time
	var tickCount uint32
	err = binary.Read(br, binary.LittleEndian, &tickCount)
	if err != nil {
		return err
	}
	msg.TickCount = int(tickCount)

	// version
	var version [5]byte
	_, err = br.Read(version[:])
	if err != nil {
		return err
	}
	msg.Version = utils.TrimStr(version[:])

	// serial
	var serial [16]byte
	_, err = br.Read(serial[:])
	if err != nil {
		return err
	}
	msg.Serial = string(serial[:])
	return nil
}

type MsgLoginReply struct {
	// 0: password doesn't match 密码错误
	// 1: success
	// 2: account doesn't exist 账号错误
	// 3: already online 该账号正在使用中
	// 4: machine id limit 本服务器可容纳的人数已满
	// 5: machine id banned 客服提示：该账号目前被禁止使用
	// 6: version unmatched 您的游戏版本不对，请到官方网站下载最新的版本
	// 8: login counts exceeded 3 失败3次连接中断
	// 9: 没有付款信息
	// 10: 本账号的使用期限已到期
	// 11: 本账号的储值点数不足
	// 12: 这个IP的使用期限已到期
	// 13: 这个IP的储值点数不足
	// 14: invalid or expired login ticket 登录票据无效或已过期
	// 17: 是15岁以上能够使用的服务器
	// 64: non-vip 未购买收费服务器入场券而无法进入
	Result int `json:"result"`
}

func (msg *MsgLoginReply) Marshal() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte(byte(msg.Result))
	return buf.Bytes(), nil
}

type MsgIssueLoginTicket struct {
	AccountID int    `json:"account_id"`
	UserEmail string `json:"user_email"`
}

type MsgIssueLoginTicketReply struct {
	Ticket    string `json:"ticket"`
	ExpiresIn int    `json:"expires_in"`
	AccountID int    `json:"account_id"`
}

type MsgLoginWithTicket struct {
	Ticket    string `json:"ticket"`
	TickCount int    `json:"tick_count"`
	Version   string `json:"version"`
}

type MsgSetAccount struct {
	*MsgLogin
	*Account
	Err error
}

type MsgLogout struct {
	Flag int `json:"flag"`
}

func (msg *MsgLogout) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)
	// flag
	flag, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Flag = int(flag)
	return nil
}

type MsgLogoutReply struct {
	Flag int `json:"flag"`
}

func (msg *MsgLogoutReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Flag))
	return bw.Bytes(), nil
}

type MsgHack struct {
	Flag1 int
	Flag2 int
}

func (msg *MsgHack) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// flag1
	flag, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Flag1 = int(flag)

	// flag2
	flag2, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Flag2 = int(flag2)

	return nil
}

type MsgCharacter struct {
	Index    int    `json:"index"`
	Name     string `json:"name"`
	Level    int    `json:"level"`
	CtlCode  int    `json:"ctl_code"`
	Class    int    `json:"class"`
	ChangeUp int    `json:"change_up"`
	// CharSet     [18]byte
	Inventory   [9]*item.Item `json:"inventory"`
	GuildStatus int           `json:"guild_status"`
	PKLevel     int           `json:"pk_level"`
}

func MakeCharacterFrame(Class, ChangeUp int, Inventory [9]*item.Item) [18]byte {
	var chars [18]byte

	// class
	class := byte(Class << 5)
	switch ChangeUp {
	case 1:
		class |= 0x10
	case 2:
		class |= 0x18
	}
	chars[0] = class

	// inventory
	inventory := make([]*item.Item, len(Inventory))
	for i, v := range Inventory {
		if v == nil {
			inventory[i] = &item.Item{Section: 15, Index: 511}
		} else {
			inventory[i] = Inventory[i]
		}
	}

	// slot0~slot1 index -> chars[1]~chars[2]
	chars[1] = byte(inventory[0].Index)
	chars[2] = byte(inventory[1].Index)

	// slot0~slot1 section -> chars[12]bit4~-bit7~chars[13]bit4~bit7
	chars[12] = byte(inventory[0].Section << 5)
	chars[13] = byte(inventory[1].Section << 5)

	// slot2~slot6 index -> chars[3]~chars[5]
	chars[3] = byte(inventory[2].Index&0x0F<<4 | inventory[3].Index&0x0F)
	chars[4] = byte(inventory[4].Index&0x0F<<4 | inventory[5].Index&0x0F)
	chars[5] = byte(inventory[6].Index & 0x0F << 4)

	// slot2~slot6 index extention1 -> chars[9] bit3~bit7
	extend := inventory[2].Index&0x10<<3 |
		inventory[3].Index&0x10<<2 |
		inventory[4].Index&0x10<<1 |
		inventory[5].Index&0x10<<0 |
		inventory[6].Index&0x10>>1
	chars[9] = byte(extend)

	// slot2~slot6 index extention2 -> chars[13]~chars[15]
	chars[13] |= (byte(inventory[2].Index & 0x1E0 >> 5))
	chars[14] |= (byte(inventory[3].Index&0x1E0>>1 | inventory[4].Index&0x1E0>>5))
	chars[15] |= (byte(inventory[5].Index&0x1E0>>1 | inventory[6].Index&0x1E0>>5))

	// slot0~slot6 level -> chars[6]~chars[8]
	var level uint32
	var data [4]byte
	for i, v := range inventory[0:7] {
		if v.Index == 512 {
			continue
		}
		var l uint32 = uint32(v.Level)
		switch l {
		case 0, 1, 2:
			l = 0
		case 3, 4:
			l = 1
		case 5, 6:
			l = 2
		case 7, 8:
			l = 3
		case 9, 10:
			l = 4
		case 11:
			l = 5
		case 12, 13, 14:
			l = 6
		case 15:
			l = 7
		}
		level |= l << (i * 3)
	}
	binary.BigEndian.PutUint32(data[:], level)
	copy(chars[6:9], data[1:])

	// slot0~slot6 excellent -> chars[10]
	for i, v := range inventory[:7] {
		if v.IsExcellent() {
			switch i {
			case 0:
				chars[10] |= 0x04
			case 1:
				chars[10] |= 0x02
			case 2:
				chars[10] |= 0x80
			case 3:
				chars[10] |= 0x40
			case 4:
				chars[10] |= 0x20
			case 5:
				chars[10] |= 0x10
			case 6:
				chars[10] |= 0x08
			}
		}
	}

	// slot0~slot6 set -> chars[11]
	for i, v := range inventory[:7] {
		if v.IsSet() {
			switch i {
			case 0:
				chars[11] |= 0x04
			case 1:
				chars[11] |= 0x02
			case 2:
				chars[11] |= 0x80
			case 3:
				chars[11] |= 0x40
			case 4:
				chars[11] |= 0x20
			case 5:
				chars[11] |= 0x10
			case 6:
				chars[11] |= 0x08
			}
		}
	}

	// slot7 -> chars[5] bit2~bit3 4=1D, 8=2D, 12=3D 0=empty
	// slot7 -> chars[9] bit0~bit2
	// slot7 -> chars[16] bit2~bit4
	switch inventory[7].Index {
	case 0, 1, 2:
		chars[5] |= 4                            // 1D
		chars[9] |= byte(inventory[7].Index + 1) // 1=精灵之翼 2=天使之翼 3=恶魔之翼
	case 41:
		chars[5] |= 4 // 1D
		chars[9] |= 4 // 4=灾难之翼
	case 266, 267:
		chars[5] |= 4                              // 1D
		chars[9] |= byte(inventory[7].Index - 261) // 5=征服者的翅膀 6=善恶的翅膀
	case 3, 4, 5, 6:
		chars[5] |= 8                            // 2D
		chars[9] |= byte(inventory[7].Index - 2) // 1=圣灵之翼 2=魔魂之翼 3=飞龙之翼 4=暗黑之翼
	case 42:
		chars[5] |= 8 // 2D
		chars[9] |= 6 // 6=绝望之翼
	case 49:
		chars[5] |= 8 // 2D
		chars[9] |= 7 // 7=武者披风
	case 36, 37, 38, 39, 40:
		chars[5] |= 12                            // 3D
		chars[9] |= byte(inventory[7].Index - 35) // 1=暴风之翼 2=时空之翼 3=幻影之翼 4=破灭之翼 5=帝王披风
	case 43:
		chars[5] |= 12 // 3D
		chars[9] |= 6  // 6=次元之翼
	case 50:
		chars[5] |= 12 // 3D
		chars[9] |= 7  // 7=斗皇披风
	case 262:
		chars[5] |= 8  // 2.5D
		chars[16] |= 4 // 死亡披风
	case 263:
		chars[5] |= 8  // 2.5D
		chars[16] |= 8 // 混沌之翼
	case 264:
		chars[5] |= 8   // 2.5D
		chars[16] |= 12 // 魔力之翼
	case 265:
		chars[5] |= 8   // 2.5D
		chars[16] |= 16 // 生命之翼
	}

	// slot8 -> chars[5] bit0~bit1 0=守护天使 1=小恶魔 3=empty
	// slot8 -> chars[16] bit5~bit7 bit0~bit1
	switch inventory[8].Index {
	case 0, 1, 2:
		chars[5] |= byte(inventory[8].Index)
	case 64:
		chars[16] |= 0x20 // 强化恶魔
	case 65:
		chars[16] |= 0x40 // 强化天使
	case 80:
		chars[16] |= 0xE0 // 熊猫
	case 123:
		chars[16] |= 0x60 // 幼龙骨架
	default:
		chars[5] |= 3
	}

	return chars
}

type MsgGetCharacterListReply struct {
	EnableCharacterClass int             `json:"enable_character_class"`
	MoveCnt              int             `json:"move_cnt"`
	Count                int             `json:"count"`
	WarehouseExpansion   int             `json:"warehouse_expansion"`
	CharacterList        []*MsgCharacter `json:"character_list"`
}

func (msg *MsgGetCharacterListReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer

	// EnableCharacter
	bw.WriteByte(byte(msg.EnableCharacterClass))

	// MoveCnt
	bw.WriteByte(byte(msg.MoveCnt))

	// Count
	bw.WriteByte(byte(len(msg.CharacterList)))

	// WarehouseExpansion
	bw.WriteByte(byte(msg.WarehouseExpansion))

	// CharacterList
	for _, c := range msg.CharacterList {
		// index
		bw.WriteByte(byte(c.Index))

		// name
		gbk, err := simplifiedchinese.GBK.NewEncoder().String(c.Name)
		if err != nil {
			return nil, err
		}
		var name [10]byte
		copy(name[:], gbk)
		bw.Write(name[:])
		bw.WriteByte(0) // padding 1 byte

		// level
		binary.Write(&bw, binary.LittleEndian, uint16(c.Level))

		// ctlcode
		bw.WriteByte(byte(c.CtlCode))

		// chars
		chars := MakeCharacterFrame(c.Class, c.ChangeUp, c.Inventory)
		bw.Write(chars[:])

		bw.WriteByte(byte(c.GuildStatus))
		bw.WriteByte(byte(c.PKLevel))
		bw.WriteByte(0) // padding 1 byte
	}
	return bw.Bytes(), nil
}

type MsgCreateCharacter struct {
	Name  string `json:"name"`
	Class int    `json:"class"`
}

func (msg *MsgCreateCharacter) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// name
	var name [10]byte
	_, err := br.Read(name[:])
	if err != nil {
		return err
	}
	utf8, err := simplifiedchinese.GBK.NewDecoder().Bytes(name[:])
	if err != nil {
		return err
	}
	msg.Name = utils.TrimStr(utf8[:])

	// class
	// 0x00 - Dark Wizard
	// 0x10 - Dark Knight
	// 0x20 - Elf
	// 0x30 - Magic Gladiator
	// 0x40 - Dark Lord
	// 0x50 - Summoner
	// 0x60 - Rage Fighter
	// 0x70 - GrowLancer
	class, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Class = int(class >> 4)

	return nil
}

type MsgCreateCharacterReply struct {
	Result    int      `json:"result"`
	Name      string   `json:"name"`
	Index     int      `json:"index"`
	Level     int      `json:"level"`
	Class     int      `json:"class"`
	Equipment [24]byte `json:"-"`
}

func (msg *MsgCreateCharacterReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer

	// result
	bw.WriteByte(byte(msg.Result))

	// name
	gbk, err := simplifiedchinese.GBK.NewEncoder().String(msg.Name)
	if err != nil {
		return nil, err
	}
	var name [10]byte
	copy(name[:], gbk)
	bw.Write(name[:])

	// index
	bw.WriteByte(byte(msg.Index))

	// level
	binary.Write(&bw, binary.LittleEndian, uint16(msg.Level))

	// class
	bw.WriteByte(byte(msg.Class << 5))

	// equipment
	bw.Write(msg.Equipment[:])

	bw.WriteByte(0) // padding 1 byte

	return bw.Bytes(), nil
}

type MsgDeleteCharacter struct {
	Name     string `json:"name"`
	Password string `json:"password,omitempty"`
}

func (msg *MsgDeleteCharacter) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// name
	var name [10]byte
	_, err := br.Read(name[:])
	if err != nil {
		return err
	}
	utf8, err := simplifiedchinese.GBK.NewDecoder().Bytes(name[:])
	if err != nil {
		return err
	}
	msg.Name = utils.TrimStr(utf8[:])

	// password
	var password [7]byte
	_, err = br.Read(password[:])
	if err != nil {
		return err
	}
	msg.Password = utils.TrimStr(password[:])

	return nil
}

type MsgDeleteCharacterReply struct {
	// 0: failed
	// 1: success
	// 2: password doesn't match 密码错误
	Result int `json:"result"`
}

func (msg *MsgDeleteCharacterReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Result))
	return bw.Bytes(), nil
}

type MsgLoadCharacter struct {
	Name     string `json:"name"`
	Position int    `json:"position"`
}

func (msg *MsgLoadCharacter) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// name
	var name [10]byte
	_, err := br.Read(name[:])
	if err != nil {
		return err
	}
	utf8, err := simplifiedchinese.GBK.NewDecoder().Bytes(name[:])
	if err != nil {
		return err
	}
	msg.Name = utils.TrimStr(utf8[:])

	// position
	position, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Position = int(position)

	return nil
}

type MsgLoadCharacterReply struct {
	X                  int `json:"x"`
	Y                  int `json:"y"`
	MapNumber          int `json:"map_number"`
	Dir                int `json:"dir"`
	Experience         int `json:"experience"`
	NextExperience     int `json:"next_experience"`
	LevelPoint         int `json:"level_point"`
	Strength           int `json:"strength"`
	Dexterity          int `json:"dexterity"`
	Vitality           int `json:"vitality"`
	Energy             int `json:"energy"`
	HP                 int `json:"hp"`
	MaxHP              int `json:"max_hp"`
	MP                 int `json:"mp"`
	MaxMP              int `json:"max_mp"`
	SD                 int `json:"sd"`
	MaxSD              int `json:"max_sd"`
	AG                 int `json:"ag"`
	MaxAG              int `json:"max_ag"`
	Money              int `json:"money"`
	PKLevel            int `json:"pk_level"`
	CtlCode            int `json:"ctl_code"`
	AddPoint           int `json:"add_point"`
	MaxAddPoint        int `json:"max_add_point"`
	Leadership         int `json:"leadership"`
	MinusPoint         int `json:"minus_point"`
	MaxMinusPoint      int `json:"max_minus_point"`
	InventoryExpansion int `json:"inventory_expansion"`
}

func (msg *MsgLoadCharacterReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.X))
	bw.WriteByte(byte(msg.Y))
	bw.WriteByte(byte(msg.MapNumber))
	bw.WriteByte(byte(msg.Dir))
	binary.Write(&bw, binary.BigEndian, uint64(msg.Experience))
	binary.Write(&bw, binary.BigEndian, uint64(msg.NextExperience))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.LevelPoint))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.Strength))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.Dexterity))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.Vitality))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.Energy))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.HP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxHP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxMP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.SD))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxSD))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.AG))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxAG))
	bw.Write([]byte{0, 0}) // padding
	binary.Write(&bw, binary.LittleEndian, uint32(msg.Money))
	bw.WriteByte(byte(msg.PKLevel))
	bw.WriteByte(byte(msg.CtlCode))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.AddPoint))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxAddPoint))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.Leadership))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MinusPoint))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxMinusPoint))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.InventoryExpansion))
	bw.Write([]byte{0, 0}) // padding
	return bw.Bytes(), nil
}

// pack(1)
type MsgReloadCharacterReply struct {
	X          int `json:"x"`
	Y          int `json:"y"`
	MapNumber  int `json:"map_number"`
	Dir        int `json:"dir"`
	HP         int `json:"hp"`
	MP         int `json:"mp"`
	SD         int `json:"sd"`
	AG         int `json:"ag"`
	Experience int `json:"experience"`
	Money      int `json:"money"`
}

func (msg *MsgReloadCharacterReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.X))
	bw.WriteByte(byte(msg.Y))
	bw.WriteByte(byte(msg.MapNumber))
	bw.WriteByte(byte(msg.Dir))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.HP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.SD))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.AG))
	binary.Write(&bw, binary.BigEndian, uint64(msg.Experience))
	binary.Write(&bw, binary.LittleEndian, uint32(msg.Money))
	return bw.Bytes(), nil
}

type MsgLevelUpReply struct {
	Level      int
	LevelPoint int
	MaxHP      int
	MaxMP      int
	MaxSD      int
	MaxAG      int
}

func (msg *MsgLevelUpReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.LittleEndian, uint16(msg.Level))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.LevelPoint))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxHP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxMP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxSD))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxAG))
	return bw.Bytes(), nil
}

type MsgAddLevelPoint struct {
	// 0=Strength
	// 1=Dexterity
	// 2=Vitality
	// 3=Energy
	// 4=Leadership
	Type int
}

func (msg *MsgAddLevelPoint) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)
	Type, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Type = int(Type)
	return nil
}

type MsgAddLevelPointReply struct {
	Type    int
	MaxHPMP int
	MaxSD   int
	MaxAG   int
}

func (msg *MsgAddLevelPointReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Type))
	bw.WriteByte(0) // padding
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxHPMP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxSD))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxAG))
	return bw.Bytes(), nil
}

// pack(1)
type MsgItemListReply struct {
	Items []*item.Item `json:"items"`
}

func (msg *MsgItemListReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	count := 0
	for i, item := range msg.Items {
		if item == nil {
			continue
		}
		count++
		bw.WriteByte(byte(i))
		data, err := item.Marshal()
		if err != nil {
			return nil, err
		}
		bw.Write(data)
	}
	var bw2 bytes.Buffer
	bw2.WriteByte(byte(count))
	bw2.Write(bw.Bytes())
	return bw2.Bytes(), nil
}

type MsgSkillListReply struct {
	Skills []*skill.Skill `json:"skills"`
}

func (msg *MsgSkillListReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(len(msg.Skills)))
	bw.WriteByte(0)
	for i, v := range msg.Skills {
		bw.WriteByte(byte(i))
		data, _ := v.Marshal()
		bw.Write(data)
	}
	return bw.Bytes(), nil
}

type MsgSkillOneReply struct {
	Flag  int // -2=add -1=delete
	Skill *skill.Skill
}

func (msg *MsgSkillOneReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Flag))
	bw.WriteByte(0)
	bw.WriteByte(byte(0))
	data, _ := msg.Skill.Marshal()
	bw.Write(data)
	return bw.Bytes(), nil
}

type MsgCheckCharacter struct {
	Name string
}

func (msg *MsgCheckCharacter) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// name
	var name [10]byte
	_, err := br.Read(name[:])
	if err != nil {
		return err
	}
	utf8, err := simplifiedchinese.GBK.NewDecoder().Bytes(name[:])
	if err != nil {
		return err
	}
	msg.Name = utils.TrimStr(utf8[:])

	return nil
}

type MsgBattleCoreNoticeReply struct {
	Notice bool
}

func (msg *MsgBattleCoreNoticeReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	if msg.Notice {
		bw.WriteByte(1) // true
	} else {
		bw.WriteByte(0) // false
	}
	return bw.Bytes(), nil
}

type MsgCheckCharacterReply struct {
	Name string

	// 0=success 1=failed
	Result int
}

func (msg *MsgCheckCharacterReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer

	// name
	gbk, err := simplifiedchinese.GBK.NewEncoder().String(msg.Name)
	if err != nil {
		return nil, err
	}
	var name [10]byte
	copy(name[:], gbk)
	bw.Write(name[:])

	// result
	bw.WriteByte(byte(msg.Result))

	return bw.Bytes(), nil
}

// pack(1)
type MsgMuKey struct {
	Skill [20]byte `json:"skill"`
	Game  int      `json:"game"`
	Q     int      `json:"q"`
	W     int      `json:"w"`
	E     int      `json:"e"`
	Chat  int      `json:"chat"`
	R     int      `json:"r"`
	QWER  int      `json:"qwer"`
}

func (msg *MsgMuKey) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// skill
	var skill [20]byte
	_, err := br.Read(skill[:])
	if err != nil {
		return err
	}
	msg.Skill = skill

	// Game
	Game, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Game = int(Game)

	// Q
	Q, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Q = int(Q)

	// W
	W, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.W = int(W)

	// E
	E, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.E = int(E)

	// Chat
	Chat, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Chat = int(Chat)

	// R
	R, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.R = int(R)

	// var paddings [2]byte // padding
	// _, err = br.Read(paddings[:])
	// if err != nil {
	// 	return err
	// }

	// QWER
	var QWER uint32
	err = binary.Read(br, binary.LittleEndian, &QWER)
	if err != nil {
		return err
	}
	msg.QWER = int(QWER)

	return nil
}

func (msg *MsgMuKey) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.Write(msg.Skill[:])
	bw.WriteByte(byte(msg.Game))
	bw.WriteByte(byte(msg.Q))
	bw.WriteByte(byte(msg.W))
	bw.WriteByte(byte(msg.E))
	bw.WriteByte(byte(msg.Chat))
	bw.WriteByte(byte(msg.R))
	// bw.Write([]byte{0, 0}) // padding
	binary.Write(&bw, binary.LittleEndian, uint32(msg.QWER))
	return bw.Bytes(), nil
}

func (msg MsgMuKey) Value() (driver.Value, error) {
	return json.Marshal(msg)
}

func (msg *MsgMuKey) Scan(value any) error {
	buf, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to Scan MsgDefineKey value:", value))
	}
	return json.Unmarshal(buf, msg)
}

type MsgDefineMuKey struct {
	MsgMuKey
}

type MsgMuKeyReply struct {
	MsgMuKey
}

type MsgServerCMDReply struct {
	Type int `json:"type"`
	X    int `json:"x"`
	Y    int `json:"y"`
}

func (msg *MsgServerCMDReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.WriteByte(byte(msg.Type))
	bw.WriteByte(byte(msg.X))
	bw.WriteByte(byte(msg.Y))
	return bw.Bytes(), nil
}

// pack(1)
type MsgMasterDataReply struct {
	MasterLevel          int `json:"master_level"`
	MasterExperience     int `json:"master_experience"`
	MasterNextExperience int `json:"master_next_experience"`
	MasterPoint          int `json:"master_point"`
	MaxHP                int `json:"max_hp"`
	MaxMP                int `json:"max_mp"`
	MaxSD                int `json:"max_sd"`
	MaxAG                int `json:"max_ag"`
}

func (msg *MsgMasterDataReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MasterLevel))
	binary.Write(&bw, binary.BigEndian, uint64(msg.MasterExperience))
	binary.Write(&bw, binary.BigEndian, uint64(msg.MasterNextExperience))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MasterPoint))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxHP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxMP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxSD))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxAG))
	return bw.Bytes(), nil
}

type MsgMasterLevelUpReply struct {
	MasterLevel         int
	MasterPointPerLevel int
	MasterPoint         int
	MaxMasterLevel      int
	MaxHP               int
	MaxMP               int
	MaxSD               int
	MaxAG               int
}

func (msg *MsgMasterLevelUpReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MasterLevel))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MasterPointPerLevel))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MasterPoint))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxMasterLevel))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxHP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxMP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxSD))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MaxAG))
	return bw.Bytes(), nil
}

type MsgLearnMasterSkill struct {
	SkillIndex int
}

func (msg *MsgLearnMasterSkill) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)
	var SkillIndex uint32
	err := binary.Read(br, binary.LittleEndian, &SkillIndex)
	if err != nil {
		return err
	}
	msg.SkillIndex = int(SkillIndex)
	return nil
}

type MsgMasterSkill struct {
	MasterSkillUIIndex   int     `json:"master_skill_ui_index"`
	MasterSkillLevel     int     `json:"master_skill_level"`
	MasterSkillCurValue  float32 `json:"master_skill_cur_value"`
	MasterSkillNextValue float32 `json:"master_skill_next_value"`
}

type MsgLearnMasterSkillReply struct {
	Result           int
	MasterPoint      int
	MasterSkillIndex int
	MsgMasterSkill
}

func (msg *MsgLearnMasterSkillReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.LittleEndian, uint16(msg.Result))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.MasterPoint))
	binary.Write(&bw, binary.LittleEndian, uint32(msg.MasterSkillUIIndex))
	binary.Write(&bw, binary.LittleEndian, uint32(msg.MasterSkillIndex))
	binary.Write(&bw, binary.LittleEndian, uint32(msg.MasterSkillLevel))
	binary.Write(&bw, binary.LittleEndian, math.Float32bits(msg.MasterSkillCurValue))
	binary.Write(&bw, binary.LittleEndian, math.Float32bits(msg.MasterSkillNextValue))
	return bw.Bytes(), nil
}

type MsgMasterSkillListReply struct {
	Skills []*MsgMasterSkill `json:"skills"`
}

func (msg *MsgMasterSkillListReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	bw.Write([]byte{0, 0, 0}) // padding
	binary.Write(&bw, binary.LittleEndian, uint32(len(msg.Skills)))
	for _, v := range msg.Skills {
		bw.WriteByte(byte(v.MasterSkillUIIndex))
		bw.WriteByte(byte(v.MasterSkillLevel))
		bw.Write([]byte{0, 0}) // padding
		binary.Write(&bw, binary.LittleEndian, math.Float32bits(v.MasterSkillCurValue))
		binary.Write(&bw, binary.LittleEndian, math.Float32bits(v.MasterSkillNextValue))
		binary.Write(&bw, binary.LittleEndian, uint32(0)) // unknown field
	}
	return bw.Bytes(), nil
}

// pack(1)
type MsgAttackEffectReply struct {
	Target       int
	HP           int
	MaxHP        int
	Level        int
	IceEffect    int
	PoisonEffect int
}

func (msg *MsgAttackEffectReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.LittleEndian, uint16(msg.Target))
	binary.Write(&bw, binary.LittleEndian, uint32(msg.HP))
	binary.Write(&bw, binary.LittleEndian, uint32(msg.MaxHP))
	binary.Write(&bw, binary.LittleEndian, uint16(msg.Level))
	bw.WriteByte(byte(msg.IceEffect))
	bw.WriteByte(byte(msg.PoisonEffect))
	return bw.Bytes(), nil
}

type MsgResetCharacterReply struct {
	Reset string `json:"reset"`
}

func (msg *MsgResetCharacterReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer

	// reset
	bw.WriteString(msg.Reset)

	return bw.Bytes(), nil
}

// pack(1)
type MsgResetGameReply struct {
}

func (msg *MsgResetGameReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer
	binary.Write(&bw, binary.LittleEndian, uint16(0))
	return bw.Bytes(), nil
}

type MsgKeepLive struct {
	TickCount   int `json:"tick_count"`
	AttackSpeed int `json:"attack_speed"`
	MagicSpeed  int `json:"magic_speed"`
}

func (msg *MsgKeepLive) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// time
	var tickCount uint32
	if err := binary.Read(br, binary.LittleEndian, &tickCount); err != nil {
		return err
	}
	msg.TickCount = int(tickCount)

	// attack speed
	var attackSpeed uint16
	if err := binary.Read(br, binary.LittleEndian, &attackSpeed); err != nil {
		return err
	}
	msg.AttackSpeed = int(attackSpeed)

	// magic speed
	var magicSpeed uint16
	if err := binary.Read(br, binary.LittleEndian, &magicSpeed); err != nil {
		return err
	}
	msg.MagicSpeed = int(magicSpeed)
	return nil
}

type MsgTest struct{}

func (msg *MsgTest) Marshal() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte(0x01)
	return buf.Bytes(), nil
}

func (msg *MsgTest) Unmarshal([]byte) error {
	return nil
}
