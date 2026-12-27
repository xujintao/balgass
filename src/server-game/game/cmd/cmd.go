package cmd

import (
	"strings"

	"github.com/xujintao/balgass/src/server-game/game/bot"
	"github.com/xujintao/balgass/src/server-game/game/fixture"
	"github.com/xujintao/balgass/src/server-game/game/model"
	"github.com/xujintao/balgass/src/server-game/game/object"
	"github.com/xujintao/balgass/src/server-game/game/ticket"
)

var Command command

type command struct{}

func (*command) AddBot(msg *model.MsgAddBot) (any, error) {
	return bot.BotManager.AddBot(msg)
}

func (*command) DeleteBot(msg *model.MsgDeleteBot) (any, error) {
	return bot.BotManager.DeleteBot(msg)
}

func (*command) DeleteAllBots(msg any) (any, error) {
	bot.BotManager.DeleteAllBots()
	return nil, nil
}

func (*command) StartFixture(msg any) (any, error) {
	return nil, fixture.Fixture.Start()
}

func (*command) OfflineAllObjects(msg any) (any, error) {
	object.ObjectManager.OfflineAllObjects()
	return nil, nil
}

func (*command) GetOnlineObjectsNumber(msg any) (*model.MsgGetOnlineObjectNumberReply, error) {
	return object.ObjectManager.GetOnlineObjectsNumber(), nil
}

// func (*command) GetObjectsByMapNumber(msg *model.MsgSubscribeMap) (*model.MsgSubscribeMapReply, error) {
// 	number := msg.Number
// 	pots := object.ObjectManager.GetObjectsByMapNumber(number)
// 	return &model.MsgSubscribeMapReply{
// 		Name: "object",
// 		Data: pots,
// 	}, nil
// }

func (*command) CreateAccount(msg *model.Account) (any, error) {
	if err := model.DB.CreateAccount(msg); err != nil {
		return nil, err
	}
	return struct {
		ID        int    `json:"id"`
		Name      string `json:"name"`
		UserEmail string `json:"user_email"`
	}{ID: msg.ID, Name: msg.Name, UserEmail: msg.UserEmail}, nil
}

func (*command) GetAccountList(msg *model.Account) ([]*model.Account, error) {
	return model.DB.GetAccountList(msg.UserEmail)
}

func (*command) IssueLoginTicket(msg *model.MsgIssueLoginTicket) (*model.MsgIssueLoginTicketReply, error) {
	if msg == nil {
		return nil, model.ErrInvalidAccountInput
	}
	email := strings.TrimSpace(msg.UserEmail)
	if msg.AccountID <= 0 || email == "" {
		return nil, model.ErrInvalidAccountInput
	}
	account, err := model.DB.GetAccountByID(msg.AccountID)
	if err != nil {
		return nil, err
	}
	if account.UserEmail != email {
		return nil, model.ErrAccountForbidden
	}
	token, expiresIn, err := ticket.Store.Issue(account.ID)
	if err != nil {
		return nil, err
	}
	return &model.MsgIssueLoginTicketReply{
		Ticket:    token,
		ExpiresIn: expiresIn,
		AccountID: account.ID,
	}, nil
}

func (*command) DeleteAccount(msg *model.Account) (any, error) {
	err := model.DB.DeleteAccount(msg.ID)
	return nil, err
}
