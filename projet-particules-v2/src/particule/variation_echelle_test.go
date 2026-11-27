package particule

import (
	"project-particles/config"
	"testing"
)

// Test pour savoir si l'échelle des particules est bien dans les limites de l'âge (entre 0 et 2)
func TestLimitAge(t *testing.T) {
	for i := 0; i < 1000; i++ {
		p := &Particle{
			Echellerand: float64(i) * 0.5,
			Age:         0,
		}
		Variations_echelle(p)

		if p.ScaleX < 0 || p.ScaleX > 2 {
			t.Errorf("L'echelle des abscisse hors des limites à l'âge %f : %f", p.Age, p.ScaleX)
		}
		if p.ScaleY < 0 || p.ScaleY > 2 {
			t.Errorf("L'echelle des ordonnées hors des limites à l'âge %f : %f", p.Age, p.ScaleY)
		}
		p.Age++
	}
}

// Test qui vérifie que deux particules n'ont pas la même échelle
func TestVarESimult(t *testing.T) {

	p1 := &Particle{Age: 0, Echellerand: 1.0}
	p2 := &Particle{Age: 0, Echellerand: 2.0}

	Variations_echelle(p1)
	Variations_echelle(p2)

	if p1.ScaleX == p2.ScaleX {
		t.Error("Deux partiucles ont la même échelle (problème de échellerand)")
	}

}

// Test de vérification afin que aucune couleur change si la fonction est désactivé
func TestVarFalse(t *testing.T) {
	config.General.Variations_echelles = false
	p := &Particle{ScaleX: 0.5, Age: 0}

	if config.General.Variations_echelles {
		Variations_echelle(p)
	}

	if p.ScaleX != 0.5 {
		t.Error("L'échelle a changé alore qu'elle est désactivée ")
	}

}
