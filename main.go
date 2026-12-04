package main

import (
	laravel "go.laravel.com"

	"kasir/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
