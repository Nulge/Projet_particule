package system

import (
	"container/list"
	"project-particles/config"
	"project-particles/particule"
)

// Update mets à jour l'état du système de particules (c'est-à-dire l'état de
// chacune des particules) à chaque pas de temps. Elle est appellée exactement
// 60 fois par seconde (de manière régulière) par la fonction principale du
// projet.
// C'est à vous de développer cette fonction.

var cpt int = 0

func (s *System) Update() {

	// Si le système de particules est vide, on ne fait rien
	if s.Content.Len() != 0 {

		var toRemove []*list.Element

		// boucle pour modifier la position de toute les particule du systéme, donc simuler leur vitesse
		for i := s.Content.Front(); i != nil; i = i.Next() {
			p := i.Value.(*particule.Particle)

			// On marque les particules à supprimer
			if (p.Age > config.General.LifeTimeValue) && config.General.LifeTime {
				toRemove = append(toRemove, i)

			}

			// Condition pour activer la graviter
			if config.General.Gravite {
				particule.Graviter(p)
			} else {
				particule.Update_position(p)
			}

			// Condition pour activer la Variations de couleurs
			if config.General.Variations_couleurs {
				particule.Variations_couleur(p)
			}

			// Condition pour activer la Variations de l'echelles
			if config.General.Variations_echelles {
				particule.Variations_echelle(p)
			}
			p.Age++
		}

		// Suppression des particules après la boucle
		for _, elem := range toRemove {
			s.Content.Remove(elem)
		}

		// Ajout d'une nouvelle particule toutes les "SpawnRate" secondes
		// On utilise un compteur "cpt" qui s'incrémente à chaque appel de la fonction Update

		if config.General.RandomSpawn {
			if cpt >= 60 {
				for i := 0; i < (cpt / 60); i++ {
					newParticule := particule.New_Particule()
					if config.General.Gravite {
						particule.Graviter(newParticule)
						s.Content.PushFront(newParticule)
					} else {
						s.Content.PushFront(newParticule)
					}

				}
				cpt = 0
			} else {
				cpt = cpt + int(config.General.SpawnRate)
			}
		}

	}

}
