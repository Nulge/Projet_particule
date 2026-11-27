package particule

import (
	"math"
)

func Variations_echelle(p *Particle) {
	Speed := 0.05

	Shift := float64(p.Age)*Speed + p.Echellerand
	Valeurechelle := ((math.Sin(Shift) + 1) / 2) * 2
	//permet de faire varier la taille entre 0 et 2 (pour qu'elle soit plus petite et plus grosse)

	p.ScaleX = Valeurechelle
	p.ScaleY = Valeurechelle

}
