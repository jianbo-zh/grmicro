package biz

type PublishEventMessageParam struct {
	Source    string
	EventId   string
	MessageId string
	Params    string
}

type SubscribeMessageParam struct {
	UserType  string
	UserId    int32
	OpenId    string
	MessageId string
}

type UnsubscribeMessageParam struct {
	UserType  string
	UserId    int32
	MessageId string
}
