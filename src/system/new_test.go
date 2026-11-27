package system

import (
	"project-particles/config"
	"project-particles/particule"
	"testing"
)

//Test pour la fonction NewSystem (On garde les "//" pour la documentation)

// On test si on a le bon nombre de particule au lancement du systeme si randomSpawn est vrai
func TestNoArgs_true(t *testing.T) {
	config.General.RandomSpawn = true
	system := NewSystem()

	expected := config.General.InitNumParticles
	actual := system.Content.Len()

	if expected != actual {
		t.Fatal("marche pas")
	}
}

// On test si on a le bon nombre de particule au lancement du systeme si randomSpawn est faux
func TestNoArgs_false(t *testing.T) {
	config.General.RandomSpawn = false
	system := NewSystem()

	expected := config.General.InitNumParticles
	actual := system.Content.Len()

	if expected != actual {
		t.Fatal("marche pas")
	}
}

// On test si les particules sont bien crées aux coordonnées définies par SpawnX et SpawnY dans le fichier de configuration lorsque randomSpawn est faux
func TestDef_False(t *testing.T) {
	config.General.RandomSpawn = false
	config.General.SpawnX = 400
	config.General.SpawnY = 400
	config.General.InitNumParticles = 1
	system := NewSystem()
	p := system.Content.Front().Value.(*particule.Particle)

	expectedX := float64(config.General.SpawnX)
	actualX := p.PositionX

	expectedY := float64(config.General.SpawnY)
	actualY := p.PositionY

	for expectedX != actualX {
		t.Errorf("PositionX incorrecte en mode fixe. Attendu: %f, Obtenu: %f", expectedX, actualX)
	}
	for expectedY != actualY {
		t.Errorf("PositionY incorrecte en mode fixe. Attendu: %f, Obtenu: %f", expectedY, actualY)
	}

}

// On test si les particules sont bien crées à une position aléatoire lorsque randomSpawn est vrai
func TestRandom_true(t *testing.T) {
	config.General.RandomSpawn = true
	config.General.WindowSizeX = 800
	config.General.WindowSizeY = 600
	config.General.InitNumParticles = 1

	system := NewSystem()
	p := system.Content.Front().Value.(*particule.Particle)

	minX := float64(0)
	MaxX := float64(config.General.WindowSizeX)
	minY := float64(0)
	MaxY := float64(config.General.WindowSizeY)

	actualX := p.PositionX
	actualY := p.PositionY
	for actualX < minX || actualX >= MaxX {
		t.Errorf("PositionX (%f) hors des bornes attendues [%f, %f[", actualX, minX, MaxX)
	}
	for actualY < minY || actualY >= MaxY {
		t.Errorf("PositionX (%f) hors des bornes attendues [%f, %f[", actualX, minX, MaxX)
	}

}
