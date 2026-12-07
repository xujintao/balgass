package model

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/xujintao/balgass/src/utils"
)

type MsgConnectReply struct {
	Result int
}

func (msg *MsgConnectReply) Marshal() ([]byte, error) {
	return []byte{1}, nil
}

type Version struct {
	Major int
	Minor int
	Patch int
}

type AutoUpdateConfig struct {
	Ver         Version
	VerStr      string
	HostURL     string
	FTPPort     int
	FTPLogin    string
	FTPPasswd   string
	VersionFile string
}

type MsgCheckVersion struct {
	Version
}

func (msg *MsgCheckVersion) Unmarshal(buf []byte) error {
	br := bytes.NewReader(buf)

	// major
	major, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Major = int(major)

	// minor
	minor, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Minor = int(minor)

	patch, err := br.ReadByte()
	if err != nil {
		return err
	}
	msg.Patch = int(patch)

	return nil
}

type MsgCheckVersionSuccess struct {
	Result bool
}

func (msg *MsgCheckVersionSuccess) Marshal() ([]byte, error) {
	return []byte{1}, nil
}

type MsgCheckVersionFailed struct {
	*AutoUpdateConfig
}

func (msg *MsgCheckVersionFailed) Marshal() ([]byte, error) {
	bw := new(bytes.Buffer)

	// Ver
	if err := bw.WriteByte(byte(msg.Ver.Major)); err != nil {
		return nil, err
	}
	if err := bw.WriteByte(byte(msg.Ver.Minor)); err != nil {
		return nil, err
	}
	if err := bw.WriteByte(byte(msg.Ver.Patch)); err != nil {
		return nil, err
	}

	// host
	var host [100]byte
	copy(host[:], msg.HostURL)
	if _, err := bw.Write(utils.Xor(host[:])); err != nil {
		return nil, err
	}

	// port
	if err := binary.Write(bw, binary.LittleEndian, uint16(msg.FTPPort)); err != nil {
		return nil, err
	}

	// login
	var login [20]byte
	copy(login[:], msg.FTPLogin)
	if _, err := bw.Write(utils.Xor(login[:])); err != nil {
		return nil, err
	}

	// passwd
	var passwd [20]byte
	copy(passwd[:], msg.FTPPasswd)
	if _, err := bw.Write(utils.Xor(passwd[:])); err != nil {
		return nil, err
	}

	// file
	var file [20]byte
	copy(file[:], msg.VersionFile)
	if _, err := bw.Write(utils.Xor(file[:])); err != nil {
		return nil, err
	}

	return bw.Bytes(), nil
}

type ServerState struct {
	Code    int    `json:"code"`
	Name    string `json:"name"`
	Percent int    `json:"percent"`
	Type_   int    `json:"type"`
}

type ServerStateSlice []*ServerState

func (s ServerStateSlice) Len() int {
	return len(s)
}

func (s ServerStateSlice) Less(i, j int) bool {
	return s[i].Code < s[j].Code
}

func (s ServerStateSlice) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

type ServerConfig struct {
	Code    int    `json:"code"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
	Visible bool   `json:"-"`
	Name    string `json:"name"`
}

type MsgRegister struct {
	ServerState
	Config ServerConfig
}

func (msg *MsgRegister) Unmarshal(buf []byte) error {
	if len(buf) < 25 || buf[0] != 0 {
		return fmt.Errorf("invalid server registration length or prefix")
	}
	nameLen := int(buf[24])
	if nameLen == 0 || nameLen > 64 || len(buf) != 25+nameLen {
		return fmt.Errorf("invalid server name length")
	}
	code := int(binary.LittleEndian.Uint16(buf[1:3]))
	host := strings.TrimRight(string(buf[5:21]), "\x00")
	if !utils.ValidAddress(host) {
		return fmt.Errorf("invalid server host")
	}
	port := int(binary.LittleEndian.Uint16(buf[21:23]))
	if port == 0 || buf[23] > 1 || !utf8.Valid(buf[25:]) || strings.TrimSpace(string(buf[25:])) == "" {
		return fmt.Errorf("invalid server port, visibility or name")
	}
	name := string(buf[25:])
	msg.ServerState = ServerState{Code: code, Name: name, Percent: int(buf[3]), Type_: int(buf[4])}
	msg.Config = ServerConfig{Code: code, Host: host, Port: port, Visible: buf[23] == 1, Name: name}
	if msg.Percent > 100 {
		return fmt.Errorf("invalid server load")
	}
	return nil
}

type MsgUnregister struct {
	Code int
}

type MsgGetServerList struct {
}

func (msg *MsgGetServerList) Unmarshal(buf []byte) error {
	return nil
}

type MsgGetServerListReply struct {
	ServerList []*ServerState `json:"server_list"`
}

func (msg *MsgGetServerListReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer

	// array len
	binary.Write(&bw, binary.BigEndian, uint16(len(msg.ServerList)))

	// array elements
	for _, s := range msg.ServerList {
		if err := binary.Write(&bw, binary.LittleEndian, uint16(s.Code)); err != nil {
			return nil, err
		}
		if err := bw.WriteByte(byte(s.Percent)); err != nil {
			return nil, err
		}
		if err := bw.WriteByte(byte(s.Type_)); err != nil {
			return nil, err
		}
	}

	return bw.Bytes(), nil
}

type MsgGetServer struct {
	Code int `json:"code"`
}

func (msg *MsgGetServer) Unmarshal(buf []byte) error {
	bw := bytes.NewReader(buf)

	var code uint16
	if err := binary.Read(bw, binary.LittleEndian, &code); err != nil {
		return err
	}
	msg.Code = int(code)
	return nil
}

type MsgGetServerReply struct {
	Server ServerConfig `json:"server"`
}

func (msg *MsgGetServerReply) Marshal() ([]byte, error) {
	var bw bytes.Buffer

	// host
	var host [16]byte
	copy(host[:], msg.Server.Host)
	if _, err := bw.Write(host[:]); err != nil {
		return nil, err
	}

	//  port
	if err := binary.Write(&bw, binary.LittleEndian, uint16(msg.Server.Port)); err != nil {
		return nil, err
	}

	return bw.Bytes(), nil
}
