// @title TaskFlow API
// @description API for creating, listing, retrieving, updating, and deleting tasks.
package main

import (
	laravel "go.laravel.com"

	"app/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
