package system

import (
	"project-particles/config"
	"project-particles/particule"
	"testing"
)

// Test pour la fonction Update (On garde les "//" pour la documentation)

// On test si on a un système de particules vide
func TestEmptySystem(t *testing.T) {
	config.General.InitNumParticles = 0
	system := NewSystem()
	expected := 0

	system.Update()
	actual := system.Content.Len()

	if expected != actual {
		t.Fatal("Le système de particules n'est pas vide au lancement")
	}
}

// On test si les positions de toute les particules sont bien mise à jour en fonction de leur vitesse
func TestPositionUpdate(t *testing.T) {
	config.General.InitNumParticles = 2
	system := NewSystem()
	var lst_positionsX []float64
	var lst_positionsY []float64
	var lst_vitessesX []float64
	var lst_vitessesY []float64

	for i := system.Content.Front(); i != nil; i = i.Next() {
		p := i.Value.(*particule.Particle)
		lst_positionsX = append(lst_positionsX, p.PositionX)
		lst_positionsY = append(lst_positionsY, p.PositionY)
		lst_vitessesX = append(lst_vitessesX, p.VitesseX)
		lst_vitessesY = append(lst_vitessesY, p.VitesseY)
	}

	expectedX := []float64{lst_positionsX[0] + lst_vitessesX[0], lst_positionsX[1] + lst_vitessesX[1]}
	expectedY := []float64{lst_positionsY[0] + lst_vitessesY[0], lst_positionsY[1] + lst_vitessesY[1]}

	system.Update()

	actualX := []float64{}
	actualY := []float64{}

	for i := system.Content.Front(); i != nil; i = i.Next() {
		p := i.Value.(*particule.Particle)
		actualX = append(actualX, p.PositionX)
		actualY = append(actualY, p.PositionY)
	}

	delta := 0.0005

	val_pos_X := false
	val_pos_Y := false

	for i := 0; i < 2; i++ {
		if expectedX[i] <= actualX[i]-delta && expectedX[i] >= actualX[i]+delta {
			val_pos_X = true
		}
	}

	for i := 0; i < 2; i++ {
		if expectedY[i] <= actualY[i]-delta && expectedY[i] >= actualY[i]+delta {
			val_pos_Y = true
		}
	}

	for i := 0; i < 2; i++ {
		if val_pos_X || val_pos_Y {
			t.Fatal("La position des particules n'a pas été mise à jour correctement")
		}
	}
}

// On test si une nouvelle particule est bien ajoutée toutes les "SpawnRate" secondes
func TestSpawnRate(t *testing.T) {
	config.General.InitNumParticles = 1
	config.General.SpawnRate = 1
	system := NewSystem()
	expected := 2
	for i := 0; i <= 60; i++ {
		system.Update()
	}
	actual := system.Content.Len()

	if expected != actual {
		t.Fatal("Une nouvelle particule n'a pas été ajoutée après SpawnRate secondes")
	}
}

// On test si il n'y a pas de nouvelle particule crée avant les "SpawnRate" secondes
func TestNoSpawnBeforeRate(t *testing.T) {
	config.General.InitNumParticles = 1
	config.General.SpawnRate = 1
	system := NewSystem()
	expected := 1
	for i := 0; i < 60; i++ {
		system.Update()
	}
	actual := system.Content.Len()

	if expected != actual {
		t.Fatal("Une nouvelle particule a été ajoutée avant SpawnRate secondes")
	}
}
