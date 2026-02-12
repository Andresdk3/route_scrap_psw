package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/chromedp/chromedp"
)

func main() {

	edgePath := `C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(edgePath),
		chromedp.Flag("headless", false), // 🔥 cambiar a false si quieres ver el navegador
		chromedp.Flag("disable-gpu", false),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	var resultado string

	err := chromedp.Run(ctx,

    chromedp.Navigate("http://192.168.1.150"),

    chromedp.WaitVisible(`#userName`, chromedp.ByID),

    chromedp.Focus(`#userName`, chromedp.ByID),
    chromedp.SetValue(`#userName`, "", chromedp.ByID),
    chromedp.SendKeys(`#userName`, "TU_USUARIO", chromedp.ByID),

    chromedp.Focus(`#pcPassword`, chromedp.ByID),
    chromedp.SetValue(`#pcPassword`, "", chromedp.ByID),
    chromedp.SendKeys(`#pcPassword`, "TU_PASSWORD", chromedp.ByID),

    chromedp.Click(`#loginBtn`, chromedp.ByID),

    chromedp.Sleep(3*time.Second),
)


	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Contenido después del login:")
	fmt.Println(resultado)
}
