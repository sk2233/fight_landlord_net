package common

import (
	"encoding/binary"
	"encoding/json"
	"io"
)

const (
	TypeStartGame = iota + 1
	TypeGrabLandlord
	TypeSetLandlord
	TypeSetCardState
	TypePlayCard
	TypeReset
	TypeStartMatch
	TypeCheckout
	TypeExitMain
)

type SetCardState struct {
	State         int
	MaxCards      []*Card
	PreCardCount  int
	NextCardCount int
}

type SetLandlord struct {
	IsLandlord    bool
	LandlordCards []*Card
}

type Cmd struct {
	Type int
	Data string
}

func (c *Cmd) Unmarshal(data any) {
	err := json.Unmarshal([]byte(c.Data), data)
	HandleErr(err)
}

func WriteCmd(writer io.Writer, type0 int, data any) {
	bs, err := json.Marshal(data)
	HandleErr(err)
	cmd := &Cmd{Type: type0, Data: string(bs)}
	bs, err = json.Marshal(cmd)
	HandleErr(err)

	tmp := make([]byte, 2) // 防止粘包
	binary.LittleEndian.PutUint16(tmp, uint16(len(bs)))

	tmp = append(tmp, bs...)
	_, err = writer.Write(tmp)
	HandleErr(err)
}

func ReadCmd(reader io.Reader) *Cmd {
	bs := make([]byte, 2) // 防止粘包
	_, err := io.ReadFull(reader, bs)
	HandleErr(err)
	count := binary.LittleEndian.Uint16(bs)

	bs = make([]byte, count)
	_, err = io.ReadFull(reader, bs)
	HandleErr(err)

	cmd := &Cmd{}
	err = json.Unmarshal(bs, cmd)
	HandleErr(err)
	return cmd
}
