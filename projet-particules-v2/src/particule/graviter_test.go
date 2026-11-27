package particule

import (
	"testing"
)

// Test pour un cas normal
func TestGraviter(t *testing.T) {
	p := &Particle{
		PositionX: 50,
		PositionY: 60,
		VitesseX:  -6,
		VitesseY:  7,
		Age:       0,
	}

	// calcul attendu
	expectedVitesseY := p.VitesseY + (9.806*(1+p.Age*(1.0/60.0)*0.01))*(1.0/60.0)
	expectePositionX := p.PositionX + p.VitesseX
	expectePositionY := p.PositionY + expectedVitesseY

	Graviter(p)

	if p.PositionX != expectePositionX || p.PositionY != expectePositionY {
		t.Fatalf("La particule n'a pas bougé correctement")
	}

}

// Test pour un cas particulier. Une Particule imobile
func TestGraviter_MixedMovement(t *testing.T) {
	p := &Particle{
		PositionX: 0,
		PositionY: 0,
		VitesseX:  0,
		VitesseY:  0,
		Age:       0,
	}

	// calcul attendu
	expectedVitesseY := p.VitesseY + (9.806*(1+p.Age*(1.0/60.0)*0.01))*(1.0/60.0)
	expectePositionX := p.PositionX + p.VitesseX
	expectePositionY := p.PositionY + expectedVitesseY

	Graviter(p)

	if p.PositionX != expectePositionX || p.PositionY != expectePositionY {
		t.Fatalf("La particule n'a pas bougé correctement")
	}

}

// Test pour l'esthétique
func TestPlui(t *testing.T) {
	p := &Particle{
		ColorBlue:  0,
		ColorGreen: 220,
		ColorRed:   220,
		ScaleX:     1,
		ScaleY:     1,
	}

	expColorBule := 200.0
	expColorGreen := 0.0
	expColorRed := 0.0
	expcaleX := 0.1
	expScaleY := 3.0

	Graviter(p)

	if p.ColorBlue != expColorBule || p.ColorGreen != expColorGreen ||
	   p.ColorRed != expColorRed || p.ScaleX != expcaleX || p.ScaleY != expScaleY {
		t.Fatalf("La particule n'a pas changer correctement")
	}

}
