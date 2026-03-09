package game

type Player struct {
	ModPlayer *ModPlayer
	ModIcon   *ModIcon
	ModCard   *ModCard
}

func NewTestPlayer() *Player {
	player := new(Player)
	player.ModPlayer = new(ModPlayer)
	player.ModIcon = new(ModIcon)
	player.ModCard = new(ModCard)

	// ***************
	player.ModPlayer.Icon = 0
	return player
}

func (this *Player) RecvSetIcon(iconId int) {
	this.ModPlayer.SetIcon(iconId, this)
}

func (this *Player) RecvSetCard(cardId int) {

	this.ModPlayer.SetCard(cardId, this)

}
