package biz

import (
	"context"
	"fmt"
	"grmicro/app/micro/message/internal/repo"

	"github.com/go-kratos/kratos/v2/log"

	configV1 "grmicro/pkg/pb/config/v1"

	jpushclient "github.com/ylywyn/jpush-api-go-client"
)

type Message struct {
	app  *configV1.App
	repo repo.IMessage
	log  *log.Helper
}

func NewMessage(app *configV1.App, repo repo.IMessage, logger log.Logger) *Message {
	msgbiz := &Message{app: app, repo: repo, log: log.NewHelper(logger)}

	// go msgbiz.runJob()

	return msgbiz
}

func (b *Message) AppPush(ctx context.Context, user string, title string, content string) error {
	apush, err := b.repo.CreateAppPush(ctx, user, title, content)
	if err != nil {
		return fmt.Errorf("repo.CreateAppPush error: %w", err)
	}

	// Platform
	var pf jpushclient.Platform
	pf.Add(jpushclient.ANDROID)
	// pf.Add(jpushclient.IOS)
	// pf.Add(jpushclient.WINPHONE)
	// pf.All()

	// Audience
	var ad jpushclient.Audience
	// s := []string{"1", "2", "3"}
	// ad.SetTag(s)
	ad.SetAlias([]string{user})
	// ad.SetID([]string{user})
	//ad.All()

	// Notice
	var notice jpushclient.Notice
	notice.SetAlert(content)
	notice.SetAndroidNotice(&jpushclient.AndroidNotice{Alert: content, Title: title})
	notice.SetIOSNotice(&jpushclient.IOSNotice{Alert: content})
	notice.SetWinPhoneNotice(&jpushclient.WinPhoneNotice{Alert: content, Title: title})

	var msg jpushclient.Message
	msg.Title = title
	msg.Content = content

	payload := jpushclient.NewPushPayLoad()
	payload.SetPlatform(&pf)
	payload.SetAudience(&ad)
	payload.SetMessage(&msg)
	payload.SetNotice(&notice)

	bytes, _ := payload.ToBytes()

	// push
	c := jpushclient.NewPushClient(b.app.Jpush.MasterSecret, b.app.Jpush.AppKey)
	str, err := c.Send(bytes)
	if err != nil {
		if err1 := b.repo.UpdateAppPushFailed(ctx, apush.ID, err.Error()); err1 != nil {
			b.log.Errorf("repo.UpdateAppPushFailed error: %w", err1)
		}
		return fmt.Errorf("send error: %w", err)
	}

	if err1 := b.repo.UpdateAppPushSuccess(ctx, apush.ID, str); err1 != nil {
		b.log.Errorf("repo.UpdateAppPushSuccess error: %w", err1)
	}
	return nil
}
