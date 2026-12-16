package main

import "slices"

func suggestions(artistes []Artiste) []string {
	var liste []string
	for _, artiste := range artistes {
		liste = append(liste, artiste.Name+" – artiste/groupe")
		for _, membre := range artiste.Members {
			texte := membre + " – membre"
			if !slices.Contains(liste, texte) {
				liste = append(liste, texte)
			}
		}
	}
	return liste
}
