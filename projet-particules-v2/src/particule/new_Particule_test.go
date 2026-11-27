package particule

import (
	"project-particles/config"
	"testing"
)

//Test pour la fonction New_particule (On garde les "//" pour la documentation)

// On test si on crée bien une nouvelle particule
func TestNewParticule(t *testing.T) {
	p := New_Particule()
	if p == nil {
		t.Fatal("La particule n'a pas été créée correctement")
	}
}

// On test si tous les paramètres de la particule sont bien initialisés
func TestParametersInitialization(t *testing.T) {
	p := New_Particule()
	if p.PositionX < 0 || p.PositionX > float64(config.General.WindowSizeX) {
		t.Fatal("PositionX non initialisée correctement")
	}
	if p.PositionY < 0 || p.PositionY > float64(config.General.WindowSizeY) {
		t.Fatal("PositionY non initialisée correctement")
	}
	if p.VitesseX < -1 || p.VitesseX > 1 {
		t.Fatal("VitesseX non initialisée correctement")
	}
	if p.VitesseY < -1 || p.VitesseY > 1 {
		t.Fatal("VitesseY non initialisée correctement")
	}
	if p.ColorRed < 0 || p.ColorRed > 1 {
		t.Fatal("ColorRed non initialisée correctement")
	}
	if p.ColorGreen < 0 || p.ColorGreen > 1 {
		t.Fatal("ColorGreen non initialisée correctement")
	}
	if p.ColorBlue < 0 || p.ColorBlue > 1 {
		t.Fatal("ColorBlue non initialisée correctement")
	}
	if p.Opacity != 1 {
		t.Fatal("Opacity non initialisée correctement")
	}
	if p.ScaleX != 1 || p.ScaleY != 1 {
		t.Fatal("Scale non initialisée correctement")
	}
}

// Si randomSpawn est vrai, la particule est créée à une position aléatoire
func TestCreate_True(t *testing.T) {
	config.General.RandomSpawn = true
	config.General.WindowSizeX = 800
	config.General.WindowSizeY = 600
	config.General.InitNumParticles = 1

	p := New_Particule()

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
	p2 := New_Particule()
	actualX2 := p2.PositionX
	actualY2 := p2.PositionY
	for actualX == actualX2 && actualY == actualY2 {
		t.Logf("Avertissment: Deux particules générés sur la même position (%f, %f), peut devenir un problème si il y en a beaoucp de généré,", actualX, actualY)
	}

}

// Si randomSpawn est false, la particule est créée aux coordonnées définies par SpawnX et SpawnY dans le fichier de configuration
func TestDef_False(t *testing.T) {
	config.General.RandomSpawn = false
	config.General.SpawnX = 400
	config.General.SpawnY = 400
	config.General.InitNumParticles = 1
	p := New_Particule()

	expectedX := float64(config.General.SpawnX)
	actualX := p.PositionX

	expectedY := float64(config.General.SpawnY)
	actualY := p.PositionY
	for expectedX != actualX {
		t.Errorf("Position impossible avec un random faux, Attendus: %f Obtenu: %f", expectedX, actualX)
	}
	for expectedY != actualY {
		t.Errorf("Position impossible avec un random faux, Attendus: %f Obtenu: %f", expectedY, actualY)
	}

}
