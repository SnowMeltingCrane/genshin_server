package main

import (
	"fmt"
	"genshin_server/server/src/game"
)

func main() {

	fmt.Println("数据测试-----start\n")

	player := game.NewTestPlayer()
	player.RecvSetIcon(1)
	player.RecvSetIcon(2)
	player.RecvSetIcon(3)
	player.RecvSetIcon(4)
	player.RecvSetIcon(5)
	fmt.Println("---------")
	player.RecvSetCard(1)
	player.RecvSetCard(2)
	player.RecvSetCard(3)
	player.RecvSetCard(4)
}
