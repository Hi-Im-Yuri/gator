package main

import (
	"fmt"

	"github.com/Hi-Im-Yuri/gator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		panic(err)
	}
	err = cfg.SetUser("justin")
	if err != nil {
		panic(err)
	}
	updated_cfg, err := config.Read()
	if err != nil {
		panic(err)
	}
	fmt.Printf("user: %s, database: %s\n", updated_cfg.CurrentUserName, updated_cfg.DBURL)
}
