package main

import "github.com/collamen/bililive-monitor/internal/client"

func main() {
	cli := client.NewClient("12345", client.WithCookie("your_cookie_here"), client.WithHost("127.0.0.1:8080"))

	cli.Start()
	defer cli.Stop()

	select {}
}
