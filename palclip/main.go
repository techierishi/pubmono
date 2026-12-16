package main

import (
	"context"
	_ "embed"

	"palclip/internal/ui"
	"palclip/pkg/clipm"
	"palclip/pkg/config"

	"gioui.org/app"
)

//go:embed appicon.png
var appIconPNG []byte

func main() {
	cfg := config.GetInstance()

	ctx, cancel := context.WithCancel(context.Background())
	go clipm.Record(ctx)

	application := ui.NewApp(cfg, appIconPNG, cancel)
	application.StartBackground()
	application.ShowWindow()

	app.Main()
}
