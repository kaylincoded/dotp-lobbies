package main

import (
	laravel "go.laravel.com"

	"app/bootstrap"
	"app/steam"
)

func main() {
	steam.RunHelperIfRequested()
	laravel.Run(bootstrap.Options())
}
