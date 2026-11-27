package particule

func Graviter(p *Particle) {
	p.VitesseY = p.VitesseY + (9.806*(1+p.Age*(1.0/60.0)*0.01))*(1.0/60.0)
	p.PositionY = p.PositionY + p.VitesseY
	p.PositionX = p.PositionX + p.VitesseX

	// Purement esthétique
	p.ColorBlue = 200.0
	p.ColorGreen = 0.0
	p.ColorRed = 0.0
	p.ScaleX = 0.1
	p.ScaleY = 3.0
}
