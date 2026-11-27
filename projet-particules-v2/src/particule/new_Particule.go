package particule

import (
	"math/rand"
	"project-particles/config"
)

//crée un nouvelle particule aléatoire

func New_Particule() *Particle {

	if config.General.RandomSpawn {
		return &Particle{
			PositionX: rand.Float64()*float64(config.General.WindowSizeX) - config.General.Dx,
			PositionY: rand.Float64()*float64(config.General.WindowSizeY) - config.General.Dy,
			ScaleX:    1, ScaleY: 1,
			ColorRed: rand.Float64(), ColorGreen: rand.Float64(), ColorBlue: rand.Float64(),
			Opacity:     1,
			VitesseX:    rand.Float64()*2 - 1,
			VitesseY:    rand.Float64()*2 - 1,
			Age:         0,
			Colorand:    rand.Float64() * 100,
			Echellerand: rand.Float64() * 100,
		}
	} else {
		return &Particle{
			PositionX: float64(config.General.SpawnX),
			PositionY: float64(config.General.SpawnY),
			ScaleX:    1, ScaleY: 1,
			ColorRed: rand.Float64(), ColorGreen: rand.Float64(), ColorBlue: rand.Float64(),
			Opacity:     1,
			VitesseX:    rand.Float64()*2 - 1,
			VitesseY:    rand.Float64()*2 - 1,
			Age:         0,
			Colorand:    rand.Float64() * 100,
			Echellerand: rand.Float64() * 100,
		}
	}

}
