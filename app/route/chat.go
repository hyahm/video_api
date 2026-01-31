package route

import (
	"api/app/handle/chat"
	"api/app/module"
	"api/model"

	"github.com/hyahm/xmux"
)

// 规则页面
func ChatRouter() *xmux.RouteGroup {
	chatRouter := xmux.NewRouteGroup()
	// websocket 连接
	chatRouter.Get("/chat/post", chat.WS).DelModule(module.CheckToken)
	chatRouter.Post("/message/send", chat.Message).BindJson(model.Message{})
	chatRouter.Post("/message/get", chat.GetMessage).BindJson(chat.ChatsId{})
	chatRouter.Post("/chats/get", chat.GetChats)
	// 规则列表页面
	return chatRouter
}
