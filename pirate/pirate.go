package pirate

import (
    "errors"
    "strings"
)

type Pirate struct {
	Name  string
	Prime string
	Img   string
}

func New(name, prime, img string) (*Pirate, error){
	if name != strings.ToUpper(name) {
        return nil, errors.New("le nom du pirate doit être en majuscule")
    }
	
	return &Pirate{
		Name:  name,
		Prime: prime,
		Img:   img,
	},nil
}