package particule

// Particle définit une particule.
// Elle possède une position, une rotation, une taille, une couleur, et une
// opacité. Vous ajouterez certainement d'autres caractéristiques aux particules
// durant le projet.

// Ajout des vitesses sur les axes X et Y

type Particle struct {
	PositionX, PositionY            float64
	Rotation                        float64
	ScaleX, ScaleY                  float64
	ColorRed, ColorGreen, ColorBlue float64
	Opacity                         float64
	VitesseX, VitesseY              float64
	Age                             float64
	Colorand                        float64
	Echellerand                     float64
}
