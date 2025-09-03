package cmd

import "project-app-inventaris-cli-aditff/handler"

var categoryHandler *handler.CategoryHandler
var itemHandler *handler.ItemHandler

func RegisterHandlers(kh *handler.CategoryHandler, bh *handler.ItemHandler) {
	categoryHandler = kh
	itemHandler = bh
}
