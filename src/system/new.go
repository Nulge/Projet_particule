package system

import (
	"container/list"
	"project-particles/config"
	"project-particles/particule"
)

// NewSystem est une fonction qui initialise un système de particules et le
// retourne à la fonction principale du projet, qui se chargera de l'afficher.
// C'est à vous de développer cette fonction.
// Dans sa version actuelle, cette fonction affiche une particule blanche au
// centre de l'écran.
//

func NewSystem() System {
	l := list.New()

	for i := 0; i < config.General.InitNumParticles; i++ {
		p := particule.New_Particule()
		l.PushFront(p)
	}
	return System{Content: l}
}
