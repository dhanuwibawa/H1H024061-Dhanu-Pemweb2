package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Klaim menyimpan informasi pengguna di dalam JWT.
type Klaim struct {
	Peran string `json:"peran"`
	jwt.RegisteredClaims
}

// TerbitkanToken membuat JWT untuk pengguna.
func TerbitkanToken(
	id uint,
	peran string,
	secret string,
	ttlMenit int,
) (string, error) {
	waktuSekarang := time.Now()

	klaim := Klaim{
		Peran: peran,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(id), 10),
			Issuer:    "latihan-fiber-api",
			IssuedAt:  jwt.NewNumericDate(waktuSekarang),
			ExpiresAt: jwt.NewNumericDate(waktuSekarang.Add(time.Duration(ttlMenit) * time.Minute)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, klaim)

	return token.SignedString([]byte(secret))
}

// PeriksaToken memeriksa validitas JWT.
func PeriksaToken(tokenString string, secret string) (*Klaim, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&Klaim{},
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}

			return []byte(secret), nil
		},
	)

	if err != nil {
		return nil, err
	}

	klaim, ok := token.Claims.(*Klaim)
	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return klaim, nil
}

// HashToken menghasilkan SHA-256 dari token JWT.
func HashToken(tokenString string) string {
	hash := sha256.Sum256([]byte(tokenString))
	return hex.EncodeToString(hash[:])
}
