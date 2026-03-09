package game

import "fmt"

type ModPlayer struct {
	UserId         int
	Icon           int
	Card           int
	Name           string
	Sign           string
	PlayerLevel    int
	PlayerExp      int
	WorldLevel     int
	WorldLevelCool int64
	Birthday       int
	ShowTeam       []int
	ShowCard       []int

	// 看不见的字段
	IsProhibit int
	IsGM       int
}

func (this *ModPlayer) SetIcon(iconId int, player *Player) {

	if !player.ModIcon.IsHasIcon(iconId) {
		// 通知客户端操作非法
		return
	}

	player.ModPlayer.Icon = iconId

	fmt.Println("当前图标：", player.ModPlayer.Icon)

}

func (this *ModPlayer) SetCard(cardId int, player *Player) {

	if !player.ModCard.IsHasCard(cardId) {
		// 通知客户端操作非法
		return
	}

	player.ModPlayer.Card = cardId

	fmt.Println("当前名片：", player.ModPlayer.Card)

}
