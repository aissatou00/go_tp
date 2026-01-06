package main

import (
	"flag"
	"fmt"
	"os"

	"my_generator_prime/csvparser"
	"my_generator_prime/pdf"
	"my_generator_prime/pirate"
)

func main() {
	
	modeCLI := flag.Bool("cli", false, "Mode CLI pour 1 pirate")
	modeFile := flag.Bool("file", false, "Mode FILE pour plusieurs pirates via CSV")

	name := flag.String("name", "", "Nom du pirate (MAJUSCULES)")
	prime := flag.String("prime", "", "Prime du pirate")
	img := flag.String("img", "", "Chemin de l'image")
	out := flag.String("out", "./output", "Dossier de sortie")

	csvPath := flag.String("path", "", "Chemin du fichier CSV pour le mode FILE")

	flag.Parse()

	if _, err := os.Stat(*out); os.IsNotExist(err) {
		if err := os.MkdirAll(*out, 0755); err != nil {
			fmt.Println("Erreur création dossier sortie :", err)
			return
		}
	}

	if *modeCLI {
		if *name == "" || *prime == "" || *img == "" {
			fmt.Println("Erreur : -name, -prime et -img sont obligatoires en mode CLI")
			return
		}

		if _, err := os.Stat(*img); os.IsNotExist(err) {
			fmt.Println("Erreur : l'image n'existe pas :", *img)
			return
		}

		p, err := pirate.New(*name, *prime, *img)
		if err != nil {
			fmt.Println("Erreur :", err)
			return
		}

		saver, err := pdf.New(*out)
		if err != nil {
			fmt.Println("Erreur :", err)
			return
		}

		if err := saver.Save(p); err != nil {
			fmt.Println("Erreur génération PDF :", err)
			return
		}

		fmt.Println("PDF généré avec succès !")
		fmt.Println("Nom  :", p.Name)
		fmt.Println("Prime:", p.Prime)
		fmt.Println("Sortie:", *out)
		return
	}

	if *modeFile {
		if *csvPath == "" {
			fmt.Println("Erreur : -path est obligatoire en mode FILE")
			return
		}

		pirates, err := csvparser.Parse(*csvPath)
		if err != nil {
			fmt.Println("Erreur CSV :", err)
			return
		}

		saver, err := pdf.New(*out)
		if err != nil {
			fmt.Println("Erreur PDF :", err)
			return
		}

		for _, p := range pirates {
			if _, err := os.Stat(p.Img); os.IsNotExist(err) {
				fmt.Println("Erreur : image manquante pour", p.Name, ":", p.Img)
				continue
			}

			if err := saver.Save(p); err != nil {
				fmt.Println("Erreur génération PDF pour", p.Name, ":", err)
				continue
			}
			fmt.Println("PDF généré pour :", p.Name)
		}

		fmt.Println("Tous les PDFs ont été générés dans :", *out)
		return
	}

	fmt.Println("Erreur : vous devez choisir -cli ou -file")
}
