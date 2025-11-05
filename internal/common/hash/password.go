package hash

import "golang.org/x/crypto/bcrypt"

func HashPassword(pw string) (string, error) {
	// cost = 10 -> 2^10 = 1024
	// cost = 14 -> 2^14 = 16,384
	bytes, err := bcrypt.GenerateFromPassword([]byte(pw), 14)
	return string(bytes), err
}

func CheckPassword(hashedPw, pw string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPw), []byte(pw))
	return err == nil
}
