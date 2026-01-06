# go_tp

# MyGeneratorPrime

Générateur d’avis de recherche de pirates de l’univers **One Piece** en Go (Golang).  
Ce projet permet de créer automatiquement des PDFs "Wanted" avec le **nom du pirate**, sa **prime** et son **image**.  

---

##  Initialisation du projet et dépendances Go

# Cloner le projet depuis GitHub :
```bash
git clone https://github.com/aissatou00/go_tp.git
cd go_tp
```

# Installer les dépendances :
go mod tidy


## Structure du projet

my_generator_prime/
├─ assets/ # Image de fond wanted
├─ images/ # Images des pirates
├─ output/ # PDFs générés
├─ pirate/ # Package Pirate
├─ pdf/ # Package PDF
├─ csvparser/ # Package CSV
├─ main.go
├─ go.mod
├─ go.sum
├─ Dockerfile
├─ exemple.csv # Exemple de fichier CSV pour mode FILE
├─ README.md
└─ .gitignore


---

##  Prérequis

- [Go 1.25+](https://golang.org/dl/)  

---

##  Usage en local (sans Docker)

### Mode CLI (1 pirate)

```bash
go run main.go -cli -name "LUFFY" -prime "5000000000" -img "images/luffy.jpg" -out "output"
```

### Mode FILE (CSV)
```bash
go run main.go -file -path "exemple.csv" -out "output"
```

### Usage avec Docker
# Construire l’image

# Depuis la racine du projet :
docker build -t mygeneratorprime .

## Mode CLI
docker run --rm -v ${PWD}/output:/app/output mygeneratorprime \
-cli -name "LUFFY" -prime "5000000000" -img "images/luffy.jpg" -out "output"

## Mode FILE
docker run --rm -v ${PWD}/output:/app/output -v ${PWD}/exemple.csv:/app/exemple.csv mygeneratorprime \
-file -path "exemple.csv" -out "output"