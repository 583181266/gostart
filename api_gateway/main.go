package main

import (
	"context"
	"gostart/kitex_gen/bot"
	botService "gostart/kitex_gen/bot/botcallbackservice"
	"log"
	"net/http"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/client/callopt"
)

var (
	cli botService.Client
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			log.Println("Recovered in Handler", r)
		}
	}()
	c, err := botService.NewClient("com.yisuo.bot", client.WithHostPorts("0.0.0.0:8890"))
	if err != nil {
		log.Fatal(err)
	}
	cli = c

	hz := server.New(server.WithHostPorts("192.227.184.117:8888"))

	hz.POST("/api/callback", Handler)
	hz.GET("/ping", func(ctx context.Context, c *app.RequestContext) {
		c.JSON(consts.StatusOK, utils.H{"message": "pong"})
	})

	if err := hz.Run(); err != nil {
		log.Fatal(err)
	}
}

func Handler(ctx context.Context, c *app.RequestContext) {
	defer func() {
		if r := recover(); r != nil {
			log.Println("Recovered in Handler", r)
		}
	}()
	req := bot.NewBotCallBackRequest()
	err := c.BindAndValidate(req)
	if err != nil {
		c.JSON(http.StatusOK, utils.H{
			"message": err.Error(),
			"code":    http.StatusBadRequest,
		})
		return
	}

	resp, err := cli.CallBack(context.Background(), req, callopt.WithRPCTimeout(3*time.Second))
	if err != nil {
		log.Fatal(err)
	}

	c.JSON(200, resp)
}
