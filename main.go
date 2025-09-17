package main

import (
	"CipherVault/crypto"
	"fmt"
)

func main() {
	pass := "password123"
	encr := crypto.EncryptedPassword(pass)
	fmt.Println("Shefr --- ", encr)

	decr := crypto.DecryptedPassword(encr)
	fmt.Println("decr --- ", decr)
}
