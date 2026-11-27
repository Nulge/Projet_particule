package particule

import (
	"math"
)

func Variations_couleur(p *Particle) {
	Speed := 0.05 //on initialise la vitessse de changement de variation de couleur

	Shift := float64(p.Age)*Speed + p.Colorand
	//Cette variable permet d'invididualiser la variation pour chaque particule
	p.ColorBlue = (math.Sin(Shift) + 1) / 2    //Permet de faire varier la couleur entre 0 et 1 (grâce à Sinus)
	p.ColorGreen = (math.Sin(Shift+2) + 1) / 2 // décalage de 2 en 2 afin qu'elle change de couleur individuellement
	p.ColorRed = (math.Sin(Shift+4) + 1) / 2

}
