package particule

import (
	"project-particles/config"
	"testing"
)

// Test pour savoir si la couleur des particules est bien dans les limites de l'âge (entre 0 et 1)
func TestColorinter(t *testing.T) {
	for i := 0; i < 1000; i++ {
		p := &Particle{
			Colorand: float64(i) * 0.5,
			Age:      0,
		}
		Variations_couleur(p)

		if p.ColorRed < 0 || p.ColorRed > 1 {
			t.Errorf("Rouge hors des limites à l'âge %f : %f", p.Age, p.ColorRed)
		}
		if p.ColorGreen < 0 || p.ColorGreen > 1 {
			t.Errorf("Vert hors des limites à l'âge %f : %f", p.Age, p.ColorGreen)
		}
		if p.ColorBlue < 0 || p.ColorBlue > 1 {
			t.Errorf("Rouge hors des limites à l'âge %f : %f", p.Age, p.ColorBlue)
		}
		p.Age++
	}

}

// Test qui vérifie que deux particules n'ont pas la même couleur
func TestVarCSimult(t *testing.T) {

	p1 := &Particle{Age: 0, Colorand: 1.0}
	p2 := &Particle{Age: 0, Colorand: 2.0}

	Variations_couleur(p1)
	Variations_couleur(p2)

	if p1.ColorRed == p2.ColorRed {
		t.Error("Deux partiucles ont la même couleur (problème de colorand)")
	}

}

// Test de vérification afin que aucune couleur change si la fonction est désactivé
func TestVarFalseC(t *testing.T) {
	config.General.Variations_couleurs = false
	p := &Particle{ColorRed: 0.5, Age: 0}

	if config.General.Variations_couleurs {
		Variations_couleur(p)
	}

	if p.ColorRed != 0.5 {
		t.Error("Les couleurs ont changé alore qu'elles sont désactivées ")
	}

}
