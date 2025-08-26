package main

import (
	"github.com/gotk3/gotk3/gtk"
	"log"
	"os"
)

func main() {

	gtk.Init(&os.Args)
	builder, err := gtk.BuilderNew()
	if err != nil {
		log.Fatal("无法创建 Builder:", err)
	}
	err1 := builder.AddFromFile("/Users/xh/workspaces/goland/first_go/src/UI1.glade")
	if err1 != nil {
		log.Fatal("无法加载 Glgade 文件:", err)
	}

	win1, err := builder.GetObject("win1")
	if err != nil {
		log.Fatal("无法获取窗口对象:", err)
	}
	win := win1.(*gtk.Window)
	win.Connect("destroy", gtk.MainQuit)
	win.ShowAll()
	gtk.Main()
}
