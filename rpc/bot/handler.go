package main

import (
	"context"
	bot "gostart/kitex_gen/bot"
)

// BotCallBackServiceImpl implements the last service interface defined in the IDL.
type BotCallBackServiceImpl struct{}

// CallBack implements the BotCallBackServiceImpl interface.
func (s *BotCallBackServiceImpl) CallBack(ctx context.Context, req *bot.BotCallBackRequest) (resp *bot.BotCallBackResponse, err error) {
	// TODO: Your code here...
	resp = &bot.BotCallBackResponse{
		Challenge: req.Challenge,
	}
	return
}
