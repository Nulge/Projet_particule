package particule

import "testing"

//Test pour la fonction UpdatePosition (On garde les "//" pour la documentation)

// particule ne bouge pas (VitesseX est égale a 0 et VitesseY est égale a 0)
func TestNoMovement(t *testing.T) {
	p := &Particle{
		PositionX: 10,
		PositionY: 15,
		VitesseX:  0,
		VitesseY:  0,
	}
	expectedX := p.PositionX
	expectedY := p.PositionY
	Update_position(p)
	actualX := p.PositionX
	actualY := p.PositionY
	if expectedX != actualX || expectedY != actualY {
		t.Fatal("La particule a bougé alors qu'elle ne devait pas")
	}
}

// particule bouge (VitesseX est positif et VitesseY est positif)
func TestPositiveMovement(t *testing.T) {
	p := &Particle{
		PositionX: 5,
		PositionY: 7,
		VitesseX:  3,
		VitesseY:  4,
	}
	expectedX := p.PositionX + p.VitesseX
	expectedY := p.PositionY + p.VitesseY
	Update_position(p)
	actualX := p.PositionX
	actualY := p.PositionY
	if expectedX != actualX || expectedY != actualY {
		t.Fatal("La particule n'a pas bougé correctement")
	}
}

// particule bouge (VitesseX est négatif et VitesseY est négatif)
func TestNegativeMovement(t *testing.T) {
	p := &Particle{
		PositionX: 20,
		PositionY: 25,
		VitesseX:  -2,
		VitesseY:  -3,
	}
	expectedX := p.PositionX + p.VitesseX
	expectedY := p.PositionY + p.VitesseY
	Update_position(p)
	actualX := p.PositionX
	actualY := p.PositionY
	if expectedX != actualX || expectedY != actualY {
		t.Fatal("La particule n'a pas bougé correctement")
	}
}

// particule bouge (VitesseX est positif et VitesseY est négatif)
func TestMixedMovement1(t *testing.T) {
	p := &Particle{
		PositionX: 30,
		PositionY: 40,
		VitesseX:  5,
		VitesseY:  -4,
	}
	expectedX := p.PositionX + p.VitesseX
	expectedY := p.PositionY + p.VitesseY
	Update_position(p)
	actualX := p.PositionX
	actualY := p.PositionY
	if expectedX != actualX || expectedY != actualY {
		t.Fatal("La particule n'a pas bougé correctement")
	}
}

// particule bouge (VitesseX est négatif et VitesseY est positif)
func TestMixedMovement2(t *testing.T) {
	p := &Particle{
		PositionX: 50,
		PositionY: 60,
		VitesseX:  -6,
		VitesseY:  7,
	}
	expectedX := p.PositionX + p.VitesseX
	expectedY := p.PositionY + p.VitesseY
	Update_position(p)
	actualX := p.PositionX
	actualY := p.PositionY
	if expectedX != actualX || expectedY != actualY {
		t.Fatal("La particule n'a pas bougé correctement")
	}
}
