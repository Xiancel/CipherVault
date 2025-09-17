package crypto

func EncryptedPassword(password string) string {
	result := ""
	for i := 0; i < len(password); i++ {
		b := password[i]

		smesh := (i*7 + 3) % 10

		encryptedchar := b + byte(smesh)
		result += string(encryptedchar)
	}
	return result
}

func DecryptedPassword(encrypt string) string {
	result := ""
	for i := 0; i < len(encrypt); i++ {
		b := encrypt[i]

		smesh := (i*7 + 3) % 10

		decryptedchar := b - byte(smesh)
		result += string(decryptedchar)
	}
	return result
}
