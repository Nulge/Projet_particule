package particule 

import (
	
)

// modifie la position en vontion de la VitesseX et la vitesseY

func Update_position(p *Particle) {
	p.PositionX = p.PositionX + p.VitesseX
	p.PositionY = p.PositionY + p.VitesseY

}
