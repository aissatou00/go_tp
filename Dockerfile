# Étape 1 : build
FROM golang:1.25.5 AS builder

WORKDIR /app

# Copier les modules Go
COPY go.mod go.sum ./
RUN go mod download

# Copier tout le projet
COPY . .

# Compiler le binaire
RUN go build -o MyGeneratorPrime main.go

# Étape 2 : image finale légère
FROM debian:bullseye-slim

WORKDIR /app

# Copier le binaire
COPY --from=builder /app/MyGeneratorPrime ./

# Copier les assets et images nécessaires
COPY assets ./assets
COPY images ./images

# Créer dossier output
RUN mkdir -p output

# Commande par défaut
ENTRYPOINT ["./MyGeneratorPrime"]
